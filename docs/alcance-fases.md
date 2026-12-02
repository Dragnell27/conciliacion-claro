# Alcance y fases

Propuesta para congelar **antes** de escribir código y así evitar reprocesos. Parte de `docs/CONTEXTO.md` (decisiones ya tomadas) y del documento del cliente. Todo lo marcado *por confirmar* depende de archivos de muestra o respuestas de Claro.

## Alcance de la primera entrega (piloto JEP, carga manual)

**Dentro**
- Login propio con roles: analista, jefa de Tesorería, gerente, administrador.
- Parametrización de banco (RF-01) con JEP sembrado.
- Cargadores dedicados: RCC de Axis, extracto bancario, archivo línea a línea, PDF de retenciones. Cada uno con validación de formato y pantalla "qué se cargó".
- Conciliación diaria (RF-02 a RF-07): esperado por día y producto, asignación de créditos, escenarios de pago exacto, fin de semana, ajuste y feriado, retenciones y cruce por autorización.
- Bandeja de excepciones con comentarios (RF-08) y tablero por banco y día (RF-14).
- Layout IOU (RF-09) y liquidación (RF-10), validación de factura (RF-11) y formulario FI (RF-12), generados como Excel y PDF.
- Aprobaciones por rol y auditoría de cada valor hasta su fuente.

**Fuera, para después**
- Ingesta automática: RPA de Axis, SFTP, buzón de correo, OneDrive, descarga de SAP.
- Envío por DocuSign (RF-13): en el piloto los documentos se descargan y firman por el canal actual.
- Los otros 8 bancos (se despliegan tras el piloto, solo con parametrización y, si hace falta, un cargador nuevo).
- Autenticación con proveedor de identidad externo y 2FA (según respuesta de Claro).

## Fases

Cada fase termina con un criterio de salida comprobable y se revisa con `owasp-security` y `web-design-guidelines` antes de pasar a la siguiente.

| Fase | Contenido | Salida |
|---|---|---|
| **F0 Diseño y contexto** (esta sesión) | Investigación de skills, seguridad y UI/UX; sistema visual; mocks; este alcance | Documentos en `docs/` y mocks aprobados por el usuario |
| **F1 Esqueleto** (hecha) | `backend/` (Go + Gin + pgx, sin ORM), `frontend/` (Next.js 15 + Tailwind v4), Postgres en Docker en 5435, migraciones desde 000001, `.env.example`, tokens de Cuadre, claro y oscuro | Postgres por Docker; backend y frontend se ejecutan en local (los Dockerfiles se difieren a la fase de despliegue). La pantalla de inicio se ve como el mock y muestra el estado real de la API y la base |
| **F2 Acceso y bancos** (hecha) | Login con sesión en cookie `HttpOnly`, cuatro roles con matriz de permisos aplicada en el servidor, auditoría que solo permite agregar (trigger), parametrización de banco (RF-01) con JEP sembrado, comando `seed` del administrador | Pruebas negativas de autorización pasan; el administrador edita bancos y los demás roles solo leen; cada cambio queda auditado con antes y después |
| **F3 Cargadores JEP** (hecha con datos sintéticos) | RCC y extracto con contrato de columnas en un solo lugar (`backend/internal/cargas/contrato.go`), normalización, pantalla "qué se cargó", huella del archivo, duplicados y aviso de fechas ya cargadas | Un archivo de muestra por fuente se carga y se reporta bien; archivo inválido se rechaza con mensaje útil. **Pendiente: repetir con las muestras reales de Claro** |
| **F4 Conciliación diaria** (hecha con datos sintéticos, salvo RF-07) | Esperado (RF-03), asignación de créditos (RF-04), escenarios de fin de semana, feriado y ajuste con tolerancia (RF-05), retenciones por carga manual o planilla (RF-06), bandeja de excepciones con historial (RF-08), tablero con calendario del mes (RF-14), calendario de feriados editable | Un mes de JEP coincide con el papel de trabajo del analista. **Pendiente: validar contra el papel de trabajo real; RF-07 (cruce línea a línea) y lectura del PDF de retenciones esperan muestras** |
| **F5 Compensación y liquidación** (hecha con datos sintéticos) | Mayor SAP como fuente de carga, aprobación de la conciliación del mes, layout IOU por producto (RF-09), liquidación en PDF (RF-10), validación de la factura (RF-11), formulario FI con provisión (RF-12), aprobaciones por etapa con huella y anulación en cascada | IOU, liquidación y FI aceptados por Contabilidad y Cuentas por pagar. **Pendiente: ajustar los formatos a las plantillas reales de Claro y confirmar la matriz de firmantes** |
| **F6 Paralelo y estabilización** (hecha la parte técnica) | Prueba de volumen con 9 bancos (644 mil ventas al mes), revisión de seguridad OWASP con correcciones, dependencias sin vulnerabilidades conocidas, CSP, imágenes Docker sin root, respaldos probados, CI. Ver `docs/estabilizacion.md` y `docs/despliegue.md` | **Pendiente: corrida en paralelo con datos reales de Claro**, cruce línea a línea (RF-07) y lectura del PDF de retenciones con muestras |

