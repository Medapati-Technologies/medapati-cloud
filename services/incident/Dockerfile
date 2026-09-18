FROM golang:1.26-alpine

WORKDIR /app
COPY . .
WORKDIR /app/services/incident
RUN go mod download
RUN go build -o /app/incident-service .
WORKDIR /app

EXPOSE 8005

CMD ["/app/incident-service"]
