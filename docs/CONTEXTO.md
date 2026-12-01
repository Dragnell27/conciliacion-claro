# Contexto del proyecto: Conciliación Claro Ecuador

Documento de traspaso desde la sesión del panel admin (`c:\aplicacionDesa\Admin\ott-front`). Una sesión nueva debe leerlo completo antes de proponer nada.

## 1. Qué es

Es una solución **dedicada y personalizada** (no un módulo genérico ni dinámico) para automatizar el ciclo de conciliación, compensación contable y liquidación de comisiones de Claro Ecuador (Conecel S.A., Tesorería / Pagos a proveedores). Cubre la venta de **Tiempo aire (PVIR)** y **Paquetes** a través de **9 bancos y cooperativas**. El piloto es la **Cooperativa JEP**, que paga vía Banco Guayaquil.

El documento fuente del cliente está en `docs/alcance/especificacion-alcance-claro.docx` (24/11/2026, Dirección de Operaciones, levantamiento del 13/11/2026 con Doménica Figueroa). Sus figuras son `docs/alcance/arquitectura-propuesta.png` (fuentes → plataforma → entregables) y `docs/alcance/cronograma.png`.

Repositorio remoto: `https://github.com/Dragnell27/conciliacion-claro.git` (privado), rama `main`.

## 2. Decisiones ya tomadas con el usuario (no reabrir)

1. **Repo independiente** `conciliacion-claro` (cuenta GitHub Dragnell27) en `c:\aplicacionDesa\Admin\conciliacion-claro`. No es parte del monorepo `ott-front`.
2. **BD propia**: Postgres 16 en su propio contenedor Docker, puerto **127.0.0.1:5435**, migraciones propias desde `000001`. No comparte nada con la BD del panel (`admin_ott`, puerto 5433).
3. **Stack igual al panel**: backend Go + Gin (+ GORM o sqlx, según lo que decida el diseño) y frontend Next.js 15 + TanStack Query + Tailwind v4 + shadcn con tema claro/oscuro.
4. **Login propio** con usuarios y roles simples: analista, jefa de Tesorería, gerente, administrador. El proceso exige aprobaciones por rol. No depende del panel.
5. **Qué se reutiliza del módulo "Cargas manuales"** (rama descartable `feat/cargas-manuales` del panel): solo la base técnica (lectura de Excel/CSV con `github.com/xuri/excelize/v2`, exportación con defensa contra inyección de fórmulas, estructura backend, shell de UI, normalización de llaves). **No** las recetas genéricas (Conciliar / Buscar y traer / Calidad). En su lugar van **cargadores dedicados por fuente**, con validación de formato y la pantalla "qué se cargó", y una conciliación con las **reglas de negocio de Claro**.
6. **Primera fase**: piloto JEP con **carga manual** de archivos. La automatización de la ingesta (RPA Axis, SFTP, buzón, OneDrive, SAP, DocuSign) viene después. El propio documento del cliente acepta "la analista deja el archivo" como plan B para Axis.
7. La rama `feat/cargas-manuales` del panel se conserva como referencia hasta que este proyecto arranque. Después se descarta desde la sesión del panel: quitar el esquema `cargas`, la migración 000011 y los permisos `cargas` del rol Administrador total en `admin_ott`.

## 3. Reglas de trabajo del usuario

- Escribe en español. Commits locales en español.
- **Push solo con OK explícito del usuario**, con la cuenta **Dragnell27** (`user.name=Dragnell27`, `user.email=jaduvase27@gmail.com`, `credential.username=Dragnell27` en config local del repo).
- **Cero código muerto**: al quitar algo se borra toda la cadena (handlers, estado, endpoints, imports) y se reporta: archivos tocados, funciones borradas y dependencias limpiadas.
- No tocar el ambiente del usuario: puertos del panel 8081/3000, cargas 8082/3001, workflows del panel 8083/3002, BD panel 5433. **Puertos de este proyecto: backend 8090, frontend 3010, BD 5435.**
- Entorno Windows con bash muy inestable: los comandos a veces devuelven exit -1 vacío y el shell se cuelga, sobre todo con procesos Node en worktrees que usan junction de `node_modules`. Evitar worktrees con junction en este repo. `next dev` falló en el worktree del panel; con `next build` + `next start` funciona. Para destrabar, el usuario corre en PowerShell `Get-CimInstance Win32_Process | Where-Object { $_.CommandLine -like '*<carpeta>*' } | ForEach-Object { Stop-Process -Id $_.ProcessId -Force }`.
- Puede haber una sesión de AWS SSM (`session-manager-plugin.exe`) ocupando puertos locales; si un puerto está tomado, revisar eso primero.

