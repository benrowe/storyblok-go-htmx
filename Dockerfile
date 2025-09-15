# Development Dockerfile with Air for hot reloading
FROM golang:1.21-alpine AS development

# Set working directory
WORKDIR /app

# Install Air for hot reloading
RUN go install github.com/cosmtrek/air@latest

# Install system dependencies
RUN apk add --no-cache \
    git \
    make \
    curl

# Copy go mod files first for better layer caching
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Create bin directory for builds
RUN mkdir -p bin

# Expose port
EXPOSE 8080

# Default command runs Air for hot reloading
CMD ["air"]

# Production build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bin/server ./cmd/server

# Production stage
FROM alpine:latest AS production

# Install ca-certificates for HTTPS requests
RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy binary from builder stage
COPY --from=builder /app/bin/server .

# Copy web assets
COPY --from=builder /app/web ./web

# Expose port
EXPOSE 8080

# Run the binary
CMD ["./server"]