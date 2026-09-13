# Simulation Service — Medapati Cloud

Team Alpha — Failure Engineering & Simulation.

The **Simulation Service** is responsible for creating and executing failure simulations. It provides APIs for managing failure catalogs, simulation profiles, scenario plans, and simulation execution. It also publishes simulation-related events to NATS for consumption by downstream services such as `telemetry-service`.

This document describes the currently implemented functionality, APIs, event communication, persistence, tracing behavior, configuration, and testing.

---

## 1. Feature Status

| # | Feature                       | Status          | Description                                                 |
| - | ----------------------------- | --------------- | ----------------------------------------------------------- |
| 1 | Simulation Profile Management | **Implemented** | Create, retrieve, update and delete simulation profiles     |
| 2 | Failure Catalog Management    | **Implemented** | Manage and retrieve available failure types                 |
| 3 | Failure Scenario Generation   | **Implemented** | Generate scenario plans from profiles and catalog entries   |
| 4 | Failure Execution Engine      | **Implemented** | Start, execute, list and cancel simulations                 |
| 5 | Operational Event Generation  | **Implemented** | Generates standardized simulation events                    |
| 6 | NATS Event Publishing         | **Implemented** | Publishes simulation events to the configured NATS subjects |
| 7 | PostgreSQL Persistence        | **Implemented** | Stores simulations, profiles and scenario plans             |
| 8 | Distributed Trace Generation/Propagation | **Implemented** | Generates a Trace ID when absent and preserves one when supplied |

---

# 2. Architecture

```text
                         Simulation Service
                                |
                +---------------+---------------+
                |               |               |
             Catalog         Profiles        Scenarios
                |               |               |
                +---------------+---------------+
                                |
                         Simulation Engine
                                |
                     +----------+----------+
                     |                     |
                 PostgreSQL               NATS
                     |                     |
              Persistent Data       Event Publishing
                                           |
                                           v
                                  Downstream Services
                                  /      |       \
                           Telemetry  Detection  Correlation
```

### Project Structure

```text
main.go                     Application entry point

internal/
  catalog/                   Failure catalog management
  taxonomy/                  Failure category and subcategory management
  profiles/                  Simulation profile management
  scenario/                  Scenario generation
  simulator/                 Simulation execution engine
  storage/                   Memory and PostgreSQL storage
  models/                    Data and event models
    handlers/                  HTTP API handlers
  middleware/                Request ID, Trace ID and logging middleware
  db/                        Database connection
```

---

# 3. Functional Flow

The primary profile-based simulation flow is:

```text
Simulation Profile
        |
        | POST /scenarios/generate/:profileId
        v
   Scenario Plan
        |
        | POST /scenarios/:id/execute
        v
    Simulation
        |
        +-------------------+
        |                   |
        v                   v
   PostgreSQL             NATS
        |                   |
        |                   v
        |            Telemetry Event
        |                   |
        |                   v
        |          Downstream Services
        |
        v
 Persistent Simulation Data
```

An ad-hoc simulation can also be started directly using:

```text
Failure Catalog
      |
      | POST /simulate/start/:scenarioId
      v
Simulation Engine
      |
      +-----------> PostgreSQL
      |
      +-----------> NATS
```

---

# 4. API

## 4.1 Failure Catalog Management

### GET `/catalog`

Returns the available failure types.

### GET `/catalog/:id`

Returns details of a specific failure type.

### GET `/taxonomy`

Returns failure categories and subcategories.

---

## 4.2 Simulation Profile Management

### POST `/profiles`

Creates a simulation profile.

A profile can contain:

* Name
* Catalog ID
* Description
* Parameter overrides
* Repeat count
* Repeat interval
* Tags

### GET `/profiles`

Returns all simulation profiles.

### GET `/profiles/:id`

Returns a specific simulation profile.

### PUT `/profiles/:id`

Updates an existing simulation profile.

