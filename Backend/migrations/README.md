# Database Migrations

This directory contains SQL migration files for the database schema.

## Migration Files

Migration files should be named with the following pattern:
- `001_initial_schema.up.sql` - Up migration
- `001_initial_schema.down.sql` - Down migration

## Running Migrations

Migrations can be run manually or using a migration tool like `golang-migrate`.

### Manual Migration

```bash
psql -U postgres -d lawn_management -f migrations/001_initial_schema.up.sql
```

### Using golang-migrate (recommended)

Install:
```bash
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

Create migration:
```bash
migrate create -ext sql -dir migrations -seq migration_name
```

Run migrations:
```bash
migrate -path migrations -database "postgresql://user:pass@localhost:5432/lawn_management?sslmode=disable" up
```

Roll back:
```bash
migrate -path migrations -database "postgresql://user:pass@localhost:5432/lawn_management?sslmode=disable" down
```
