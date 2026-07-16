FROM golang:1.26 AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY pkg ./pkg
COPY services/replay ./services/replay
WORKDIR /app/services/replay
RUN CGO_ENABLED=0 GOOS=linux go build -o replay .

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/services/replay/replay .
EXPOSE 8081
CMD ["./replay"]