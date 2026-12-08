## Declaración del hito 3 - 2026-12-06
Pareja: Henry German Cordova Pincay y Amaro Jair Gaibor Alcivar | Producto: EquipRent

### 1. La plataforma del cliente
- **Elegimos:** Aplicación web responsiva desplegada con HTTPS.
- **Por qué, para nuestro negocio:** Organizadores de eventos y clientes en Ecuador necesitan cotizar y alquilar equipos audiovisuales y mobiliario desde su teléfono o computadora sin instalar aplicaciones adicionales.
- **Cómo llega una persona desde la publicación de la red social:** El enlace de la publicación abre directamente la aplicación web con el parámetro de origen (`?ref=`) y activa el cupón promocional `BIENVENIDA`.

---

### 1. Direcciones y acceso
- **API Principal:** https://equiprent-api.onrender.com
- **Microservicio de Pagos:** https://equiprent-pagos.onrender.com
- **Servidor MCP:** https://equiprent-api.onrender.com/mcp
- **Salud API:** https://equiprent-api.onrender.com/salud
- **Salud Pagos:** https://equiprent-pagos.onrender.com/salud
- **Ruta de registro / inicio de sesión:** `POST /login`
- **Usuario rol operario (administra todo):** `luis` / clave: `luis-2026`
- **Usuario 1 rol cliente (solo ve lo suyo):** `ana` / clave: `ana-2026`
- **Usuario 2 rol cliente (solo ve lo suyo):** `eva` / clave: `eva-2026`
- **Petición que cambia el estado de un registro:** `PATCH /alquileres/{id}/estado` con cuerpo `{"estado":"Reservado"}` (solo rol `operario`).
- **Ruta prohibida para rol cliente (responde 403):** `PATCH /alquileres/1/estado` con token del usuario `ana`.
- **Palabras legítimas de la lista de datos creíbles:** Ninguna.

### 2. El cliente
- **Plataforma:** Aplicación web responsiva accesible desde navegador moderno mediante HTTPS.
- **Pantallas por rol:**
  - **Cliente (`ana` / `eva`):** Catálogo de equipos (`GET /equipos`), Mis alquileres (`GET /alquileres`, `POST /alquileres`), Pago de prueba (`POST /alquileres/{id}/pago`, `GET /alquileres/{id}/pago`) y Asistente IA (`POST /ia/recomendar`).
    - Carga: `"Cargando información..."`
    - Sin datos: `"No tienes alquileres registrados todavía."`
    - Error: `"No se pudo completar la operación. Intenta nuevamente."`
  - **Operario (`luis`):** Panel de gestión (`GET /alquileres`, `PATCH /alquileres/{id}/estado`).
    - Carga: `"Cargando solicitudes de alquiler..."`
    - Sin datos: `"No hay solicitudes pendientes."`
    - Error: `"Error al actualizar el estado del alquiler."`

### 3. Matriz rol x ruta
| Ruta | Método | Sin token | Cliente (`ana`, `eva`) | Operario (`luis`) |
| :--- | :--- | :---: | :---: | :---: |
| `/salud` | `GET` | 200 | 200 | 200 |
| `/login` | `POST` | 200 / 401 | 200 | 200 |
| `/equipos` | `GET` | 401 | 200 | 200 |
| `/alquileres` | `GET` | 401 | 200 (propios) | 200 (todos) |
| `/alquileres` | `POST` | 401 | 201 | 201 |
| `/alquileres/{id}` | `GET` | 401 | 200 (propio) / 403 | 200 |
| `/alquileres/{id}/estado` | `PATCH` | 401 | 403 | 200 / 422 |
| `/alquileres/{id}/pago` | `POST` | 401 | 202 / 409 / 422 | 403 |
| `/alquileres/{id}/pago` | `GET` | 401 | 200 (propio) / 403 | 200 |
| `/ia/recomendar` | `POST` | 401 | 200 / 429 / 502 | 200 |
| `/ws` | `GET` | 401 | 101 (propios) | 101 (todos) |
| `/mcp` | `POST` | 401 | 200 (según rol) | 200 |

### 4. Los mensajes de pagos
- **Tabla de cola:** `cola.mensajes` (en la base `neondb`).
- **Clave de idempotencia:** `clave` (`PRIMARY KEY` en la tabla `cobros` de la base `pagos`).
- **Prueba automática:** `TestMismoPagoDosVecesSeCobraUnaVez` en `pagos/internal/cobros`.
- **Estado de pagado:** El alquiler pasa de `Reservado` a `Pagado` cuando llega `cobro_resuelto` con estado `aprobado`.

| Mensaje | Campos (`nombre: tipo`) | Lo publica | Lo consume |
| :--- | :--- | :---: | :---: |
| `cobro_pedido` | `clave: string`, `alquiler_id: uint`, `monto: int`, `cupon: string`, `tarjeta: string` | API (`equiprent-api`) | Pagos (`equiprent-pagos`) |
| `cobro_resuelto` | `clave: string`, `alquiler_id: uint`, `estado: string`, `monto_cobrado: int`, `motivo: string` | Pagos (`equiprent-pagos`) | API (`equiprent-api`) |

### 5. Los avisos del WebSocket
- **Dirección:** `wss://equiprent-api.onrender.com/ws?token=<token>`
- **Avisos emitidos:** JSON con `{"tipo": "estado_cambiado" | "pago_aprobado" | "pago_rechazado", "id": <alquiler_id>, "estado": "<nuevo_estado>"}`.
- **Cuándo y quién lo recibe:** Se envía en tiempo real al actualizar el estado de un alquiler o resolverse su pago; lo recibe únicamente el usuario propietario del alquiler y los usuarios con rol `operario`.

### 6. Los reportes de GraphQL
- **Endpoint:** `POST /graphql` (autenticado con `Authorization: Bearer <token>`, rol `operario`).
- **Límite configurado:** Profundidad máxima de 5 niveles (`MaxDepth: 5`).
- **Consulta 1 (Resumen de ingresos por estado):**
  ```graphql
  query {
    reporteIngresos {
      estado
      cantidad
      totalRecaudado
    }
  }
## Cambio del cliente — Pagos DeUna, Efectivo y Cancelaciones

Implementación de los criterios 1 al 9 sin modificar el microservicio `pagos/` ni alterar pruebas existentes:

- **Criterios 1–6 (DeUna):** `POST /alquileres/{id}/pago/deuna` con referencia única y vencimiento a 24 h; confirmación exclusiva por rol operario en `POST /alquileres/{id}/pago/confirmar` exigiendo número de comprobante.
- **Criterio 7 (GraphQL):** `reporteIngresos` distingue el `medioPago` (`tarjeta`, `deuna`, `efectivo`).
- **Criterio 8 (Efectivo):** `POST /alquileres/{id}/pago/efectivo` con vencimiento a 2 h y confirmación por operario sin comprobante.
- **Criterio 9 (Cancelación):** Al pasar un alquiler a `Cancelado`, se anula automáticamente cualquier pago `por_confirmar` y se responde `409 Conflict` si se intenta confirmar después.
- **Contrato y artefactos:** `docs/openapi.yaml` actualizado, `docs/hito3/prediccion.md` (commit inicial) y `docs/hito3/listos-8-9.md` (corte intermedio).
- **Pruebas unitarias nuevas (`cambio_cliente_test.go`):** `TestCriterio2`, `TestCriterio4`, `TestCriterio5`, `TestCriterio8` y `TestCriterio9` en verde.
https://github.com/uleam-web-2026-2/webII-Gaibor-Cordova/pull/1
