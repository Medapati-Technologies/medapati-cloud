FROM golang:1.26 AS builder
WORKDIR /app
COPY services/telemetry/go.mod services/telemetry/go.sum ./
RUN go mod download
COPY services/telemetry ./services/telemetry
WORKDIR /app/services/telemetry
RUN CGO_ENABLED=0 GOOS=linux go build -o telemetry .

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/services/telemetry/telemetry .
EXPOSE 8081
CMD ["./telemetry"]
