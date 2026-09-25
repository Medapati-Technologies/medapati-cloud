# --- Build Stage ---
FROM golang:1.26-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download
COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o detection ./services/detection/main.go

# --- Final Lightweight Stage ---
FROM alpine:latest
WORKDIR /app

COPY --from=builder /app/detection .

EXPOSE 8003
CMD ["./detection"]