# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Install dependencies
RUN apk add --no-cache git ca-certificates tzdata

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o enterprise-ci ./cmd/enterprise-ci

# Final stage
FROM alpine:latest

# Install ca-certificates for HTTPS requests
RUN apk --no-cache add ca-certificates tzdata

WORKDIR /root/

# Copy the binary from builder stage
COPY --from=builder /app/enterprise-ci .

# Create results directory
RUN mkdir -p /tmp/workspace/.enterprise-ci/results

# Set environment variables
ENV RESULTS_DIR=/tmp/workspace/.enterprise-ci/results

# Expose results directory as volume
VOLUME ["/tmp/workspace/.enterprise-ci/results"]

# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
    CMD enterprise-ci --version || exit 1

# Labels for metadata
LABEL org.opencontainers.image.title="Sky Genesis Enterprise CI"
LABEL org.opencontainers.image.description="Enterprise-grade GitHub CI orchestrator for security, governance, and DevOps standardization"
LABEL org.opencontainers.image.vendor="Sky Genesis Enterprise"
LABEL org.opencontainers.image.licenses="MIT"

# Set the entrypoint
ENTRYPOINT ["./enterprise-ci"]
CMD ["run"]