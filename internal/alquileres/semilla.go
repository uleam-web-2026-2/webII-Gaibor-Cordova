package alquileres

import (
	"log"
	"time"

	"gorm.io/gorm"
)

// SembrarDatos inyecta datos iniciales para probar el sistema
func SembrarDatos(db *gorm.DB) {
	// 1. Verificar si ya hay datos (para no duplicar)
	var count int64
	db.Model(&Usuario{}).Count(&count)
	if count > 0 {
		log.Println("La base de datos ya tiene datos iniciales.")
		return
	}

	// 2. Crear Usuarios (Roles)
	usuarios := []Usuario{
		{Nombre: "Admin Sistema", Email: "admin@equiprent.com", Rol: "Admin"},
		{Nombre: "Juan Operario", Email: "bodega@equiprent.com", Rol: "Operario"},
		{Nombre: "Constructora Manta", Email: "contacto@constructoramanta.com", Rol: "Cliente"},
	}
	db.Create(&usuarios)

	// 3. Crear Equipos (Catálogo)
	equipos := []Equipo{
		{Nombre: "Concretera 1 Saco", TarifaDiaria: 25.0, DepositoGarantia: 100.0},
		{Nombre: "Taladro Percutor Industrial", TarifaDiaria: 10.0, DepositoGarantia: 50.0},
	}
	db.Create(&equipos)

	// 4. Crear Unidades Físicas (Inventario real en bodega)
	unidades := []Unidad{
		{EquipoID: equipos[0].ID, NumeroSerie: "CONC-001", EstadoFisico: "Disponible"},
		{EquipoID: equipos[0].ID, NumeroSerie: "CONC-002", EstadoFisico: "Disponible"},
		{EquipoID: equipos[1].ID, NumeroSerie: "TAL-001", EstadoFisico: "Disponible"},
		{EquipoID: equipos[1].ID, NumeroSerie: "TAL-002", EstadoFisico: "En Mantenimiento"}, // Unidad rota para pruebas
	}
	db.Create(&unidades)

	// 5. Crear un Alquiler de prueba en estado Reservado
	alquiler := Alquiler{
		UsuarioID:   usuarios[2].ID,
		Estado:      "Reservado",
		FechaInicio: time.Now().Add(24 * time.Hour),     // Mañana
		FechaFin:    time.Now().Add(4 * 24 * time.Hour), // En 4 días
		Total:       25.0,
	}
	db.Create(&alquiler)

	// Agregar el detalle (se lleva la Concretera CONC-001)
	detalle := Detalle{
		AlquilerID: alquiler.ID,
		UnidadID:   unidades[0].ID,
		Precio:     25.0,
	}
	db.Create(&detalle)

	log.Println("Datos semilla insertados correctamente.")
}