## Hito 3

### 1. Broker o tabla de pendientes para la cola
- **Qué elegimos:** Una tabla de pendientes (`cola.mensajes`) en PostgreSQL utilizando `SELECT ... FOR UPDATE SKIP LOCKED` y sondeo cada 2 segundos.
- **Qué descartamos:** Un broker externo como RabbitMQ o Kafka.
- **Por qué:** Permite insertar la solicitud de pago y el mensaje `cobro_pedido` dentro de la misma transacción ACID de la base de datos, evitando inconsistencias y eliminando dependencias de infraestructura adicional.

### 2. Cómo evitan cobrar dos veces
- **Qué elegimos:** Una clave de idempotencia única (`clave`) generada por la API y almacenada como `PRIMARY KEY` en la tabla `cobros` del microservicio de pagos (`INSERT ... ON CONFLICT (clave) DO NOTHING`).
- **Qué descartamos:** Validar duplicados mediante consultas `SELECT` previas en memoria o en código Go.
- **Por qué:** Garantiza atomicidad a nivel de motor de base de datos ante entregas repetidas de la cola o instancias concurrentes.

### 3. WebSocket frente a SSE y sondeo
- **Qué elegimos:** Conexión persistente WebSocket en `/ws?token=<token>` autenticada por sesión y filtrada por propietario del alquiler.
- **Qué descartamos:** Sondeo periódico (`polling`) desde el cliente y Server-Sent Events (SSE).
- **Por qué:** Entrega notificaciones instantáneas cuando el microservicio de pagos resuelve un cobro asíncrono sin sobrecargar la API con peticiones repetitivas.

### 4. Por qué los reportes van por GraphQL y el resto por REST
- **Qué elegimos:** Mantener las operaciones transaccionales en REST y exponer los reportes agregados mediante un endpoint `/graphql` con límite de profundidad configurado.
- **Qué descartamos:** Migrar toda la API a GraphQL o crear múltiples endpoints REST ad-hoc para cada combinación de reporte.
- **Por qué:** GraphQL permite al cliente solicitar exactamente los campos agregados necesarios en una sola consulta tipada mientras REST conserva la semántica HTTP y caché estándar.

### 5. La plataforma del cliente
- **Qué elegimos:** Aplicación web responsiva (SPA) accesible directamente desde navegador móvil y de escritorio mediante enlace HTTPS.
- **Qué descartamos:** Aplicación nativa móvil compilada (APK/IPA) que requiere instalación previa.
- **Por qué:** Reduce la fricción de entrada desde publicaciones en redes sociales y permite rastrear parámetros UTM (`?ref=`) y aplicar cupones de bienvenida automáticamente.

### 6. Qué cambiaron por las pruebas con usuarios que no habrían visto solos
- **Qué cambiamos:** Se incorporaron mensajes descriptivos en lenguaje natural para errores HTTP (`409`, `422`) y actualización automática del estado del pago pendiente en pantalla sin recargar la página.
- **Por qué:** Durante las pruebas de usabilidad los usuarios no comprendían los códigos técnicos ni sabían si debían refrescar el navegador tras enviar el pago.

### 7. Los dos proveedores de IA y cómo se cambia de uno a otro
- **Qué elegimos:** Desacoplar la lógica de recomendación de equipos mediante una interfaz en el paquete de negocio con adaptadores HTTP desde el servidor, seleccionables mediante variables de entorno.
- **Qué descartamos:** Llamar a la API del modelo directamente desde el frontend o acoplar el SDK del proveedor dentro del controlador HTTP.
- **Por qué:** Protege la clave API en el servidor, aplica límites de uso por usuario (`429`) y permite cambiar de modelo o proveedor sin alterar las reglas del negocio.

### 8. Qué herramientas expone el servidor MCP y cuáles dejaron fuera, y por qué
- **Qué elegimos:** Exponer `mis_alquileres`, `ver_alquiler` y `cambiar_estado_alquiler` sobre el endpoint `/mcp` reutilizando la sesión y los servicios de negocio.
- **Qué descartamos:** Exponer herramientas de borrado definitivo (`DELETE`) o procesamiento de pagos con tarjeta.
- **Por qué:** Evita acciones destructivas irreversibles o exposición de datos financieros mediante lenguaje natural, manteniendo exactamente los mismos permisos por rol de la API.
## Decisión: Pagos locales (DeUna y efectivo) dentro de la API principal
- **Contexto:** Se requería soportar pagos por DeUna (24 h, con comprobante) y efectivo (2 h, sin comprobante) confirmados por operario, sin modificar el microservicio `pagos/`.
- **Decisión:** Extender `SolicitudPago` con `medio_pago`, `referencia`, `comprobante` y `vence_en`, gestionando la lógica en `AlquilerServicio` con reloj inyectable (`ConReloj`) para probar vencimientos de 2 h y 24 h sin esperas reales.
- **Consecuencia:** El microservicio de tarjeta permanece intacto y todas las reglas de negocio se validan con pruebas unitarias rápidas en memoria.