### DELETE `/profiles/:id`

Deletes a simulation profile.

Parameter overrides are validated against the parameters supported by the referenced catalog entry.

---

# 5. Failure Scenario Generation

### POST `/scenarios/generate/:profileId`

Generates a `ScenarioPlan` by combining:

```text
Simulation Profile
        +
Failure Catalog Entry
        |
        v
   Scenario Plan
```

### GET `/scenarios`

Returns generated scenario plans.

### GET `/scenarios/:id`

Returns a specific scenario plan.

### POST `/scenarios/:id/execute`

Executes the selected scenario plan using the Simulation Execution Engine.

---

# 6. Simulation Execution

### POST `/simulate/start/:scenarioId`

Starts an ad-hoc simulation.

Optional request parameters include:

```json
{
  "params": {
    "targetPercent": 70
  },
  "scheduledFor": "2026-09-12T20:00:00Z",
  "repeatCount": 1,
  "repeatIntervalMs": 1000
}
```

### GET `/simulate`

Returns the list of simulations.

### GET `/simulation/:id`

Returns details of a specific simulation.

### POST `/simulation/:id/cancel`

Cancels a running or scheduled simulation.

---

# 7. Health API

### GET `/health`

Returns the health status of the service.

Example response:

```json
{
  "status": "ok"
}
```

HTTP status:

```text
200 OK
```

---

# 8. NATS Event Communication

The Simulation Service publishes **one NATS event per simulation run** for Team Bravo's Telemetry Service.

### NATS Subject

```text
telemetry.generated
```

This matches the subject currently consumed by Team Bravo's Telemetry Service.

### Published Event Structure

The event uses a small canonical envelope. The `payload` is the exact `Health` structure required by Team Bravo:

```json
{
  "eventId": "evt-<uuid>",
  "eventType": "TelemetryGenerated",
  "timestamp": "2026-09-13T10:30:00Z",
  "source": "simulation-service",
  "traceId": "trace-<uuid>",
  "payload": {
    "status": "",
    "service": "High CPU",
    "version": ""
  }
}
```

The payload model is:

```go
type Health struct {
    Status  string `json:"status"`
    Service string `json:"service"`
    Version string `json:"version"`
}
```

### Field Mapping

| Health field | Simulation Service value |
|---|---|
| `status` | `""` (blank) |
| `service` | `ScenarioName` |
| `version` | `""` (blank) |

`ScenarioName` is **not renamed** anywhere in the Simulation Service. It is mapped to `Health.Service` only while constructing the outgoing event.

### Event Publishing Rule

The Simulation Service no longer publishes the old `failure.simulated` event or the previous large `TelemetryGeneratedPayload`. Only the Bravo-compatible event above is published through NATS.

```text
Simulation
    |
    | ScenarioName
    v
Health payload
    |
    | status = ""
    | service = ScenarioName
    | version = ""
    v
Canonical Event Envelope
    |
    | traceId = generated/preserved Trace ID
    v
telemetry.generated
    |
    v
Team Bravo Telemetry Service
```

> **Integration note:** Team Bravo's subscriber must deserialize the incoming event's `payload` as the `Health` contract shown above. The Simulation Service does not generate CPU, memory, latency, or other metric values; Team Bravo generates those metrics using its existing telemetry data/database.

---

# 9. Trace ID Handling

## Current Design

**Simulation Service generates a Trace ID when the incoming request does not provide one.** If a caller already provides `X-Trace-Id`, that value is preserved. The resulting Trace ID is placed on the published NATS event envelope.

### Behavior

| Incoming `X-Trace-Id` | Simulation Service Behavior |
|---|---|
| Present | Preserve the supplied Trace ID |
| Not present | Generate a new `trace-<UUID>` Trace ID |
| Simulation repeats | Reuse the same Trace ID for the simulation lifecycle |

### Trace ID Generation

The service uses the UUID package to generate a unique Trace ID:

