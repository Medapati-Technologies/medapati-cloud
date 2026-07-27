# Build Stage
FROM golang:1.26-bookworm AS builder

WORKDIR /app

COPY go.mod .
COPY go.sum .

RUN go mod download

COPY . .

RUN go mod tidy

RUN go build -o validation-service .

# Runtime Stage
FROM debian:bookworm-slim

WORKDIR /app

COPY --from=builder /app/validation-service .

EXPOSE 8089

CMD ["./validation-service"]
