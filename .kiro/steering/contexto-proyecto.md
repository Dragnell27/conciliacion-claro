---
inclusion: always
---

# Proyecto Conciliación Claro Ecuador

Antes de cualquier tarea, lee el contexto completo de traspaso: #[[file:docs/CONTEXTO.md]]

Alcance, fases y diseño acordados: #[[file:docs/alcance-fases.md]] y #[[file:docs/diseno/sistema-visual.md]]. Seguridad: #[[file:docs/investigacion/seguridad.md]].

Reglas fijas:
- Responde y haz commits en español. Push solo con OK explícito del usuario y con la cuenta Dragnell27.
- Cero código muerto: al quitar algo, elimina toda la cadena (UI, handlers, estado, endpoints, imports) y reporta archivos tocados, funciones borradas y dependencias limpiadas.
- Puertos de este proyecto: backend 8090, frontend 3010, Postgres 5435. No toques 8081/3000/8082/3001/8083/3002/5433 (son del panel admin del usuario).
- El shell bash del host Windows es inestable. Si un comando devuelve exit -1 vacío, redirige la salida a un .log, léelo, reintenta una vez y bórralo. Evita worktrees con junction de node_modules. Usa `next build` + `next start` en lugar de `next dev` si aparecen errores raros.
- Es una solución dedicada a Claro Ecuador, no un motor genérico. Cargadores por fuente y reglas de negocio explícitas.
