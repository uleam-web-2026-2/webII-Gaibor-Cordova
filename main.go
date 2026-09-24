package main

import (
	"flag"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/uleam-web-2026-2/webII-Gaibor-Alcivar/internal/pedidos"
) 

func main() {
	reset := flag.Bool("reset", false, "borra las tablas y arranca con la base vacía")
	flag.Parse()

	
	dsn := "host=localhost port=5432 user=postgres password=pasarelsemestre2 dbname=cafeteria"
	db, err := gorm.Open(postgres.Open(dsn))
	if err != nil {
		log.Fatal(err)
	}

	if *reset {
		
		db.Migrator().DropTable(&pedidos.Pedido{}, &pedidos.Mesa{})
	}

	// AutoMigrate
	err = db.Debug().AutoMigrate(&pedidos.Mesa{}, &pedidos.Pedido{})
	if err != nil {
		log.Fatal(err)
	}

	pedidos.Sembrar(db)

	r := chi.NewRouter()

	(&pedidos.Manejador{DB: db}).Rutas(r)

	log.Println("Servidor corriendo en puerto 8080...")
	log.Fatal(http.ListenAndServe(":8080", r))
}