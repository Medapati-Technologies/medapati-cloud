# Recovery Service

## Port

8088

## Health Endpoint

GET /health

Response:

{"status":"ok"}

## Input Event

Subject:

events.workflow

Event:

WorkflowStarted

## Output Events

Subject:

events.recovery

Events:

RecoveryStarted
RecoveryCompleted

Recovery command subject:

events.recovery.command

Event:

RecoveryRequested

The command payload contains the workflow and incident IDs and uses the
retry_workflow action.

## Database Table

recoveries

## Event Source

recovery-service