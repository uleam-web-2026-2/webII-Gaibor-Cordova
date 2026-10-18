# 1. Usuarios de ejemplo

| Usuario | Rol | Contraseña de ejemplo |
| :--- | :--- | :--- |
| admin@equiprent.com | admin | admin-2026 |
| contacto@productoramanabi.com | cliente | cliente-2026 |

# 2. Las seis peticiones

| # | Petición | Con qué credencial | Debe responder |
| :--- | :--- | :--- | :--- |
| 1 | GET /alquileres | Ninguna | 401 |
| 2 | POST /login con admin | Ninguna | 200 y el token |
| 3 | GET /alquileres | Token de admin | 200 |
| 4 | PATCH /alquileres/1/estado a `despachado` | Token de cliente | 403 |
| 5 | PATCH /alquileres/1/estado a `despachado` | Token de admin | 200 |
| 6 | PATCH /alquileres/1/estado a `retornado`, estando en `reservado` | Token de admin | 422 |

*(Nota: En la demostración, el registro del alquiler debe estar en estado `reservado` antes de iniciar).*

# 3. Matriz ruta x rol

| Ruta | Sin sesión | Cliente | Admin / Operario |
| :--- | :--- | :--- | :--- |
| POST /login | Sí | Sí | Sí |
| GET /alquileres | No (401) | Sí | Sí |
| POST /alquileres | No (401) | Sí | Sí |
| GET /alquileres/{id} | No (401) | Sí | Sí |
| PATCH /alquileres/{id}/estado | No (401) | No (403) | Sí |

# 4. Recuadro de cumplimiento

- [ ] El validador termina sin errores ni avisos
- [x] Los structs de todas las entidades están en el código y sus tablas existen
- [ ] Las seis peticiones están en la colección, en orden. Cada una responde lo que dice esta hoja
- [ ] `go test ./...` en verde, con una prueba de integración
- [ ] El código de la entidad principal está en capas y la estructura está explicada en `docs/decisiones.md`
- [ ] Hay una captura de respaldo de cada paso