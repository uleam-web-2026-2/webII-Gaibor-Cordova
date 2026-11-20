package main

import (
	"flag"
	"log"
	"net/http"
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

func main() {
	reset := flag.Bool("reset", false, "borra las tablas y arranca con la base vacía")
	flag.Parse()

	cfg, err := config.Cargar()
	if err != nil {
		log.Fatal("configuración: ", err)
	}

	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		log.Fatal("no se pudo conectar: ", err)
	}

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
		log.Fatal(err)
	}

	alquileres.SembrarDatos(db)

	// Siembra los usuarios de ejemplo para el login
	if err := sesion.Sembrar(db); err != nil {
		log.Fatal("no se pudieron sembrar los usuarios: ", err)
	}

	r := chi.NewRouter()

	// CORS arriba de todo: responde las peticiones previas (OPTIONS), que
	// no tienen manejador. Mínimo privilegio: se nombra el front, no "*".
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"http://localhost:5173"},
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

	// 4. El manejador recibe el servicio
	manejadorAlquileres := alquileresHTTP.NuevoManejador(servicioAlquileres)

	// Registramos las rutas pasándole los tokens al manejador HTTP
	manejadorAlquileres.Rutas(r, tokens)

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
