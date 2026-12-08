package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"log/slog"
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
	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/cola"
	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/config"
	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/graphql"
	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/ia"
	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/mcp"
	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/sesion"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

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
				&alquileres.SolicitudPago{},
				&alquileres.Detalle{},
				&alquileres.Alquiler{},
				&alquileres.Unidad{},
				&alquileres.Equipo{},
				&alquileres.Evento{},
				&alquileres.Usuario{},
				&sesion.Usuario{},
			)
		}

		err = db.Debug().AutoMigrate(
			&alquileres.Usuario{},
			&alquileres.Evento{},
			&alquileres.Equipo{},
			&alquileres.Unidad{},
			&alquileres.Alquiler{},
			&alquileres.Detalle{},
			&alquileres.SolicitudPago{},
			&sesion.Usuario{},
		)
		if err != nil {
			log.Fatal("no se pudo migrar: ", err)
		}

		alquileres.SembrarDatos(db)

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

	// CORS arriba de todo: usa los orígenes configurados en ORIGENES_PERMITIDOS
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.Origenes,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE"},
		AllowedHeaders:   []string{"Authorization", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           300,
	}))
	r.Use(ipDelCliente(cfg.CabeceraIP)) // anota la IP real del cliente
	r.Use(middleware.Logger)

	// Endpoint de salud para Render y evaluación automática
	r.Get("/salud", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	tokens := sesion.NuevosTokens(cfg.ClaveFirma)
	login := &sesion.Manejador{DB: db, Tokens: tokens}

	// Pública, con límite: 5 intentos por minuto por IP. El sexto responde 429.
	r.With(httprate.LimitBy(5, time.Minute, porIP)).Post("/login", login.Login)

	conexion, err := db.DB()
	if err != nil {
		log.Fatal("no se pudo obtener la conexión: ", err)
	}

	repoGorm := &repositorio.AlquilerGormRepo{DB: db}
	repoSqlc := repositorio.NuevoAlquilerSqlc(repoGorm, conexion)
	servicioAlquileres := services.NuevoServicio(repoSqlc)

	// Conectamos el repositorio de pagos
	servicioAlquileres.CobrarCon(&repositorio.PagosGorm{DB: db})

	// Los avisos: pasamos los orígenes permitidos para el WebSocket
	avisos := alquileresHTTP.NuevosAvisos(tokens, cfg.Origenes[0])
	servicioAlquileres.AvisarCon(avisos)

	manejadorAlquileres := alquileresHTTP.NuevoManejador(servicioAlquileres)
	manejadorAlquileres.Rutas(r, tokens)
	manejadorAlquileres.RutasDePago(r, tokens)

	// Asistente de IA con dos proveedores (Gemini / Groq) y límite por usuario
	modeloIA := ia.ElegirProveedor(cfg.ProveedorIA, cfg.IAKey, cfg.GroqKey)
	asistenteIA := ia.NuevoAsistente(db, modeloIA)
	manejadorIA := ia.Manejador{Asistente: asistenteIA}
	manejadorIA.Rutas(r, tokens)

	// Reportes operativos con GraphQL
	manejadorGraphQL := &graphql.Manejador{DB: db}
	manejadorGraphQL.Rutas(r, tokens)

	r.Get("/ws", avisos.Conectar)

	// Servidor MCP (Streamable HTTP) dentro de la API principal
	r.Handle("/mcp", &mcp.Manejador{Servicio: servicioAlquileres, Tokens: tokens})

	// Escucha en segundo plano las respuestas del microservicio de pagos
	go cola.Escuchar(
		context.Background(),
		conexion,
		services.TemaCobroResuelto,
		2*time.Second,
		alquileresHTTP.AtenderCobros(servicioAlquileres),
	)

	log.Println("escuchando en el puerto", cfg.Puerto)
	log.Fatal(http.ListenAndServe(":"+cfg.Puerto, r))
}

// ipDelCliente elige de dónde sale la IP. En local (sin cabecera), de la conexión.
// En Render, lee la cabecera que pone Cloudflare (CF-Connecting-IP).
func ipDelCliente(cabecera string) func(http.Handler) http.Handler {
	if cabecera == "" {
		return middleware.ClientIPFromRemoteAddr
	}
	return middleware.ClientIPFromHeader(cabecera)
}

