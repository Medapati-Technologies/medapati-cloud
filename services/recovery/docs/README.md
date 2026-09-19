# Recovery Service

Handles executing recovery actions after a workflow decides one is needed, and reports the outcome back to the platform.

## Port

8008

## Endpoints
- `GET /health` — returns `{"status":"ok"}`
- `POST /recoveries` — start a recovery (used by the Workflow-triggered flow and for manual testing)
- `GET /recoveries` — list all recoveries
- `GET /recoveries/{id}` — get a single recovery by ID

## Events
- Subscribes to: `WorkflowStarted` (subject resolved from the shared event registry — see `pkg/events`, not hardcoded here)
- Publishes: `RecoveryStarted`, `RecoveryCompleted` (subjects resolved the same way)

## Local development
1. Ensure Postgres and NATS are running: `docker compose up -d postgres nats`
2. Set `.env` with `localhost` hostnames for local testing
3. Run: `go run ./services/recovery`

## Testing manually

POST /recoveries
```json
{
  "workflowId": "wf-123",
  "incidentId": "inc-456",
  "action": "restart_service",
  "target": "telemetry-service",
  "correlationId": "corr-789"
}
```

GET /recoveries/{id}

GET /recoveries

## Known open items
- `serviceName` on the recovery record is under team discussion — Workflow's event may not reliably supply it, and Validation's health-check step needs some way to identify the affected service (currently `target` may or may not cover this depending on the action type).
- `traceId` propagation depends on `pkg/events.Event` gaining a `TraceID` field, which does not exist there yet. Until it's added upstream, treat any `traceId` handling in this service as provisional.
- `restart_service` / `reset_state` / `restore_dependency` do not yet perform real remediation — the underlying mechanism (Docker, Kubernetes, HTTP call, etc.) is not defined in the platform docs and needs a team decision.
- Recovery attempt tracking is not yet implemented — a retried recovery for the same `workflowId`/`incidentId` is not currently recorded as a new attempt.