## 4. El proceso del cliente (resumen operativo)

### Fase 1, conciliación diaria (por banco)
- **RCC de Axis** (ventas): reporte SCO "Tarjetas facturadas a instituciones bancarias", con fecha inicio, fecha fin (+1 día) y código de banco (p. ej. `COOPJEP`). Archivo .xls. Normalizar: quitar columnas vacías y totales, separar fecha/hora, punto → coma decimal. Campos: fecha, hora, autorización banco/Claro, valor, teléfono, origen, factura, producto.
- **Esperado por día y producto**: base sin IVA, IVA 15 %, retención renta 2,75 %, retención IVA 20 %, recaudo neto esperado.
- **Créditos bancarios**: estado de cuenta del banco receptor (carpeta Tesorería "Movimientos bancarios 2026 › mes"), filtrando "Información adicional" por el nombre de la cooperativa. Se guarda el **número de asignación** de cada crédito (sin él no se da de baja en SAP). Campos del extracto: cuenta, fecha valor, nº documento, información adicional, regla contable, asignación, importe.
- **Dos créditos por día**: el menor es Tiempo aire y el mayor Paquetes. Regla observada en JEP; validar por banco.
- **Retenciones**: PDF por correo el día del crédito (número, fecha de emisión, base, impuesto, %, valor). Se asocian por fecha y valor. Control: `esperado − crédito − retención = 0`, con tolerancia de centavos.
- **Línea a línea (SFTP / web CCP)**: archivo plano diario (≈ 3 a. m.) con autorización, monto codificado y fecha. Quitar la letra "C" de la autorización. El monto se divide por factores distintos según tenga 13 o 14 dígitos (factores a confirmar con muestras). Se cruza por autorización contra el RCC (banco positivo, Claro negativo) y se listan las no cruzadas.
- **Escenarios**: (1) pago exacto; (2) fin de semana: vie–dom se pagan el lunes; (3) crédito de ajuste: el banco paga de menos y el mismo día transfiere la diferencia, quedando 2 créditos + 2 retenciones por producto; (4) feriado: se agrupa hasta el siguiente día hábil (calendario Ecuador).
- Volumen: ≈ 66.000 transacciones al mes solo en JEP; debe escalar a 9 bancos.

### Fase 2, compensación contable (mensual)
- Mayor de CxC del deudor desde SAP (archivo).
- **Layout IOU** con formato fijo: fecha de envío, créditos con asignación, retenciones con número, CxC a dar de baja, texto "Cooperativa JEP – Tiempo aire – mes". Diferencias de hasta ≈ USD 0,10 van a cuenta de ajuste. Se envía a Contabilidad, que lo registra en SAP.

### Fase 3, liquidación y pago (mensual)
- Liquidación el 1.º o 2.º día hábil: detalle diario (monto recarga y neta), subtotal, comisión (JEP 7 %), IVA 15 % y total. PDF por correo al banco, con 1 día de plazo para la factura.
- Validar la factura contra la liquidación (subtotal, IVA, total).
- **Formulario FI**: fecha y nº factura, subtotal, IVA, total, cuenta contable fija, centro de costo fijo, código de provisión de SAP (subtotal ≤ provisión) y nº de anexo (p. ej. 1101).
- **DocuSign** en el orden FI → factura → liquidación.

### Requerimientos del cliente (IDs del documento)
RF-01 parametrizar banco (código Axis, cuenta receptora, texto de búsqueda en el extracto, % comisión, dígitos/divisor SFTP, correos) · RF-02 RCC por banco y rango · RF-03 cálculos de esperado · RF-04 asignar créditos · RF-05 reglas fin de semana/feriado/ajuste con tolerancia configurable · RF-06 retenciones desde PDF · RF-07 cruce SFTP · RF-08 bandeja de excepciones con comentarios · RF-09 mayor SAP + IOU · RF-10 liquidación PDF · RF-11 validar factura · RF-12 FI con provisión · RF-13 DocuSign · RF-14 tablero por banco y día con reportes. No funcionales: credenciales en bóveda, trazabilidad de cada valor hasta su fuente con quién aprobó, salidas Excel/PDF con los formatos actuales de Claro, procesamiento antes de la jornada.

