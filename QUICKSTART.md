# Enterprise CI Orchestrator v2.0 - Quick Start Guide

## 🚀 Quick Start

### 1. **Basic CI/CD Run**
```bash
# Run with default configuration
docker-compose up enterprise-ci

# Run with custom environment file
docker-compose --env-file .env up enterprise-ci
```

### 2. **Enable Mobile Builds**
```bash
# Set environment variables
export ENTERPRISE_CI_BUILD_MOBILE_ENABLED=true
export ENTERPRISE_CI_BUILD_DOCKER_ENABLED=true

# Run with mobile support
docker-compose up enterprise-ci
```

### 3. **Enable Web UI**
```bash
# Start with results UI
docker-compose --profile ui up

# Access results at http://localhost:8080
```

### 4. **Development Mode**
```bash
# Start development tools
docker-compose --profile dev up dev-tools

# Attach to development container
docker-compose exec dev-tools bash
```

### 5. **Security Scanning Focus**
```bash
# Run security-focused workflow
docker-compose --profile security up security-scanner
```

## 📁 Environment Setup

### **Create .env file**
```bash
cp .env.example .env
```

### **Enable Mobile Support**
```bash
# In .env file
ENTERPRISE_CI_BUILD_MOBILE_ENABLED=true
IOS_API_KEY=your_ios_api_key
ANDROID_KEYSTORE=path/to/keystore
```

### **Enable Registries**
```bash
# Docker registries
ENTERPRISE_CI_REGISTRY_DOCKER_ENABLED=true
DOCKER_USERNAME=your_docker_username
DOCKER_PASSWORD=your_docker_password

# Mobile stores
ENTERPRISE_CI_REGISTRY_MOBILE_ENABLED=true
IOS_API_KEY=your_ios_api_key
GOOGLE_PLAY_SERVICE_ACCOUNT=path/to/service-account.json
```

## 🐳 Docker Configuration

### **Multi-Target Build**
- ✅ **Docker**: Multi-platform (amd64/arm64)
- ✅ **Mobile**: iOS/Android with Capacitor
- ✅ **Desktop**: Windows/macOS/Linux (framework ready)

### **Security Integration**
- ✅ **Code Signing**: Docker (Cosign), iOS, Android
- ✅ **SCA**: Snyk, Trivy, Safety, pip-audit
- ✅ **SAST**: SonarQube, Checkmarx, Semgrep
- ✅ **Secrets**: Custom patterns and exclusions

### **Artifact Management**
- ✅ **Storage**: Local, S3, GCS
- ✅ **Lifecycle**: Promotion and retention
- ✅ **Metadata**: SBOM, CVE scans, provenance

## 🔧 Development Workflow

### **1. Local Development**
```bash
# Start development environment
docker-compose --profile dev up

# Access development container
docker-compose exec enterprise-ci bash
```

### **2. Configuration Development**
```bash
# Edit configuration
vim .enterprise-ci.yml

# Test configuration
docker-compose run --rm enterprise-ci ./enterprise-ci run --dry-run
```

### **3. WebApp Development**
```bash
# Start mobile webapp development
cd webapp
npm run dev

# Sync with mobile platforms
npm run cap:sync
npm run cap:run:ios
npm run cap:run:android
```

## 📊 Monitoring & Results

### **View Results**
```bash
# Access web UI
open http://localhost:8080

# View results in container
docker-compose exec enterprise-ci ls -la results/
```

### **Artifacts**
```bash
# List build artifacts
docker-compose exec enterprise-ci ls -la artifacts/

# Copy artifacts to host
docker cp enterprise-ci-action:/home/enterprise/artifacts ./local-artifacts
```

## 🎯 Production Deployment

### **Docker Registry Push**
```bash
# Enable Docker registry
export ENTERPRISE_CI_REGISTRY_DOCKER_ENABLED=true
export DOCKER_USERNAME=your_username
export DOCKER_PASSWORD=your_token

# Run release workflow
docker-compose run --rm enterprise-ci ./enterprise-ci run --workflow release
```

### **Mobile Store Deployment**
```bash
# Enable mobile stores
export ENTERPRISE_CI_BUILD_MOBILE_ENABLED=true
export ENTERPRISE_CI_REGISTRY_MOBILE_ENABLED=true
export IOS_API_KEY=your_api_key
export GOOGLE_PLAY_SERVICE_ACCOUNT=path/to/service-account.json

# Run mobile CI
docker-compose run --rm enterprise-ci ./enterprise-ci run --workflow mobile-ci
```

## 🔍 Troubleshooting

### **Common Issues**

#### **Build Failures**
```bash
# Check logs
docker-compose logs enterprise-ci

# Run in debug mode
export ENTERPRISE_CI_ADVANCED_DEBUG_ENABLED=true
export ENTERPRISE_CI_ADVANCED_DEBUG_VERBOSE=true
docker-compose up enterprise-ci
```

#### **Permission Issues**
```bash
# Fix volume permissions
sudo chown -R $USER:$USER ./workspace ./results ./artifacts ./cache
```

#### **Memory Issues**
```bash
# Increase memory limits
# Edit docker-compose.yml -> deploy.resources.limits.memory
```

### **Health Checks**
```bash
# Check container health
docker-compose ps

# Check health status
docker inspect enterprise-ci-action | grep Health
```

## 📝 Configuration Examples

### **Mobile-First Configuration**
```yaml
workflows:
  mobile-ci:
    triggers:
      push:
        branches: ["mobile/*"]
        paths: ["webapp/**"]

build:
  mobile:
    enabled: true
    ios:
      signing: { enabled: true }
    android:
      signing: { enabled: true }
```

### **Production Deployment**
```yaml
deployment:
  environments:
    production:
      type: "kubernetes"
      strategy: "blue-green"
      require_approval: true
```

### **Multi-Registry Setup**
```yaml
registries:
  docker:
    - name: "github"
      type: "ghcr"
      username: "${{ github.actor }}"
      password: "${{ secrets.GITHUB_TOKEN }}"
  mobile:
    - name: "ios-appstore"
      type: "apple"
      api_key: "${{ secrets.IOS_API_KEY }}"
```

## 🚀 Next Steps

1. **Configure** your `.env` file with credentials
2. **Create** your `.enterprise-ci.yml` workflow configuration
3. **Test** with `docker-compose up enterprise-ci`
4. **Deploy** with `docker-compose --profile production up`
5. **Monitor** through the web UI at `http://localhost:8080`

## 📚 Documentation

- 📖 [Complete Configuration Guide](docs/enterprise-ci-v2-overview.md)
- 🏗️ [Dockerfile Documentation](Dockerfile)
- 🐳 [Docker Compose Reference](docker-compose.yml)
- 📱 [Mobile Development Guide](webapp/README.md)

---

**Enterprise CI Orchestrator v2.0** - Complete CI/CD orchestration for modern enterprises! 🎯