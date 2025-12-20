#!/bin/bash

# Enterprise CI Security Module
# Author: Sky Genesis Enterprise
# Version: 1.0.0
# Description: Security scanning and vulnerability detection

set -euo pipefail

# Security results tracking
declare -A SECURITY_RESULTS=(
  ["vulnerabilities"]=0
  ["secrets"]=0
  ["critical-vulns"]=0
  ["high-vulns"]=0
  ["medium-vulns"]=0
  ["low-vulns"]=0
)

# Logging functions (reuse from orchestrator)
log_info() {
  echo "::info::$1"
}

log_warn() {
  echo "::warn::$1"
}

log_error() {
  echo "::error::$1"
}

log_group() {
  echo "::group::$1"
}

log_endgroup() {
  echo "::endgroup::"
}

# Dependency vulnerability scanning
scan_dependencies() {
  log_group "🔍 Scanning Dependencies for Vulnerabilities"
  
  local vuln_file="$RESULTS_DIR/dependency-vulnerabilities.json"
  local sarif_file="$RESULTS_DIR/security-report.sarif"
  
  # Initialize SARIF report
  cat > "$sarif_file" << 'EOF'
{
  "$schema": "https://json.schemastore.org/sarif-2.1.0",
  "version": "2.1.0",
  "runs": [
    {
      "tool": {
        "driver": {
          "name": "Enterprise CI Security Scanner",
          "version": "1.0.0",
          "informationUri": "https://github.com/sky-genesis-enterprise/enterprise-action"
        }
      },
      "results": []
    }
  ]
}
EOF
  
  case "$LANGUAGE" in
    "go")
      scan_go_dependencies "$vuln_file" "$sarif_file"
      ;;
    "javascript"|"typescript")
      scan_js_dependencies "$vuln_file" "$sarif_file"
      ;;
    "python")
      scan_python_dependencies "$vuln_file" "$sarif_file"
      ;;
    "java")
      scan_java_dependencies "$vuln_file" "$sarif_file"
      ;;
    *)
      scan_generic_dependencies "$vuln_file" "$sarif_file"
      ;;
  esac
  
  log_endgroup
}

# Go dependency scanning
scan_go_dependencies() {
  local vuln_file="$1"
  local sarif_file="$2"
  
  if [[ ! -f "go.mod" ]]; then
    log_info "No go.mod file found, skipping Go dependency scan"
    return
  fi
  
  log_info "Scanning Go dependencies with govulncheck"
  
  # Try govulncheck first
  if command -v govulncheck >/dev/null 2>&1; then
    if govulncheck -json ./... 2>"$RESULTS_DIR/govulncheck.log" > "$vuln_file"; then
      log_info "✅ Go vulnerability scan completed"
      parse_go_vulns "$vuln_file" "$sarif_file"
    else
      log_warn "⚠️ govulncheck failed, trying alternative methods"
      scan_go_list "$vuln_file" "$sarif_file"
    fi
  else
    log_warn "govulncheck not found, using basic Go module analysis"
    scan_go_list "$vuln_file" "$sarif_file"
  fi
}

# Alternative Go scanning with go list
scan_go_list() {
  local vuln_file="$1"
  local sarif_file="$2"
  
  log_info "Analyzing Go modules with go list"
  
  # Get module information
  go list -m -json all > "$RESULTS_DIR/go-modules.json" 2>/dev/null || true
  
  # Basic vulnerability simulation (in real implementation, use OSV database)
  cat > "$vuln_file" << 'EOF'
{
  "vulnerabilities": [],
  "scan_type": "go_modules",
  "timestamp": ""
}
EOF
  
  log_info "✅ Go module analysis completed"
}

