# Seguridad aplicada al proyecto

Base: OWASP Top 10:2025 y ASVS 5.0 (skill `owasp-security`). Esta lista traduce esos controles al caso concreto: datos financieros de Tesorería, archivos subidos por analistas, aprobaciones por rol y salidas que van a SAP y DocuSign. Prioridad: **P0** se resuelve antes de la primera carga real, **P1** antes del piloto, **P2** antes de los 9 bancos.

## Superficie de ataque

| Superficie | Riesgo principal |
|---|---|
| Subida de RCC, extractos, mayor SAP, PDF de retenciones | Archivo malicioso, inyección de fórmulas, zip bomb, PDF con contenido activo |
| Login y roles (analista, jefa, gerente, admin) | Acceso indebido, escalada de privilegios, saltarse aprobaciones |
| Aprobaciones y salidas (IOU, liquidación, FI) | Alteración de montos tras aprobar, aprobar lo propio |
| Credenciales de bancos, SFTP, SAP, DocuSign | Secretos en repo, logs o BD |
| API Go/Gin | Inyección SQL, mass assignment, filtración de errores internos |
| Frontend Next.js | XSS, token expuesto, CSRF |

## Controles

### Subida de archivos (P0)
- Lista blanca de extensión **y** verificación de firma real (magic bytes): `.xls`, `.xlsx`, `.csv`, `.pdf`, `.txt`. Nunca confiar en el `Content-Type`.
- Límite de tamaño y de filas por fuente (un mes de JEP ≈ 66.000 filas; dimensionar con margen), tiempo máximo de parseo, y límite de descompresión de `.xlsx` (es un zip) contra zip bomb.
- Parseo en memoria acotada, sin ejecutar macros ni resolver enlaces externos. Rechazar `.xlsm` y `.xlsb`.
- Nombre de archivo del usuario nunca se usa como ruta: se guarda con UUID, el nombre original solo como metadato escapado.
- Hash SHA-256 del archivo guardado: detecta duplicados (misma carga dos veces) y sirve de prueba de integridad.
- Antivirus o escaneo en el servidor de almacenamiento: P1.

### Inyección de fórmulas en exportaciones Excel/CSV (P0)
- Toda celda de texto que empiece por `=`, `+`, `-`, `@`, tab o retorno se prefija con `'` al exportar. Ya existe la defensa en el módulo de referencia del panel (`ott-front`, rama `feat/cargas-manuales`); se copia y se prueba con casos.
- Los IOU y la liquidación son salidas con formato fijo de Claro: la defensa no debe romper números legítimos negativos. Distinguir celdas numéricas (tipo número) de texto.

### Autenticación y sesión (P0) — implementado en F2
Decisión: **sesión en el servidor con cookie** en lugar de JWT. El token es aleatorio (32 bytes), solo se guarda su huella SHA-256 y la sesión se puede revocar al instante. Cookie `cuadre_sesion`: `HttpOnly`, `SameSite=Strict` y `Secure` cuando se sirve por HTTPS (`COOKIE_SECURE=true`). El JavaScript de la página nunca ve el token. Se descartó `localStorage` (como usa el panel) por ser un proceso financiero.
- Contraseñas con bcrypt (coste 12), de 12 a 72 caracteres. Se rechaza más de 72 bytes en lugar de truncar en silencio.
- Bloqueo de la cuenta 15 minutos tras 5 fallos y límite de 20 intentos por IP cada 15 minutos. La respuesta es idéntica ante usuario inexistente, clave errónea, cuenta inactiva o bloqueada, y se compara contra un hash señuelo para que el tiempo tampoco delate si el usuario existe.
- Sesión: 30 minutos de inactividad y 12 horas como máximo absoluto.
- CSRF: `SameSite=Strict` más validación del encabezado `Origin` en todo POST, PUT, PATCH y DELETE.
- Si no se puede dejar constancia en la auditoría, el inicio de sesión no se completa.
- 2FA: P2 (valorar según política de Claro).

