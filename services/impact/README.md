# Impact Service

## Project Structure

- `cmd/main.go` - service entrypoint and database initialization
- `configs/database.go` - PostgreSQL connection logic
- `configs/schema.sql` - database schema definition
- `internal/models/impact.go` - impact data model
- `internal/models/request.go` - API request model
- `Dockerfile` - container build configuration

## How to Run

1. Set environment variables:
   - `DB_HOST`
   - `DB_PORT`
   - `DB_USER`
   - `DB_PASSWORD`
   - `DB_NAME`
2. Run the service:
   ```bash
   go run cmd/main.go
   ```

## Required Environment Variables

- `DB_HOST`
- `DB_PORT`
- `DB_USER`
- `DB_PASSWORD`
- `DB_NAME`
