package alquileres

import (
	"log"
	"time"

	"gorm.io/gorm"
	"golang.org/x/crypto/bcrypt"
)

func SembrarDatos(db *gorm.DB) {
	var count int64
	db.Model(&Usuario{}).Count(&count)
	if count > 0 {
		return
	}

	hashAdmin, _ := bcrypt.GenerateFromPassword([]byte("admin-2026"), bcrypt.DefaultCost)
	hashOperario, _ := bcrypt.GenerateFromPassword([]byte("operario-2026"), bcrypt.DefaultCost)
	hashCliente, _ := bcrypt.GenerateFromPassword([]byte("cliente-2026"), bcrypt.DefaultCost)

	usuarios := []Usuario{
		{Nombre: "Admin Sistema", Email: "admin@equiprent.com", Password: string(hashAdmin), Rol: "Admin"},
		{Nombre: "Juan Operario", Email: "bodega@equiprent.com", Password: string(hashOperario), Rol: "Operario"},
		{Nombre: "Productora Manabí", Email: "contacto@productoramanabi.com", Password: string(hashCliente), Rol: "Cliente"},
	}
	db.Create(&usuarios)

	// 2. Eventos (Faltaba esto para que no dé error de llave foránea)
	eventos := []Evento{
		{Nombre: "Conferencia Ingeniería", Tipo: "Académico", Ubicacion: "Auditorio Principal ULEAM"},
		{Nombre: "Boda en la Playa", Tipo: "Social", Ubicacion: "Playa El Murciélago"},
	}
	db.Create(&eventos)

	// 3. Equipos
	equipos := []Equipo{
		{Nombre: "Silla Tiffany Blanca", TarifaDiaria: 2.50, DepositoGarantia: 10.0},
		{Nombre: "Parlante Amplificado JBL", TarifaDiaria: 40.0, DepositoGarantia: 200.0},
	}
	db.Create(&equipos)

	// 4. Unidades
	unidades := []Unidad{
		{EquipoID: equipos[0].ID, NumeroSerie: "TIF-001", EstadoFisico: "Disponible"},
		{EquipoID: equipos[0].ID, NumeroSerie: "TIF-002", EstadoFisico: "Disponible"},
		{EquipoID: equipos[1].ID, NumeroSerie: "JBL-001", EstadoFisico: "Disponible"},
	}
	db.Create(&unidades)

	// 5. Alquiler
	alquiler := Alquiler{
		UsuarioID:   usuarios[2].ID,
		EventoID:    eventos[0].ID, // Aquí ya toma el ID correcto
		Estado:      "Cotizacion",
		FechaInicio: time.Now().Add(24 * time.Hour),
		FechaFin:    time.Now().Add(48 * time.Hour),
		Total:       45.0,
	}
	db.Create(&alquiler)

	// 6. Detalles
	detalles := []Detalle{
		{AlquilerID: alquiler.ID, UnidadID: unidades[0].ID, Precio: 2.50},
		{AlquilerID: alquiler.ID, UnidadID: unidades[1].ID, Precio: 2.50},
		{AlquilerID: alquiler.ID, UnidadID: unidades[2].ID, Precio: 40.0},
	}
	db.Create(&detalles)

	log.Println("Datos semilla insertados correctamente.")
}
