# Recovery migrations

Recovery owns `recoveries` and `recovery_steps`. Apply the versioned SQL with
golang-migrate before starting the service. Version 000001 creates the current
tables and upgrades local tables created by the former `schema.sql` startup
path. It carries existing `service_name` into `target`, `step_name` into
`description`, and `message` into `statement` before removing those old columns.

From the repository root, run `docker compose up -d postgres nats recovery-migrate`.
The Compose migration job uses its own `recovery_schema_migrations` version
table so another service's migration history is unaffected.

For a locally running PostgreSQL server, the equivalent command is:

```powershell
migrate -path services/recovery/migrations -database 'postgres://medapati123DB:medapati_cloud@localhost:5432/medapati_cloud?sslmode=disable&x-migrations-table=recovery_schema_migrations' up
```

The `.down.sql` file drops both Recovery tables and their data. Use it only
when that data can be discarded. Once a version is applied, add a new numbered
pair for future schema changes rather than editing that version.
