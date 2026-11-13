| Petición | Con go run | En el contenedor | Con Compose |
|---|---|---|---|
| 1 sin token | 401 | 401 | 401 |
| 2 login | 200 | 200 | 200 |
| 3 con token | 200 | 200 | 200 |
| 4 rol sin permiso | 403 | 403 | 403 |
| 5 cambio permitido | 200 | 200 | 200 |
| 6 transición prohibida | 422 | 422 | 422 |

**Respuesta JSON de la Petición 3 (En el contenedor):**
```json
[
  {
    "id": 1,
    "usuario_id": 3,
    "evento_id": 1,
    "estado": "Cotizacion",
    "fecha_inicio": "2026-11-14T04:02:16.129506Z",
    "fecha_fin": "2026-11-15T04:02:16.129506Z",
    "total": 45
  }
]