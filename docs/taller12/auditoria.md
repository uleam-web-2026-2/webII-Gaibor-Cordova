# Auditoría de Inyección SQL (Taller 12 - Punto 1)

| Línea | ¿Arma SQL? | ¿Llega texto del cliente? | ¿Va aparte? | Qué hicimos |
| :--- | :--- | :--- | :--- | :--- |
| `alquiler_gorm.go:22` `Find(&lista)` | Sí | No (lista todos los alquileres) | No aplica | Nada: es segura. |
| `alquiler_gorm.go:34` `First(&l, id)` | Sí | Sí, el `{id}` de la ruta | Sí: `id` se convierte a entero antes de llegar al repositorio | Nada: es segura. |
| `filas/consultas.sql.go:30, 61` (`QueryRowContext`, `ExecContext`) | Sí | Sí | Sí: código generado por `sqlc` con parámetros `$1` | Nada: es código generado seguro. |
| `sesion/usuarios.go:39` `Where("nombre = ?", e.nombre)` | Sí | No (datos semilla) | Sí, con `?` | Nada: es segura. |
| `sesion/usuarios.go:66` `Where("nombre = ?", pedido.Usuario)` | Sí | Sí, `usuario` del cuerpo JSON en `/login` | Sí, con `?` (parámetro en GORM) | Nada: es segura. |
| `filas/db.go:13, 15, 16`, `guardia.go:45`, `main.go:97` | No (interfaces de `sqlc`, mensaje de error 403 y puerto del servidor) | No | No aplica | Nada. |