### Autorización y aprobaciones (P0)
- RBAC en el backend en **cada** endpoint (la UI oculta, el servidor decide). Denegar por defecto.
- Segregación de funciones: quien carga o concilia no puede aprobar el mismo lote; la jefa aprueba conciliación; el gerente aprueba liquidación; admin no aprueba por defecto. El cruce firmante-documento está en la lista de inconsistencias a aclarar con el cliente (`docs/CONTEXTO.md` §5), por lo que **la matriz de firmas debe ser configurable**.
- Control de acceso a objetos: validar que el lote, banco o liquidación pedido pertenece al ámbito del rol (evita IDOR).
- Un lote aprobado es **inmutable**: cualquier corrección crea una nueva versión con motivo, nunca un UPDATE sobre cifras aprobadas.

### Auditoría y trazabilidad (P0, requisito del cliente)
- Tabla de eventos de solo anexar (append-only): quién, cuándo, qué, valor anterior y nuevo, IP. Sin UPDATE ni DELETE para el usuario de aplicación.
- Cada valor de un entregable enlaza a su archivo fuente, fila y lote. Es requisito no funcional del documento del cliente.
- Cada aprobación guarda usuario, rol, fecha y hash del contenido aprobado.

### Credenciales y secretos (P0)
- Nada de secretos en el repo: `.env.example` sin valores reales y `.env` en `.gitignore` (verificar el `.gitignore` actual).
- Credenciales de SFTP, SAP y DocuSign (fases futuras) en bóveda o variable de entorno cifrada, nunca en la BD en claro. El documento del cliente exige "credenciales en bóveda".
- Escaneo de secretos en pre-commit y CI (gitleaks).
- Rotación documentada.

### API Go/Gin (P0 a P1)
- Consultas parametrizadas siempre; sin concatenar SQL. En SQL dinámico de ordenar o filtrar, lista blanca de columnas.
- `gin.New()` con middlewares explícitos (recover, logging propio, CORS restrictivo con orígenes exactos), no `gin.Default()`.
- Binding con validación; estructuras de entrada separadas de las de BD para evitar mass assignment.
- Errores al cliente con mensaje fijo y referencia `(ref: xxxxxxxx)`; el detalle real solo en logs. Patrón ya existente en `admin-backend/internal/api/source_errors.go` del panel. Nunca devolver `err.Error()`.
- Cabeceras de seguridad (HSTS, `X-Content-Type-Options`, CSP en el frontend), tiempos de espera del servidor y límite de cuerpo.
- Rate limit global y más estricto en login y subida.
- Transacciones en pasos multi-tabla (carga, conciliación, aprobación) para no dejar estados a medias.

### Base de datos (P1)
- Postgres solo en `127.0.0.1:5435`; usuario de aplicación sin permisos DDL; usuario de migraciones aparte.
- Cifrado en disco del volumen y de los respaldos; respaldos probados.
- Datos personales (teléfonos de clientes finales del RCC): minimizar y no mostrar completos fuera de lo necesario; no registrar en logs. Valorar enmascarado en la UI y retención definida (LOPDP de Ecuador).

### Frontend (P1)
- Sin `dangerouslySetInnerHTML`; los textos de archivos subidos se tratan como no confiables en toda tabla.
- CSP estricta, sin `unsafe-inline` en scripts.
- Descargas de archivos generados con `Content-Disposition` y nombre saneado.
- Tokens nunca en URL ni en logs.

### Cadena de suministro y despliegue (P1 a P2)
- Dependencias fijadas (`go.sum`, lockfile de npm); `govulncheck` y `npm audit` en CI; Dependabot.
- Imágenes Docker mínimas, sin ejecutar como root.
- Los skills instalados solo se aceptan tras revisión (ver `skills.md`).
- Datos de prueba: nunca archivos reales de Claro en el repo; usar muestras sintéticas.

## Decisiones que necesitan al cliente
1. Nube de Claro u on-premise (define bóveda, respaldos y cifrado).
2. Política de retención de archivos y de datos personales de teléfonos.
3. Si exigen 2FA o integración con su proveedor de identidad.
4. Matriz de firmantes definitiva (inconsistencia del documento).

## Verificación sugerida en cada fase
- Revisión con `owasp-security` y `/security-review` al cerrar cada fase.
- Pruebas negativas automatizadas: archivo con extensión falsa, fórmula maliciosa, usuario sin rol llamando a un endpoint, aprobar el propio lote, modificar un lote aprobado, ID de otro banco.
