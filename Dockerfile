# Build stage
FROM golang:1.25.1-alpine AS builder

WORKDIR /build

# Install git and certificates for private modules
RUN apk add --no-cache git ca-certificates

# Copy go mod files
COPY go.mod go.sum* ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o /build/logayzer ./cmd/logayzer

# Runtime stage
# Note: For GitLab CI with proxy, you can pass RUNTIME_IMAGE as build-arg
# For local development, we use eclipse-temurin:24-jre
FROM eclipse-temurin:24-jre

WORKDIR /app

# Copy the binary from builder
COPY --from=builder /build/logayzer /app/logayzer

# Make the binary executable
RUN chmod +x /app/logayzer

# Set the entrypoint
ENTRYPOINT ["/app/logayzer"]
