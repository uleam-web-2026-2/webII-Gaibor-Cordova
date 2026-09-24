## Semana 4

**Decisión (D3):** Prueba que no escribimos. No escribimos la prueba del caso de éxito (creación correcta del pedido) que devuelve 201.
**Dónde empieza la base:** En `internal/pedidos/manejadores.go`, la base de datos empieza exactamente en la línea `if err := m.DB.Debug().Create(&p).Error; err != nil {`.
**Qué haría falta para probarla:** Haría falta levantar una base de datos de prueba real o utilizar un *mock* (simulador) de la base de datos para GORM, de modo que `m.DB` no sea `nil`.