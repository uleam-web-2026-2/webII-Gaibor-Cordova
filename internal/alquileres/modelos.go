package alquileres

import (
	"time"

	"gorm.io/gorm"
)

// Usuario representa los roles en el sistema (Admin, Operario, Cliente)
type Usuario struct {
	gorm.Model
	Nombre string `gorm:"size:100;not null" json:"nombre"`
	Email  string `gorm:"unique;not null" json:"email"`
	Rol    string `gorm:"type:varchar(20);not null" json:"rol"` // 'Admin', 'Operario', 'Cliente'
}

// Equipo es el catálogo general (ej. Taladro Bosch)
type Equipo struct {
	gorm.Model
	Nombre           string   `gorm:"size:150;not null" json:"nombre"`
	TarifaDiaria     float64  `gorm:"not null" json:"tarifa_diaria"`
	DepositoGarantia float64  `gorm:"not null" json:"deposito_garantia"`
	Unidades         []Unidad `json:"unidades,omitempty"` // Relación 1:N
}

// Unidad es el inventario físico real con número de serie
type Unidad struct {
	gorm.Model
	EquipoID     uint   `gorm:"not null" json:"equipo_id"`
	NumeroSerie  string `gorm:"unique;not null" json:"numero_serie"`
	EstadoFisico string `gorm:"type:varchar(30);default:'Disponible'" json:"estado_fisico"`
}

// Alquiler es la cabecera transaccional y maneja la máquina de estados
type Alquiler struct {
	gorm.Model
	UsuarioID   uint      `gorm:"not null" json:"usuario_id"`
	Estado      string    `gorm:"type:varchar(30);default:'Cotizacion'" json:"estado"` // 'Cotizacion', 'Reservado', 'En Curso', 'Finalizado', 'En Mora', 'Con Incidencias'
	FechaInicio time.Time `gorm:"not null" json:"fecha_inicio"`
	FechaFin    time.Time `gorm:"not null" json:"fecha_fin"`
	Total       float64   `gorm:"not null" json:"total"`
	Detalles    []Detalle `json:"detalles,omitempty"` // Relación 1:N
}

// Detalle representa las unidades físicas específicas alquiladas
type Detalle struct {
	gorm.Model
	AlquilerID uint    `gorm:"not null" json:"alquiler_id"`
	UnidadID   uint    `gorm:"not null" json:"unidad_id"`
	Precio     float64 `gorm:"not null" json:"precio"`
}