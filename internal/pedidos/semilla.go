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
        // Agregamos la mesa 3 (vacía por ahora, sin pedidos iniciales)
        {
            Numero: 3,
        },
        // Agregamos la mesa 4 (vacía por ahora)
        {
            Numero: 4,
        },
    }
    db.Create(&datos) // Guarda las mesas y sus pedidos automáticamente
}