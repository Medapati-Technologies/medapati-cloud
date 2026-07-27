# Workflow Service

Response orchestrator for Medapati Cloud. Consumes `ImpactCalculated`,
creates and dispatches a workflow in response, and publishes
`WorkflowStarted` / `WorkflowCompleted`. Owned by Team Delta (Alpha
Team implementation, Sprint 03 foundational build).

## Running locally

```bash
export DB_URL=postgres://medapati:secret@localhost:5432/medapati_cloud?sslmode=disable
export NATS_URL=nats://localhost:4222
export PORT=8087
go mod tidy   # regenerates go.sum with real checksums (needs network)
go run ./cmd
```

Env var names (`DB_URL`, `NATS_URL`, `PORT`, `ENV`, `LOG_LEVEL`) and
the port (`8087`) follow the Shared Keywords, Variables & Contracts
Reference (section 4, "Environment Variables", and its port
allocation table) -- check there before changing any of them.

## Running via Docker Compose

Merge the service block from the project's Phase 6 Step 13 notes into
the repo-root `docker-compose.yml`, then:

```bash
docker compose up workflow-service
```

## Tests

```bash
go test ./...                          # unit tests only
go test -tags=integration ./tests/...  # requires a running Postgres + NATS
```

## Key assumptions

See the inline `// ASSUMPTION:` comments throughout the codebase --
notably in `internal/service/workflow_service.go` (synchronous
execute-then-complete scaffold behavior) and
`internal/events/producer` / `internal/events/consumer` (local
stand-in for the platform's shared `pkg/events` envelope package).
