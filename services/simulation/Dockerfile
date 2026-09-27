# Build Stage
FROM golang:1.26-bookworm AS builder

WORKDIR /app

# Copy the root module files
COPY go.mod go.sum ./

# Copy the shared packages
COPY pkg ./pkg

# Copy the Simulation Service
COPY services/simulation ./services/simulation

# Build the Simulation Service
WORKDIR /app/services/simulation

RUN go mod download

RUN go build -o /app/simulation-service .

# Runtime Stage
FROM debian:bookworm-slim

WORKDIR /app

COPY --from=builder /app/simulation-service .

EXPOSE 8001

CMD ["./simulation-service"]