```go
func NewTraceID() string {
    return TraceIDPrefix + uuid.New().String()
}
```

Example:

```text
trace-7d4f3c5e-8a22-4f4b-9f0c-3d7b6c1a2e11
```

### Trace Flow

```text
HTTP Request
     |
     | X-Trace-Id (optional)
     v
Simulation Service
     |
     +--> supplied Trace ID -> preserve
     |
     +--> no Trace ID -> generate trace-<UUID>
     |
     v
Simulation.TraceID
     |
     v
NATS Event.traceId
     |
     v
Team Bravo / downstream services
```

The Trace ID is **not duplicated inside the Health payload**. The Health payload remains exactly:

```json
{
  "status": "",
  "service": "<ScenarioName>",
  "version": "",
  "traceId": "trace-<UUID>"
}
```

### Example Without Incoming Trace ID

```bash
curl -X POST http://localhost:8001/simulate/start/high-cpu \
  -H "Content-Type: application/json" \
  -d '{"params":{"targetPercent":70}}'
```

The Simulation Service generates a Trace ID such as:

```text
trace-7d4f3c5e-8a22-4f4b-9f0c-3d7b6c1a2e11
```

and publishes it on the event envelope.

### Example With Incoming Trace ID

```bash
curl -X POST http://localhost:8001/simulate/start/high-cpu \
  -H "X-Trace-Id: trace-existing-123" \
  -H "Content-Type: application/json" \
  -d '{"params":{"targetPercent":70}}'
```

The published event keeps:

```text
traceId = trace-existing-123
```

---

# 10. Correlation ID Handling

The Simulation Service does **not generate Correlation IDs**.

Correlation ID creation is handled by the **Correlation Service** when events/detections are grouped into an incident.

Therefore, events published by the Simulation Service use:

```text
CorrelationID = ""
```

The distinction is:

```text
Trace ID
    |
    +--> Propagated by Simulation Service
    +--> Represents distributed request/operation flow

Correlation ID
    |
    +--> Generated by Correlation Service
    +--> Represents incident/correlation grouping
```

---

# 11. Request ID vs Trace ID

The service uses different identifiers for different purposes.

| ID | Purpose | Generated By |
|---|---|---|
| Request ID | Identifies an individual HTTP request | Request middleware |
| Trace ID | Tracks an operation across multiple services | Simulation Service when absent; otherwise preserved from caller |
| Simulation ID | Identifies a simulation | Simulation Service |
| Event ID | Identifies a published event | Simulation Service |
| Correlation ID | Identifies an incident/correlation group | Correlation Service |

Trace ID and Correlation ID have different responsibilities. Simulation Service owns the Trace ID for the simulation event when no upstream Trace ID exists; Correlation Service owns Correlation ID generation.

---

# 12. Persistence

The service supports two storage implementations:

```text
Storage Interface
       |
       +-------------------+
       |                   |
       v                   v
 MemoryStore         PostgresStore
```

PostgreSQL is the default storage backend.

The service maintains data for:

* Simulations
* Simulation Profiles
* Scenario Plans

The `simulations` table also stores the Trace ID associated with the simulation, whether it was supplied by the caller or generated by Simulation Service.

Example:

```text
simulations
--------------------------------
id
scenario_id
status
trace_id
created_at
updated_at
...
```

If no Trace ID is supplied by the caller, Simulation Service generates one and stores it in `trace_id`.

---

# 13. Environment Variables

| Variable          | Default            | Description                  |
| ----------------- | ------------------ | ---------------------------- |
| `PORT`            | `8001`             | HTTP server port             |
| `DB_URL`          | —                  | PostgreSQL connection string |
| `DB_HOST`         | `postgres`         | PostgreSQL host              |
| `DB_PORT`         | `5432`             | PostgreSQL port              |
| `DB_USER`         | `medapati`         | PostgreSQL user              |
| `DB_PASSWORD`     | `secret`           | PostgreSQL password          |
| `DB_NAME`         | `medapati_cloud`   | Database name                |
| `NATS_URL`        | `nats://nats:4222` | NATS server URL              |
| `ENV`             | `development`      | Application environment      |
| `LOG_LEVEL`       | `info`             | Logging level                |
| `STORAGE_BACKEND` | `postgres`         | `postgres` or `memory`       |

