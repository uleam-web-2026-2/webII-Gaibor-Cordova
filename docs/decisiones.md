## Semana 11: Empaquetado y Contenedores (Fase 2)

**D1: ¿Por qué usamos un build multi-etapa y Distroless?**
Para separar el entorno de construcción del de producción. La imagen final (`distroless`) no incluye el compilador de Go ni un shell (bash), lo que reduce drásticamente el peso de la imagen y minimiza la superficie de ataque.

**D2: ¿Por qué pasamos las variables con `--env-file` en lugar de copiarlas en el `Dockerfile`?**
Por seguridad. Si copiamos el `.env` en la imagen, las credenciales quedarían guardadas en el historial de capas de Docker. Pasarlas en tiempo de ejecución protege los secretos.

**D3: ¿Por qué cambiamos `localhost` a `host.docker.internal`?**
Porque dentro de Docker, `localhost` es el propio contenedor. Para que la API pueda comunicarse con el PostgreSQL instalado físicamente en la computadora anfitriona (Windows), debe usar `host.docker.internal`.

**D4: ¿El contenedor respondió igual que el entorno local?**
Sí, todas las peticiones desde Bruno devolvieron los mismos códigos HTTP y cuerpos JSON. La única diferencia detectada es la zona horaria en las respuestas, ya que el contenedor opera por defecto en UTC (terminación 'Z').

**D5: ¿Cómo solucionamos el problema de la zona horaria UTC en el contenedor?**
Por defecto, los contenedores operan en la zona horaria UTC (identificada por la 'Z' en las fechas). Para que la API devuelva las fechas en la hora local de Ecuador, inyectamos la variable de entorno `TZ: America/Guayaquil` en el archivo `docker-compose.yml`. Al usar una imagen base como `distroless/static-debian13`, la base de datos de zonas horarias (`tzdata`) ya viene incluida, por lo que Go adoptó el desfase de `-05:00` correctamente.

## Semana 10: Reto de diseño (Transacciones)

**Estado:** Aceptado
**Fecha:** 5 de noviembre de 2026

### Contexto y Problema
En el sistema EquipRent, cuando se registra un nuevo alquiler, no solo se inserta la cabecera en la tabla `alquilers`, sino que también se deben insertar los equipos seleccionados en la tabla `detalles`. Si ocurre un error al insertar los detalles (por ejemplo, una unidad ya no está disponible o hay un fallo de red), la cabecera del alquiler quedaría guardada en la base de datos sin detalles, generando una inconsistencia grave (un alquiler "fantasma"). Necesitamos garantizar que ambas operaciones se ejecuten como una única unidad atómica.

### Opciones Consideradas
1. **Transacciones nativas con sqlc (`*sql.Tx`):** Iniciar una transacción con `db.BeginTx()`, pasar la transacción a las consultas de sqlc usando `q.WithTx(tx)` y hacer `tx.Commit()` si todo sale bien, o `tx.Rollback()` si hay un error.
2. **Transacciones automáticas con GORM:** Usar `db.Transaction(func(tx *gorm.DB) error { ... })`.
3. **Compensación manual:** Guardar la cabecera, intentar guardar los detalles, y si fallan, ejecutar una consulta manual para borrar la cabecera. (Descartada por alto riesgo de fallos en cascada).

### Decisión
Se elige la **Opción 1 (Transacciones con sqlc)** para las operaciones críticas de escritura múltiple, ya que el proyecto está migrando progresivamente la capa de persistencia hacia `sqlc` por su rendimiento y seguridad de tipos.

### Consecuencias
*   **Positivas:** Se garantiza la integridad referencial y de negocio de los alquileres. No habrán cobros o registros de reservas sin equipos asignados.
*   **Negativas:** El código del repositorio se vuelve ligeramente más verboso al tener que inyectar el contexto de la transacción (`WithTx`) en múltiples llamadas.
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