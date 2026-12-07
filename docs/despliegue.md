## Despliegue

- **API:** https://equiprent-api.onrender.com
- **Base de datos:** Neon (PostgreSQL 16, región AWS US East 1 - N. Virginia)
- **Mínimo privilegio:** Usuario `equiprent_api` creado por SQL (`pg_has_role` = `f` para `neon_superuser`).

### D1. Dónde y por qué
Publicamos la API como Web Service en Render (plan gratuito, construcción con Docker) y la base de datos en Neon (PostgreSQL 16 en US East 1). No usamos la base de datos de Render porque en su plan gratuito expira y se borra a los 30 días, mientras que Neon no vence.

### D2. Las variables
- **Secretos:** `DATABASE_URL` (con las credenciales de `equiprent_api`) y `CLAVE_FIRMA` (generada aleatoriamente en Render, distinta a la local para aislar entornos).
- **Configuración:** `ORIGENES_PERMITIDOS` y `CABECERA_IP` (`CF-Connecting-IP` en Render; vacía en local). `PORT` lo inyecta Render automáticamente (10000).

### D3. Lo que cambia en internet
- **Proxies e IP del límite:** En Render las peticiones pasan por Cloudflare y los proxies internos (`[::1]`). Usar `RemoteAddr` bloquearía a todos los usuarios al fallar 5 logins, y la primera IP de `X-Forwarded-For` es falsificable por el cliente. Por eso leemos `CF-Connecting-IP`, cabecera protegida por Cloudflare.
- **Usuarios de ejemplo y reposo:** Se cambiaron/protegieron los accesos de prueba para producción. Render duerme el servicio tras 15 minutos de inactividad y tarda ~50 segundos en despertar en la primera petición.