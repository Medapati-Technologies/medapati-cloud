# Recovery Service

The Recovery Service executes recovery actions selected by the
Workflow Service and publishes the recovery result for downstream
Validation.

## Port

8008

## Health Endpoint

GET /health

Response:

```json
{
  "status": "ok"
}