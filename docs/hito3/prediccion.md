# Predicción del Cambio del Cliente (Criterios 8 y 9)

Archivos que se crearán o modificarán para implementar el pago en efectivo con vencimiento de 2 horas (Criterio 8) y la anulación automática de pagos por confirmar al cancelar un alquiler (Criterio 9):

1. `internal/alquileres/modelos.go` — Agregar campos a `SolicitudPago` (`MedioPago`, `Referencia`, `Comprobante`, `VenceEn`) y constantes de estado (`por_confirmar`, `anulado`, `vencido`) y medio de pago (`tarjeta`, `efectivo`).
2. `internal/alquileres/services/pagos.go` — Agregar lógica de negocio para iniciar pago en efectivo, confirmar pago sin comprobante por rol operario, validar vencimiento de 2 horas (con reloj inyectable para pruebas) y rechazar confirmaciones sobre pagos anulados con error de conflicto (`409`).
3. `internal/alquileres/services/servicios.go` — Al cambiar el estado de un alquiler a `Cancelado`, anular automáticamente cualquier solicitud de pago que se encuentre `por_confirmar`.
4. `internal/alquileres/repositorio/pagos_gorm.go` — Implementar en GORM los nuevos métodos de `RepositorioPagos` para registrar pagos locales, confirmar pagos y anular solicitudes por confirmar.
5. `internal/alquileres/http/pagos.go` — Exponer las rutas HTTP para registrar el pago en efectivo y confirmar pagos por parte del operario, traduciendo los errores de negocio a `403`, `409` y `422`.
6. `internal/alquileres/services/cambio_cliente_test.go` — Nuevo archivo de pruebas unitarias con `TestCriterio8...` y `TestCriterio9...` sin modificar ninguna prueba existente.cls