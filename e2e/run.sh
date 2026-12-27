#!/bin/sh
# Gives the browser tests a new, empty database, so they never touch your data.
set -eu
cd "$(dirname "$0")/.."

docker compose exec -T db dropdb -U matchy --if-exists --force matchy_e2e
docker compose exec -T db createdb -U matchy matchy_e2e

export DATABASE_URL="${DATABASE_URL%/*}/matchy_e2e"
export PORT=3142 BASE_URL=http://localhost:3142 WEB_DIR=web/dist UPLOAD_DIR=tmp/e2e-uploads
rm -rf tmp/e2e-uploads
go build -o tmp/api-e2e ./cmd/api
./tmp/api-e2e migrate
cd e2e
exec npx playwright test "$@"
