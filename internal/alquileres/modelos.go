package alquileres

import (
	"time"

	"gorm.io/gorm"
)

// Usuario representa los roles en el sistema (Admin, Operario, Cliente)
type Usuario struct {
	gorm.Model
	Nombre   string `gorm:"size:100;not null" json:"nombre"`
	Email    string `gorm:"unique;not null" json:"email"`
	Password string `gorm:"not null" json:"-"`
	Rol      string `gorm:"type:varchar(20);not null" json:"rol"`
}

// NUEVA ENTIDAD: Evento (Para dar contexto al alquiler)
type Evento struct {
	gorm.Model
	Nombre     string     `gorm:"size:150;not null" json:"nombre"`    // ej: "Boda de Carlos y Ana"
	Tipo       string     `gorm:"size:50;not null" json:"tipo"`       // ej: "Social", "Corporativo", "Académico"
	Ubicacion  string     `gorm:"size:200;not null" json:"ubicacion"` // ej: "Playa El Murciélago", "Auditorio ULEAM"
	Alquileres []Alquiler `json:"alquileres,omitempty"`               // Relación 1:N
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
	UsuarioID   uint      `gorm:"not null"`
	EventoID    uint      `gorm:"not null"`          // LLAVE FORÁNEA HACIA EVENTO
	Evento      Evento    `gorm:"foreignKey:EventoID"` // Relación para que GORM traiga los datos
	Estado      string    `gorm:"type:varchar(30);default:'Cotizacion'"`
	FechaInicio time.Time `gorm:"not null"`
	FechaFin    time.Time `gorm:"not null"`
	Total       float64   `gorm:"not null"`
	Detalles    []Detalle // Sin etiquetas
}

// Detalle representa las unidades físicas alquiladas
type Detalle struct {
	gorm.Model
	AlquilerID uint    `gorm:"not null" json:"alquiler_id"`
	UnidadID   uint    `gorm:"not null" json:"unidad_id"`
	Precio     float64 `gorm:"not null" json:"precio"`
}

// SolicitudPago guarda el historial de cobros pedidos (tarjeta, efectivo o DeUna)
type SolicitudPago struct {
	gorm.Model
	AlquilerID   uint       `gorm:"not null;index" json:"alquiler_id"`
	Clave        string     `gorm:"size:64;uniqueIndex;not null" json:"-"`
	MedioPago    string     `gorm:"size:20;default:'tarjeta'" json:"medio_pago"`
	Referencia   string     `gorm:"size:64;index" json:"referencia,omitempty"`
	Comprobante  string     `gorm:"size:100" json:"comprobante,omitempty"`
	VenceEn      *time.Time `json:"vence_en,omitempty"`
	Monto        int        `gorm:"not null" json:"monto"` // en centavos
	Cupon        string     `gorm:"size:50" json:"cupon"`
	Estado       string     `gorm:"size:20;not null" json:"estado"` // pendiente, por_confirmar, aprobado, rechazado, anulado, vencido
	MontoCobrado int        `gorm:"not null" json:"monto_cobrado"`
	Motivo       string     `gorm:"size:200" json:"motivo"`
}

const (
	TemaCobroPedido   = "cobro_pedido"
	TemaCobroResuelto = "cobro_resuelto"

	PagoPendiente    = "pendiente"
	PagoPorConfirmar = "por_confirmar"
	PagoAprobado     = "aprobado"
	PagoRechazado    = "rechazado"
	PagoAnulado      = "anulado"
	PagoVencido      = "vencido"

	MedioTarjeta  = "tarjeta"
	MedioEfectivo = "efectivo"
	MedioDeUna    = "deuna"
)

// PedidoCobro es el mensaje que la API deja en la cola para el microservicio pagos
type PedidoCobro struct {
	Clave      string `json:"clave"`
	AlquilerID uint   `json:"alquiler_id"`
	Monto      int    `json:"monto"` // centavos
	Cupon      string `json:"cupon"`
	Tarjeta    string `json:"tarjeta"`
}

// CobroResuelto es el mensaje que pagos devuelve cuando termina de cobrar
type CobroResuelto struct {
	Clave        string `json:"clave"`
	AlquilerID   uint   `json:"alquiler_id"`
	Estado       string `json:"estado"` // aprobado o rechazado
	MontoCobrado int    `json:"monto_cobrado"`
	Motivo       string `json:"motivo"`
}