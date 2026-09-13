# Simulation Service

The **Simulation Service** is responsible for creating and executing predefined simulation scenarios. It manages simulation lifecycle, scenario parameters, scheduling, recurring runs, Trace ID generation, and publishing simulation events through **NATS**.

The service is located at:

```text
services/simulation/
```

---

## 1. Purpose

The Simulation Service provides a controlled way to simulate system scenarios such as:

* CPU spikes
* Memory pressure
* Service failures
* Network-related scenarios
* Other predefined operational scenarios

The service generates simulation events and publishes the required event through NATS for downstream services such as detection and correlation services.

---

## 2. Service Responsibilities

The Simulation Service is responsible for:

* Managing predefined simulation scenarios
* Validating simulation parameters
* Starting simulations
* Scheduling simulations
* Supporting recurring simulations
* Maintaining simulation state
* Generating Trace IDs
* Preserving Trace IDs for repeat runs
* Publishing simulation events through NATS
* Providing APIs to create, retrieve, list, and cancel simulations

---

## 3. Project Structure

```text
services/simulation/
│
├── main.go
├── README.md
│
└── internal/
    │
    ├── catalog/
    │   └── ...
    │
    ├── models/
    │   ├── health.go
    │   ├── ids.go
    │   ├── profile.go
    │   ├── scenarioplan.go
    │   └── simulations.go
    │
    ├── simulator/
    │   ├── manager.go
    │   ├── publisher.go
    │   └── ...
    │
    └── storage/
        └── ...
```

The service uses the shared repository packages:

```text
pkg/events
pkg/nats
```

These packages provide the common event and NATS functionality used by the service.

---

## 4. Technology Stack

| Component            | Technology                                 |
| -------------------- | ------------------------------------------ |
| Programming Language | Go                                         |
| Messaging            | NATS                                       |
| API                  | HTTP/REST                                  |
| Event Format         | JSON                                       |
| Event Management     | Shared `pkg/events`                        |
| NATS Connectivity    | Shared `pkg/nats`                          |
| Storage              | In-memory / service storage implementation |

---

## 5. Simulation Lifecycle

The general simulation flow is:

```text
Client
  │
  │ Start Simulation
  ▼
Simulation API
  │
  ▼
Validate Scenario
  │
  ▼
Create Simulation
  │
  ├── Generate/accept Trace ID
  │
  ▼
Save Simulation
  │
  ▼
Publish Event through NATS
  │
  ▼
Complete Simulation
  │
  ▼
Repeat if configured
```

---

## 6. Trace ID

Every simulation is associated with a Trace ID.

If a Trace ID is supplied by the caller, the service uses that Trace ID.

If no Trace ID is supplied, the Simulation Service generates a new Trace ID.

Example:

```text
trace-xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
```

For recurring simulations, the same Trace ID is retained for the repeat runs.

This allows downstream services to identify events belonging to the same simulation flow.

---

## 7. Team Bravo Event Payload

The Simulation Service publishes the required Team Bravo event payload through NATS.

The payload is represented by:

```go
type Health struct {
    Status  string `json:"status"`
    Service string `json:"service"`
    Version string `json:"version"`
    TraceID string `json:"traceId"`
}
```

### Field Mapping

| Field     | Value                          |
| --------- | ------------------------------ |
| `status`  | Empty string                   |
| `service` | `ScenarioName`                 |
| `version` | Empty string                   |
| `traceId` | Generated or supplied Trace ID |

Example:

```json
{
  "status": "",
  "service": "CPU Spike",
  "version": "",
  "traceId": "trace-xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
}
```

`ScenarioName` remains unchanged in the Simulation model. It is mapped to the `service` field only when constructing the Team Bravo payload.

---

## 8. NATS Integration

The Simulation Service uses the shared NATS package from:

```text
pkg/nats
```

Events are created using the shared event package:

```text
pkg/events
```

The Simulation Service publishes the required Team Bravo telemetry event to NATS.

### Event Flow

```text
Simulation Service
        │
        │ Create Health payload
        ▼
   Event Envelope
        │
        │ Trace ID
        ▼
       NATS
        │
        │ telemetry event
        ▼
 Downstream Services
```

The NATS connection configuration is provided through the service configuration/environment used by the repository.

---

## 9. Event Payload Structure

