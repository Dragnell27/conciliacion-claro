# Sistema visual (nombre de trabajo: Cuadre)

Producto: herramienta diaria de Tesorería para conciliar ventas de Tiempo aire y Paquetes contra créditos y retenciones bancarias, aprobar y liquidar. Audiencia: analista (uso intensivo, primera hora del día), jefa, gerente. Trabajo principal: ver en segundos qué cuadra y qué no.

La identidad es **propia**, no de Claro (decisión del usuario, ver `docs/CONTEXTO.md`). Nombre y colores son provisionales hasta validar con el product owner.

## Revisión del plan inicial contra el brief

Primer plan: papel cálido `#F6F4EF`, teal profundo y acento cobre. Al contrastarlo con la guía de `frontend-design`, cae en dos tics de diseño generado: fondo crema con acento terracota, y mono para etiquetas. Cambios y por qué:

| Antes | Ahora | Razón |
|---|---|---|
| Fondo crema cálido | Lienzo gris mineral con matiz verde (`#E8EDEB`) | El crema + arcilla es el sello de lo genérico |
| Acento cobre | Amarillo marcador (`#F2D13A`) solo como resaltado de "hoy" y selección | Viene del oficio: el auditor resalta lo revisado. No es acento de marca decorativo |
| Primario teal brillante | Verde abeto casi negro (`#123D38`) para riel y botones | Sobrio, y deja libres el verde y el rojo para estados |
| Mono en etiquetas | Mono solo en cifras, referencias y asignaciones | Es dato tabular real, no adorno |

## Idea rectora

El vocabulario del oficio es el **cuadre**: la diferencia llega a cero y el auditor la marca. De ahí sale lo único memorable de la interfaz, el **calendario del mes por banco**: una tira de 30 celdas, una por día, cada una con su estado. En una mirada se ve qué días cuadraron, cuáles están agrupados por fin de semana o feriado y dónde hay una excepción. Todo lo demás se mantiene callado.

## Color

Tokens semánticos; ningún color suelto en pantallas. Pares verificados para contraste AA (texto 4,5:1, componentes 3:1).

| Token | Claro | Oscuro | Uso |
|---|---|---|---|
| `lienzo` | `#E8EDEB` | `#0D1413` | Fondo de página |
| `superficie` | `#F7F9F8` | `#141D1B` | Paneles, tablas |
| `superficie-2` | `#EFF3F1` | `#1A2523` | Cabeceras de tabla, zonas hundidas |
| `borde` | `#CCD6D2` | `#2A3A37` | Líneas, divisiones |
| `tinta` | `#16211F` | `#E6EEEB` | Texto principal |
| `tinta-2` | `#4B5B57` | `#A5B5B0` | Texto secundario |
| `primario` | `#123D38` | `#9ED8CB` | Riel, botones principales |
| `marcador` | `#F2D13A` | `#F2D13A` | Resaltado de hoy y selección; siempre con texto oscuro encima |
| `ok` conciliado | `#1B7A4B` | `#6FCB98` | Estado |
| `proceso` pendiente | `#3F55A0` | `#9DB0F2` | Estado |
| `ajuste` agrupado o ajustado | `#8A5A00` sobre `#FBEFC8` | `#F2C65A` | Estado |
| `exc` excepción | `#B3261E` | `#FF8A80` | Estado. El rojo significa solo esto |

Regla: todo estado lleva icono y texto además del color (conciliado ✓, pendiente ◔, agrupado ⇄, excepción !).

## Tipografía

- **Hanken Grotesk** para toda la interfaz: grotesca humanista con buena lectura a tamaños pequeños. Pesos 400, 500 y 700.
- **Spline Sans Mono** únicamente para cifras, referencias, asignaciones y números de autorización, con numerales tabulares.
- Escala: 12, 13, 14 (base), 16, 20, 28 px. Títulos de página en 28 y peso 700; sin etiquetas en mayúsculas, sin sobretítulos.
- Interlineado 1,45 en texto, 1,2 en títulos. Líneas de texto de menos de 80 caracteres.

## Layout

- Riel de navegación a la izquierda, estrecho y oscuro, con el contador de excepciones siempre visible.
- Contenido alineado a la izquierda; las cifras, a la derecha de su columna.
- Dos densidades conmutables en tablas: cómoda (40 px por fila) y compacta (30 px).
- Una sola jerarquía de radios: 6 px en controles, 10 px en paneles. Sin sombras decorativas; los paneles se separan por borde y tono.

## Movimiento

Solo el que responde a una acción: abrir el panel de detalle, confirmar una aprobación. Duración de 150 a 200 ms. Respeta `prefers-reduced-motion`.

## Voz

Frases cortas, voz activa, mayúscula solo inicial. Botones con el verbo exacto ("Aprobar conciliación", "Cargar archivo") y que se repite en la confirmación ("Conciliación aprobada"). Errores que dicen qué pasó y cómo arreglarlo, sin disculpas.

## Mocks

`docs/diseno/mocks/`. Abrir `index.html` en el navegador; el conmutador del riel cambia entre claro y oscuro.

| Archivo | Pantalla |
|---|---|
| `login.html` | Acceso |
| `index.html` | Tablero del día con calendario del mes |
| `carga.html` | Carga de archivos y pantalla "qué se cargó" |
| `conciliacion.html` | Conciliación diaria, esperado frente a recibido |
| `excepciones.html` | Bandeja de excepciones con detalle |
| `aprobaciones.html` | Aprobaciones por rol |
| `banco.html` | Parametrización de banco (RF-01) |

Los datos son sintéticos y coherentes entre sí (JEP, noviembre de 2026, fin de semana del 27 al 29, feriados 2 y 3). No son datos reales de Claro.

## Revisión con web-design-guidelines (2026-12-01)

Corregido en los mocks: enlace para saltar al contenido, `theme-color`, placeholders con ejemplo y puntos suspensivos, `name` y `autocomplete="off"` en campos que no son de acceso, usuario sin corrector, marca con `translate="no"`, `text-wrap: balance` en títulos, `touch-action: manipulation` y hover en el selector de estado.

Pendiente para la app real, no aplicable a un mock estático:
- Fechas, números y moneda con `Intl.DateTimeFormat` e `Intl.NumberFormat` (`es-EC`), no con texto fijo.
- Filtros, pestañas y orden en la URL (estado de la bandeja de excepciones) para enlazar y volver.
- Confirmación o deshacer en acciones destructivas ("Descartar" lote); aprobar lleva confirmación que nombra la cifra.
- `aria-live="polite"` en validaciones y avisos asíncronos; foco en el primer error al enviar.
- Virtualizar tablas con más de 50 filas; el mock muestra 10.
- Espacio fijo entre "USD" y la cifra (`&nbsp;`) para que no se parta la línea.
- Regla de la guía de Title Case en títulos y botones **no se adopta**: el producto está en español y usa mayúscula inicial solo en la primera palabra.