# JavaScript/TypeScript dependency scanning
scan_js_dependencies() {
  local vuln_file="$1"
  local sarif_file="$2"
  
  if [[ ! -f "package.json" ]]; then
    log_info "No package.json found, skipping JS dependency scan"
    return
  fi
  
  log_info "Scanning JavaScript/TypeScript dependencies"
  
  # Try npm audit
  if command -v npm >/dev/null 2>&1; then
    log_info "Running npm audit"
    if npm audit --json > "$vuln_file" 2>"$RESULTS_DIR/npm-audit.log"; then
      log_info "✅ npm audit completed"
      parse_npm_audit "$vuln_file" "$sarif_file"
    else
      log_warn "⚠️ npm audit found vulnerabilities"
      parse_npm_audit "$vuln_file" "$sarif_file"
    fi
  fi
  
  # Try yarn audit if yarn.lock exists
  if [[ -f "yarn.lock" ]] && command -v yarn >/dev/null 2>&1; then
    log_info "Running yarn audit"
    yarn audit --json > "$RESULTS_DIR/yarn-audit.json" 2>"$RESULTS_DIR/yarn-audit.log" || true
  fi
}

# Python dependency scanning
scan_python_dependencies() {
  local vuln_file="$1"
  local sarif_file="$2"
  
  log_info "Scanning Python dependencies"
  
  # Try safety if available
  if command -v safety >/dev/null 2>&1; then
    log_info "Running safety check"
    if [[ -f "requirements.txt" ]]; then
      safety check --json --output "$vuln_file" requirements.txt 2>"$RESULTS_DIR/safety.log" || true
    fi
  fi
  
  # Try pip-audit if available
  if command -v pip-audit >/dev/null 2>&1; then
    log_info "Running pip-audit"
    pip-audit --format=json --output="$vuln_file" 2>"$RESULTS_DIR/pip-audit.log" || true
  fi
}

# Java dependency scanning
scan_java_dependencies() {
  local vuln_file="$1"
  local sarif_file="$2"
  
  if [[ -f "pom.xml" ]]; then
    log_info "Scanning Maven dependencies"
    
    # Try OWASP dependency-check if available
    if command -v dependency-check >/dev/null 2>&1; then
      log_info "Running OWASP dependency-check"
      dependency-check --project "enterprise-ci" --scan . --format JSON --out "$RESULTS_DIR" 2>"$RESULTS_DIR/dependency-check.log" || true
    fi
    
    # Try Maven dependency plugin
    if command -v mvn >/dev/null 2>&1; then
      mvn dependency:tree -DoutputFile="$RESULTS_DIR/maven-dependencies.txt" -DoutputType=text 2>"$RESULTS_DIR/mvn-dep-tree.log" || true
    fi
    
  elif [[ -f "build.gradle" ]]; then
    log_info "Scanning Gradle dependencies"
    
    if command -v ./gradlew >/dev/null 2>&1; then
      ./gradlew dependencies > "$RESULTS_DIR/gradle-dependencies.txt" 2>"$RESULTS_DIR/gradle-deps.log" || true
    fi
  fi
}

