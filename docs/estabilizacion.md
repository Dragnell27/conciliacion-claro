# Estabilización (F6)

Resultados de la prueba de volumen y de la revisión de seguridad del código completo, con lo que se corrigió y lo que queda para producción.

## Prueba de volumen (2026-12-02)

Nueve bancos sintéticos (JEP más ocho generados con `cmd/muestras -codigo ... -semilla ...`), un mes completo cada uno, en el equipo de desarrollo (Postgres en Docker Desktop, Windows).

| Medida | Resultado |
|---|---|
| Ventas en la base (`rcc_filas`) | 644.006 (unas 71.500 por banco) |
| Tamaño de la base | 147 MB |
| Cargar el RCC de un banco (lectura, validación, `COPY` y archivo original) | 3,7 a 6,1 s |
| Cargar extracto y mayor de SAP | menos de 1 s cada uno |
| Conciliar un banco | 0,27 a 0,67 s |
| Consulta de ventas de la conciliación con la tabla llena | 79 ms, por índice (`rcc_fecha_idx`) |
| Leer la conciliación o el cierre de un banco (con el proxy de Next) | alrededor de 0,5 s |

Los nueve bancos conciliaron igual que JEP (36 filas conciliadas, 2 excepciones previstas en las muestras). No hizo falta optimizar. Para repetirla: el guion de la prueba genera los archivos en `data/volumen/` (no se sube al repo).

## Revisión de seguridad (skill `owasp-security`, OWASP Top 10:2025 y ASVS 5.0)

Alcance: todas las rutas de `backend/internal/api/router.go`, los paquetes `auth`, `cargas`, `conciliacion`, `cierre`, `httpx` y el frontend. Sin funciones de IA, así que no aplican las listas de LLM ni de agentes.

### Hallazgos y correcciones

| Severidad | Hallazgo | Corrección |
|---|---|---|
| Media | **Bloqueo de inicio de sesión para todos** (CWE-770, A06). El backend no confiaba en ningún proxy y veía todas las peticiones con la IP del servidor de Next: el límite "por IP" de 20 intentos era global. Sin autenticarse, 20 intentos fallidos bloqueaban el acceso de todos durante 15 minutos, y la auditoría registraba siempre `127.0.0.1` | El backend toma la IP de `X-Forwarded-For` solo si la petición viene de un proxy de confianza (`TRUSTED_PROXIES`, por defecto `127.0.0.1,::1`). Prueba unitaria y verificación en vivo. **En producción el proxy TLS debe sobrescribir `X-Forwarded-For`** (ver `docs/despliegue.md`): Next conserva el que traiga el cliente |
| Alta (dependencia) | Next 15.5.27 con ejecución remota de código en el optimizador de imágenes y otras (GHSA-2464-fhr4-w9xw y relacionadas); `postcss` 8.4.31 dentro de Next | Next 15.5.29; `override` de `postcss` a 8.5.34 (misma serie 8.x que Tailwind). Además se apagó el optimizador de imágenes, que Cuadre no usa. `npm audit`: 0 vulnerabilidades |
| Alta (dependencia) | Go 1.25 ya sin soporte: fallas de `net/http`, `crypto/tls`, `mime/multipart` y `encoding/xml` corregidas solo en 1.26. Excelize 2.10 con varias fallas al leer `.xlsx` maliciosos, justo lo que suben las analistas. `x/net` 0.56 y `quic-go` 0.59.0 | Go 1.26.11, excelize 2.11.1, `x/net` 0.63, `x/crypto` 0.59 y `quic-go` 0.59.1. `govulncheck`: sin vulnerabilidades |
| Media | Al corregir lo anterior apareció un defecto de diseño: el límite por IP contaba **también los inicios de sesión correctos**. En una oficina donde todos salen con la misma IP pública, 20 accesos legítimos en 15 minutos (el arranque de la jornada) bloqueaban a los siguientes | Solo cuentan los intentos fallidos por IP; el bloqueo de 15 minutos tras 5 fallos sigue siendo por cuenta. Prueba: 10 accesos correctos seguidos desde la misma IP no se bloquean |
| Baja | Varias cargas grandes simultáneas podían agotar la memoria (CWE-400) | Como mucho 2 archivos se procesan a la vez; el resto recibe "inténtalo en un momento" |
| Baja | Las denegaciones de permiso (403) no se registraban (ASVS 5.0 16.3.2) | Cada 403 queda en el log con usuario, rol, permiso, IP y ruta |
| Baja | Dos subidas simultáneas del mismo archivo respondían 503 en vez de 409 | La violación del índice único se traduce a "archivo ya cargado" |
| Info | El comando `seed` creaba por defecto la cuenta `admin` (ASVS 6.3.2) | `-usuario` es obligatorio |
| Info | Faltaba CSP y HSTS | CSP con nonce por petición para scripts (`src/middleware.ts`) y HSTS. `style-src` conserva `'unsafe-inline'` porque Next inserta estilos sin nonce |

### Revisado sin hallazgos

- Inyección SQL: todo parametrizado; las concatenaciones de SQL son constantes del código (listas de columnas, condiciones y nombres de tabla fijos).
- XSS: React escapa; no hay `dangerouslySetInnerHTML` ni `eval`.
- CSRF: cookie `SameSite=Strict` y `Origin` obligatorio en escrituras.
- Archivos: tipo por contenido, tope de tamaño y de descompresión, nombre interno (sin recorrido de rutas), parser XML de Go sin entidades externas, salidas Excel sin fórmulas.
- Sesiones: token de 256 bits, solo la huella en la base, nuevo en cada inicio, caduca por inactividad y por tiempo absoluto, se invalida al desactivar la cuenta.
- Control de acceso: permiso en cada ruta, denegar por defecto, aprobaciones con rol y sin autoaprobación, huella del contenido aprobado.
- Errores: mensaje fijo con referencia; el detalle solo en el log.

### Pendiente para producción (no son vulnerabilidades del código)

- Proxy TLS delante de Next que sobrescriba `X-Forwarded-For` y `COOKIE_SECURE=true`.
- Usuario de base de datos de la aplicación sin permisos de DDL ni de `TRUNCATE`/`UPDATE`/`DELETE` sobre `auditoria`, distinto del de migraciones (`MIGRATIONS_DATABASE_URL`). Así ni la aplicación comprometida puede desactivar el trigger de auditoría.
- Bóveda para las credenciales cuando lleguen SFTP, SAP y DocuSign.
- 2FA y lista de claves filtradas (ASVS nivel 2) según la política de Claro.
- `govulncheck` y `npm audit` en cada integración (ver `.github/workflows/ci.yml`).

## Otros ajustes de esta fase

- Cargas usa el mismo selector de banco por URL que el resto de pantallas: el banco se puede enlazar y sobrevive a recargar la página.
- El generador de muestras acepta `-codigo`, `-texto` y `-semilla` para producir cualquier banco; para JEP produce exactamente los mismos archivos que antes.
