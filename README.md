# Conciliación Claro Ecuador

Solución dedicada para automatizar la conciliación diaria, la compensación contable (IOU) y la liquidación de comisiones de la venta de Tiempo aire y Paquetes de Claro Ecuador (Conecel S.A.) con 9 bancos y cooperativas. El piloto es la Cooperativa JEP.

- Contexto completo y decisiones: [docs/CONTEXTO.md](docs/CONTEXTO.md)
- Alcance del cliente: [docs/alcance/](docs/alcance/)

## Documentación

- Alcance y fases a congelar antes de codificar: [docs/alcance-fases.md](docs/alcance-fases.md)
- Investigación: [skills](docs/investigacion/skills.md), [seguridad](docs/investigacion/seguridad.md), [UI/UX de conciliación](docs/investigacion/ui-ux-conciliacion.md)
- Sistema visual y mocks (abrir `docs/diseno/mocks/index.html`; añade `?tema=claro` u `?tema=oscuro`): [docs/diseno/sistema-visual.md](docs/diseno/sistema-visual.md)

## Estado

Fase F0 (diseño y contexto). El desarrollo todavía no arranca; la primera tarea de código está descrita en la sección 7 de `docs/CONTEXTO.md` y en la fase F1 de `docs/alcance-fases.md`.

## Stack previsto

- Backend: Go + Gin (`backend/`)
- Frontend: Next.js 15, TanStack Query, Tailwind v4, shadcn (`frontend/`)
- Base de datos: PostgreSQL 16 propia en Docker (`127.0.0.1:5435`)

Puertos locales: backend 8090, frontend 3010, BD 5435.
