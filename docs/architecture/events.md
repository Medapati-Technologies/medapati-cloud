# Event Architecture

## Event-driven communication overview

Medapati Cloud uses event-driven communication to connect services across the platform lifecycle. This allows each service to contribute to the overall operational flow without requiring direct, tightly coupled integration.

## Why NATS is used

NATS provides a lightweight, asynchronous messaging backbone for the platform. It supports rapid event propagation, loose coupling between services, and a clear separation between event producers and consumers.

## Standard event structure

The shared event model includes:

- Event ID
- Event Type
- Timestamp
- Source Service
- Correlation ID
- Payload

## High-level event flow

Platform events flow through the lifecycle in sequence, beginning with telemetry and progressing through detection, correlation, incident formation, impact analysis, workflow execution, recovery, validation, and replay.

## Common platform events

Representative platform events include:

- TelemetryCreated
- DetectionCreated
- CorrelationCreated
- IncidentCreated
- ImpactCalculated
- WorkflowStarted
- RecoveryCompleted
- ValidationCompleted

## Contract ownership

Shared event contracts are maintained under the shared packages and contracts directories. These contracts provide the common language for cross-service communication and may evolve in future sprints as the platform expands.
