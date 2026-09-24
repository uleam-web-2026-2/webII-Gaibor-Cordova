package pedidos

// Mesa es el lado del UNO
type Mesa struct {
	ID      uint     `json:"id"`
	Numero  int      `json:"numero"`
	Pedidos []Pedido `json:"pedidos" gorm:"foreignKey:MesaID"`
}

// Pedido es el lado de los MUCHOS (entidad con estados)
type Pedido struct {
	ID          uint   `json:"id"`
	Descripcion string `json:"descripcion"`
	Estado      string `json:"estado"`
	MesaID      uint   `json:"mesa_id"` // Llave foránea
}

// Mapa de estados válidos
var estadosValidos = map[string]bool{
	"pendiente":  true,
	"preparando": true,
	"entregado":  true,
}