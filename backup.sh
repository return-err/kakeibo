#!/bin/sh
set -eu
cd "$(dirname "$0")"
mkdir -p backups

f="backups/kakeibo-$(date +%F-%H%M%S).sql"
docker compose exec -T db sh -c 'pg_dump -U "$POSTGRES_USER" "$POSTGRES_DB"' > "$f.tmp"
mv "$f.tmp" "$f"
echo "saved: $f"