### Criterios de aceptación del cliente
Un mes completo de JEP igual al papel de trabajo manual; 100 % de retenciones con número correcto; IOU, liquidación y FI aceptados por Contabilidad y Cuentas por pagar; excepciones visibles en menos de 24 h.

## 5. Hallazgos de la revisión del documento

- Las cifras de esfuerzo cuadran: 3.252 h base, 3.740 h con 15 % de contingencia, 43 % ETL. Cronograma de 27 semanas (01/12/2026 – 11/06/2027), piloto JEP 12/04/2027, 9 bancos 21/05/2027.
- **Inconsistencias a aclarar con el cliente**:
  - Firmantes: en el proceso actual firman analista, jefa y gerente. Según las reglas, el FI lo firman analista, gerente y director financiero, y la liquidación analista, jefa y gerente.
  - "6 fuentes" en el resumen contra 5 en el diagrama (DocuSign es destino).
  - Festivos de "Colombia y Ecuador" en la estimación contra solo Ecuador en las reglas.
- **El documento propone Talend** (licencia Claro) para ingesta y conciliación, con la capa de informes "a definir" (web ligera o Power BI). La decisión del usuario es construir una **solución propia dedicada**. Esto cambia la propuesta comercial y hay que validarlo con el product owner. Antes de comprometer, medir rendimiento con ~600 k filas al mes.
- **Preguntas abiertas del cliente**: qué bancos envían SFTP y con qué layout; si "menor = Tiempo aire" aplica a los 9 bancos; comisión y retenciones por banco; si se automatiza la descarga de SAP; nube de Claro u on-premise.

## 6. Código de referencia en el panel (rama `feat/cargas-manuales`, HEAD `cec2eb7`)

Ubicación: worktree `c:\aplicacionDesa\Admin\ott-front\.worktrees\cargas-manuales`. Su `admin-frontend\node_modules` es una junction al repo principal; **quitarla con `cmd //c rmdir` antes de cualquier `git worktree remove`**.

- Backend: `admin-backend/internal/cargas/*` (parseo Excel/CSV, almacenamiento en tablas temporales, `cross_exec.go` con SQL de cruce, normalización de llave: ceros a la izquierda, mayúsculas, tildes con `translate`, espacios), `admin-backend/internal/api/cargas_handler.go`, migración `000011_create_cargas.{up,down}.sql`.
- Frontend: `admin-frontend/src/features/cargas/` (`components/cross/*`: export-buttons, key-normalization, etc.) y páginas `src/app/(protected)/cargas/{catalogo,nueva,cruzar}`.
- Documentación: `c:\aplicacionDesa\Admin\ott-front\.agents\tasks\cargas-manuales\` (report.md con el descarte en 8 pasos en §6, report-f2.md, design-f2.md, live-verify-f2.md, capturas).
- Del panel también sirve como patrón: login con token en localStorage, helper de errores de infraestructura con mensaje fijo + `(ref: xxxxxxxx)` sin filtrar `err.Error()` (`admin-backend/internal/api/source_errors.go`), y el tema claro/oscuro.

Se copia y adapta lo útil. No se importa el panel como dependencia.

## 7. Próximo paso propuesto (primera tarea de la sesión nueva)

Workflow pesado con diseño previo:
1. Esqueleto del repo: `backend/` (Go) y `frontend/` (Next.js), `docker-compose` con Postgres 5435, migraciones, `.env.example`, README y config git local de Dragnell27.
2. Login y roles propios.
3. Parametrización de banco (RF-01) con JEP sembrado.
4. Cargadores dedicados de JEP: RCC de Axis y extracto bancario (créditos con asignación), con validación de columnas, normalización y la pantalla "qué se cargó" (lote, banco, rango de fechas, filas, errores).
5. Hoy no hay archivos de muestra reales. Claro se comprometió a entregar el papel de trabajo y muestras. Definir el formato esperado como contrato configurable y marcar lo pendiente de confirmar.
