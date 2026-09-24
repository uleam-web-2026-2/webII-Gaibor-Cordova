package pedidos

import "gorm.io/gorm"

func Sembrar(db *gorm.DB) {
	var total int64
	db.Model(&Pedido{}).Count(&total)
	if total > 0 {
		return
	}
	datos := []Mesa{
		{
			Numero: 1,
			Pedidos: []Pedido{
				{Descripcion: "2 Cafés americanos", Estado: "entregado"},
				{Descripcion: "1 Tostada mixta", Estado: "preparando"},
			},
		},
		{
			Numero: 2,
			Pedidos: []Pedido{
				{Descripcion: "1 Latte macchiato", Estado: "pendiente"},
			},
		},
	}
	db.Create(&datos) // Guarda las mesas y sus pedidos automáticamente
}