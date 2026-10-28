package main

import (
	"flag"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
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

	// Configura los tokens usando la variable de entorno CLAVE_FIRMA
	tokens := sesion.NuevosTokens(cfg.ClaveFirma)
	login := &sesion.Manejador{DB: db, Tokens: tokens}

	// Puerta pública para conseguir el token
	r.Post("/login", login.Login)

	// Inicializamos las 3 capas de la entidad principal (alquileres)
	// 1. Usamos el constructor específico de GORM que devuelve la interfaz
	repoAlquileres := repositorio.NuevoRepositorioGorm(db)
	// 2. Pasamos la interfaz al servicio
	servicioAlquileres := services.NuevoServicio(repoAlquileres)
	// 3. El manejador solo recibe el servicio, ya no el repositorio
	manejadorAlquileres := alquileresHTTP.NuevoManejador(servicioAlquileres)

	// Registramos las rutas pasándole los tokens al manejador HTTP
	manejadorAlquileres.Rutas(r, tokens)

	log.Println("escuchando en el puerto", cfg.Puerto)
	log.Fatal(http.ListenAndServe(":"+cfg.Puerto, r))
}
