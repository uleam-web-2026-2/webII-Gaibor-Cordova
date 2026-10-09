package main

import (
	"flag"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/config"
	// Fíjate en esta línea 13: ya dice alquileres en lugar de pedidos
	"github.com/uleam-web-2026-2/webII-Gaibor-Cordova/internal/alquileres" 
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
			&alquileres.Usuario{},
		)
	}

	err = db.Debug().AutoMigrate(
		&alquileres.Usuario{},
		&alquileres.Equipo{},
		&alquileres.Unidad{},
		&alquileres.Alquiler{},
		&alquileres.Detalle{},
	)
	if err != nil {
		log.Fatal(err)
	}

	alquileres.SembrarDatos(db)

	r := chi.NewRouter()
	(&alquileres.Handler{DB: db}).Rutas(r)

	log.Println("escuchando en el puerto", cfg.Puerto)
	log.Fatal(http.ListenAndServe(":"+cfg.Puerto, r))
}