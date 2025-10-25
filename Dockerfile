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

# Create a template Go module with pre-installed popular libraries
WORKDIR /go-template
RUN go mod init playground-template && \
    go get github.com/dustin/go-humanize@v1.0.1 && \
    go get github.com/google/uuid@v1.6.0 && \
    go get golang.org/x/exp@v0.0.0-20241108190413-2d47ceb2692f && \
    go get github.com/shopspring/decimal@v1.4.0 && \
    go mod download && \
    go mod verify

WORKDIR /app

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# Run the application
CMD ["./goplayground"]




