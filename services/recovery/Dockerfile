FROM golang:1.26 AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o recovery-service ./services/recovery

FROM debian:bookworm-slim
WORKDIR /app
COPY --from=builder /app/recovery-service .
EXPOSE 8088
CMD ["./recovery-service"]