## Semana 13 — reto: lo nuevo, al negocio

### D4 — Cómo sabe a quién avisar
El rol de cada conexión sale directamente del token JWT validado en `Conectar` (`internal/alquileres/http/aviso.go`) mediante `s, err := a.tokens.Leer(...)`, usando `s.Rol` para guardar el canal en el mapa `porRol`. La decisión de qué rol recibe los avisos de nuevos alquileres (`sesion.RolOperario`) se toma en `Avisos` (`EnviarAlNegocio`) y no en el servicio (`internal/alquileres/services/servicios.go`), para mantener el servicio desacoplado de los detalles de transporte y de los roles de sesión: `Crear` solo dispara el evento de dominio (`alquiler_nuevo`) a través de `EnviarAlNegocio` en la interfaz `Avisador`. Si a un usuario le cambian el rol en la base de datos mientras su WebSocket sigue abierto, su conexión continúa suscrita bajo el rol original en `porRol` hasta que se desconecte y vuelva a iniciar sesión con un token nuevo, porque el rol solo se lee del token al abrir la conexión.

## Semana 13 — los avisos en tiempo real

### D1 — Por qué WebSocket y no SSE ni sondeo
En EquipRent avisamos en tiempo real los cambios de estado de un `Alquiler` (`estado_cambiado`, con `id` y `estado`) desde el servidor hacia el cliente dueño del registro. El sondeo no nos basta porque el aviso tarda lo que dure el intervalo de consulta (varios segundos) y genera peticiones HTTP innecesarias a `/alquileres` cuando no hubo cambios. Aunque SSE bastaría para avisos unidireccionales en un navegador, usamos WebSocket porque además de ser requerido por el hito, permite conectar clientes fuera del navegador (como una futura app móvil o de escritorio donde `EventSource` no está disponible) y deja abierta la comunicación bidireccional. El costo del WebSocket es mantener conexiones abiertas en memoria dentro del mapa `canales` protegido con `sync.Mutex` en `internal/alquileres/http/avisos.go`, limpiar las suscripciones al desconectar y validar el token y el origen manualmente fuera del guardia HTTP.

### D2 — Quién recibe cada aviso
La llave del mapa `canales` en `Avisos` es el `UsuarioID` convertido a texto (`strconv.Itoa(int(s.UsuarioID))`), y el dueño de cada registro se guarda en el campo `UsuarioID` del modelo `Alquiler` (`internal/alquileres/modelos.go`), tomado del token en `CrearAlquiler` (`internal/alquileres/http/manejadores.go`) cuando crea un usuario con rol `cliente`. Para que coincidan, tanto `CambiarEstado` en `internal/alquileres/services/servicios.go` como `Conectar` en `internal/alquileres/http/avisos.go` convierten el `UsuarioID` a `string` con `strconv.Itoa`. Si una conexión está lenta y su canal con buffer de 16 se llena, `Avisos.Enviar` entra en la rama `default` del `select` y descarta ese aviso para no bloquear al servidor ni a otros clientes. Si corriéramos dos copias de la API, cada una tendría su propio mapa en memoria: si `ana` se conecta a la copia A y el `PATCH /alquileres/{id}/estado` llega a la copia B, `ana` no recibiría el aviso.

### D3 — El token en la dirección
La ruta `/ws` va fuera del guardia `tokens.Autenticar` (registrada con `r.Get("/ws", avisos.Conectar)` en `main.go`) porque el navegador no permite enviar la cabecera `Authorization` al abrir un WebSocket. El token se revisa en `Conectar` antes de llamar a `websocket.Accept` para rechazar peticiones sin sesión con un `401 Unauthorized` estándar sin llegar a abrir la conexión. Validar el origen (`origenFront = "http://localhost:5173"`) sigue siendo necesario aunque haya token para evitar que un sitio externo malicioso abra conexiones WebSocket contra nuestra API desde el navegador del usuario. Como el token viaja en la URL, quedó escrito en texto plano en los logs de `middleware.Logger` (en `docs/taller13/logs_avisos.txt` apareció en las líneas `GET /ws?token=... 101`, por lo que se limpió con `sed` antes de subirlo). Si el token vence mientras la conexión ya está abierta, el WebSocket sigue funcionando hasta que se cierre, porque el token solo se verifica al inicio antes de `Accept`.

