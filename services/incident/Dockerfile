<<<<<<< HEAD
# ---------- Build Stage ----------
FROM golang:1.26 AS builder

WORKDIR /app

# Copy Go module files
COPY go.mod ./
COPY go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY services/incident ./services/incident

# Build the Incident Service
RUN go build -o incident-service ./services/incident

# ---------- Runtime Stage ----------
FROM debian:bookworm-slim

WORKDIR /app

# Copy compiled binary
COPY --from=builder /app/incident-service .

# Expose service port
EXPOSE 8080

# Start the service
CMD ["./incident-service"]
=======
FROM golang:1.26-alpine

WORKDIR /app
COPY . .
WORKDIR /app/services/incident
RUN go mod download
RUN go build -o /app/incident-service .
WORKDIR /app

EXPOSE 8005

CMD ["/app/incident-service"]
>>>>>>> Service/Impact-sprint05
