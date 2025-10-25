# Multi-stage build for Go Learning Playground

# Stage 1: Build the Go binary
FROM golang:1.23-alpine AS builder

WORKDIR /build

# Copy go mod files
COPY go.mod ./

# Copy source code
COPY main.go ./
COPY features/ ./features/
COPY executor/ ./executor/

# Build the application
RUN go build -o goplayground main.go

# Stage 2: Runtime image with Go toolchain (needed for code execution)
FROM golang:1.23-alpine

WORKDIR /app

# Install necessary tools
RUN apk add --no-cache ca-certificates

# Copy the binary from builder
COPY --from=builder /build/goplayground .

# Copy frontend assets
COPY frontend/ ./frontend/

# Create temp directory for code execution
RUN mkdir -p /tmp/goplay && chmod 777 /tmp/goplay

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# Run the application
CMD ["./goplayground"]



