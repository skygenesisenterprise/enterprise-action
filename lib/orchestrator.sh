#!/bin/bash

# Enterprise CI Orchestrator
# Author: Sky Genesis Enterprise
# Version: 1.0.0
# Description: Main orchestration script for Enterprise CI Action

set -euo pipefail

# Global variables
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
WORKSPACE="${WORKSPACE:-${{ github.workspace }}/.enterprise-ci}"
RESULTS_DIR="${RESULTS_DIR:-$WORKSPACE/results}"
CONFIG_FILE="${CONFIG_FILE:-.enterprise-ci.yml}"
MODE="${MODE:-strict}"
LANGUAGE="${DETECTED_LANGUAGE:-auto}"
SECURITY_SCAN="${SECURITY_SCAN:-true}"
SECRET_SCAN="${SECRET_SCAN:-true}"
FAIL_ON_CRITICAL="${FAIL_ON_CRITICAL:-true}"
GOVERNANCE_CHECKS="${GOVERNANCE_CHECKS:-true}"
COMPLIANCE_REPORT="${COMPLIANCE_REPORT:-true}"

# Initialize results
declare -A RESULTS=(
  ["status"]="success"
  ["security-score"]=100
  ["governance-score"]=100
  ["critical-issues"]=0
  ["warnings"]=0
  ["execution-time"]=0
)

# Logging functions
log_info() {
  echo "::info::$1"
}

log_warn() {
  echo "::warn::$1"
  ((RESULTS["warnings"]++))
}

log_error() {
  echo "::error::$1"
  RESULTS["status"]="failure"
}

log_group() {
  echo "::group::$1"
}

log_endgroup() {
  echo "::endgroup::"
}

# Load configuration
load_config() {
  log_group "📋 Loading Configuration"
  
  if [[ -f "$CONFIG_FILE" ]]; then
    log_info "Loading configuration from: $CONFIG_FILE"
    
    # Parse YAML configuration (basic implementation)
    if command -v yq >/dev/null 2>&1; then
      # Use yq if available
      eval "$(yq eval '.' "$CONFIG_FILE" | sed 's/^/CONFIG_/' | sed 's/: /=/' | tr '[:lower:]' '[:upper:]')"
    else
      # Basic YAML parsing fallback
      log_warn "yq not found, using basic configuration parsing"
    fi
  else
    log_info "No configuration file found, using defaults"
    # Create default config
    cat > "$WORKSPACE/default-config.yml" << EOF
# Enterprise CI Configuration
mode: $MODE
language: $LANGUAGE
security:
  enabled: $SECURITY_SCAN
  fail_on_critical: $FAIL_ON_CRITICAL
governance:
  enabled: $GOVERNANCE_CHECKS
  branch_patterns:
    - "main"
    - "master"
    - "develop"
    - "feature/.*"
    - "hotfix/.*"
  commit_patterns:
    - "^(feat|fix|docs|style|refactor|test|chore)(\\(.+\\))?: .+"
compliance:
  reports: $COMPLIANCE_REPORT
  export_artifacts: true
EOF
  fi
  
  log_endgroup
}

# Language-specific CI execution
execute_language_ci() {
  log_group "🔧 Language-Specific CI: $LANGUAGE"
  
  case "$LANGUAGE" in
    "go")
      execute_go_ci
      ;;
    "javascript"|"typescript")
      execute_js_ci
      ;;
    "python")
      execute_python_ci
      ;;
    "java")
      execute_java_ci
      ;;
    "csharp")
      execute_csharp_ci
      ;;
    "ruby")
      execute_ruby_ci
      ;;
    *)
      log_info "No specific CI steps for language: $LANGUAGE"
      ;;
  esac
  
  log_endgroup
}

# Go-specific CI
execute_go_ci() {
  log_info "Executing Go CI pipeline"
  
  # Check for Go files
  if ! ls *.go >/dev/null 2>&1 && [[ ! -d "cmd" ]] && [[ ! -d "pkg" ]]; then
    log_warn "No Go source files found"
    return
  fi
  
  # Initialize Go module if needed
  if [[ ! -f "go.mod" ]]; then
    log_info "Initializing Go module"
    go mod init enterprise-ci-temp 2>/dev/null || true
  fi
  
  # Download dependencies
  log_info "Downloading Go dependencies"
  go mod download 2>/dev/null || log_warn "Failed to download dependencies"
  
  # Run tests
  if [[ -f "go.mod" ]]; then
    log_info "Running Go tests"
    if go test -v -race -cover ./... 2>"$RESULTS_DIR/go-tests.log"; then
      log_info "✅ Go tests passed"
    else
      log_warn "⚠️ Go tests failed or had issues"
      RESULTS["warnings"]=$((RESULTS["warnings"] + 1))
    fi
  fi
  
  # Build
  log_info "Building Go application"
  if go build -o "$RESULTS_DIR/app" ./... 2>"$RESULTS_DIR/go-build.log"; then
    log_info "✅ Go build successful"
  else
    log_error "❌ Go build failed"
    RESULTS["status"]="failure"
  fi
  
  # Go vet
  log_info "Running go vet"
  if go vet ./... 2>"$RESULTS_DIR/go-vet.log"; then
    log_info "✅ go vet passed"
  else
    log_warn "⚠️ go vet found issues"
    RESULTS["warnings"]=$((RESULTS["warnings"] + 1))
  fi
  
  # Format check
  log_info "Checking Go formatting"
  if ! gofmt -l . | grep -q .; then
    log_info "✅ Go formatting is correct"
  else
    log_warn "⚠️ Go formatting issues found"
    RESULTS["warnings"]=$((RESULTS["warnings"] + 1))
  fi
}

