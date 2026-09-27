# ---------- Build stage ----------
FROM golang:1.26 AS builder

WORKDIR /app

# Copy Go module files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy project source
COPY . .

# Build Recovery Service
RUN CGO_ENABLED=0 GOOS=linux go build -o recovery ./services/recovery


# ---------- Runtime stage ----------
FROM alpine:3.22

WORKDIR /app

# Copy compiled Recovery Service
COPY --from=builder /app/recovery .

# Recovery Service port
EXPOSE 8008

# Start Recovery Service
CMD ["./recovery"]