## Semana 8: Estructura en capas

Elegimos organizar la entidad principal (`alquileres`) en una arquitectura de tres capas basada en dominio, dividiendo las responsabilidades en carpetas distintas dentro del módulo `internal/alquileres/` para garantizar el desacoplamiento:

1. **Capa `http/` (Presentación):** Contiene los manejadores (handlers). Su única responsabilidad es recibir las peticiones HTTP, extraer parámetros o JSON, llamar a la capa de servicio y devolver la respuesta o el código de error HTTP correspondiente (ej. 401, 403, 422). No interactúa con la base de datos de forma directa.
2. **Capa `services/` (Lógica de Negocio):** Centraliza las reglas de nuestra API. Aquí se valida la máquina de estados y se decide si un usuario con un rol específico puede realizar una acción o cambiar un estado. Esta capa no sabe nada de peticiones HTTP ni de consultas SQL.

Separamos el código de esta forma para cumplir con la regla principal del negocio: aislar la validación de estados y permisos de las peticiones web.

## Semana 7 D1: Qué nivel lleva cada ruta
| Ruta | Nivel | Por qué |
|---|---|---|
| `POST /login` | Pública | Es la puerta por la que se consigue el token. |
| `GET /alquileres` | Con sesión | Todo usuario registrado (cliente, operario o admin) debe poder ver el listado de alquileres. |
| `POST /alquileres` | Con sesión | Cualquier usuario que inicie sesión puede solicitar o iniciar una cotización de alquiler. |
| `PATCH /alquileres/{id}/estado` | Solo admin/operario | Solo el personal de la empresa tiene la autoridad para despachar equipos o finalizar alquileres. |

## Semana 7 D2: La ruta de un solo rol
**Decisión:** `PATCH /alquileres/{id}/estado` es permitida solo para los roles `admin` y `operario`. El rol `cliente` tiene el acceso denegado (403).
**Por qué:** Si un cliente pudiera cambiar el estado, podría marcar su alquiler como "despachado" sin autorización, o "retornado" sin haber devuelto los equipos reales, descontrolando el inventario físico.

## Semana 7 D3: La transición prohibida
**Transición:** de `reservado` a `retornado`.
**Por qué el negocio no la permite:** Un alquiler no puede terminarse (retornado) si los equipos físicos nunca salieron de la bodega (despachado). Físicamente es imposible devolver algo que no ha sido entregado al cliente.
**Qué responde y dónde se valida:** Responde 422 (Unprocessable Entity). Se valida en la capa de servicio (`internal/alquileres/services/servicio.go`), dentro de la función `CambiarEstado`, asegurando que la regla no dependa de HTTP.