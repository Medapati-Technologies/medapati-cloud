# Validation Service

Validation consumes `RecoveryCompleted` from `recovery.completed`, stores a
verdict, and publishes `ValidationCompleted` on `validation.completed`.
Startup fails if NATS cannot connect or subscribe. A failed publish is returned
as an error (HTTP 500 for manual requests) after the verdict is stored; check
the service logs for event-driven requests. Core NATS has no durable delivery
or replay here, so a stored verdict does not prove downstream receipt.
It propagates the event's trace and correlation IDs. The default port is 8009.
On `RecoveryStarted`, it records `status: "in_progress"` until a
completion arrives. A missing recovery ID returns 404 rather than implying
that validation is in progress.

## Incident state integration

Charlie team's contract requires Validation to request
`PATCH /api/v1/incidents/{incidentId}/state` with
`{"newState":"RESOLVED"}` before publishing `ValidationCompleted`.
Under the agreed workflow policy, Validation makes that request only when all
four Recovery-report checks pass. A failed validation does not request
`RESOLVED`; it still publishes its failed verdict. If Incident rejects the
transition or cannot be reached, Validation returns/logs the error and does
not publish `ValidationCompleted`. The validation record is already stored,
so its `status` can be `success` even while the Incident transition is
pending or rejected. This delivery gap needs a durable retry design.

Set `INCIDENT_SERVICE_URL` to the Incident Service base URL, for example
`http://localhost:8005` for local processes or
`http://incident-service:8005` when that service exists on the same Docker
network. An empty URL causes successful validations to return an Incident
configuration error before they publish. The Incident service currently in
this repository exposes only `/health`; its state-transition route must be
provided by the Incident team before real cross-service success can work.
Resolving the incident here is a workflow policy; the four checks do not
measure client-service health.

## Agreed checks

The four checks use only Recovery's event, in the one-way
Recovery → Validation flow:

| Check | Passes when |
| --- | --- |
| `recovery-acknowledged` | `recoveryId` is present |
| `payload-complete` | `incidentId` and `target` (the service name) are present |
| `trace-propagated` | Payload `traceId` is present and equals the event envelope `traceId` |
| `recovery-outcome` | Recovery reports `status: "completed"` |

Any failed check makes validation fail. A recovery status of `failed` or an
absent status fails `recovery-outcome`. These checks verify the recovery
report's completeness and outcome; they do not establish live client health
or post-recovery telemetry. Those require evidence or a client control
contract that has not been defined.

## API

- `GET /health`: database and NATS health.
- `GET /validations`: list results.
- `GET /validations/:traceId`: get a result.
- `GET /validations/by-recovery/:recoveryId`: latest result for a recovery.
- The full result includes `serviceName`, `status`, `checks`, and
  `message` (for example, `payments passed validation - 4 of 4 checks passed`).
- `GET /validations/by-recovery/:recoveryId/status`: frontend response containing
  only `status` (`in_progress`, `success`, or `failed`).
- `POST /validations`: manually evaluate a recovery report.
- `POST /validate/:recoveryId`: manually evaluate a recovery report with
  the recovery ID in the path.

Manual requests need `traceId` for the event envelope. To pass the trace
check, also provide matching `recoveryTraceId` for the recovery payload.
Include `incidentId`, `target`, and `status` to evaluate the other
checks. For `POST /validations`, include `recoveryId` too. For example:

```json
{
  "traceId": "trace-123",
  "recoveryTraceId": "trace-123",
  "recoveryId": "rec-123",
  "incidentId": "inc-456",
  "target": "payments",
  "status": "completed"
}
```

Validation stores and publishes that target as `serviceName` in its own result.
The input `status` describes Recovery. Validation's API output also uses
`status`, with `success`, `failed`, or `in_progress`. For
example, `GET /validations/by-recovery/rec-123/status` returns
`{"status":"success"}` after all four checks pass. `success`
confirms the Recovery report passed these checks; it is not a live client
health measurement.

The `ValidationCompleted` event published on `validation.completed` uses the
shared `pkg/events.Event` envelope (`eventId`, `eventType`, `timestamp`,
`source`, `traceId`, optional `correlationId`, and `payload`). Its payload
contains `recoveryId`, `incidentId`, `serviceName`, `validationStatus`, all
four `checks`, and the human-readable `message`. Validation logs this complete
outgoing event after publishing it; it does not print the incoming Recovery
payload. The status-only API remains intentionally small for the frontend;
use the full result endpoint when the UI needs checks and the message.

Set `DB_URL` and `NATS_URL` before running
`go run ./services/validation` from the repository root. Run the
[Validation migrations](migrations/README.md) first. Check whether your root
Compose file defines `validation-migrate`: the original integration checkout
does, while the clean Validation-only branch does not. With that job,
`docker compose up -d validation` runs migrations first; without it, apply
them manually.