func porIP(r *http.Request) (string, error) {
	ip := middleware.GetClientIP(r.Context())
	return httprate.CanonicalizeIP(ip), nil
}

// configurarUsuarioAPI otorga únicamente los permisos necesarios tabla por tabla
// al rol de la API previamente creado y configura el esquema de la cola.
func configurarUsuarioAPI(db *gorm.DB) {
	usuario := os.Getenv("API_DB_USER")
	clave := os.Getenv("API_DB_PASSWORD")
	if usuario == "" {
		log.Fatal("falta API_DB_USER para configurar los permisos de la API")
	}

	// Si se provee clave (en local), crea o actualiza el rol; en Neon se crea antes por SQL
	if clave != "" {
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
	}

	// Asegura que el rol pagos_cola exista (para local o si no se creó antes en Neon)
	claveCola := os.Getenv("PAGOS_COLA_PASSWORD")
	if claveCola == "" {
		claveCola = "pagos_cola_local"
	}
	crearRolCola := fmt.Sprintf(`
		DO $$
		BEGIN
			IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'pagos_cola') THEN
				CREATE ROLE pagos_cola LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE PASSWORD '%s';
			END IF;
		END $$;`, claveCola)
	if err := db.Exec(crearRolCola).Error; err != nil {
		log.Fatal("error asegurando rol pagos_cola: ", err)
	}

	// Crea el esquema y tabla de la cola si no existen
	esquemaCola := []string{
		"CREATE SCHEMA IF NOT EXISTS cola",
		`CREATE TABLE IF NOT EXISTS cola.mensajes (
			id bigserial PRIMARY KEY,
			tema text NOT NULL,
			cuerpo text NOT NULL,
			creado_en timestamptz NOT NULL DEFAULT now(),
			procesado_en timestamptz
		)`,
		"CREATE INDEX IF NOT EXISTS idx_cola_pendientes ON cola.mensajes (tema, id) WHERE procesado_en IS NULL",
	}
	for _, q := range esquemaCola {
		if err := db.Exec(q).Error; err != nil {
			log.Fatalf("error creando esquema cola (%s): %v", q, err)
		}
	}

	var nombreBD string
	if err := db.Raw("SELECT current_database()").Scan(&nombreBD).Error; err != nil {
		log.Fatal("no se pudo obtener el nombre de la base de datos: ", err)
	}

	permisos := []string{
		fmt.Sprintf("GRANT CONNECT ON DATABASE %s TO %s", nombreBD, usuario),
		fmt.Sprintf("GRANT CONNECT ON DATABASE %s TO pagos_cola", nombreBD),
		fmt.Sprintf("GRANT USAGE ON SCHEMA public TO %s", usuario),
		fmt.Sprintf("REVOKE ALL ON ALL TABLES IN SCHEMA public FROM %s", usuario),
		fmt.Sprintf("GRANT SELECT ON TABLE cuentas, usuarios, eventos, equipos TO %s", usuario),
		fmt.Sprintf("GRANT SELECT, UPDATE ON TABLE unidads TO %s", usuario),
		fmt.Sprintf("GRANT SELECT, INSERT, UPDATE ON TABLE alquilers, solicitud_pagos TO %s", usuario),
		fmt.Sprintf("GRANT SELECT, INSERT ON TABLE detalles TO %s", usuario),
		fmt.Sprintf("GRANT USAGE, SELECT ON SEQUENCE alquilers_id_seq, detalles_id_seq, solicitud_pagos_id_seq TO %s", usuario),
		fmt.Sprintf("GRANT USAGE ON SCHEMA cola TO %s, pagos_cola", usuario),
		fmt.Sprintf("GRANT SELECT, INSERT, UPDATE ON cola.mensajes TO %s, pagos_cola", usuario),
		fmt.Sprintf("GRANT USAGE ON SEQUENCE cola.mensajes_id_seq TO %s, pagos_cola", usuario),
	}

	for _, q := range permisos {
		if err := db.Exec(q).Error; err != nil {
			log.Fatalf("error aplicando permiso (%s): %v", q, err)
		}
	}
}