# Validation Service

Part of the **Medapati Cloud** platform. Owned by **Team Delta**, with
**Team Alpha** providing implementation support.

Built to match the exact conventions established in `simulation-service`
(Sprint 01/02) and the **Shared Keywords, Variables & Contracts Reference**
— same shared `pkg/events.Event` envelope, same Gin + zerolog + lib/pq +
nats.go stack, same middleware, same layout.

## Purpose

Verify that a recovery action actually restored the target service to a
healthy state — the last stage before Replay:

```
... → Recovery → Validation → Replay
```

## Events

Per the shared contracts reference (sections 2/3):

| Direction | Subject            | EventType            | Published by / Consumed by                  |
|-----------|--------------------|-----------------------|-----------------------------------------------|
| Consumes  | `events.recovery`  | `RecoveryStarted`     | recovery-service → validation-service         |
| Consumes  | `events.recovery`  | `RecoveryCompleted`   | recovery-service → validation-service         |
| Produces  | `events.validation`| `ValidationCompleted` | validation-service → incident-service, replay-service |

- `RecoveryStarted` is logged only (no action) — validation runs once
  `RecoveryCompleted` arrives.
- All events use the single shared `medapati-cloud/pkg/events.Event`
  struct — never a service-local event type.
- `CorrelationID` is **propagated** from the triggering `RecoveryCompleted`
  event onto the `ValidationCompleted` event it produces, so Replay can
  link the whole chain. A new one is only generated for manually-triggered
  (API-initiated) validations that didn't originate from an event.
- `Source` is always `"validation-service"`.
- IDs use the `val-` prefix (`ValidationID`), per section 9 of the
  contracts reference.

## API

| Method | Path                              | Description                                     |
|--------|-------------------------------------|--------------------------------------------------|
| GET    | `/health`                          | Returns `{"status":"ok"}` (HTTP 200)              |
| GET    | `/validations`                     | List all validation results                       |
| GET    | `/validations/:id`                 | Fetch one validation result by ID                 |
| GET    | `/validations/by-recovery/:recoveryId` | Fetch the latest validation for a recovery    |
| POST   | `/validate/:recoveryId`            | Manually trigger a validation (bypasses the event path) |

### Example: manually trigger a validation

```bash
curl -X POST http://localhost:8089/validate/rec-123 \
  -H "Content-Type: application/json" \
  -d '{"incidentId": "inc-456", "serviceName": "telemetry-service"}'
```

## Configuration

Environment variables (see `internal/config/config.go`):

| Variable      | Default                  |
|----------------|---------------------------|
| `PORT`         | `8089`                    |
| `DB_HOST`      | `postgres`                |
| `DB_PORT`      | `5432`                    |
| `DB_USER`      | `medapati`                |
| `DB_PASSWORD`  | `secret`                  |
| `DB_NAME`      | `medapati_cloud`          |
| `NATS_URL`     | `nats://nats:4222`        |
| `ENV`          | `development`             |
| `LOG_LEVEL`    | `info`                    |

## Running locally

```bash
go mod tidy
go run .
```

Requires Postgres and NATS reachable at the configured `DB_*` / `NATS_URL`
values. The service fails fast on startup if Postgres is unreachable
after 10 retries; it logs a warning and continues without event support
if NATS is unreachable (so the API still comes up).

## Running with Docker

```bash
docker compose up --build
```

This spins up its own `postgres` and `nats` containers. **Note:** if
you're running this alongside `simulation-service`'s own
`docker-compose.yaml` at the same time, both map host ports `5432` and
`4222` — you'll get a port clash. For local integration testing across
services, either run one compose stack at a time, or the team should
consolidate onto a single shared `postgres`/`nats` stack at the monorepo
root (all services already point at the same `medapati_cloud` database
and NATS instance per the contracts reference, so this is just a
docker-compose wiring issue, not a code issue).

## Status

Foundational implementation:

- [x] Service starts, exposes `/health`
- [x] Consumes `RecoveryStarted` / `RecoveryCompleted` on `events.recovery`
- [x] Produces `ValidationCompleted` on `events.validation`, using the shared `Event` envelope
- [x] Postgres-backed `validations` table + in-memory store for tests
- [x] Manual trigger API for testing without a live event
- [ ] Real health/connectivity checks against the recovered service (currently a placeholder pass-through — see `internal/validator/manager.go`)
