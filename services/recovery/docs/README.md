# Recovery Service

Handles executing recovery actions after a workflow decides one is needed, and reports the outcome back to the platform.

## Endpoints
- `GET /health` — returns `{"status":"ok"}`
- `POST /recovery/start` — manually trigger a recovery (testing only)
- `GET /recovery/status/{id}` — check a recovery's status
- `GET /recovery/history` — list past recoveries

## Events
- Subscribes to: `events.workflow` (listens for `WorkflowStarted`)
- Publishes to: `events.recovery` (`RecoveryStarted`, `RecoveryCompleted`)

## Local development
1. Ensure Postgres and NATS are running: `docker compose up -d postgres nats`
2. Set `.env` with `localhost` hostnames for local testing
3. Run: `go run ./services/recovery`
## Testing manually
POST /recovery/start with { "incidentId": "...", "service": "...", "strategy": "..." }
GET /recovery/status/{id}
GET /recovery/history