#!/usr/bin/env bash
# Restaura un respaldo de la base en una base NUEVA (no pisa la actual).
# Uso: scripts/restaurar.sh backups/cuadre_AAAAMMDD_HHMMSS.dump nombre_base_nueva
# Después de revisar la base restaurada, apunta DATABASE_URL a ella o renómbrala.
set -euo pipefail
cd "$(dirname "$0")/.."
set -a; . ./.env; set +a

ARCHIVO="${1:?indica el archivo .dump}"
NUEVA="${2:?indica el nombre de la base nueva}"
[[ "$NUEVA" =~ ^[a-z_][a-z0-9_]*$ ]] || { echo "nombre de base no válido: $NUEVA" >&2; exit 1; }

docker compose exec -T db createdb -U "$DB_USER" "$NUEVA"
docker compose exec -T db pg_restore -U "$DB_USER" -d "$NUEVA" --no-owner --exit-on-error < "$ARCHIVO"
echo "Restaurado en la base $NUEVA. Comprobación:"
docker compose exec -T db psql -U "$DB_USER" -d "$NUEVA" -tAc \
  "select 'lotes: '||count(*) from lotes; select 'auditoría: '||count(*) from auditoria; select 'documentos del cierre: '||count(*) from documentos;"
