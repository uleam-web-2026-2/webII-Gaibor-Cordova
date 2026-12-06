package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-chi/httprate"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/alquileres"
	alquileresHTTP "github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/alquileres/http"
	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/alquileres/repositorio"
	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/alquileres/services"
	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/config"
	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/sesion"
)

// origenFront es el único front que puede leer las respuestas (CORS) y
// abrir el WebSocket. Se escribe una vez, igual que en la barra del navegador.
const origenFront = "http://localhost:5173"

func main() {
	reset := flag.Bool("reset", false, "borra las tablas y arranca con la base vacía")
	migrar := flag.Bool("migrar", false, "ejecuta migraciones, siembra y permisos del usuario API")
	flag.Parse()

	cfg, err := config.Cargar()
	if err != nil {
		log.Fatal("configuración: ", err)
	}

	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		log.Fatal("no se pudo conectar: ", err)
	}

	if *reset || *migrar {
		if *reset {
			db.Migrator().DropTable(
				&alquileres.Detalle{},
				&alquileres.Alquiler{},
				&alquileres.Unidad{},
				&alquileres.Equipo{},
				&alquileres.Evento{},
				&alquileres.Usuario{},
				&sesion.Usuario{}, // Borra también la tabla de cuentas
			)
		}

		err = db.Debug().AutoMigrate(
			&alquileres.Usuario{},
			&alquileres.Evento{},
			&alquileres.Equipo{},
			&alquileres.Unidad{},
			&alquileres.Alquiler{},
			&alquileres.Detalle{},
			&sesion.Usuario{}, // Crea la tabla de cuentas para el login
		)
		if err != nil {
			log.Fatal("no se pudo migrar: ", err)
		}

		alquileres.SembrarDatos(db)

		// Siembra los usuarios de ejemplo para el login
		if err := sesion.Sembrar(db); err != nil {
			log.Fatal("no se pudieron sembrar los usuarios: ", err)
		}

		if *migrar {
			configurarUsuarioAPI(db)
			log.Println("migración y permisos de mínimo privilegio listos")
			return
		}
	}

	r := chi.NewRouter()

	// CORS arriba de todo: responde las peticiones previas (OPTIONS), que
	// no tienen manejador. Mínimo privilegio: se nombra el front, no "*".
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{origenFront},
		AllowedMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE"},
		AllowedHeaders: []string{"Authorization", "Content-Type"},
		MaxAge:         300,
	}))
	r.Use(middleware.ClientIPFromRemoteAddr) // anota la IP del cliente
	r.Use(middleware.Logger)

	// Configura los tokens usando la variable de entorno CLAVE_FIRMA
	tokens := sesion.NuevosTokens(cfg.ClaveFirma)
	login := &sesion.Manejador{DB: db, Tokens: tokens}

	// Pública, pero con límite: 5 intentos por minuto por IP. El sexto, 429.
	r.With(httprate.LimitBy(5, time.Minute, porIP)).Post("/login", login.Login)

	// Extraemos la conexión nativa de base de datos que sqlc necesita
	conexion, err := db.DB()
	if err != nil {
		log.Fatal("no se pudo obtener la conexión: ", err)
	}

	// 1. Instanciamos el repositorio base de GORM
	repoGorm := &repositorio.AlquilerGormRepo{DB: db}

	// 2. Lo envolvemos con el repositorio de sqlc
	repoSqlc := repositorio.NuevoAlquilerSqlc(repoGorm, conexion)

	// 3. Pasamos el repositorio mixto (que cumple la interfaz) al servicio
	servicioAlquileres := services.NuevoServicio(repoSqlc)

	// Los avisos: el servicio avisa al dueño cuando cambia su alquiler.
	avisos := alquileresHTTP.NuevosAvisos(tokens, origenFront)
	servicioAlquileres.AvisarCon(avisos)

	// 4. El manejador recibe el servicio
	manejadorAlquileres := alquileresHTTP.NuevoManejador(servicioAlquileres)

	// Registramos las rutas pasándole los tokens al manejador HTTP
	manejadorAlquileres.Rutas(r, tokens)
	r.Get("/ws", avisos.Conectar) // fuera del guardia: el token va en la dirección

	log.Println("escuchando en el puerto", cfg.Puerto)
	log.Fatal(http.ListenAndServe(":"+cfg.Puerto, r))
}

// porIP dice a quién se le cuenta cada petición: a la IP que anotó
// ClientIPFromRemoteAddr, la de la conexión. No se lee ninguna cabecera
// que el cliente pueda escribir.
func porIP(r *http.Request) (string, error) {
	ip := middleware.GetClientIP(r.Context())
	return httprate.CanonicalizeIP(ip), nil
}

// configurarUsuarioAPI crea el usuario de la API sin superusuario y le otorga
// únicamente los permisos necesarios tabla por tabla.
func configurarUsuarioAPI(db *gorm.DB) {
	usuario := os.Getenv("API_DB_USER")
	clave := os.Getenv("API_DB_PASSWORD")
	if usuario == "" || clave == "" {
		log.Fatal("faltan API_DB_USER o API_DB_PASSWORD para configurar el usuario de la API")
	}

	crearRol := fmt.Sprintf(`
		DO $$
		BEGIN
			IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = '%s') THEN
				CREATE ROLE %s LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE PASSWORD '%s';
			ELSE
				ALTER ROLE %s WITH LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE PASSWORD '%s';
			END IF;
		END $$;`, usuario, usuario, clave, usuario, clave)

	if err := db.Exec(crearRol).Error; err != nil {
		log.Fatal("error creando rol de API: ", err)
	}

	permisos := []string{
		fmt.Sprintf("GRANT CONNECT ON DATABASE equiprent TO %s", usuario),
		fmt.Sprintf("GRANT USAGE ON SCHEMA public TO %s", usuario),
		fmt.Sprintf("REVOKE ALL ON ALL TABLES IN SCHEMA public FROM %s", usuario),
		// Tablas de solo lectura para la API
		fmt.Sprintf("GRANT SELECT ON TABLE cuentas, usuarios, eventos, equipos TO %s", usuario),
		// Unidades: lectura y actualización de estado
		fmt.Sprintf("GRANT SELECT, UPDATE ON TABLE unidads TO %s", usuario),
		// Alquileres y detalles: lectura, creación y cambio de estado
		fmt.Sprintf("GRANT SELECT, INSERT, UPDATE ON TABLE alquilers TO %s", usuario),
		fmt.Sprintf("GRANT SELECT, INSERT ON TABLE detalles TO %s", usuario),
		// Secuencias para poder hacer INSERT con ID autoincremental
		fmt.Sprintf("GRANT USAGE, SELECT ON SEQUENCE alquilers_id_seq, detalles_id_seq TO %s", usuario),
	}

	for _, q := range permisos {
		if err := db.Exec(q).Error; err != nil {
			log.Fatalf("error aplicando permiso (%s): %v", q, err)
		}
	}
}