The event contains the simulation event information and the Team Bravo Health payload.

Conceptually:

```json
{
  "eventId": "evt-...",
  "eventType": "TelemetryGenerated",
  "timestamp": "2026-09-13T00:00:00Z",
  "source": "simulation-service",
  "traceId": "trace-...",
  "payload": {
    "status": "",
    "service": "ScenarioName",
    "version": "",
    "traceId": "trace-..."
  }
}
```

The exact event envelope is provided by the shared:

```text
pkg/events
```

package.

---

## 10. APIs

The Simulation Service exposes HTTP APIs for managing simulations.

Typical operations include:

### Start Simulation

```http
POST /simulations
```

Starts a simulation for a selected scenario.

### Get Simulation

```http
GET /simulations/{id}
```

Returns details of a specific simulation.

### List Simulations

```http
GET /simulations
```

Returns available simulations.

### Cancel Simulation

```http
POST /simulations/{id}/cancel
```

Cancels a running or scheduled simulation.

The exact routes should be verified against the handlers registered in `main.go`.

---

## 11. Scheduling

A simulation can be started immediately or scheduled for a future time.

For scheduled simulations:

```text
Scheduled
    │
    ▼
Wait until scheduled time
    │
    ▼
Running
    │
    ▼
Publish NATS Event
    │
    ▼
Completed
```

---

## 12. Recurring Simulations

The service supports repeated simulation runs using:

```text
RepeatCount
RepeatInterval
```

Example:

```text
Run 1
  ↓
Wait RepeatInterval
  ↓
Run 2
  ↓
Wait RepeatInterval
  ↓
Run 3
```

The Trace ID is retained across repeat runs so that downstream services can associate the events with the same simulation execution flow.

---

## 13. Simulation States

A simulation can have states such as:

```text
SCHEDULED
RUNNING
COMPLETED
CANCELLED
```

The state changes according to the simulation lifecycle.

---

## 14. Error Handling

The service validates:

* Scenario existence
* Simulation parameters
* Scheduling time
* Simulation state
* Storage operations
* NATS publishing operations

Errors are logged and returned appropriately by the service.

---

## 15. Running the Service

From the repository root:

```bash
go run ./services/simulation/main.go
```

If the service is configured to use repository-level packages, ensure the repository dependencies are available.

Before starting the service, ensure the required NATS server/configuration is available.

---

## 16. NATS Verification

After starting the Simulation Service:

1. Start the NATS server.
2. Start the Simulation Service.
3. Create a simulation.
4. Observe the service logs.
5. Verify that the telemetry event is published.
6. Verify that the payload contains:

```json
{
  "status": "",
  "service": "<ScenarioName>",
  "version": "",
  "traceId": "<trace-id>"
}
```

7. Verify that the downstream subscriber receives the event.

---

## 17. Important Implementation Notes

### ScenarioName

The existing field:

```go
ScenarioName
```

must not be renamed.

It is mapped to the Team Bravo `service` field:

```go
Service: sim.ScenarioName
```

### Status

The Team Bravo requirement specifies no value for status:

```go
Status: ""
```

### Version

The Team Bravo requirement specifies no value for version:

```go
Version: ""
```

### Trace ID

The Simulation Service generates a Trace ID when one is not provided and includes it in the Health payload.

---

## 18. Dependencies

The Simulation Service relies on shared repository packages:

```text
pkg/events
pkg/nats
```

These packages should not be duplicated or modified inside the Simulation Service.

The service should use the existing repository-level event and NATS implementations.

---

## 19. Integration Readiness

The Simulation Service is designed to integrate with downstream services through NATS.

The integration flow is:

```text
Simulation
    │
    │ NATS Event
    ▼
Detection Service
    │
    │ Detection Event
    ▼
Correlation Service
    │
    ▼
Correlation / Dashboard
```

The Trace ID allows events from the same simulation flow to be correlated across services.

---

## 20. Summary

The Simulation Service provides:

* Scenario-based simulation
* Parameter validation
* Simulation lifecycle management
* Scheduling
* Recurring execution
* Trace ID generation
* Trace ID propagation
* Team Bravo-compatible Health payload
* NATS event publishing
* Integration with shared repository event and NATS packages

The service is located under:

```text
services/simulation/
```

and uses the shared repository infrastructure under:

```text
pkg/events
pkg/nats
```
