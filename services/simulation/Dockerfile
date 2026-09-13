# Build Stage
FROM golang:1.26-bookworm AS builder

WORKDIR /app

COPY go.mod .
COPY go.sum .

RUN go mod download

COPY . .

RUN go build -o simulation-service .

# Runtime Stage
FROM debian:bookworm-slim

WORKDIR /app

COPY --from=builder /app/simulation-service .

EXPOSE 8001

CMD ["./simulation-service"]
