# Multi-stage build for Enterprise CI Orchestrator
# Supports Docker, Mobile (iOS/Android), Desktop builds and deployments

# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Install comprehensive dependencies for multi-target builds
RUN apk add --no-cache \
    git \
    ca-certificates \
    tzdata \
    curl \
    wget \
    unzip \
    jq \
    nodejs \
    npm \
    python3 \
    py3-pip \
    make \
    gcc \
    musl-dev \
    linux-headers

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download && go mod verify

# Copy source code
COPY . .

# Build enterprise-ci binary with optimizations
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -a -installsuffix cgo \
    -ldflags='-w -s -extldflags "-static"' \
    -o enterprise-ci \
    ./cmd/enterprise-ci

# Verification stage
FROM builder AS verifier

WORKDIR /app

# Verify binary
RUN ./enterprise-ci --version

# Check for required directories
RUN ls -la app/modules/ && \
    ls -la pkg/types/ && \
    ls -la cmd/enterprise-ci/

# Web assets preparation stage (for mobile builds)
FROM node:20-alpine AS web-assets

WORKDIR /app

# Install Capacitor CLI for mobile support
RUN npm install -g @capacitor/cli@6

# Copy webapp if it exists (for mobile builds)
COPY webapp/package*.json ./webapp/
WORKDIR /app/webapp

RUN npm ci --only=production

COPY webapp/ ./

# Prepare Capacitor assets for potential mobile builds
RUN if [ -f "capacitor.config.json" ]; then \
        npx cap sync; \
    fi

# Final runtime stage
FROM alpine:3.19

# Install runtime dependencies
RUN apk --no-cache add \
    ca-certificates \
    tzdata \
    curl \
    wget \
    jq \
    git \
    python3 \
    py3-virtualenv \
    docker-cli \
    docker-compose \
    nodejs \
    npm \
    make

# Create Python virtual environment for security tools
RUN python3 -m venv /opt/enterprise-ci-venv && \
    /opt/enterprise-ci-venv/bin/pip install --upgrade pip && \
    /opt/enterprise-ci-venv/bin/pip install --no-cache-dir \
        safety==2.3.5

# Install Node.js packages for security scanning
RUN npm install -g \
    snyk@latest \
    @npmcli/arborist@latest

# Install pip-audit separately to avoid conflicts
RUN python3 -m venv /opt/enterprise-ci-audit-venv && \
    /opt/enterprise-ci-audit-venv/bin/pip install --upgrade pip && \
    /opt/enterprise-ci-audit-venv/bin/pip install --no-cache-dir \
        pip-audit==2.6.1

# Create symlinks for tools
RUN ln -sf /opt/enterprise-ci-venv/bin/safety /usr/local/bin/safety && \
    ln -sf /opt/enterprise-ci-audit-venv/bin/pip-audit /usr/local/bin/pip-audit

# Create symlink for Python tools in PATH
RUN ln -sf /opt/enterprise-ci-venv/bin/safety /usr/local/bin/safety && \
    ln -sf /opt/enterprise-ci-venv/bin/pip-audit /usr/local/bin/pip-audit

# Create enterprise user
RUN addgroup -S enterprise && \
    adduser -S enterprise -G enterprise

WORKDIR /home/enterprise

# Copy binary from builder
COPY --from=builder --chown=enterprise:enterprise /app/enterprise-ci .

# Copy web assets from web-assets stage (for mobile builds)
COPY --from=web-assets --chown=enterprise:enterprise /app/webapp ./webapp

# Create workspace directories
RUN mkdir -p \
    /home/enterprise/workspace \
    /home/enterprise/cache \
    /home/enterprise/artifacts \
    /home/enterprise/.enterprise-ci/results && \
    chown -R enterprise:enterprise /home/enterprise

# Set environment variables
ENV RESULTS_DIR=/home/enterprise/.enterprise-ci/results
ENV WORKSPACE_DIR=/home/enterprise/workspace
ENV CACHE_DIR=/home/enterprise/cache
ENV ARTIFACTS_DIR=/home/enterprise/artifacts
ENV WEBAPP_DIR=/home/enterprise/webapp

# Switch to enterprise user
USER enterprise

# Create symbolic links for convenience
RUN ln -sf /home/enterprise/.enterprise-ci/results ./results && \
    ln -sf /home/enterprise/workspace ./workspace && \
    ln -sf /home/enterprise/cache ./cache && \
    ln -sf /home/enterprise/artifacts ./artifacts && \
    ln -sf /home/enterprise/webapp ./webapp

# Expose volumes for persistent storage
VOLUME ["/home/enterprise/workspace"]
VOLUME ["/home/enterprise/cache"]
VOLUME ["/home/enterprise/artifacts"]
VOLUME ["/home/enterprise/.enterprise-ci/results"]

# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=10s --retries=3 \
    CMD ./enterprise-ci --version || exit 1

# Comprehensive metadata labels
LABEL org.opencontainers.image.title="Enterprise CI Orchestrator"
LABEL org.opencontainers.image.description="Enterprise-grade CI/CD orchestrator with Docker, mobile, desktop, and multi-environment support"
LABEL org.opencontainers.image.vendor="Sky Genesis Enterprise"
LABEL org.opencontainers.image.licenses="MIT"
LABEL org.opencontainers.image.version="2.0.0"
LABEL org.opencontainers.image.source="https://github.com/skygenesisenterprise/enterprise-action"
LABEL org.opencontainers.image.url="https://skygenesisenterprise.com"
LABEL org.opencontainers.image.documentation="https://github.com/skygenesisenterprise/enterprise-action/docs"
LABEL org.opencontainers.image.vcs-ref="${VCS_REF}"
LABEL org.opencontainers.image.vcs-url="https://github.com/skygenesisenterprise/enterprise-action.git"
LABEL org.opencontainers.image.created="${BUILD_DATE}"
LABEL enterprise.ci.version="2.0.0"
LABEL enterprise.ci.features="docker,mobile,desktop,kubernetes,multi-registry"
LABEL enterprise.ci.security="sca,sast,secrets,code-signing"

# Security labels
LABEL org.opencontainers.image.security.scan="enabled"
LABEL org.opencontainers.image.security.tools="snyk,trivy,semgrep,checkmarx"
LABEL enterprise.ci.security.sca="enabled"
LABEL enterprise.ci.security.sast="enabled"
LABEL enterprise.ci.security.secrets="enabled"

# Feature capability labels
LABEL enterprise.ci.docker="enabled"
LABEL enterprise.ci.mobile="enabled"
LABEL enterprise.ci.desktop="enabled"
LABEL enterprise.ci.kubernetes="enabled"
LABEL enterprise.ci.multi-registry="enabled"
LABEL enterprise.ci.code-signing="enabled"
LABEL enterprise.ci.artifact-management="enabled"

# Set entrypoint
ENTRYPOINT ["./enterprise-ci"]

# Default command
CMD ["run", "--config", ".enterprise-ci.yml"]