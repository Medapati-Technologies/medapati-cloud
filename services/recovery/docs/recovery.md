# Recovery Service

The Recovery Service executes recovery actions selected by the Workflow
Service and publishes the recovery result for downstream Validation.

It sits in the operational lifecycle between Workflow and Validation:

Team Delta — Impact Analysis, Response & Recovery.

## Port

8008

## Responsibilities

- Execute the recovery procedure selected by Workflow Service.
- Record and report recovery status.
- Publish `RecoveryStarted` and `RecoveryCompleted` events.
- Own its recovery data (`recoveries` table) — no other service writes to
  it directly.

## Health Endpoint

`GET /health`

Response:

```json
{
  "service": "recovery-service",
  "status": "ok",
  "database": true,
  "nats": true
}
```

Returns HTTP 503 with `"status": "degraded"` if the database or NATS
connection is unavailable.

## API

| Method | Path | Purpose |
|---|---|---|
| GET | `/health` | Service health check |
| POST | `/recoveries` | Manually start a recovery (testing / manual use) |
| GET | `/recoveries/{id}` | Get a single recovery by ID |
| GET | `/recoveries` | List all recoveries, most recent first |
| GET | `/recoveries/{id}/statements` | View step confirmation statements |
| GET | `/api/recovery/status` | Poll the latest or requested recovery steps |

See `docs/README.md` for full request/response payload examples.

## Data model

Each recovery record represents one execution of a single recovery action
for a given workflow + incident pair:

- `recovery_id` — unique ID for this execution (`rec-<uuid>`)
- `workflow_id` / `incident_id` — unique together; duplicate
  `WorkflowStarted` events for the same pair do not create a second row
- `trace_id`, `correlation_id` — propagated from the
  triggering event
- `action`, `target` — the recovery action and service it targets
- `status` — `recovering` → `completed` or `failed`
- `attempt` — currently always `1`; retry handling is not yet implemented
- `started_at`, `completed_at`, `error`

Step descriptions, statuses, and confirmation statements are stored in
`recovery_steps`. Apply the versioned SQL in `services/recovery/migrations`
before starting Recovery; the application no longer creates tables at startup.

## Recovery actions

| Action | Meaning |
|---|---|
| `restart_service` | Restart the affected service |
| `reset_state` | Reset an affected service/system to a valid state |
| `restore_dependency` | Restore a dependency needed by the affected service |

The underlying remediation mechanism (Docker / Kubernetes / SSH / HTTP)
is intentionally left as an execution boundary — the platform docs do not
specify which mechanism to use. The current executor simulates each step by
waiting and logging; `completed` does not prove the target service is healthy.

## Event flow

- **Consumes:** `WorkflowStarted` (subject resolved from the shared event
  registry). Required payload fields: `workflowId`, `incidentId`,
  `action`, `target`.
- **Publishes:** `RecoveryStarted` (before execution) and
  `RecoveryCompleted` (after execution, success or failure). Both carry a
  `RecoveryPayload` with `recoveryId`, `workflowId`, `incidentId`,
  `traceId`, `correlationId`, `action`, `target`, `status`,
  `attempt`, and `error`.

After successful step execution, Recovery calls Charlie team's Incident API
with `PATCH /api/v1/incidents/{incidentId}/state` and
`{"newState":"RECOVERING"}` before publishing `RecoveryCompleted`. Configure
`INCIDENT_SERVICE_URL` for that API. Failed executions publish a failed
Recovery event without requesting `RECOVERING`.

`RecoveryCompleted` is consumed by `validation-service`, which checks the
Recovery report. Its current checks do not measure live client health.

## Known pending items

- Recovery attempt tracking exists as a field but no retry logic is
  implemented — a recovery is attempted exactly once.
- A failed Incident request prevents the successful completion event. A
  durable retry for this cross-service gap is still needed.
