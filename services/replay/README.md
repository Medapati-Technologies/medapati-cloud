# Replay Service

Replay re-emits platform events onto NATS so Sprint 01 can validate the shared event contract and the platform wiring.

## Run

Set `PORT`, `DB_URL`, and `NATS_URL`, then start the service.

## Endpoints

- `GET /health` checks PostgreSQL and NATS connectivity.
- `GET /replay/all` returns the distinct stored Replay Trace IDs.
- `POST /replay` publishes an event to `events.replay`.