

FROM golang:1.26


WORKDIR /app

COPY . .

RUN go mod download

RUN go build -o impact-service .

EXPOSE 8086

CMD ["./impact-service"]

