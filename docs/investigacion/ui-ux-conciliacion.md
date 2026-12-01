# UI/UX para una app de conciliación financiera

Fuentes: Modern Treasury (diseño de su UI y conciliación compleja), AppMaster (patrones de pantalla de conciliación), análisis de tablas de Stripe y Mercury, y las guías Vercel y `frontend-design` instaladas. La evidencia es de practicantes, no estudios de usabilidad con usuarios; son criterios razonables, no datos duros.

## Quién usa la app y qué necesita

| Rol | Tarea dominante | Lo que la UI debe darle |
|---|---|---|
| Analista | Cargar, revisar, resolver excepciones cada mañana | Velocidad, teclado, ver la brecha de un vistazo |
| Jefa de Tesorería | Aprobar conciliación y liquidación | Resumen claro de qué se aprueba y qué cambió |
| Gerente / director | Aprobar FI y liquidación | Una pantalla de decisión, sin ruido |
| Administrador | Parametrizar bancos, usuarios | Formularios seguros y auditables |

El usuario principal trabaja a primera hora, con prisa, sobre cifras. La interfaz es herramienta de trabajo diaria, no vitrina: la diferenciación visual va en el cuidado, no en el adorno.

## Principios que se adoptan

1. **Las excepciones son el punto de partida.** El tablero abre con lo que requiere acción hoy, no con gráficas decorativas. Un tablero financiero es una lista de pendientes con números.
2. **Bandeja de triaje, no reporte.** La cola de excepciones se lee como un inbox: cada fila se entiende en un segundo, se decide y se avanza sin perder contexto. Flujo: *qué cambió* → *qué hicimos* (comentario y responsable).
3. **Esperado frente a recibido, lado a lado.** Venta esperada, crédito, retención y diferencia en columnas contiguas; la diferencia es la protagonista. Es el control central `esperado − crédito − retención = 0`.
4. **Nada de excepciones escondidas en pestañas.** Contador visible y persistente de excepciones abiertas en la navegación.
5. **Tablas densas y legibles.** Cifras con numerales tabulares y alineadas a la derecha, tipografía monoespaciada para referencias y asignaciones, color reservado a estado, cabecera fija, filas compactas. La tendencia de rellenar con espacio hace que los analistas lo perciban "liviano" y pidan condensar: se ofrece densidad cómoda y compacta conmutable.
6. **Volumen real en el servidor.** 66.000 filas al mes por banco: paginación, orden y filtros en backend, virtualización de filas; nunca cargar todo al cliente.
7. **Estado siempre con icono y texto**, no solo color (WCAG 1.4.1). Un daltónico debe distinguir "conciliado" de "excepción".
8. **Confianza visible.** Cada cifra clave enlaza a su origen (archivo, fila, lote) y a quién lo aprobó: es requisito de trazabilidad del cliente y también el mejor recurso de confianza de la UI.
9. **Acciones destructivas o irreversibles con confirmación explícita** que nombre el efecto ("Aprobar liquidación de JEP, noviembre: USD 12.345,67"). Aprobar es inmutable.
10. **Estados vacíos y de carga con intención.** "Sin excepciones hoy" es una buena noticia y se diseña como tal; los esqueletos de carga conservan el ancho real de columnas.

## Pantallas núcleo (cada una con mock en `docs/diseno/mocks/`)

| Pantalla | Propósito | Elementos clave |
|---|---|---|
| Inicio / tablero | Qué hacer hoy | Tarjetas por banco con estado del día, contador de excepciones, línea de tiempo de la jornada, accesos a cargar y a aprobar |
| Carga de archivos | Subir RCC, extracto, SFTP, mayor SAP | Zona de arrastre por fuente, validación de columnas, pantalla "qué se cargó": lote, banco, rango, filas, errores |
| Conciliación diaria | Cruce por banco y día | Tabla con esperado, crédito, retención, diferencia, escenario detectado (exacto, fin de semana, ajuste, feriado) |
| Bandeja de excepciones | Resolver diferencias | Filtros guardados, panel lateral de detalle, comentarios, asignar, resolver |
| Aprobaciones | Firmar etapas | Resumen de cifras, qué cambió desde la versión anterior, firmantes pendientes |
| Parametrización de banco | RF-01 | Formulario por secciones, vista previa de reglas, historial de cambios |
| Login | Acceso | Sobrio, con mensaje de error fijo, sin revelar si existe el usuario |

## Interacción y accesibilidad

- Teclado de primera: navegación de filas con flechas, `Enter` abre detalle, atajos para resolver y aprobar; foco visible siempre.
- Contraste mínimo WCAG 2.2 AA (4,5:1 texto, 3:1 componentes) en claro y oscuro; validar con el validador del skill `dataviz`.
- Respeta `prefers-reduced-motion`; el movimiento es corto y solo confirma acciones.
- Objetivos táctiles de 24 px o más; no se depende del hover.
- Formularios con etiquetas visibles, errores junto al campo, mensajes en español claro.
- Formato local: miles con punto y decimales con coma, fechas `dd/mm/aaaa`, moneda USD explícita.
- Claro y oscuro desde el inicio, con tokens semánticos, no colores sueltos.

## Cómo se evita el aspecto genérico

Orientación de `frontend-design`: partir del tema real del producto y su audiencia, definir paleta, tipos y layout antes de programar, y evitar los tics de diseño generado por IA (degradados morados, tarjetas idénticas con sombra suave, ilustraciones de relleno). Aquí el tema es una **mesa de tesorería**: papel, tinta y sellos de control. De ahí salen la paleta cálida, las cifras tipográficas protagonistas y los estados con aspecto de "sello" (conciliado, pendiente, excepción). Ver `docs/diseno/sistema-visual.md`.

## Revisión con skills

Cada mock y cada pantalla se revisa con `web-design-guidelines` (reglas fijas, salida `archivo:línea`) antes de darse por buena. La auditoría WCAG completa (`accessibility-audit`) queda pendiente hasta que existan pantallas navegables.
