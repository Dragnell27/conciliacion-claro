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
| **F3 Cargadores JEP** | RCC y extracto con contrato de columnas configurable, normalización, pantalla "qué se cargó", huella del archivo y detección de duplicados | Un archivo de muestra por fuente se carga y se reporta bien; archivo inválido se rechaza con mensaje útil |
| **F4 Conciliación diaria** | Esperado (RF-03), asignación de créditos (RF-04), escenarios (RF-05), retenciones (RF-06), cruce línea a línea (RF-07), excepciones (RF-08) y tablero (RF-14) | Un mes de JEP coincide con el papel de trabajo del analista |
| **F5 Compensación y liquidación** | Mayor SAP, IOU (RF-09), liquidación (RF-10), validación de factura (RF-11), FI (RF-12), aprobaciones por etapa | IOU, liquidación y FI aceptados por Contabilidad y Cuentas por pagar |
| **F6 Paralelo y estabilización** | Corrida en paralelo con el proceso manual, ajustes, prueba de volumen con ~600 mil filas al mes | Criterios de aceptación del cliente cumplidos |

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
