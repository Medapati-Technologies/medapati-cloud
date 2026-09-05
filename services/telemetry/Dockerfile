FROM golang:1.26 AS builder

WORKDIR /app

# Cache module downloads
COPY go.mod go.sum ./
RUN go mod download

# Copy shared packages and telemetry source
COPY pkg ./pkg
COPY services/telemetry ./services/telemetry

WORKDIR /app/services/telemetry

RUN CGO_ENABLED=0 GOOS=linux go build -o telemetry-service .

# Final minimal runtime image
FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/services/telemetry/telemetry-service .
COPY --from=builder /app/services/telemetry/events.json .

EXPOSE 8002

CMD ["./telemetry-service"]