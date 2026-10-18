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
	Password string `gorm:"not null" json:"-"`
	Rol    string `gorm:"type:varchar(20);not null" json:"rol"` 
}

// NUEVA ENTIDAD: Evento (Para dar contexto al alquiler)
type Evento struct {
	gorm.Model
	Nombre      string     `gorm:"size:150;not null" json:"nombre"`       // ej: "Boda de Carlos y Ana"
	Tipo        string     `gorm:"size:50;not null" json:"tipo"`          // ej: "Social", "Corporativo", "Académico"
	Ubicacion   string     `gorm:"size:200;not null" json:"ubicacion"`    // ej: "Playa El Murciélago", "Auditorio ULEAM"
	Alquileres  []Alquiler `json:"alquileres,omitempty"`                  // Relación 1:N
}

// Equipo es el catálogo general
type Equipo struct {
	gorm.Model
	Nombre           string   `gorm:"size:150;not null" json:"nombre"`
	TarifaDiaria     float64  `gorm:"not null" json:"tarifa_diaria"`
	DepositoGarantia float64  `gorm:"not null" json:"deposito_garantia"`
	Unidades         []Unidad `json:"unidades,omitempty"` 
}

// Unidad es el inventario físico real
type Unidad struct {
	gorm.Model
	EquipoID     uint   `gorm:"not null" json:"equipo_id"`
	NumeroSerie  string `gorm:"unique;not null" json:"numero_serie"`
	EstadoFisico string `gorm:"type:varchar(30);default:'Disponible'" json:"estado_fisico"`
}

// Alquiler es la cabecera transaccional
type Alquiler struct {
	gorm.Model
	UsuarioID   uint      `gorm:"not null" json:"usuario_id"`
	EventoID    uint      `gorm:"not null" json:"evento_id"` // LLAVE FORÁNEA HACIA EVENTO
	Evento      Evento    `gorm:"foreignKey:EventoID" json:"evento,omitempty"` // Relación para que GORM traiga los datos
	Estado      string    `gorm:"type:varchar(30);default:'Cotizacion'" json:"estado"` 
	FechaInicio time.Time `gorm:"not null" json:"fecha_inicio"`
	FechaFin    time.Time `gorm:"not null" json:"fecha_fin"`
	Total       float64   `gorm:"not null" json:"total"`
	Detalles    []Detalle `json:"detalles,omitempty"` 
}

// Detalle representa las unidades físicas alquiladas
type Detalle struct {
	gorm.Model
	AlquilerID uint    `gorm:"not null" json:"alquiler_id"`
	UnidadID   uint    `gorm:"not null" json:"unidad_id"`
	Precio     float64 `gorm:"not null" json:"precio"`
}