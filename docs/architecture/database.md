# Database Architecture

## Purpose of PostgreSQL in Medapati Cloud

PostgreSQL serves as the relational data store for the Medapati Cloud platform. It provides a durable foundation for service-owned state and supports the platform’s local development, integration, and operational workflows.

## High-level data ownership

Each service owns its own data and is expected to preserve domain boundaries rather than directly modifying another service’s data. This keeps responsibilities clear and supports the platform’s event-driven design.

## Service ownership model

- Platform: foundational runtime and platform-level state.
- Telemetry, detection, correlation, incident, impact, workflow, recovery, validation, and replay: each service owns its relevant operational domain data.
- Communication between services occurs through events and well-defined APIs rather than direct data mutation across services.

## Database design philosophy

The platform follows a service-oriented data philosophy: keep data close to the domain that owns it, preserve clear contracts, and evolve storage design incrementally as the platform matures.

## Future database expansion

Detailed schemas, persistence patterns, and service-specific data models will be added in future sprints as the platform grows beyond its current foundational implementation.
