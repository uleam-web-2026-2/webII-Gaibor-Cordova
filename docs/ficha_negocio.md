# Ficha del negocio

> Máximo 4 páginas. Se entrega en este archivo, antes de la sesión A de la semana 3.
> No se califica: es el insumo de la compuerta de validación. Corregida y ampliada, se entrega como Hito 1 (5 %) en la semana 5.

## 1. Negocio de referencia

**Producto:** Sistema de gestión de pedidos en sala para cafetería.

Vende café y repostería a estudiantes y oficinistas. Los métodos de cobro son pagos digitales y transferencias. El fundador declara haber facturado $10M en 2021 (Blank Street Coffee).

**Enlace al caso:** https://www.starterstory.com/ideas/coffee-shop

## 2. Contraste obligatorio

**Caso comparable:** Cafeterías tradicionales de campus.

**Hipótesis del fracaso o estancamiento:** El cuello de botella en la toma manual de comandas por mesa limita las ventas en horas pico.

## 3. Adaptación al Ecuador

1. **Alta dependencia de transferencias o billeteras como De Una:** Requiere un paso de validación visual del pago antes de comenzar a preparar el pedido.
2. **Obligación de facturación electrónica SRI/RIMPE:** Obliga a emitir notas de venta o facturas válidas en el sistema.
3. **Consumo grupal en recesos universitarios:** Requiere agrupar los pedidos lógicamente por mesas físicas.

**Cambio en el modelo (por la restricción 3):**
Se implementó la entidad `Mesa` como eje central del consumo en sala, donde una mesa agrupa múltiples `Pedidos` para facilitar la logística del mesero y mantener el orden del flujo de clientes grupales.

## 4. Modelo preliminar

**Entidades y Atributos:**

*   **Mesa:**
    *   numero: entero

*   **Pedido:**
    *   descripcion: texto
    *   estado: texto (pendiente, preparando, entregado)
    *   mesa_id: referencia a Mesa

**Relaciones:**
Mesa 1—N Pedido (Una mesa agrupa varios pedidos; cada pedido pertenece a una sola mesa).

**Máquina de Estados (para Pedido):**
*   **pendiente** (estado inicial)
*   **preparando** (El barista cambia a este estado cuando el pago es validado y es su turno en barra).
*   **entregado** (El mesero cambia a este estado cuando el café es servido en la mesa).

**Transición prohibida:** De `entregado` no se puede volver a `pendiente`. Si hay un reclamo o error en el pedido, se debe abrir un pedido nuevo en esa mesa para que el tiempo de preparación y el inventario no queden falseados.

**Roles y Permisos:**
*   **Mesero:** Puede crear nuevas comandas por mesa (`POST /pedidos`) y ver el mapa de la sala (`GET /mesas`).
*   **Barista:** Puede ver la bandeja general de pedidos (`GET /pedidos`) y cambiar el estado de los pedidos mientras los prepara (`PUT /pedidos/{id}`).

Contrato estructural mínimo — verifiquen antes de entregar:

- [x] Dos entidades relacionadas como mínimo
- [x] Al menos una entidad con máquina de estados de tres o más estados
- [x] Al menos dos roles con permisos distintos sobre los mismos datos

## 5. Declaración de IA

Se utilizó Gemini para la extracción y formateo de los datos del negocio, adaptando el contenido desde la presentación en PowerPoint hacia la estructura requerida en Markdown para la Ficha del Negocio.
