#!/usr/bin/env bash
# Respaldo de Cuadre: la base completa (formato custom de pg_dump) y los archivos originales cargados.
# Uso: scripts/respaldo.sh [carpeta-destino]   (por defecto ./backups; conserva 30 días)
# Programarlo a diario (cron o el Programador de tareas) y copiar la carpeta fuera del servidor.
set -euo pipefail
# En el bash de Windows (Git Bash) las rutas /... se convierten a rutas de Windows al llamar a docker.
export MSYS_NO_PATHCONV=1
cd "$(dirname "$0")/.."
set -a; . ./.env; set +a

DESTINO="${1:-backups}"
DIAS="${RETENCION_DIAS:-30}"
SELLO="$(date +%Y%m%d_%H%M%S)"
mkdir -p "$DESTINO"

docker compose exec -T db pg_dump -U "$DB_USER" -d "$DB_NAME" -Fc > "$DESTINO/cuadre_${SELLO}.dump"
# Los originales viven en la carpeta local (desarrollo) o en el volumen del backend (perfil app).
if [ -d "${CARGAS_DIR:-./data/cargas}" ]; then
  # Por la salida estándar: así una ruta de Windows (C:/...) no se confunde con un host remoto.
  tar -czf - -C "${CARGAS_DIR:-./data/cargas}" . > "$DESTINO/cargas_${SELLO}.tar.gz"
elif docker compose ps --status running backend >/dev/null 2>&1 && [ -n "$(docker compose ps -q backend)" ]; then
  docker run --rm --volumes-from "$(docker compose ps -q backend)" -v "$PWD/$DESTINO:/destino" alpine \
    tar -czf "/destino/cargas_${SELLO}.tar.gz" -C /data/cargas .
fi

# Verificación mínima: el volcado se puede leer.
docker compose exec -T db pg_restore --list < "$DESTINO/cuadre_${SELLO}.dump" > /dev/null
find "$DESTINO" -name 'cuadre_*.dump' -mtime +"$DIAS" -delete
find "$DESTINO" -name 'cargas_*.tar.gz' -mtime +"$DIAS" -delete
echo "Respaldo listo: $DESTINO/cuadre_${SELLO}.dump"
