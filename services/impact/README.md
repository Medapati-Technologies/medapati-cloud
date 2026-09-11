# Impact Service

## Overview
The Impact Service analyzes cloud incidents by identifying affected components, calculating severity, and producing impact assessment results. It is the first service in the incident response pipeline.

## Features
- Dependency Analysis
- Impact Assessment
- Severity Calculation
- Affected Component Identification
- PostgreSQL Database Integration
- Repository Layer
- NATS Event Consumption
- NATS Event Publishing
- TraceID Propagation
- Event Payload Validation

## APIs
- GET /health
- GET /api/v1/impact/{id}
- POST /api/v1/impact/analyze

## Project Structure
- main.go
- server.go
- config.go
- db.go
- handler/
- model/
- severity/
- dependency/
- repository/
- events/
- schema.sql
- .env
- Dockerfile

## Configuration
PORT=8086
DB_URL=<PostgreSQL connection string>
NATS_URL=nats://localhost:4222

## Running the Service
```bash
go run ./services/impact

