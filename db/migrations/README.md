# Migrations

This folder contains SQL migrations for the EliteFixers project, compatible with `golang-migrate` (https://github.com/golang-migrate/migrate).

Files:
- `000001_init.up.sql` — creates extensions, enum types, tables, triggers, and indexes.
- `000001_init.down.sql` — drops objects created by the up migration.

Run migrations (example using Docker-hosted Postgres or local):

1) Install `migrate` CLI (see project docs) or use `golang-migrate` Docker image.

2) Example command (replace placeholders):

```powershell
# run up migrations
migrate -path db/migrations -database "postgres://USER:PASSWORD@HOST:PORT/DBNAME?sslmode=disable" up

# rollback one migration
migrate -path db/migrations -database "postgres://USER:PASSWORD@HOST:PORT/DBNAME?sslmode=disable" down 1
```

Notes:
- The migration enables `pgcrypto` (for `gen_random_uuid()`) and `postgis`.
- The SQL uses `timestamptz` for timestamps and PostGIS `GEOGRAPHY` types for location coordinates.
- If your DB user cannot create extensions, create them manually as a superuser before running the migration.
