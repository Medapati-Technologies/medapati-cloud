# syntax=docker/dockerfile:1

# ---- build stage ----------------------------------------------------
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Cache module downloads separately from source changes.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /out/workflow-service ./cmd

# ---- runtime stage ----------------------------------------------------
# A minimal Alpine base (not distroless) so the built-in wget can
# power the HEALTHCHECK below without adding a separate tool.
FROM alpine:3.19

RUN apk add --no-cache ca-certificates

WORKDIR /app

COPY --from=builder /out/workflow-service ./workflow-service
COPY --from=builder /app/migrations ./migrations


# 8087 is workflow-service's assigned port in the shared
# port-allocation table (Shared Keywords, Variables & Contracts
# Reference, section 4). Every Medapati Cloud service must use a
# unique port.
EXPOSE 8087

# Reuses the same /health endpoint an external load balancer or
# orchestrator would use -- one source of truth for "is this
# container actually healthy," not a separate Docker-only check.
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
  CMD wget -qO- http://localhost:8087/health || exit 1

ENTRYPOINT ["./workflow-service"]
