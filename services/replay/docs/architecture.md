# Replay Module Architecture

## Overview

The Replay module retrieves previously stored events from PostgreSQL and returns them as a structured ReplayTimeline. It follows a layered architecture consisting of Handler, Service, Repository, and Model layers.

---

## Architecture

```
HTTP Request
      │
      ▼
Replay Handler
      │
      ▼
Replay Service
      │
      ▼
Replay Repository
      │
      ▼
PostgreSQL
      │
      ▼
[]events.Event
      │
      ▼
ReplayTimeline
      │
      ▼
JSON Response
```

---

## Components

### Replay Handler
- Receives replay requests from the client.
- Calls the Replay Service.
- Returns the ReplayTimeline as a JSON response.

### Replay Service
- Applies business logic.
- Sorts replay events by timestamp.
- Builds the ReplayTimeline model.

### Replay Repository
- Fetches matching events from PostgreSQL.
- Converts database records into `[]events.Event`.

### ReplayTimeline Model
The ReplayTimeline model contains:
- CorrelationID
- IncidentID
- StartTime
- EndTime
- TotalEvents
- Events

### PostgreSQL
Stores all event records used for replay.

---

## Data Flow

1. Client sends a replay request.
2. Replay Handler receives the request.
3. Replay Service processes the request.
4. Replay Repository retrieves events from PostgreSQL.
5. Events are converted into `[]events.Event`.
6. Replay Service sorts the events and creates a ReplayTimeline.
7. Replay Handler returns the ReplayTimeline as a JSON response.

---

## Responsibilities

| Component | Responsibility |
|----------|----------------|
| Replay Handler | Handles HTTP requests and responses |
| Replay Service | Business logic and ReplayTimeline creation |
| Replay Repository | Reads events from PostgreSQL |
| ReplayTimeline | Holds replay data |
| PostgreSQL | Stores event records |

---

## Benefits

- Clean layered architecture
- Separation of concerns
- Easy to maintain and extend
- Consistent JSON response format
- Reusable ReplayTimeline model

---

## Summary

The Replay module provides a structured way to retrieve and replay stored events. By separating responsibilities across the Handler, Service, Repository, and Model layers, the module remains clean, maintainable, and scalable.