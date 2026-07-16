# Medapati Cloud Architecture

## Platform overview

Medapati Cloud is an Autonomous Infrastructure Cognition Platform that transforms telemetry into operational action. The platform is designed to observe infrastructure signals, identify meaningful failures, correlate related evidence, trigger incident response, and support recovery and validation in a continuous lifecycle.

## Purpose of Medapati Cloud

The purpose of Medapati Cloud is to help engineering teams move from passive monitoring to active operational cognition. Instead of treating signals as isolated events, the platform connects them into a shared operating model that supports detection, response, recovery, and learning.

## Engineering goals

- Establish a clear platform lifecycle from failure to replay.
- Keep services focused on distinct responsibilities while sharing common contracts.
- Use event-driven communication to reduce tight coupling between services.
- Support local development and integration through container-based infrastructure.
- Create a foundation for progressive expansion in later sprints.

## Repository overview

The repository contains the core platform services, shared packages, deployment assets, and supporting infrastructure needed to run the Medapati Cloud platform. The organization reflects a modular architecture where each service contributes to a larger lifecycle and shares common platform infrastructure.

## Repository structure

- services/: platform services for the lifecycle stages and operational functions.
- pkg/: shared platform packages, including event definitions and contracts.
- contracts/: shared API and event contract definitions for future service integration.
- deployments/: deployment assets and environment configuration.
- docker-compose.yml: local orchestration for key platform dependencies.
- scripts/: operational and build helper scripts.

## Repository Layout

The repository follows a modular structure where each service owns a single responsibility while sharing common platform utilities and infrastructure.

```text
medapati-cloud/
│
├── services/
│   ├── simulation/
│   ├── telemetry/
│   ├── detection/
│   ├── correlation/
│   ├── incident/
│   ├── impact/
│   ├── workflow/
│   ├── recovery/
│   ├── validation/
│   ├── replay/
│   └── platform/
│
├── pkg/
├── contracts/
├── deployments/
├── docs/
├── scripts/
├── docker-compose.yml
├── go.mod
└── go.sum
```

## Service architecture

Medapati Cloud is organized as a set of services that each own a stage in the platform lifecycle:

- Simulation: generates or exercises platform scenarios for testing and validation.
- Telemetry: captures and normalizes operational signals from infrastructure or platform sources.
- Detection: identifies anomalies or meaningful conditions from incoming telemetry.
- Correlation: connects related signals into a more complete operational picture.
- Incident: turns correlated evidence into an incident record and shared operational context.
- Impact: evaluates the consequence and scope of the incident.
- Workflow: drives response steps and coordination across the platform.
- Recovery: manages remediation and restoration actions.
- Validation: confirms that actions and outcomes meet expected results.
- Replay: re-emits events for validation, contract testing, and platform verification.
- Platform: provides the shared platform runtime and foundational integration layer.

## Event-driven architecture

Medapati Cloud uses asynchronous events to connect services in a loosely coupled manner. Each stage of the lifecycle emits or consumes events so that progress can be observed without requiring direct database access or synchronous service-to-service calls.

## Overall platform lifecycle

The platform lifecycle is intentionally expressed as a sequence that moves from detection to learning:

Failure → Telemetry → Detection → Correlation → Incident → Impact → Workflow → Recovery → Validation → Replay

## High-level architecture diagram

```text
                    +------------------+
                    |   Simulation     |
                    +--------+---------+
                             |
                             v
+------------------+   +------------------+   +------------------+
|    Telemetry     |-->|   Detection      |-->|  Correlation     |
+------------------+   +------------------+   +------------------+
                             |                      |
                             v                      v
                    +------------------+   +------------------+
                    |    Incident      |-->|    Impact        |
                    +------------------+   +------------------+
                             |                      |
                             v                      v
                    +------------------+   +------------------+
                    |   Workflow       |-->|   Recovery       |
                    +------------------+   +------------------+
                             |                      |
                             v                      v
                    +------------------+   +------------------+
                    |  Validation      |-->|    Replay        |
                    +------------------+   +------------------+
                             |
                             v
                    +------------------+
                    |   NATS / Events  |
                    +------------------+
```

## Shared packages overview

Shared platform contracts are maintained in the repository to keep event and API semantics consistent across services. The shared event package provides the common event structure used by the platform, while the contracts directories hold future-facing exchange definitions for cross-service integration.





## Planned Shared Package Organization

As part of the Core Platform Engineering roadmap, Sprint 02 proposes expanding the shared `pkg` directory to centralize reusable platform utilities and reduce duplication across services.



```text

pkg/
│
├── events/
│   ├── event.go
│   ├── subjects.go
│   ├── validation.go
│   └── codec.go
│
├── database/
│   └── db.go
│
├── nats/
│   └── nats.go
│
├── config/
│   └── config.go
│
├── logger/
│   └── logger.go
│
└── http/
    ├── response.go
    └── error.go
```

These packages provide reusable implementations for database connectivity, NATS messaging, configuration management, logging, HTTP utilities, and shared event contracts, allowing all services to use common platform components instead of maintaining duplicate implementations.

## Docker Compose architecture

Docker Compose provides the local runtime foundation for the platform. It brings up PostgreSQL and NATS as shared infrastructure services and connects the platform and replay services to them. This setup supports local development, integration testing, and service-to-service wiring.

## PostgreSQL

PostgreSQL is the core relational store for the platform runtime. It provides persisted state for service-owned data and supports service health checks and platform integration during local and container-based execution.

## NATS messaging

NATS is the messaging backbone of the platform. It enables asynchronous event publication and consumption across lifecycle services and supports the event-driven architecture at the center of Medapati Cloud.

## Repository organization

The repository is structured to separate platform concerns into service domains, shared contracts, and infrastructure. This allows the platform to evolve by adding or refining services without collapsing the overall architecture into a single monolith.

## Engineering principles

- Service ownership: each service is responsible for its own domain and data boundary.
- Platform cohesion: shared contracts keep the system understandable and interoperable.
- Progressive architecture: the platform grows through incremental service and contract maturity.
- Operational orientation: the design is centered on incidents, response, and recovery.
- Local readiness: development and integration should be possible through the repository itself.

## Team ownership overview

The Core Platform Engineering team is responsible for the shared platform architecture, infrastructure wiring, and lifecycle coherence. Individual service domains are expected to evolve around the shared platform model while remaining aligned with the broader engineering goals.

## Current Sprint 02 status

The repository currently shows a foundational Sprint 02 state: the core platform and replay services are present, PostgreSQL and NATS are wired through Docker Compose, and a shared event contract exists in the shared package. The architecture is therefore expressed as a working platform skeleton rather than as a fully implemented production system.

## Planned future architecture

Future architecture work will expand the platform from its current foundation into a richer operating system for incident cognition. Planned growth includes more complete service implementations, richer event contracts, expanded data ownership boundaries, and stronger workflow and recovery orchestration across the lifecycle.
