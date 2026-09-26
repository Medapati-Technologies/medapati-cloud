FROM golang:1.26-bookworm AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /workflow-service ./services/workflow

FROM debian:bookworm-slim
WORKDIR /app
COPY --from=builder /workflow-service ./workflow-service
COPY migrations/workflow_service ./migrations/workflow_service
EXPOSE 8087
CMD ["./workflow-service"]
