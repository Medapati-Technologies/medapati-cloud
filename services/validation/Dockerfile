FROM golang:1.26-bookworm AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o /validation-service ./services/validation

FROM debian:bookworm-slim

WORKDIR /app
COPY --from=builder /validation-service .

EXPOSE 8009

CMD ["./validation-service"]