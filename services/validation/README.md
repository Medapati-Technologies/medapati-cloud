# Validation Service

Validation consumes `RecoveryCompleted` from `recovery.completed`, stores a
verdict, and publishes `ValidationCompleted` on `validation.completed`.
It propagates the event's trace and correlation IDs. The default port is 8009.

## Agreed checks

The four checks use only Recovery's event, in the one-way
Recovery → Validation flow:

| Check | Passes when |
| --- | --- |
| `recovery-acknowledged` | `recoveryId` is present |
| `payload-complete` | `incidentId` and `serviceName` are present |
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
- `POST /validations`: manually evaluate a recovery report.
- `POST /validate/:recoveryId`: manually evaluate a recovery report with
  the recovery ID in the path.

Manual requests need `traceId` for the event envelope. To pass the trace
check, also provide matching `recoveryTraceId` for the recovery payload.
Include `incidentId`, `serviceName`, and `status` to evaluate the other
checks. For `POST /validations`, include `recoveryId` too. For example:

```json
{
  "traceId": "trace-123",
  "recoveryTraceId": "trace-123",
  "recoveryId": "rec-123",
  "incidentId": "inc-456",
  "serviceName": "payments",
  "status": "completed"
}
```

Set `DB_URL` and `NATS_URL` before running
`go run ./services/validation` from the repository root. Run the
[Validation migrations](migrations/README.md) first. In Docker Compose,
`docker compose up -d validation` runs the migration job before the service.
