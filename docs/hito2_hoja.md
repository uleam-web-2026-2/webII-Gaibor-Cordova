# 1. Usuarios de ejemplo

| Usuario | Rol | Contraseña de ejemplo |
| :--- | :--- | :--- |
| ana | operario | (pon aquí la clave de ana en usuarios.go) |
| luis | cliente | (pon aquí la clave de luis en usuarios.go) |

# 2. Las seis peticiones

| # | Petición | Con qué credencial | Debe responder |
| :--- | :--- | :--- | :--- |
| 1 | GET /alquileres | Ninguna | 401 |
| 2 | POST /login con operario | Ninguna | 200 y el token |
| 3 | GET /alquileres | Token de operario | 200 |
| 4 | PATCH /alquileres/1/estado a `Reservado` | Token de cliente | 403 |
| 5 | PATCH /alquileres/1/estado a `Reservado` | Token de operario | 200 |
| 6 | PATCH /alquileres/1/estado a `Finalizado`, estando en `Reservado` | Token de operario | 422 |

# 3. Matriz ruta x rol

| Ruta | Sin sesión | Cliente | Operario |
| :--- | :--- | :--- | :--- |
| POST /login | Sí (200) | Sí (200) | Sí (200) |
| GET /alquileres | No (401) | Sí (200) | Sí (200) |
| POST /alquileres | No (401) | Sí (201) | Sí (201) |
| PATCH /alquileres/{id}/estado | No (401) | No (403) | Sí (200) |

# 4. Recuadro de cumplimiento

- [x] El validador termina sin errores ni avisos
- [x] Los structs de todas las entidades están en el código y sus tablas existen
- [ ] Las seis peticiones están en la colección, en orden. Cada una responde lo que dice esta hoja
- [x] `go test ./...` en verde, con una prueba de integración
- [x] El código de la entidad principal está en capas y la estructura está explicada en `docs/decisiones.md`
- [ ] Hay una captura de respaldo de cada paso