## Semana 12: Seguridad en la API (Inyección SQL, CORS y Rate Limiting)

**D1: ¿Cómo verificamos y prevenimos la inyección SQL en el proyecto?**
Auditamos todo el código `.go` (excluyendo tests) con `git grep` sobre patrones de consultas SQL (`docs/taller12/auditoria.txt`). Las 11 coincidencias revisadas en `docs/taller12/auditoria.md` resultaron seguras: las consultas de GORM y `sqlc` envían los valores del cliente como parámetros separados (`?` y `$1`) y nunca concatenan entrada del usuario en el SQL. Además, el `{id}` de las rutas se valida como entero antes de consultar la base, lo cual comprobamos en `docs/taller12/inyeccion.txt` (`400 Bad Request` al intentar `1 OR 1=1`).

**D2: ¿Por qué restringimos CORS a `http://localhost:5173` en lugar de usar `*` y por qué `curl` sí pudo ejecutar el `PATCH`?**
Por principio de mínimo privilegio, en `AllowedOrigins` declaramos únicamente el origen del frontend (`http://localhost:5173`) para evitar que sitios externos lean respuestas autenticadas desde el navegador. Como demostramos en `docs/taller12/cors_curl_ejecuta.txt`, CORS es una política que aplican los navegadores, no el servidor: `curl` envía la petición directamente y el servidor la ejecuta si el token JWT y el rol son válidos.

**D3: ¿Por qué aplicamos el límite de peticiones (`httprate`) solo a `POST /login` y usando `ClientIPFromRemoteAddr`?**
Limitar `POST /login` a 5 intentos por minuto por IP (`429 Too Many Requests` a partir del sexto, evidenciado en `docs/taller12/rafaga.txt`) frena ataques de fuerza bruta sin afectar el uso normal de las rutas autenticadas. Usamos `middleware.ClientIPFromRemoteAddr` para identificar al cliente por la IP real de la conexión y evitar que un atacante evada el límite falsificando cabeceras HTTP como `X-Forwarded-For`.

**D4: ¿Las nuevas defensas afectaron el comportamiento normal de la API?**
No. Al repetir las 6 peticiones principales en Bruno (`docs/taller12/peticiones.md` y `docs/taller12/logs_seis.txt`), todas devolvieron exactamente los mismos códigos HTTP (`401`, `200`, `200`, `403`, `200`, `422`) que en el taller 11.

### D5 Con qué usuario se conecta la API
La API se conecta con el usuario `equiprent_api` (`LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE`), sin ser dueño de ninguna tabla. Sus permisos se asignaron tabla por tabla según lo que realmente necesita el servidor:
* `SELECT` en `cuentas`, `usuarios`, `eventos` y `equipos` (solo lectura).
* `SELECT, UPDATE` en `unidads` (lectura y actualización de estado).
* `SELECT, INSERT, UPDATE` en `alquilers` y `SELECT, INSERT` en `detalles`, más `USAGE, SELECT` en las secuencias `alquilers_id_seq` y `detalles_id_seq` para permitir registros nuevos con ID autoincremental.

Al intentar ejecutar `DROP TABLE alquilers` con `equiprent_api` (`docs/taller12/reto_drop.txt`), PostgreSQL respondió `ERROR: must be owner of table alquilers` y rechazó la operación.

### D6 Quién crea y cambia las tablas
Las tablas las crea y migra el usuario `postgres` mediante el servicio `migrador` de `docker-compose.yml`, que ejecuta el binario de la API una sola vez con la bandera `-migrar` antes de que arranque el servicio `api`. Ese proceso corre `AutoMigrate`, siembra los datos iniciales y aplica los permisos de `equiprent_api`. Si se cambia un modelo y se arranca la API normalmente con `equiprent_api`, el servidor no ejecuta `AutoMigrate` y, si intentara alterar una tabla, PostgreSQL lo rechazaría por falta de permisos de propietario.

### D7 Lo que esto no frena
Si quedara una vulnerabilidad de inyección SQL en la API, un atacante usando `equiprent_api` ya no podría borrar tablas (`DROP TABLE`), alterar el esquema, crear nuevos usuarios ni acceder a otras bases de datos. Sin embargo, todavía podría leer los datos de las tablas con `SELECT` o modificar/insertar registros en las tablas donde la API tiene permisos de escritura (`alquilers`, `detalles`, `unidads`), por lo que el mínimo privilegio en la base complementa, pero no reemplaza, las consultas parametrizadas.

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