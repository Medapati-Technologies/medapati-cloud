# Recovery Service

Handles executing recovery actions after the Workflow Service decides one is
needed, and reports the outcome back to the platform.

Recovery is the execution stage in the operational lifecycle:

## Port

8008

## Endpoints

### `GET /health`

Returns service health, including downstream dependency status.

Response:

```json
{
  "service": "recovery-service",
  "status": "ok",
  "database": true,
  "nats": true
}
```

`status` is `"degraded"` (HTTP 503) if either the database or NATS
connection is down.

### `POST /recoveries`

Manually trigger a recovery (used for testing / manual intervention).
Under normal operation, recoveries are started automatically by consuming
`WorkflowStarted` — this endpoint is not part of the primary event-driven
flow.

Request body:

```json
{
  "workflowId": "wf-123",
  "incidentId": "inc-456",
  "traceId": "trace-789",
  "correlationId": "corr-abc",
  "action": "restart_service",
  "target": "telemetry-service"
}
```

Required fields: `workflowId`, `incidentId`, `traceId`, `action`, `target`.

Response: `201 Created` with the completed `Recovery` object, or an error if
a recovery already exists for that `workflowId` + `incidentId` pair.

### `GET /recoveries/{id}`

Fetch a single recovery by its `recoveryId`.

Response: `200 OK` with the `Recovery` object, or `404` if not found.

### `GET /recoveries`

List all recoveries, most recent first (ordered by `started_at DESC`).

Response: `200 OK` with an array of `Recovery` objects (empty array if none).

## Recovery object shape

```json
{
  "recoveryId": "rec-<uuid>",
  "workflowId": "wf-123",
  "incidentId": "inc-456",
  "traceId": "trace-789",
  "correlationId": "corr-abc",
  "action": "restart_service",
  "target": "telemetry-service",
  "status": "completed",
  "attempt": 1,
  "startedAt": "2026-09-19T10:00:00Z",
  "completedAt": "2026-09-19T10:00:02Z",
  "error": ""
}
```

`status` is one of: `recovering`, `completed`, `failed`.

## Supported recovery actions

| Action | Meaning |
|---|---|
| `restart_service` | Restart the affected service |
| `reset_state` | Reset an affected service/system to a valid state |
| `restore_dependency` | Restore a dependency needed by the affected service |

Any other `action` value is rejected as unsupported.

> Note: the actual remediation mechanism (Docker, Kubernetes, SSH, HTTP,
> etc.) is not defined by the platform docs yet. Each action currently logs
> the execution and returns success as a placeholder execution boundary.

`completed` currently means the configured Recovery steps finished in this
simulation. It does not prove the target service restarted or became healthy.

## Events

### Subscribes to

- `WorkflowStarted` (from `workflow-service`) — subject resolved dynamically
  from the shared event registry (`pkg/events`), not hardcoded.

Required payload fields: `workflowId`, `incidentId`, `action`, `target`.
`traceId` / `correlationId` are taken from the event envelope, not the
payload.

### Publishes

- `RecoveryStarted` — published immediately after a recovery record is
  created, before execution begins.
- `RecoveryCompleted` — published after execution finishes, whether it
  succeeded or failed. Consumed downstream by `validation-service`.

Both event subjects are resolved from the shared event registry.

After successful step execution, Recovery requests
`PATCH /api/v1/incidents/{incidentId}/state` with
`{"newState":"RECOVERING"}` before publishing `RecoveryCompleted`. Set
`INCIDENT_SERVICE_URL` to the Incident Service base URL. Failed execution
publishes its failed Recovery result without requesting `RECOVERING`. If the
Incident request is rejected, Recovery reports the error and does not publish
the successful completion event. The checked-in Incident Service currently
does not expose this PATCH route, so live success requires Charlie team's API.

## Data ownership

Recovery Service owns its own `recoveries` table in Postgres. It does not
read from or write to another service's database. A recovery is uniquely
identified by `(workflow_id, incident_id)` — duplicate `WorkflowStarted`
events for the same pair are dropped, not re-executed.

## Local development

1. Start Postgres and NATS and apply Recovery's migrations:
   `docker compose up -d postgres nats recovery-migrate`.
2. Set `DB_URL`, `NATS_URL`, and `INCIDENT_SERVICE_URL` for your environment
   (use `localhost` hostnames for local, non-Docker testing)
3. Run: `go run ./services/recovery`

See [migrations](../migrations/README.md) for the service-owned migration
history and rollback warning. Recovery does not alter its schema at startup.

## Testing manually

```bash
# Trigger a recovery manually
curl -X POST http://localhost:8008/recoveries \
  -H "Content-Type: application/json" \
  -d '{
        "workflowId": "wf-123",
        "incidentId": "inc-456",
        "traceId": "trace-789",
        "action": "restart_service",
        "target": "telemetry-service"
      }'

# Check a specific recovery
curl http://localhost:8008/recoveries/{id}

# List recovery history
curl http://localhost:8008/recoveries
```
