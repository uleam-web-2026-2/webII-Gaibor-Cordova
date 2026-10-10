# EquipRent

**Hilo Servidor · ULEAM · Período 2026-2**
Aplicaciones Web II (TDI-610) · Aplicación para el Servidor Web (IS-503)

## Integrantes

| Integrante | Usuario de GitHub | Paralelo |
| --- | --- | --- |
| Cordova Pincay Henry German | @HenryC1410 | Web II B |
| Gaibor Alcivar Amaro Jair | @JairGaibor | Web II B |

## El producto

EquipRent es un sistema SaaS con enfoque B2B diseñado para digitalizar y optimizar la cadena de suministro de empresas dedicadas al alquiler de logística para eventos[cite: 2]. La plataforma coordina el inventario físico de alta rotación con calendarios de disponibilidad para mitigar riesgos de sobreventa y pérdida de activos[cite: 2].

## Cómo levantar el servidor

```bash
go run .

El servidor responde en `http://localhost:8080`.

Requisitos: Go (versión estable) y PostgreSQL.

## Base de datos

- Opción usada por la pareja: [nativa / contenedor]
- Con contenedor: `docker run --name pg -e POSTGRES_PASSWORD=postgres -p 5432:5432 -d postgres:16`
- Base de datos del proyecto: `[nombre]`

## Cómo correr las pruebas

```bash
go test ./...
```

Las pruebas corren también en la integración continua (pestaña Actions). Desde la semana 4, un entregable cuyas pruebas no pasan en la integración no se recibe.

## Convenciones del repositorio

- Un commit de cada integrante como mínimo por taller; el commit de cierre se hace en clase.
- Mensajes de commit: qué cambió y por qué, entendibles sin el autor presente.
- Uso de IA declarado en el cuerpo del commit: una línea con qué herramienta y para qué parte.
- Ningún secreto en el código ni en el historial: la configuración se externaliza (semana 4).

## Estructura

```
docs/ficha_negocio.md   → ficha del negocio (se entrega antes del día A de la semana 3)
main.go                 → punto de entrada del servidor
```