Cronograma del cliente como referencia (no se altera aquí): piloto 12/04/2027, 9 bancos 21/05/2027. La propuesta de Talend del documento queda sustituida por esta solución propia (decisión del usuario); la fecha del piloto se valida con el product owner antes de comprometerla.

## Cobertura de requerimientos

| Requerimiento | Fase |
|---|---|
| RF-01 parametrizar banco | F2 |
| RF-02 RCC por banco y rango | F3 |
| RF-03 cálculos de esperado | F4 |
| RF-04 asignar créditos | F4 |
| RF-05 reglas de fin de semana, feriado y ajuste con tolerancia | F4 |
| RF-06 retenciones desde PDF | F3 (lectura) y F4 (asociación) |
| RF-07 cruce con archivo línea a línea | F4 |
| RF-08 bandeja de excepciones | F4 |
| RF-09 mayor SAP e IOU | F5 |
| RF-10 liquidación en PDF | F5 |
| RF-11 validar factura | F5 |
| RF-12 formulario FI con provisión | F5 |
| RF-13 DocuSign | Posterior al piloto |
| RF-14 tablero y reportes | F4 (tablero) y F6 (reportes) |
| No funcionales: bóveda de credenciales, trazabilidad, salidas con formato de Claro | Desde F1 (bóveda y auditoría) y F5 (formatos) |

## Preguntas abiertas y a qué fase bloquean

| Pregunta | Bloquea | Plan mientras tanto |
|---|---|---|
| Archivos de muestra reales (RCC, extracto, PDF, SFTP, papel de trabajo) | F3 | Contrato de columnas configurable y datos sintéticos; marcar *por confirmar* |
| Factores del monto codificado en SFTP (13 y 14 dígitos) | F4 | Parámetro por banco sin valor por defecto |
| ¿"Menor = Tiempo aire" aplica a los 9 bancos? | F4 | Regla parametrizable por banco, validada solo en JEP |
| Firmantes de FI y liquidación (el documento se contradice) | F5 | Matriz de firmas configurable |
| Festivos: solo Ecuador o Colombia y Ecuador | F4 | Calendario de Ecuador; el de Colombia queda fuera hasta confirmar |
| Comisión y retenciones por banco | F2 | Parámetros por banco; JEP con 7 % |
| Nube de Claro u on-premise | F1 (despliegue y bóveda) | Docker local; decisión de bóveda se toma al confirmar |
| ¿Se automatiza la descarga de SAP? | Posterior | Carga manual del mayor |
| Retención de archivos y datos personales | F3 | Enmascarar teléfonos en UI; definir plazo con Claro |

## Decisiones de F3 a validar con las muestras reales

| Decisión | Por qué | Qué cambia si la muestra difiere |
|---|---|---|
| El formato se detecta por el contenido, no por la extensión. Se aceptan `.xlsx`, CSV/TXT (coma, punto y coma, tabulador) y el `.xls` que en realidad es una tabla HTML | Muchos sistemas exportan "`.xls`" que es HTML o texto | Si Axis entrega `.xls` binario de Excel 97-2003, hoy se rechaza pidiendo guardarlo como `.xlsx` (plan B del documento). Leerlo directo requiere una librería adicional |
| Fechas en día/mes/año, ISO o número de serie de Excel; nunca mes/día | En `.xlsx` se leen valores crudos para no depender del formato regional de la celda | Ninguno, salvo un formato nuevo |
| Importes con punto o coma decimal; con un solo separador se asume decimal | El documento dice que Axis usa punto decimal | Si llegan miles con punto sin decimales (`1.234`), habría que fijar el separador por fuente |
| RCC: autorización del banco obligatoria y autorización de Claro opcional | El documento dice "autorización banco/Claro" sin precisar si son una o dos columnas | Se ajustan alias en `contrato.go` |
| Producto: "paquete" → Paquetes; "tiempo aire", "PVIR" o "recarga" → Tiempo aire; lo demás es error | Solo hay dos productos | Se agregan textos al mapeo |
| Extracto: solo créditos cuya información adicional contiene el texto configurado en Bancos; débitos y otros clientes se omiten y se cuentan | Así lo hace hoy la analista | Ninguno |
| Teléfono del cliente final guardado enmascarado (2 primeros y 2 últimos dígitos) | No hace falta completo para conciliar (minimización de datos) | Si algún cruce lo necesitara completo, se revisa con Claro |
| El administrador no carga fuentes; carga la analista o la jefa | Segregación de funciones | Se cambia en la matriz de permisos |

## Decisiones de F4 a validar con el papel de trabajo