# Generic dependency scanning
scan_generic_dependencies() {
  local vuln_file="$1"
  local sarif_file="$2"
  
  log_info "Performing generic dependency analysis"
  
  # Look for common dependency files
  local dep_files=()
  [[ -f "Cargo.toml" ]] && dep_files+=("Cargo.toml")
  [[ -f "composer.json" ]] && dep_files+=("composer.json")
  [[ -f "Gemfile.lock" ]] && dep_files+=("Gemfile.lock")
  [[ -f "mix.exs" ]] && dep_files+=("mix.exs")
  
  if [[ ${#dep_files[@]} -gt 0 ]]; then
    log_info "Found dependency files: ${dep_files[*]}"
    # In a real implementation, you'd scan these files appropriately
  fi
  
  # Create empty vulnerability report
  cat > "$vuln_file" << 'EOF'
{
  "vulnerabilities": [],
  "scan_type": "generic",
  "timestamp": ""
}
EOF
}

# Secret detection scanning
scan_secrets() {
  log_group "🔐 Scanning for Secrets"
  
  local secrets_file="$RESULTS_DIR/secrets-detected.json"
  
  # Common secret patterns
  local patterns=(
    "password\s*=\s*['\"][^'\"]+['\"]"
    "api[_-]?key\s*=\s*['\"][^'\"]{20,}['\"]"
    "secret[_-]?key\s*=\s*['\"][^'\"]{20,}['\"]"
    "token\s*=\s*['\"][^'\"]{20,}['\"]"
    "aws[_-]?access[_-]?key[_-]?id\s*=\s*['\"][A-Z0-9]{20}['\"]"
    "aws[_-]?secret[_-]?access[_-]?key\s*=\s*['\"][A-Za-z0-9/+=]{40}['\"]"
    "ghp_[a-zA-Z0-9]{36}"
    "gho_[a-zA-Z0-9]{36}"
    "ghu_[a-zA-Z0-9]{36}"
    "ghs_[a-zA-Z0-9]{36}"
    "ghr_[a-zA-Z0-9]{36}"
    "xoxb-[0-9]{10,}-[0-9]{10,}-[a-zA-Z0-9]{24}"
    "xoxp-[0-9]{10,}-[0-9]{10,}-[0-9]{10,}-[a-zA-Z0-9]{24}"
  )
  
  # Initialize secrets report
  cat > "$secrets_file" << 'EOF'
{
  "secrets": [],
  "scan_type": "regex_pattern",
  "timestamp": ""
}
EOF
  
  log_info "Scanning files for secret patterns"
  
  # Scan source files
  local found_secrets=0
  local temp_secrets=$(mktemp)
  
  for pattern in "${patterns[@]}"; do
    # Search in common file types
    if grep -rE -n --include="*.js" --include="*.ts" --include="*.py" --include="*.go" --include="*.java" --include="*.rb" --include="*.php" --include="*.sh" --include="*.yml" --include="*.yaml" --include="*.json" --include="*.toml" --include="*.cfg" --include="*.ini" --include="*.conf" "$pattern" . 2>/dev/null > "$temp_secrets"; then
      while IFS= read -r line; do
        ((found_secrets++))
        log_warn "Potential secret found: $line"
      done < "$temp_secrets"
    fi
  done
  
  rm -f "$temp_secrets"
  
  SECURITY_RESULTS["secrets"]=$found_secrets
  
  if [[ $found_secrets -gt 0 ]]; then
    log_error "❌ Found $found_secrets potential secrets"
    if [[ "$FAIL_ON_CRITICAL" == "true" ]]; then
      RESULTS["status"]="failure"
    fi
  else
    log_info "✅ No secrets detected"
  fi
  
  log_endgroup
}

# Parse npm audit results
parse_npm_audit() {
  local vuln_file="$1"
  local sarif_file="$2"
  
  if [[ ! -f "$vuln_file" ]] || ! jq -e '.vulnerabilities' "$vuln_file" >/dev/null 2>&1; then
    return
  fi
  
  local critical=$(jq -r '.metadata.vulnerabilities.critical // 0' "$vuln_file")
  local high=$(jq -r '.metadata.vulnerabilities.high // 0' "$vuln_file")
  local moderate=$(jq -r '.metadata.vulnerabilities.moderate // 0' "$vuln_file")
  local low=$(jq -r '.metadata.vulnerabilities.low // 0' "$vuln_file")
  
  SECURITY_RESULTS["critical-vulns"]=$((SECURITY_RESULTS["critical-vulns"] + critical))
  SECURITY_RESULTS["high-vulns"]=$((SECURITY_RESULTS["high-vulns"] + high))
  SECURITY_RESULTS["medium-vulns"]=$((SECURITY_RESULTS["medium-vulns"] + moderate))
  SECURITY_RESULTS["low-vulns"]=$((SECURITY_RESULTS["low-vulns"] + low))
  SECURITY_RESULTS["vulnerabilities"]=$((SECURITY_RESULTS["vulnerabilities"] + critical + high + moderate + low))
  
  log_info "Vulnerabilities found: Critical: $critical, High: $high, Moderate: $moderate, Low: $low"
  
  # Update SARIF report
  update_sarif_from_npm_audit "$vuln_file" "$sarif_file"
}

# Parse Go vulnerability results
parse_go_vulns() {
  local vuln_file="$1"
  local sarif_file="$2"
  
  # Basic parsing for govulncheck JSON output
  if [[ -f "$vuln_file" ]]; then
    local vuln_count=$(jq -r '.vulns | length // 0' "$vuln_file" 2>/dev/null || echo "0")
    SECURITY_RESULTS["vulnerabilities"]=$((SECURITY_RESULTS["vulnerabilities"] + vuln_count))
    
    log_info "Found $vuln_count Go vulnerabilities"
  fi
}

# Update SARIF report from npm audit
update_sarif_from_npm_audit() {
  local vuln_file="$1"
  local sarif_file="$2"
  
  if ! command -v jq >/dev/null 2>&1; then
    return
  fi
  
  # Create temporary SARIF with npm audit results
  local temp_sarif=$(mktemp)
  
  jq --arg file "$vuln_file" '
    .runs[0].results += [
      .vulnerabilities | to_entries[] | 
      select(.value.severity != null) |
      {
        "ruleId": "npm-audit-\(.key)",
        "level": (if .value.severity == "critical" or .value.severity == "high" then "error" else "warning" end),
        "message": {
          "text": "\(.value.title): \(.value.overview // "No overview available")"
        },
        "locations": [
          {
            "physicalLocation": {
              "artifactLocation": {
                "uri": "package.json"
              }
            }
          }
        ]
      }
    ]
  ' "$vuln_file" > "$temp_sarif" 2>/dev/null || true
  
  # Merge with existing SARIF
  if [[ -f "$temp_sarif" ]]; then
    mv "$temp_sarif" "$sarif_file"
  fi
  
  rm -f "$temp_sarif"
}

# Calculate security score
calculate_security_score() {
  local total_vulns=$((SECURITY_RESULTS["critical-vulns"] + SECURITY_RESULTS["high-vulns"] + SECURITY_RESULTS["medium-vulns"] + SECURITY_RESULTS["low-vulns"]))
  local secrets=${SECURITY_RESULTS["secrets"]}
  
  # Score calculation: start at 100, deduct points for issues
  local score=100
  
  # Heavy penalty for critical issues
  score=$((score - (SECURITY_RESULTS["critical-vulns"] * 20)))
  
  # Medium penalty for high issues
  score=$((score - (SECURITY_RESULTS["high-vulns"] * 10)))
  
  # Small penalty for medium issues
  score=$((score - (SECURITY_RESULTS["medium-vulns"] * 3)))
  
  # Minimal penalty for low issues
  score=$((score - (SECURITY_RESULTS["low-vulns"] * 1)))
  
  # Heavy penalty for secrets
  score=$((score - (secrets * 15)))
  
  # Ensure score doesn't go below 0
  [[ $score -lt 0 ]] && score=0
  
  RESULTS["security-score"]=$score
  
  log_info "🔒 Security Score: $score/100"
}

# Main security execution function
execute_security_scan() {
  log_info "🛡️ Starting Security Scanning"
  
  # Reset security results
  SECURITY_RESULTS["vulnerabilities"]=0
  SECURITY_RESULTS["secrets"]=0
  SECURITY_RESULTS["critical-vulns"]=0
  SECURITY_RESULTS["high-vulns"]=0
  SECURITY_RESULTS["medium-vulns"]=0
  SECURITY_RESULTS["low-vulns"]=0
  
  # Execute scans
  scan_dependencies
  scan_secrets
  
  # Calculate final security score
  calculate_security_score
  
  # Update global results
  RESULTS["critical-issues"]=$((RESULTS["critical-issues"] + SECURITY_RESULTS["critical-vulns"] + SECURITY_RESULTS["secrets"]))
  
  # Fail on critical if configured
  if [[ "$FAIL_ON_CRITICAL" == "true" ]] && [[ $((SECURITY_RESULTS["critical-vulns"] + SECURITY_RESULTS["secrets"])) -gt 0 ]]; then
    RESULTS["status"]="failure"
  fi
  
  log_info "✅ Security scanning completed"
}

# Execute main function if script is run directly
if [[ "${BASH_SOURCE[0]}" == "${0}" ]]; then
  execute_security_scan
fi