# JavaScript/TypeScript CI
execute_js_ci() {
  log_info "Executing JavaScript/TypeScript CI pipeline"
  
  if [[ ! -f "package.json" ]]; then
    log_warn "No package.json found"
    return
  fi
  
  # Install dependencies
  log_info "Installing npm dependencies"
  if npm ci --silent 2>"$RESULTS_DIR/npm-install.log"; then
    log_info "✅ Dependencies installed"
  else
    log_warn "⚠️ Failed to install dependencies"
    RESULTS["warnings"]=$((RESULTS["warnings"] + 1))
  fi
  
  # Run tests
  if npm run test --silent 2>"$RESULTS_DIR/npm-test.log"; then
    log_info "✅ Tests passed"
  else
    log_warn "⚠️ Tests failed or not configured"
    RESULTS["warnings"]=$((RESULTS["warnings"] + 1))
  fi
  
  # Lint
  if npm run lint --silent 2>"$RESULTS_DIR/npm-lint.log"; then
    log_info "✅ Linting passed"
  else
    log_warn "⚠️ Linting issues found"
    RESULTS["warnings"]=$((RESULTS["warnings"] + 1))
  fi
  
  # Build
  if npm run build --silent 2>"$RESULTS_DIR/npm-build.log"; then
    log_info "✅ Build successful"
  else
    log_warn "⚠️ Build failed or not configured"
    RESULTS["warnings"]=$((RESULTS["warnings"] + 1))
  fi
}

# Python CI
execute_python_ci() {
  log_info "Executing Python CI pipeline"
  
  # Check for Python files
  if ! ls *.py >/dev/null 2>&1 && [[ ! -d "src" ]] && [[ ! -d "lib" ]]; then
    log_warn "No Python source files found"
    return
  fi
  
  # Create virtual environment
  log_info "Creating Python virtual environment"
  python3 -m venv "$RESULTS_DIR/venv" 2>/dev/null || true
  
  if [[ -d "$RESULTS_DIR/venv" ]]; then
    source "$RESULTS_DIR/venv/bin/activate"
    
    # Install dependencies
    if [[ -f "requirements.txt" ]]; then
      log_info "Installing Python dependencies"
      pip install -r requirements.txt 2>"$RESULTS_DIR/pip-install.log" || log_warn "Failed to install some dependencies"
    fi
    
    # Run tests
    if command -v pytest >/dev/null 2>&1; then
      log_info "Running pytest"
      if pytest --tb=short -v 2>"$RESULTS_DIR/pytest.log"; then
        log_info "✅ Tests passed"
      else
        log_warn "⚠️ Tests failed"
        RESULTS["warnings"]=$((RESULTS["warnings"] + 1))
      fi
    fi
    
    # Lint with flake8
    if command -v flake8 >/dev/null 2>&1; then
      log_info "Running flake8"
      if flake8 . 2>"$RESULTS_DIR/flake8.log"; then
        log_info "✅ Code style passed"
      else
        log_warn "⚠️ Code style issues found"
        RESULTS["warnings"]=$((RESULTS["warnings"] + 1))
      fi
    fi
  fi
}

# Java CI
execute_java_ci() {
  log_info "Executing Java CI pipeline"
  
  if [[ -f "pom.xml" ]]; then
    log_info "Running Maven CI"
    
    # Maven compile
    if mvn compile -q 2>"$RESULTS_DIR/mvn-compile.log"; then
      log_info "✅ Maven compilation successful"
    else
      log_error "❌ Maven compilation failed"
      RESULTS["status"]="failure"
    fi
    
    # Maven test
    if mvn test -q 2>"$RESULTS_DIR/mvn-test.log"; then
      log_info "✅ Maven tests passed"
    else
      log_warn "⚠️ Maven tests failed"
      RESULTS["warnings"]=$((RESULTS["warnings"] + 1))
    fi
    
  elif [[ -f "build.gradle" ]]; then
    log_info "Running Gradle CI"
    
    # Gradle build
    if ./gradlew build --quiet 2>"$RESULTS_DIR/gradle-build.log"; then
      log_info "✅ Gradle build successful"
    else
      log_error "❌ Gradle build failed"
      RESULTS["status"]="failure"
    fi
  else
    log_warn "No Java build configuration found"
  fi
}