| Decisión | Detalle | Dónde se cambia |
|---|---|---|
| Fórmula del esperado | Sobre el total vendido del día de pago (IVA incluido): base = total ÷ (1 + IVA); IVA = total − base; retención renta = base × 2,75 %; retención IVA = IVA × 20 %; crédito esperado = total − retenciones. Redondeo a centavos, mitad hacia arriba | `backend/internal/conciliacion/motor.go` (`Esperado`); tasas por banco en Bancos |
| Día de pago | Las ventas de un día se pagan el siguiente hábil; viernes a domingo, el lunes; un feriado agrupa hasta el siguiente hábil | `DiasDeVenta` |
| Control | `ventas − crédito − retención`, dentro de la tolerancia del banco (USD 0,05 inicial) | Bancos |
| Asignación de créditos y retenciones | Por la combinación que mejor cuadra con lo esperado; con dos créditos equivale a "el menor es Tiempo aire". Con la regla "por texto" se usa la información adicional del extracto | `asignar` |
| Pendiente frente a excepción | Pendiente si faltan ventas de algún día del grupo o el extracto de ese día no está cargado; excepción si hay datos y la diferencia supera la tolerancia | `clasificar` |
| Foto por ejecución | Cada "Conciliar mes" guarda los resultados; la bandeja se sincroniza: abre excepciones nuevas, reabre las resueltas cuya diferencia cambió y cierra solas las que ya cuadran | `store.go` |
| Resolver exige comentario | Una excepción resuelta cuenta como "Aceptada" en el tablero | Bandeja |
| Feriados sembrados | Solo 2 y 3 de noviembre y 25 de diciembre de 2026; 1 de enero, Carnaval (8 y 9 de febrero) y Viernes Santo (26 de marzo) de 2027. **El resto del calendario lo completa el administrador desde el decreto oficial** | Bancos › Feriados |
| Cruce línea a línea (RF-07) | No implementado: sin muestras no se conocen el layout ni los divisores de 13 y 14 dígitos | Cuando lleguen las muestras |

## Decisiones de F5 a validar con Contabilidad y Tesorería

| Decisión | Detalle | Dónde se cambia |
|---|---|---|
| Etapas y orden | Conciliación del mes, IOU (por producto), liquidación y FI. IOU y liquidación dependen de la conciliación aprobada; el FI, de la liquidación aprobada y de una factura válida | `backend/internal/cierre/reglas.go` (`Previas`) |
| Quién aprueba dentro de Cuadre | Conciliación e IOU: jefa de Tesorería. Liquidación: jefa y gerente. FI: gerente. La analista prepara. Nadie aprueba lo que preparó. **El documento de alcance se contradice sobre los firmantes y menciona un director financiero que no es un rol de Cuadre** | `Requeridos` |
| Inmutabilidad | Cada documento guarda la foto de su contenido y archivo, con huella SHA-256 calculada por Postgres. Si el contenido cambia, la aprobación se rechaza. Para corregir se anula con motivo; la anulación arrastra las etapas que dependen | `store.go`, `estado.go` |
| Conciliación aprobada | Exige cero filas pendientes y cero excepciones abiertas. Mientras esté en revisión o aprobada, el mes no se puede volver a conciliar | `etapas.go`, `conciliacion/store.go` |
| IOU | CxC del mayor de SAP de los días de venta cubiertos, separadas por producto según el texto de la partida. Ajustes: las diferencias aceptadas en la bandeja y un residuo de hasta USD 0,10 (tolerancia del banco). Si sobra más, el IOU no se genera. Texto: «Banco – Producto – mes» | `PrepararIOU` |
| Liquidación | Comisión sobre la venta neta (sin IVA) de los días de venta del mes; IVA sobre la comisión. **Por confirmar si la comisión va sobre la venta neta o la bruta** | `PrepararLiquidacion` |
| Factura | Se compara al centavo con la liquidación aprobada (subtotal = comisión, IVA, total) y se verifica que sume | `facturaYValidacion` |
| FI | Factura válida, cuenta contable, centro de costo y anexo del banco, código y monto de provisión de SAP; el subtotal no puede superar la provisión | `PrepararFI` |
| Formatos | IOU y FI en Excel, liquidación en PDF: propuestas hasta tener las plantillas de Claro. Textos de origen externo se neutralizan contra fórmulas | `archivos.go` |
| DocuSign | Fuera de esta entrega: se descargan los archivos y se firman por el canal actual en el orden FI, factura y liquidación | Posterior |

## Riesgos

| Riesgo | Mitigación |
|---|---|
| Sin muestras reales, los cargadores pueden no calzar | Contrato configurable, feedback temprano con la analista y primera carga real como hito explícito |
| Volumen de 66 mil filas al mes por banco (600 mil con 9 bancos) | Filtrado y paginación en servidor, índices, prueba de carga en F6 |
| Reglas de negocio con excepciones no documentadas | Cada regla vive en un solo lugar con pruebas; excepciones de la analista se agregan como casos |
| Diferencia con la propuesta comercial (Talend) | Validar con el product owner antes de comprometer fechas |
| Shell de Windows inestable | Ver reglas en `.kiro/steering/contexto-proyecto.md`; usar `next build` + `next start` si falla `next dev` |

## Skills propios a crear cuando el patrón se repita (tres veces o más)

`nuevo-cargador-fuente` (en F3, cuatro cargadores), `nueva-vista-mock` (en F1 y F2), `nueva-migracion` (desde F1), `regla-negocio` (en F4). Antes de F3 no se crea ninguno.
