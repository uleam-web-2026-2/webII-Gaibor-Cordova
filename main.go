package main

import (
	"flag"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/uleam-web-2026-2/webII-Gaibor-Alcivar/internal/config"
	"github.com/uleam-web-2026-2/webII-Gaibor-Alcivar/internal/pedidos"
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
		db.Migrator().DropTable(&pedidos.Pedido{}, &pedidos.Mesa{})
	}

	err = db.Debug().AutoMigrate(&pedidos.Mesa{}, &pedidos.Pedido{})
	if err != nil {
		log.Fatal(err)
	}

	pedidos.Sembrar(db)

	
	r := chi.NewRouter()
	(&pedidos.Manejador{DB: db}).Rutas(r)

	
	log.Println("escuchando en el puerto", cfg.Puerto)
	log.Fatal(http.ListenAndServe(":"+cfg.Puerto, r))
}