---

# 14. Running the Service

## Using Docker Compose

```bash
docker compose up --build
```

The service starts on:

```text
http://localhost:8001
```

Health check:

```bash
curl http://localhost:8001/health
```

Expected response:

```json
{
  "status": "ok"
}
```

---

## Running Locally

For local execution using the in-memory storage backend:

```bash
STORAGE_BACKEND=memory \
NATS_URL=nats://localhost:4222 \
go run ./cmd
```

---

# 15. Testing

Run the complete test suite using:

```bash
go test ./...
```

Tests cover:

* Failure catalog
* Catalog lookup
* Parameter validation
* Simulation execution
* Simulation cancellation
* Simulation listing
* Simulation retrieval
* Event publishing
* Simulation profile CRUD
* Profile validation
* Scenario generation
* HTTP handlers
* Health endpoint
* Profile → Scenario → Execution flow

The test suite can use the in-memory storage implementation and fake NATS publisher, so a running PostgreSQL or NATS instance is not required for the unit/service tests.

---

# 16. Service Responsibilities

The Simulation Service is responsible for:

1. Managing failure catalog information.
2. Managing simulation profiles.
3. Generating scenario plans.
4. Executing failure simulations.
5. Managing simulation lifecycle.
6. Persisting simulation information.
7. Publishing standardized events through NATS.
8. Generating a Trace ID when the caller does not provide one, and propagating the resulting Trace ID in the NATS event.
9. Providing service health information.

The Simulation Service is **not responsible for**:

* Generating Correlation IDs.
* Determining incident correlations.
* Assigning detections to incidents.

These responsibilities belong to the appropriate upstream/downstream services.

---

# 17. Design Summary

The current design is optimized for the Alpha → Bravo integration:

```text
                 Simulation Service (Alpha)
                          |
                          | execute scenario
                          v
                    Simulation
                          |
                          | ScenarioName
                          v
                 Health payload
              +-------------------+
              | status:  ""       |
              | service: ScenarioName |
              | version: ""       |
              +-------------------+
                          |
                          | Event.traceId
                          v
                    NATS
               telemetry.generated
                          |
                          v
              Telemetry Service (Bravo)
                          |
                          | generate metrics
                          v
                   Existing DB
                          |
                          v
             Detection / Correlation
```

### Key Points

* **One NATS event is published per simulation run.**
* The event is published on **`telemetry.generated`**, the subject currently consumed by Team Bravo.
* The event payload is the required `Health` structure.
* **`status` is blank (`""`).**
* **`service` is populated from `ScenarioName`.**
* **`version` is blank (`""`).**
* Simulation Service does **not** generate CPU, memory, latency, or other metric values; Team Bravo generates those metrics using its existing telemetry database/data.
* Simulation Service generates a **`trace-<UUID>` Trace ID when no incoming Trace ID is provided** and places it on the event envelope.
* If an incoming `X-Trace-Id` exists, it is preserved.
* Simulation Service does **not** generate Correlation IDs.
* The old `failure.simulated` event and old large telemetry payload are no longer published.

This keeps the Alpha output small and stable while allowing Bravo to use its existing metric data generation and database for the downstream telemetry pipeline.


### Trace ID in Health Payload

The generated or supplied Trace ID is also included in the Health payload
as `traceId`, in addition to the event envelope.

Example:

```json
{
  "status": "",
  "service": "high-cpu",
  "version": "",
  "traceId": "trace-<UUID>"
}
```
