## Semana 8: Estructura en capas

Organizamos la entidad principal (`alquileres`) en una arquitectura de tres capas dentro de `internal/alquileres/` para desacoplar las responsabilidades:

1. **Capa `http/` (`manejadores.go`):** Recibe las peticiones HTTP mediante Chi, valida parámetros de entrada y formato JSON, aplica los middlewares de sesión/rol y traduce los errores del servicio a códigos HTTP (`400`, `401`, `403`, `404`, `422`). No consulta a GORM directamente.
2. **Capa `services/` (`servicios.go`):** Contiene la lógica de negocio y la máquina de estados (`siguientes` y `puedePasar`). Valida si una transición entre estados (`Cotizacion`, `Reservado`, `En Curso`, `Finalizado`, `Cancelado`) es permitida sin depender de HTTP.
3. **Capa `repositorio/` (`repositorio.go`):** Aísla todas las consultas a PostgreSQL mediante GORM (`ObtenerTodos`, `Crear`, `ObtenerPorID`, `Guardar`).

## Semana 7 D1: Qué nivel lleva cada ruta
| Ruta | Nivel | Por qué |
|---|---|---|
| `POST /login` | Pública | Es la puerta por la que se consigue el token JWT. |
| `GET /alquileres` | Con sesión | Todo usuario autenticado (cliente u operario) debe poder consultar los alquileres. |
| `POST /alquileres` | Con sesión | Cualquier usuario con sesión iniciada puede registrar una cotización de alquiler. |
| `PATCH /alquileres/{id}/estado` | Solo operario | Solo el personal operativo tiene autoridad para aprobar reservas, despachar equipos (`En Curso`) o finalizar alquileres (`Finalizado`). |

## Semana 7 D2: La ruta de un solo rol
**Decisión:** `PATCH /alquileres/{id}/estado` es exclusiva del rol `operario` (protegida con el middleware `sesion.SoloRol(sesion.RolOperario)`).
**Por qué:** Si un `cliente` pudiera cambiar el estado, podría pasar su alquiler a `En Curso` sin autorización de bodega o a `Finalizado` sin haber devuelto físicamente las unidades, comprometiendo el inventario.
**Qué descartamos:** Permitir que ambos roles modifiquen el estado. Se descarta para evitar sobreventa (overbooking) y pérdida de trazabilidad.

## Semana 7 D3: La transición prohibida
**Transición:** de `Cotizacion` a `Finalizado` (o de `Reservado` a `Finalizado` sin pasar por `En Curso`).
**Por qué el negocio no la permite:** Un alquiler no puede cerrarse como `Finalizado` si los equipos nunca salieron de bodega ni estuvieron `En Curso`. Físicamente es imposible retornar equipos que no fueron despachados.
**Qué responde y dónde se valida:** Responde `422 Unprocessable Entity`. Se valida en la capa de servicio (`internal/alquileres/services/servicios.go`), dentro de la función `CambiarEstado`.