# C# CI
execute_csharp_ci() {
  log_info "Executing C# CI pipeline"
  
  if command -v dotnet >/dev/null 2>&1; then
    # Restore
    log_info "Restoring NuGet packages"
    if dotnet restore 2>"$RESULTS_DIR/dotnet-restore.log"; then
      log_info "✅ Package restore successful"
    else
      log_warn "⚠️ Package restore failed"
      RESULTS["warnings"]=$((RESULTS["warnings"] + 1))
    fi
    
    # Build
    log_info "Building .NET project"
    if dotnet build --no-restore 2>"$RESULTS_DIR/dotnet-build.log"; then
      log_info "✅ Build successful"
    else
      log_error "❌ Build failed"
      RESULTS["status"]="failure"
    fi
    
    # Test
    log_info "Running .NET tests"
    if dotnet test --no-build --verbosity normal 2>"$RESULTS_DIR/dotnet-test.log"; then
      log_info "✅ Tests passed"
    else
      log_warn "⚠️ Tests failed"
      RESULTS["warnings"]=$((RESULTS["warnings"] + 1))
    fi
  else
    log_warn ".NET CLI not found"
  fi
}

# Ruby CI
execute_ruby_ci() {
  log_info "Executing Ruby CI pipeline"
  
  if [[ -f "Gemfile" ]]; then
    # Install gems
    log_info "Installing Ruby gems"
    if bundle install --deployment 2>"$RESULTS_DIR/bundle-install.log"; then
      log_info "✅ Gems installed successfully"
    else
      log_warn "⚠️ Failed to install gems"
      RESULTS["warnings"]=$((RESULTS["warnings"] + 1))
    fi
    
    # Run tests
    if command -v rake >/dev/null 2>&1 && [[ -f "Rakefile" ]]; then
      log_info "Running Rake tests"
      if rake test 2>"$RESULTS_DIR/rake-test.log"; then
        log_info "✅ Tests passed"
      else
        log_warn "⚠️ Tests failed"
        RESULTS["warnings"]=$((RESULTS["warnings"] + 1))
      fi
    fi
  else
    log_warn "No Gemfile found"
  fi
}

# Main orchestration function
enterprise_ci_main() {
  local start_time=$(date +%s)
  
  log_info "🚀 Starting Enterprise CI Orchestrator v1.0.0"
  log_info "📊 Mode: $MODE | Language: $LANGUAGE"
  
  # Load configuration
  load_config
  
  # Execute language-specific CI
  execute_language_ci
  
  # Execute security scanning
  if [[ "$SECURITY_SCAN" == "true" ]]; then
    source "$SCRIPT_DIR/security.sh"
    execute_security_scan
  fi
  
  # Execute governance checks
  if [[ "$GOVERNANCE_CHECKS" == "true" ]]; then
    source "$SCRIPT_DIR/governance.sh"
    execute_governance_checks
  fi
  
  # Generate compliance reports
  if [[ "$COMPLIANCE_REPORT" == "true" ]]; then
    source "$SCRIPT_DIR/compliance.sh"
    generate_compliance_reports
  fi
  
  # Calculate execution time
  local end_time=$(date +%s)
  RESULTS["execution-time"]=$((end_time - start_time))
  
  # Set outputs
  echo "status=${RESULTS["status"]}" >> $GITHUB_OUTPUT
  echo "security-score=${RESULTS["security-score"]}" >> $GITHUB_OUTPUT
  echo "governance-score=${RESULTS["governance-score"]}" >> $GITHUB_OUTPUT
  echo "critical-issues=${RESULTS["critical-issues"]}" >> $GITHUB_OUTPUT
  echo "warnings=${RESULTS["warnings"]}" >> $GITHUB_OUTPUT
  echo "execution-time=${RESULTS["execution-time"]}" >> $GITHUB_OUTPUT
  
  # Final status
  log_group "📋 Pipeline Summary"
  log_info "Status: ${RESULTS["status"]}"
  log_info "Security Score: ${RESULTS["security-score"]}/100"
  log_info "Governance Score: ${RESULTS["governance-score"]}/100"
  log_info "Critical Issues: ${RESULTS["critical-issues"]}"
  log_info "Warnings: ${RESULTS["warnings"]}"
  log_info "Execution Time: ${RESULTS["execution-time"]}s"
  log_endgroup
  
  # Exit with appropriate code
  if [[ "${RESULTS["status"]}" == "failure" ]]; then
    exit 1
  fi
}

# Execute main function if script is run directly
if [[ "${BASH_SOURCE[0]}" == "${0}" ]]; then
  enterprise_ci_main
fi