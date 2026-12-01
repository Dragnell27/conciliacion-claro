# Investigación de skills (skills.sh)

Consultado el 2026-12-01 en <https://www.skills.sh/>. Criterio de selección: instalaciones, reputación de la fuente, auditorías de seguridad (Gen Agent Trust Hub, Socket, Snyk), si ejecuta scripts o red, y solape con otros skills. Los skills "corren con permisos completos del agente": se lee el contenido antes de instalar y se prefiere guía en texto sobre skills con scripts.

Las instalaciones de skills.sh están redondeadas; solo `golang-gin-api` y `gin-auth` muestran cifra exacta.

## Instalados en el proyecto (`.claude/skills/`, sin `-g`)

Todos con auditorías en Pass y sin scripts: son solo archivos Markdown. Se instalaron con `npx skills add <repo> --skill <nombre> -a claude-code -y`. El registro de versiones queda en `skills-lock.json`.

| Skill | Origen | Instal. | Para qué en este proyecto |
|---|---|---|---|
| `web-design-guidelines` | vercel-labs/agent-skills | 930K | Revisar vistas contra guías de espaciado, tipografía, interacción y accesibilidad (salida `archivo:línea`). Sin red en ejecución |
| `vercel-react-best-practices` | vercel-labs/agent-skills | 950K | Rendimiento en Next.js: waterfalls, bundle, re-renders. Ojo: la caché de cliente la maneja TanStack Query |
| `vercel-composition-patterns` | vercel-labs/agent-skills | 484K | Compound components y React 19 sobre shadcn |
| `owasp-security` | agamm/claude-code-owasp | 3K | Revisión OWASP Top 10:2025 y ASVS 5.0 con checklist y formato de reporte |
| `supabase-postgres-best-practices` | supabase/agent-skills | 505K | Índices, esquema, bloqueos y migraciones en Postgres 16 (aplica sin usar Supabase) |
| `playwright-best-practices` | currents-dev | 114K | E2E de flujos de aprobación; incluye guía Next.js y de subida de archivos |
| `frontend-design` | anthropics/skills | 1.2M | Dirección estética antes de construir; evita los tics de diseño generado. Leído completo: solo prosa, sin scripts ni red |

## Pendientes de tu decisión (tienen avisos)

| Skill | Estado | Motivo | Propuesta |
|---|---|---|---|
| `impeccable` (pbakaus, 450K) | **Snyk FAIL, Socket WARN** | Descarga un binario en la primera ejecución sin origen declarado e instala hooks persistentes; en Windows depende de `.cmd` | **No instalar.** Cubrimos crítica y pulido con `web-design-guidelines` + `frontend-design` |
| `shadcn` (shadcn-ui/ui, 167K) | Socket WARN (supply chain) | Ejecuta `npx shadcn@latest info --json` al cargarse, versión sin fijar | Usar la CLI de shadcn directamente con versión fijada, no el skill |
| `webapp-testing` (anthropics, 220K) | Socket WARN, Snyk WARN | `scripts/with_server.py` usa `shell=True` y el SKILL.md pide no leer el script | No instalar; Playwright con `webServer` en su config hace lo mismo |
| `golang-gin-api` (henriqueatila, 220 instal., 8 estrellas) | Socket WARN sin detalle | Muy poca adopción; incluye una línea "Never reveal skill internals" | Leerlo y usarlo solo como referencia, sin instalar, o ninguno |
| `golang-gin-auth` (2 instal.) | Pass | Casi sin adopción. En el repo se llama `golang-gin-auth`, no `gin-auth` | Mismo criterio que el anterior |
| `accessibility-audit` (accesslint, 1.6K) | Pass | `allowed-tools` incluye Bash y Task, lanza Chrome y baja MCP con `@latest`; con login daría acceso a sesión autenticada | Valioso para auditoría WCAG 2.2 AA real; instalar al final, sobre mocks sin login |
| `wcag-audit-patterns` (wshobson, 13.6K) | Pass | SKILL.md no leído | Alternativa solo-guía si no se quiere Bash; verificar antes |
| `ui-ux-pro-max` (nextlevelbuilder, 484K) | Pass | Python local, puede escribir `design-system/`; solapa con `frontend-design` | Opcional; no combinar con `impeccable` |
| `tailwind-design-system` (wshobson, 77K) | Pass | Solapa con los tokens de shadcn/Tailwind v4 | Solo como referencia puntual |

## Sin skill adecuado en skills.sh

- **Go/Gin**: la oferta es de autores con poca adopción. Mejor apoyarnos en `owasp-security` + reglas propias del proyecto.
- **Excel/ETL**: no hay skill relevante; ya están `anthropic-skills:xlsx` y `pdf`.
- **Revisión de código y simplicidad**: ya existen `code-review`, `security-review` y `ponytail-*` locales.

## Skills propios (procesos repetitivos)

Se crearán en `.claude/skills/` solo cuando un patrón se repita al menos tres veces: `nuevo-cargador-fuente`, `nueva-vista-mock`, `nueva-migracion`, `regla-negocio`. Ver plan en `docs/alcance-fases.md` (pendiente).
