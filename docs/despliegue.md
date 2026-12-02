# Despliegue de Cuadre

Guía para llevar Cuadre a un servidor de Claro (nube u on-premise, decisión pendiente con el cliente). Todo corre en contenedores; delante va un proxy TLS.

```
navegador ──HTTPS──▶ proxy TLS (nginx) ──▶ frontend Next :3010 ──/api──▶ backend Go :8090 ──▶ Postgres 16
                       sobrescribe X-Forwarded-For       red interna 172.30.10.0/24 (no publicada)
```

## 1. Requisitos

- Docker con Compose v2.
- Un certificado TLS para el nombre del servidor.
- Salida a internet durante la construcción de las imágenes (dependencias y fuentes tipográficas).

## 2. Variables de entorno (`.env`)

Copia `.env.example` a `.env` y completa:

| Variable | Producción | Notas |
|---|---|---|
| `DB_USER`, `DB_PASSWORD`, `DB_NAME` | obligatorias | Clave larga y aleatoria. El `.env` nunca va al repositorio |
| `ALLOWED_ORIGINS` | `https://cuadre.dominio.de.claro` | Origen exacto del navegador; protege contra CSRF |
| `COOKIE_SECURE` | `true` (valor por defecto del perfil `app`) | La cookie de sesión solo viaja por HTTPS |
| `MIGRATIONS_DATABASE_URL` | recomendada | Usuario con permisos de DDL solo para migraciones (ver 4) |
| `APP_PORT` | `3010` | Puerto local donde escucha el frontend para el proxy |

## 3. Arranque

```bash
docker compose --profile app up -d --build
docker compose run --rm backend /app/seed -usuario <usuario> -nombre "<nombre>" -rol administrador
```

El backend aplica las migraciones al arrancar. `seed` muestra la clave generada una sola vez; no hay cuentas por defecto. Los demás usuarios se crean igual, con `-rol analista`, `jefa_tesoreria` o `gerente`.

## 4. Base de datos con permisos mínimos (recomendado)

Con un solo usuario dueño de todo, una aplicación comprometida podría desactivar el trigger que impide alterar la auditoría. Para evitarlo, la aplicación usa un usuario sin DDL y las migraciones otro:

```sql
-- Como superusuario, una vez:
CREATE ROLE cuadre_migraciones LOGIN PASSWORD '...';
CREATE ROLE cuadre_app LOGIN PASSWORD '...';
ALTER DATABASE conciliacion_claro OWNER TO cuadre_migraciones;
\c conciliacion_claro
ALTER SCHEMA public OWNER TO cuadre_migraciones;
-- Arranca el backend una vez con DATABASE_URL = cuadre_migraciones para crear las tablas, luego:
GRANT USAGE ON SCHEMA public TO cuadre_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO cuadre_app;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO cuadre_app;
REVOKE UPDATE, DELETE, TRUNCATE ON auditoria FROM cuadre_app;
ALTER DEFAULT PRIVILEGES FOR ROLE cuadre_migraciones IN SCHEMA public
  GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO cuadre_app;
```

Después: `DATABASE_URL` con `cuadre_app` y `MIGRATIONS_DATABASE_URL` con `cuadre_migraciones`. Tras cada migración que cree tablas, revisa que `auditoria` siga sin `UPDATE`, `DELETE` ni `TRUNCATE` para `cuadre_app`.

## 5. Proxy TLS

Usa `deploy/nginx.conf.example`. Dos puntos obligatorios:

1. **Sobrescribir `X-Forwarded-For` con `$remote_addr`.** El backend usa esa IP para limitar los intentos de acceso y para la auditoría. Next conserva el encabezado que traiga el cliente, así que si el proxy no lo pisa, un atacante podría inventar su IP.
2. `client_max_body_size 27m` para las cargas de 25 MB.

El frontend ya envía CSP con nonce, HSTS, `X-Frame-Options`, `nosniff` y `Referrer-Policy`.

## 6. Respaldos

```bash
scripts/respaldo.sh /ruta/de/respaldos      # base (pg_dump) y archivos originales cargados; conserva 30 días
scripts/restaurar.sh /ruta/cuadre_AAAAMMDD_HHMMSS.dump cuadre_restaurada   # en una base NUEVA, sin pisar la actual
```

Programa `respaldo.sh` a diario y copia la carpeta fuera del servidor. Probado: un respaldo restaurado conserva lotes, auditoría, documentos del cierre y el trigger de la auditoría.

## 7. Antes de abrir a usuarios

- [ ] `.env` con claves nuevas; `GIN_MODE=release` (ya es el valor de la imagen).
- [ ] Proxy TLS con `X-Forwarded-For` sobrescrito; `ALLOWED_ORIGINS` con el dominio real.
- [ ] Usuarios de base separados (punto 4).
- [ ] Calendario de feriados del año completo, desde el decreto oficial (Bancos › Feriados).
- [ ] Datos contables de cada banco: cuenta contable, centro de costo, anexo, cuenta de ajuste.
- [ ] Respaldo diario programado y una restauración de prueba.
- [ ] Ningún usuario de prueba (`ana`, `jefa`, `gerente`) en la base de producción.
