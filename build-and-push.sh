# Build and publish script for Enterprise CI Action
#!/bin/bash

set -euo pipefail

# Configuration
REGISTRY="${REGISTRY:-docker.io/skygenesis}"
IMAGE_NAME="enterprise-ci-action"
VERSION="${VERSION:-$(git describe --tags --always --dirty 2>/dev/null || echo 'latest')}"

echo "🏗️ Building Enterprise CI Action Docker image..."
echo "Registry: $REGISTRY"
echo "Image: $IMAGE_NAME"
echo "Version: $VERSION"

# Build the image
docker build \
  --target runtime \
  --tag "$REGISTRY/$IMAGE_NAME:$VERSION" \
  --tag "$REGISTRY/$IMAGE_NAME:latest" \
  .

echo "✅ Build completed successfully!"

# Push if registry is specified
if [[ "${PUSH:-false}" == "true" ]]; then
  echo "📤 Pushing to registry..."
  
  # Login to registry if credentials provided
  if [[ -n "${DOCKER_USERNAME:-}" && -n "${DOCKER_PASSWORD:-}" ]]; then
    echo "$DOCKER_PASSWORD" | docker login -u "$DOCKER_USERNAME" --password-stdin "$REGISTRY"
  fi
  
  # Push versioned and latest tags
  docker push "$REGISTRY/$IMAGE_NAME:$VERSION"
  docker push "$REGISTRY/$IMAGE_NAME:latest"
  
  echo "✅ Push completed successfully!"
fi

echo "🎉 Docker image is ready: $REGISTRY/$IMAGE_NAME:$VERSION"