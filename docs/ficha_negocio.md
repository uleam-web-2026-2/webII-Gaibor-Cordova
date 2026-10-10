# Ficha del negocio

> Máximo 4 páginas. Se instruye entregar en este archivo.
> No se califica: es el insumo de la compuerta de validación. Corregida y ampliada, se entrega como Hito 1 (5 %) en la semana 5.

## 1. Negocio de referencia

**Producto:** Sistema de Gestión de Alquiler para Eventos (EquipRent).

Un modelo SaaS con enfoque B2B diseñado para digitalizar y optimizar la cadena de suministro de empresas dedicadas al alquiler de logística para eventos[cite: 2]. Resuelve la necesidad de coordinar inventario físico de alta rotación con un calendario estricto de disponibilidad[cite: 2].

**Enlace al caso:** [Reemplazar con un enlace de caso de negocio similar si se requiere]

## 2. Contraste obligatorio

**Caso comparable:** Empresas tradicionales de alquiler de equipos y mobiliario para eventos.

**Hipótesis del fracaso o estancamiento:** La gestión del inventario mediante contadores globales (atributos cuantitativos simples) en lugar de instancias físicas provoca cuellos de botella por concurrencia, sobreventa (overbooking) y la pérdida de activos debido a la falta de trazabilidad[cite: 2, 3].

## 3. Adaptación al Ecuador

1. **Alta informalidad en el retorno de equipos:** Requiere un control estricto de garantías, ya que las mermas o daños son comunes al finalizar los eventos.
2. **Requerimientos de facturación del SRI:** Obliga a que los valores económicos queden congelados al momento de la transacción para mantener coherencia en la facturación.
3. **Pérdida y confusión de activos físicos:** Exige identificar cada elemento del inventario de forma única e independiente para evitar extravíos en bodegas de terceros.

**Cambio en el modelo (por la restricción 3):**
El sistema se basa en el patrón de diseño "Type-Object"[cite: 3]. Instancia cada activo como un registro independiente (`Unidad`) separándolo de los metadatos comerciales (`Equipo`), garantizando la trazabilidad absoluta y permitiendo aislar activos dañados de futuras reservas[cite: 3]. Se integra además la gestión de la naturaleza de la actividad a través de la entidad `Evento`.

## 4. Modelo preliminar

**Entidades y Atributos:**

*   **Usuario:**
    *   rol: texto (administrativo, operaciones)
*   **Evento:**
    *   tipo_evento: texto (ej. corporativo, boda, concierto)
    *   descripcion_informacion: texto
    *   ubicacion: texto
*   **Equipo (Metadatos):**
    *   nomenclatura: texto
    *   tarifa_base: decimal
    *   politicas_deposito: texto
*   **Unidad (Instancia Física):**
    *   identificador_unico: texto
    *   estado: texto (libre, en_uso, dañado)
    *   equipo_id: referencia a Equipo
*   **Alquiler (Cabecera Transaccional):**
    *   evento_id: referencia a Evento
    *   cliente: texto
    *   fecha_inicio: fecha
    *   fecha_fin: fecha
    *   estado: texto (planificacion, ejecucion, auditoria, retencion)
*   **Detalle:**
    *   alquiler_id: referencia a Alquiler
    *   unidad_id: referencia a Unidad
    *   valor_congelado: decimal

**Relaciones:**
*   Evento 1—N Alquiler (Un evento específico puede requerir múltiples contratos de alquiler o adiciones, mientras que un alquiler atiende a un solo evento).
*   Equipo 1—N Unidad (Un modelo/equipo tiene múltiples unidades físicas)[cite: 2].
*   Alquiler 1—N Detalle (Un contrato agrupa múltiples unidades comprometidas)[cite: 2].
*   Unidad 1—N Detalle (Una unidad puede participar en múltiples detalles de diferentes alquileres a lo largo del tiempo)[cite: 2, 3].

**Máquina de Estados (para Alquiler):**
*   **planificacion_y_reserva** (estado inicial, se evalúa disponibilidad cruzando fechas e inventario)[cite: 2].
*   **ejecucion_y_despacho** (al iniciar el alquiler, las unidades físicas asociadas cambian de "libres" a "en uso")[cite: 2].
*   **retorno_y_auditoria** (conciliación final: si hay daños el flujo se bifurca hacia retención de garantías, si todo está óptimo, se cierra)[cite: 2].

**Transición prohibida:** 
De la fase de `retorno_y_auditoria` (o cierre definitivo) no se puede regresar a `ejecucion_y_despacho`[cite: 2]. Un activo marcado como dañado/merma no puede estar disponible para reservas sin antes pasar por una conciliación.

**Roles y Permisos:**
*   **Administrativo (Gestión de catálogo):** Gestiona la entidad Equipo, modificando tarifas y atributos estáticos[cite: 2]. Puede gestionar los tipos de Eventos.
*   **Operaciones de bodega (Despacho/Recepción):** Gestiona los cambios de estado en la fase de Ejecución (salida) y Auditoría (retorno y conciliación)[cite: 2].

Contrato estructural mínimo — verifiquen antes de entregar:

- [x] Dos entidades relacionadas como mínimo
- [x] Al menos una entidad con máquina de estados de tres o más estados
- [x] Al menos dos roles con permisos distintos sobre los mismos datos

## 5. Declaración de IA

Se utilizó Gemini para extraer, estructurar y formatear los requisitos de la "Ficha de Negocio" (EquipRent) proporcionada en formato PDF, añadiendo la entidad Evento según los requerimientos operativos, y mapeando el dominio a la estructura Markdown requerida para el entregable.