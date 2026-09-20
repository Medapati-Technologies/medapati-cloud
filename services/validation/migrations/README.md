# Validation migration history

These service-owned PostgreSQL migrations use
[golang-migrate](https://github.com/golang-migrate/migrate). Run them before
starting Validation. The application checks for the migrated schema and does
not create or alter tables at startup.

| Version | Change | Rollback |
| --- | --- | --- |
| 000001 | Create `validation_service.validations` and the recovery lookup index | Drop the table and schema |
| 000002 | Add `checks JSONB` | Drop the checks column |
| 000003 | Convert stored `passed` verdicts to frontend value `success` | Convert `success` back to `passed` |

The SQL matches Validation's current `trace_id TEXT` primary key and other
persisted fields. An existing table created by an older service startup is
preserved by the `IF NOT EXISTS` statements. The second migration also
preserves an existing `checks` column. Do not edit a version after applying
it; add the next numbered pair for later schema changes.

The platform shares one PostgreSQL database, so use a Validation-specific
golang-migrate version table. From the repository root, with the CLI
installed:

```sh
migrate -path services/validation/migrations -database 'postgres://USER:PASSWORD@localhost:5432/medapati_cloud?sslmode=disable&x-migrations-table=validation_schema_migrations' up
```

The original integration checkout's root Compose file defines a
`validation-migrate` job that runs before `validation`; the clean
Validation-only branch does not. Check `docker compose config --services` in
your checkout. If the job is absent, run the CLI command above before
starting Validation.

At version 000003, `down 1` converts `success` back to `passed`. Another
`down 1` removes the `checks` column and its stored details. Rolling back
version 000001 removes the Validation table and its data. Review a database
backup before either schema rollback.
