# Multi-stage build for Enterprise CI Action
FROM alpine:3.19 AS base

# Install required packages
RUN apk add --no-cache \
    bash \
    git \
    curl \
    jq \
    yq \
    python3 \
    py3-pip \
    go \
    npm \
    nodejs \
    coreutils \
    findutils \
    grep \
    sed

# Install security scanning tools
RUN python3 -m venv /opt/security-tools && \
    /opt/security-tools/bin/pip install --no-cache \
    bandit \
    safety \
    semgrep \
    trufflehog && \
    ln -sf /opt/security-tools/bin/* /usr/local/bin/

# Install Go security tools
RUN go install github.com/zricethezav/gitleaks/v8/cmd/gitleaks@latest && \
    go install github.com/securecodewarrior/sdlc-scanner@latest || echo "sdlc-scanner not available, using alternatives"

# Set working directory
WORKDIR /action

# Copy action files
COPY action.yml ./
COPY lib/ ./lib/
COPY .enterprise-ci.yml ./

# Create necessary directories
RUN mkdir -p /tmp/workspace/.enterprise-ci/results

# Set permissions
RUN chmod +x lib/*.sh

# Set environment variables
ENV PATH="/root/go/bin:${PATH}"
ENV WORKSPACE="/tmp/workspace/.enterprise-ci"
ENV RESULTS_DIR="/tmp/workspace/.enterprise-ci/results"

# Final stage
FROM base AS runtime

# Add entrypoint
RUN echo '#!/bin/bash' > /entrypoint.sh && \
    echo 'set -euo pipefail' >> /entrypoint.sh && \
    echo '' >> /entrypoint.sh && \
    echo '# Default to running the orchestrator' >> /entrypoint.sh && \
    echo 'if [ "$#" -eq 0 ]; then' >> /entrypoint.sh && \
    echo '    exec bash lib/orchestrator.sh' >> /entrypoint.sh && \
    echo 'else' >> /entrypoint.sh && \
    echo '    exec "$@"' >> /entrypoint.sh && \
    echo 'fi' >> /entrypoint.sh && \
    chmod +x /entrypoint.sh

# Expose results directory as volume
VOLUME ["/tmp/workspace/.enterprise-ci/results"]

# Set entrypoint
ENTRYPOINT ["/entrypoint.sh"]

# Default command
CMD ["help"]

# Labels for metadata
LABEL org.opencontainers.image.title="Enterprise CI Action"
LABEL org.opencontainers.image.description="Enterprise-grade GitHub CI orchestrator for security, governance, and DevOps standardization"
LABEL org.opencontainers.image.vendor="Sky Genesis Enterprise"
LABEL org.opencontainers.image.licenses="MIT"
LABEL version="1.0.0"