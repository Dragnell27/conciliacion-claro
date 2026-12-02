# Conciliación Claro Ecuador

Solución dedicada para automatizar la conciliación diaria, la compensación contable (IOU) y la liquidación de comisiones de la venta de Tiempo aire y Paquetes de Claro Ecuador (Conecel S.A.) con 9 bancos y cooperativas. El piloto es la Cooperativa JEP.

- Contexto completo y decisiones: [docs/CONTEXTO.md](docs/CONTEXTO.md)
- Alcance del cliente: [docs/alcance/](docs/alcance/)

## Documentación

- Alcance y fases a congelar antes de codificar: [docs/alcance-fases.md](docs/alcance-fases.md)
- Investigación: [skills](docs/investigacion/skills.md), [seguridad](docs/investigacion/seguridad.md), [UI/UX de conciliación](docs/investigacion/ui-ux-conciliacion.md)
- Sistema visual y mocks (abrir `docs/diseno/mocks/index.html`; añade `?tema=claro` u `?tema=oscuro`): [docs/diseno/sistema-visual.md](docs/diseno/sistema-visual.md)

## Cómo levantarlo en local

Requiere Docker, Go 1.26 (con una versión anterior instalada, Go descarga la correcta) y Node 22. Puertos: backend 8090, frontend 3010, Postgres 5435 (todos solo en 127.0.0.1).

```bash
cp .env.example .env            # cambia DB_PASSWORD y la misma clave dentro de DATABASE_URL
docker compose up -d db         # Postgres propio
set -a && . ./.env && set +a    # exporta las variables (en PowerShell, define cada una con $env:)
cd backend && go run ./cmd/api  # aplica las migraciones al arrancar
cd frontend && npm install && npm run build && npm start
```

En Windows, si `next dev` da errores raros, usa `npm run build` y `npm start`. Pruebas del backend: `cd backend && go test ./...`.

### Crear usuarios

Mientras no exista la pantalla de usuarios, se crean con el comando `seed` (con las variables del `.env` exportadas):

```bash
cd backend
go run ./cmd/seed                                   # administrador "admin"; la clave se genera y se muestra una sola vez
CUADRE_ADMIN_PASSWORD='una-clave-de-12+' go run ./cmd/seed -usuario ana -nombre "Ana" -rol analista
```

Roles: `analista`, `jefa_tesoreria`, `gerente`, `administrador`. Solo el administrador edita bancos; cargan archivos la analista y la jefa.

### Archivos de prueba sintéticos

Mientras Claro entrega las muestras reales, `go run ./cmd/muestras -dir ../data/muestras` (desde `backend/`) genera un RCC de JEP de noviembre de 2026 con unas 66 mil ventas, un extracto coherente con esas ventas, una planilla de retenciones (con una faltante y otra 4,50 menor, para ver la bandeja de excepciones), un mayor de SAP para el IOU y un RCC pequeño con errores. Son datos inventados y `data/` no se sube al repo. Antes de cargar el extracto, configura en Bancos el texto `COOP JEP` para JEP.

## Despliegue

Aplicación completa en contenedores: `docker compose --profile app up -d --build` (solo publica el frontend en 127.0.0.1:3010). Proxy TLS, usuarios de base con permisos mínimos, respaldos (`scripts/respaldo.sh`, `scripts/restaurar.sh`) y lista previa a producción en [docs/despliegue.md](docs/despliegue.md).

## Estado

F0 a F6 listas (probadas con datos sintéticos; F6 = volumen, seguridad y despliegue): login con roles, auditoría que solo permite agregar, bancos con tasas, feriados y datos contables, cargadores del RCC, del extracto y del mayor de SAP, retenciones, conciliación diaria con bandeja de excepciones y tablero, y el cierre del mes con aprobaciones por etapa: conciliación aprobada, layout IOU, liquidación en PDF, validación de la factura y formulario FI. Siguen el paralelo con datos reales de Claro y los ajustes que traigan las muestras; ver `docs/alcance-fases.md`, `docs/estabilizacion.md` y `docs/despliegue.md`.

## Stack previsto

- Backend: Go + Gin (`backend/`)
- Frontend: Next.js 15, TanStack Query, Tailwind v4, shadcn (`frontend/`)
- Base de datos: PostgreSQL 16 propia en Docker (`127.0.0.1:5435`)

Puertos locales: backend 8090, frontend 3010, BD 5435.
