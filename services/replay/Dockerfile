FROM golang:1.26 AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY pkg ./pkg
COPY services/replay ./services/replay
WORKDIR /app/services/replay
RUN CGO_ENABLED=0 GOOS=linux go build -o replay .

FROM alpine:3.18
WORKDIR /app
COPY --from=builder /app/services/replay/replay .
EXPOSE 8002
CMD ["./replay"]
