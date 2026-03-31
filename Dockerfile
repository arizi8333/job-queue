# Build stage
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Copy go mod and sum files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build API
RUN go build -o api ./cmd/api/main.go

# Build Worker
RUN go build -o worker ./cmd/worker/main.go

# Final stage
FROM alpine:latest
WORKDIR /app

# Install certificates
RUN apk --no-cache add ca-certificates

# Copy binaries from builder
COPY --from=builder /app/api /app/worker ./

# Default port for API
EXPOSE 8081

# Command is overridden in docker-compose
CMD ["./api"]
