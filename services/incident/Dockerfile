FROM golang:1.26-alpine AS builder

WORKDIR /app
COPY . .
WORKDIR /app/services/incident
RUN go mod download
RUN CGO_ENABLED=0 go build -o /incident-service .

FROM alpine:3.22
RUN apk add --no-cache ca-certificates wget
WORKDIR /app
COPY --from=builder /incident-service ./incident-service
EXPOSE 8005
CMD ["./incident-service"]
