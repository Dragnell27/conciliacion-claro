# Conciliación Claro Ecuador

Solución dedicada para automatizar la conciliación diaria, la compensación contable (IOU) y la liquidación de comisiones de la venta de Tiempo aire y Paquetes de Claro Ecuador (Conecel S.A.) con 9 bancos y cooperativas. El piloto es la Cooperativa JEP.

- Contexto completo y decisiones: [docs/CONTEXTO.md](docs/CONTEXTO.md)
- Alcance del cliente: [docs/alcance/](docs/alcance/)

## Documentación

- Alcance y fases a congelar antes de codificar: [docs/alcance-fases.md](docs/alcance-fases.md)
- Investigación: [skills](docs/investigacion/skills.md), [seguridad](docs/investigacion/seguridad.md), [UI/UX de conciliación](docs/investigacion/ui-ux-conciliacion.md)
- Sistema visual y mocks (abrir `docs/diseno/mocks/index.html`; añade `?tema=claro` u `?tema=oscuro`): [docs/diseno/sistema-visual.md](docs/diseno/sistema-visual.md)

## Cómo levantarlo en local

Requiere Docker, Go 1.25 y Node 22. Puertos: backend 8090, frontend 3010, Postgres 5435 (todos solo en 127.0.0.1).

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

Mientras Claro entrega las muestras reales, `go run ./cmd/muestras -dir ../data/muestras` (desde `backend/`) genera un RCC de JEP de noviembre de 2026 con unas 66 mil ventas, un extracto coherente con esas ventas, una planilla de retenciones (con una faltante y otra 4,50 menor, para ver la bandeja de excepciones) y un RCC pequeño con errores. Son datos inventados y `data/` no se sube al repo. Antes de cargar el extracto, configura en Bancos el texto `COOP JEP` para JEP.

## Estado

F0 a F4 listas (probadas con datos sintéticos): login con roles, auditoría que solo permite agregar, bancos con tasas y feriados, cargadores del RCC y del extracto, retenciones, conciliación diaria con escenarios de fin de semana, feriado y ajuste, bandeja de excepciones y tablero. Sigue F5 (compensación y liquidación); ver `docs/alcance-fases.md`.

## Stack previsto

- Backend: Go + Gin (`backend/`)
- Frontend: Next.js 15, TanStack Query, Tailwind v4, shadcn (`frontend/`)
- Base de datos: PostgreSQL 16 propia en Docker (`127.0.0.1:5435`)

Puertos locales: backend 8090, frontend 3010, BD 5435.
