# Ficha del negocio

> Máximo 4 páginas. Se instruye entregar en este archivo.
> No se califica: es el insumo de la compuerta de validación. Corregida y ampliada, se entrega como Hito 1 (5 %) en la semana 5.

## 1. Negocio de referencia

**Producto:** Sistema de Gestión de Alquiler para Eventos (EquipRent).

Un modelo SaaS con enfoque B2B diseñado para digitalizar y optimizar la cadena de suministro de empresas dedicadas al alquiler de logística para eventos. Resuelve la necesidad de coordinar inventario físico de alta rotación con un calendario estricto de disponibilidad.

## 2. Contraste obligatorio

**Caso comparable:** Empresas tradicionales de alquiler de equipos y mobiliario para eventos.

**Hipótesis del fracaso o estancamiento:** La gestión del inventario mediante contadores globales (atributos cuantitativos simples) en lugar de instancias físicas provoca cuellos de botella por concurrencia, sobreventa (overbooking) y la pérdida de activos debido a la falta de trazabilidad.

## 3. Adaptación al Ecuador

1. **Alta informalidad en el retorno de equipos:** Requiere un control estricto de garantías, ya que las mermas o daños son comunes al finalizar los eventos.
2. **Requerimientos de facturación del SRI:** Obliga a que los valores económicos queden congelados al momento de la transacción para mantener coherencia en la facturación.
3. **Pérdida y confusión de activos físicos:** Exige identificar cada elemento del inventario de forma única e independiente para evitar extravíos en bodegas de terceros.

**Cambio en el modelo (por la restricción 3):**
El sistema se basa en el patrón de diseño "Type-Object"[cite: 3]. Instancia cada activo como un registro independiente (`Unidad`) separándolo de los metadatos comerciales (`Equipo`), garantizando la trazabilidad absoluta y permitiendo aislar activos dañados de futuras reservas[cite: 3]. Se integra además la gestión de la naturaleza de la actividad a través de la entidad `Evento`.

## 4. Modelo preliminar

**Entidades y Atributos:**

*   **Usuario:** rol: texto (admin, operario, cliente)
*   **Evento:** tipo: texto (ej. social, corporativo), nombre: texto, ubicacion: texto
*   **Equipo (Metadatos):** nombre: texto, tarifa_diaria: decimal, deposito_garantia: decimal
*   **Unidad (Instancia Física):** numero_serie: texto, estado_fisico: texto, equipo_id: referencia
*   **Alquiler (Cabecera):** evento_id, usuario_id, fecha_inicio, fecha_fin, estado: texto (cotizacion, reservado, despachado, retornado), total: decimal
*   **Detalle:** alquiler_id, unidad_id, precio: decimal

**Relaciones:**
*   Evento 1—N Alquiler (Un evento específico puede requerir múltiples contratos).
*   Equipo 1—N Unidad (Un modelo/equipo tiene múltiples unidades físicas).
*   Alquiler 1—N Detalle (Un contrato agrupa múltiples unidades comprometidas).
*   Unidad 1—N Detalle (Una unidad puede participar en múltiples detalles).

**Máquina de Estados (para Alquiler):**
*   **cotizacion:** Estado inicial al crear el requerimiento.
*   **reservado:** El cliente confirma y se evalúa disponibilidad.
*   **despachado:** Al iniciar el alquiler, las unidades físicas salen de bodega.
*   **retornado:** Conciliación final, los equipos vuelven a la empresa.

**Transición prohibida:** 
De `reservado` a `retornado`. Físicamente es imposible que un cliente devuelva equipos que el sistema no ha registrado como "despachados" o entregados previamente.

**Roles y Permisos:**
*   **Admin/Operario:** Personal de la empresa. Gestiona los cambios de estado cruciales (`reservado` -> `despachado` -> `retornado`).
*   **Cliente:** Genera cotizaciones/reservas, pero no tiene autoridad para auto-despacharse ni auto-retornar equipos (403 Forbidden).

Contrato estructural mínimo — verifiquen antes de entregar:
- [x] Dos entidades relacionadas como mínimo
- [x] Al menos una entidad con máquina de estados de tres o más estados
- [x] Al menos dos roles con permisos distintos sobre los mismos datos

## 5. Declaración de IA
Se utilizó Gemini para extraer, estructurar y formatear los requisitos de la Ficha de Negocio, añadiendo la entidad Evento según los requerimientos operativos, y ajustando la máquina de estados y roles para alinear la documentación con la implementación en código del Hito 2.