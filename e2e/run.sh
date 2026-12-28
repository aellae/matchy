#!/bin/sh
# Gives the browser tests a new, empty database, so they never touch your data.
set -eu
cd "$(dirname "$0")/.."

docker compose exec -T db dropdb -U matchy --if-exists --force matchy_e2e
docker compose exec -T db createdb -U matchy matchy_e2e

export DATABASE_URL="${DATABASE_URL%/*}/matchy_e2e"
export PORT=3142 BASE_URL=http://localhost:3142 WEB_DIR=web/dist UPLOAD_DIR=tmp/e2e-uploads
rm -rf tmp/e2e-uploads
# Every test signs in from the same address.
export RATE_LIMIT_SCALE=1000
# e2e/forty-two.ts plays the part of 42.
export OAUTH_42_URL=http://localhost:3143 OAUTH_42_ID=test OAUTH_42_SECRET=test
export OAUTH_GOOGLE_ID= OAUTH_GOOGLE_SECRET=
go build -o tmp/api-e2e ./cmd/api
./tmp/api-e2e migrate
go run ./cmd/seed
cd e2e
exec npx playwright test "$@"
