## Semana 7 D1 Qué nivel lleva cada ruta
| Ruta | Nivel | Por qué |
|---|---|---|
| `POST /login` | Pública | Es la puerta por la que se consigue el token. |
| `GET /alquileres` | Con sesión | Todo usuario registrado (cliente u operario) debe poder ver el listado de alquileres. |
| `POST /alquileres` | Con sesión | Cualquier usuario que inicie sesión puede solicitar o iniciar una cotización de alquiler. |
| `PATCH /alquileres/{id}/estado` | Solo operario | Solo el personal de la empresa (operarios) tiene la autoridad para aprobar reservas, despachar equipos o finalizar alquileres. |

## Semana 7 D2 La ruta de un solo rol
**Decisión:** `PATCH /alquileres/{id}/estado` es solo del rol `operario`.
**Por qué:** Si un cliente pudiera cambiar el estado, podría marcar su alquiler como "En Curso" sin haber pagado, o "Finalizado" sin haber devuelto los equipos reales, descontrolando el inventario físico.
**Qué descartamos:** Permitir que los dos roles cambien el estado. Se descarta porque centralizarlo en el operario evita el "overbooking" y fraudes.

## Semana 7 D3 La transición prohibida
**Transición:** de `Cotizacion` a `Finalizado`.
**Por qué el negocio no la permite:** Un alquiler no puede terminarse de golpe si los equipos nunca pasaron por "Reservado" ni "En Curso". Físicamente es imposible devolver algo que no ha sido entregado.
**Qué responde y dónde se valida:** Responde 422 (Unprocessable Entity). Se valida en el archivo `internal/alquileres/estado.go`, dentro de la función `CambiarEstado`.