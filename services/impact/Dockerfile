FROM golang:1.26-alpine

WORKDIR /app

COPY . .

WORKDIR /app/services/impact
RUN go mod download
RUN go build -o /app/impact ./main.go

EXPOSE 8080

CMD ["/app/impact"]
