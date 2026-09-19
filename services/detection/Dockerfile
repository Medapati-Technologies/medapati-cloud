FROM golang:1.26.4-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

# CHANGE THIS LINE ACCORDING TO WHERE main.go IS
RUN CGO_ENABLED=0 GOOS=linux go build -o detection ./services/detection/main.go

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/detection .

COPY services/detection/migration ./migration
EXPOSE 8003

CMD ["./detection"]