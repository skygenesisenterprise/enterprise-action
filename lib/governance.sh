#!/bin/bash

# Enterprise CI Governance Module
# Author: Sky Genesis Enterprise
# Version: 1.0.0
# Description: Governance checks for branch naming, commit format, versioning

set -euo pipefail

# Governance results tracking
declare -A GOVERNANCE_RESULTS=(
  ["branch-violations"]=0
  ["commit-violations"]=0
  ["version-violations"]=0
  ["file-violations"]=0
  ["policy-violations"]=0
)

# Default governance policies
DEFAULT_BRANCH_PATTERNS=(
  "main"
  "master" 
  "develop"
  "feature/.*"
  "hotfix/.*"
  "release/.*"
  "bugfix/.*"
)

DEFAULT_COMMIT_PATTERNS=(
  "^(feat|fix|docs|style|refactor|test|chore)(\(.+\))?: .+"
  "^Merge .+"
  "^Revert .+"
)

DEFAULT_FILE_PATTERNS=(
  ".*\\.tmp$"
  ".*\\.log$"
  ".*~$"
  "^Thumbs\\.db$"
  "^\\.DS_Store$"
)

# Logging functions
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

# Branch naming validation
validate_branch_naming() {
  log_group "🌿 Validating Branch Naming"
  
  local current_branch="${GITHUB_REF_NAME:-$(git rev-parse --abbrev-ref HEAD 2>/dev/null || echo 'unknown')}"
  local violations=0
  
  log_info "Current branch: $current_branch"
  
  # Skip validation for main branches
  if [[ "$current_branch" =~ ^(main|master|develop)$ ]]; then
    log_info "✅ Main branch detected, skipping naming validation"
    GOVERNANCE_RESULTS["branch-violations"]=0
    log_endgroup
    return
  fi
  
  # Check against allowed patterns
  local pattern_matched=false
  for pattern in "${DEFAULT_BRANCH_PATTERNS[@]}"; do
    if [[ "$current_branch" =~ ^$pattern$ ]]; then
      pattern_matched=true
      log_info "✅ Branch name matches pattern: $pattern"
      break
    fi
  done
  
  if [[ "$pattern_matched" == "false" ]]; then
    log_error "❌ Branch name '$current_branch' does not match any allowed pattern"
    violations=1
    
    # Suggest corrections
    log_info "Allowed patterns:"
    for pattern in "${DEFAULT_BRANCH_PATTERNS[@]}"; do
      log_info "  - $pattern"
    done
  fi
  
  GOVERNANCE_RESULTS["branch-violations"]=$violations
  
  # Update global results
  if [[ $violations -gt 0 ]] && [[ "$MODE" == "strict" ]]; then
    RESULTS["status"]="failure"
  fi
  
  log_endgroup
}

# Commit message validation
validate_commit_messages() {
  log_group "📝 Validating Commit Messages"
  
  local violations=0
  local commit_range="${GITHUB_SHA:-HEAD}"
  
  # Get commits in the current push/PR
  if [[ -n "${GITHUB_BASE_REF:-}" ]]; then
    # PR context - compare with base branch
    commit_range="${GITHUB_BASE_REF}..HEAD"
  elif [[ -n "${GITHUB_EVENT_BEFORE:-}" ]] && [[ "$GITHUB_EVENT_BEFORE" != "0000000000000000000000000000000000000000" ]]; then
    # Push context - use event before
    commit_range="${GITHUB_EVENT_BEFORE}..HEAD"
  fi
  
  log_info "Analyzing commits in range: $commit_range"
  
  # Get commit messages (limit to last 20 for performance)
  local commits=()
  while IFS= read -r commit; do
    commits+=("$commit")
  done < <(git log --format="%s" "$commit_range" | head -20)
  
  if [[ ${#commits[@]} -eq 0 ]]; then
    log_info "No commits to validate"
    GOVERNANCE_RESULTS["commit-violations"]=0
    log_endgroup
    return
  fi
  
  log_info "Validating ${#commits[@]} commit messages"
  
  # Validate each commit
  for commit_msg in "${commits[@]}"; do
    local commit_valid=false
    
    # Skip merge commits and revert commits
    if [[ "$commit_msg" =~ ^(Merge|Revert) ]]; then
      log_info "✅ Special commit: $commit_msg"
      continue
    fi
    
    # Check against patterns
    for pattern in "${DEFAULT_COMMIT_PATTERNS[@]}"; do
      if [[ "$commit_msg" =~ $pattern ]]; then
        commit_valid=true
        log_info "✅ Valid commit: $commit_msg"
        break
      fi
    done
    
    if [[ "$commit_valid" == "false" ]]; then
      log_error "❌ Invalid commit format: $commit_msg"
      violations=$((violations + 1))
    fi
  done
  
  GOVERNANCE_RESULTS["commit-violations"]=$violations
  
  # Update global results
  if [[ $violations -gt 0 ]] && [[ "$MODE" == "strict" ]]; then
    RESULTS["status"]="failure"
  fi
  
  log_info "Commit validation completed: $violations violations"
  log_endgroup
}

# Version validation
validate_versioning() {
  log_group "🏷️ Validating Versioning"
  
  local violations=0
  
  # Check for version files
  local version_files=()
  [[ -f "package.json" ]] && version_files+=("package.json")
  [[ -f "Cargo.toml" ]] && version_files+=("Cargo.toml")
  [[ -f "pyproject.toml" ]] && version_files+=("pyproject.toml")
  [[ -f "pom.xml" ]] && version_files+=("pom.xml")
  [[ -f "build.gradle" ]] && version_files+=("build.gradle")
  [[ -f "VERSION" ]] && version_files+=("VERSION")
  
  if [[ ${#version_files[@]} -eq 0 ]]; then
    log_info "No version files found, skipping version validation"
    GOVERNANCE_RESULTS["version-violations"]=0
    log_endgroup
    return
  fi
  
  log_info "Checking version files: ${version_files[*]}"
  
  # Validate semantic versioning
  for version_file in "${version_files[@]}"; do
    case "$version_file" in
      "package.json")
        validate_package_json_version "$version_file" || violations=$((violations + 1))
        ;;
      "Cargo.toml")
        validate_cargo_toml_version "$version_file" || violations=$((violations + 1))
        ;;
      "pyproject.toml")
        validate_pyproject_toml_version "$version_file" || violations=$((violations + 1))
        ;;
      "VERSION")
        validate_plain_version_file "$version_file" || violations=$((violations + 1))
        ;;
      *)
        log_info "Skipping version validation for $version_file"
        ;;
    esac
  done
  
  GOVERNANCE_RESULTS["version-violations"]=$violations
  
  # Update global results
  if [[ $violations -gt 0 ]] && [[ "$MODE" == "strict" ]]; then
    RESULTS["status"]="failure"
  fi
  
  log_endgroup
}

# Validate package.json version
validate_package_json_version() {
  local file="$1"
  
  if ! command -v jq >/dev/null 2>&1; then
    log_warn "jq not available, skipping $file version validation"
    return 0
  fi
  
  local version=$(jq -r '.version // empty' "$file" 2>/dev/null)
  
  if [[ -z "$version" ]]; then
    log_error "❌ No version found in $file"
    return 1
  fi
  
  if validate_semver "$version"; then
    log_info "✅ Valid semantic version in $file: $version"
    return 0
  else
    log_error "❌ Invalid semantic version in $file: $version"
    return 1
  fi
}

# Validate Cargo.toml version
validate_cargo_toml_version() {
  local file="$1"
  
  local version=$(grep -E '^version\s*=' "$file" | cut -d'"' -f2 | head -1)
  
  if [[ -z "$version" ]]; then
    log_error "❌ No version found in $file"
    return 1
  fi
  
  if validate_semver "$version"; then
    log_info "✅ Valid semantic version in $file: $version"
    return 0
  else
    log_error "❌ Invalid semantic version in $file: $version"
    return 1
  fi
}

# Validate pyproject.toml version
validate_pyproject_toml_version() {
  local file="$1"
  
  local version=$(grep -E '^version\s*=' "$file" | cut -d'"' -f2 | head -1)
  
  if [[ -z "$version" ]]; then
    log_error "❌ No version found in $file"
    return 1
  fi
  
  if validate_semver "$version"; then
    log_info "✅ Valid semantic version in $file: $version"
    return 0
  else
    log_error "❌ Invalid semantic version in $file: $version"
    return 1
  fi
}

# Validate plain VERSION file
validate_plain_version_file() {
  local file="$1"
  
  local version=$(cat "$file" | tr -d '\n\r')
  
  if [[ -z "$version" ]]; then
    log_error "❌ Empty version file: $file"
    return 1
  fi
  
  if validate_semver "$version"; then
    log_info "✅ Valid semantic version in $file: $version"
    return 0
  else
    log_error "❌ Invalid semantic version in $file: $version"
    return 1
  fi
}

# Validate semantic versioning
validate_semver() {
  local version="$1"
  
  # Semantic version regex: X.Y.Z with optional pre-release and build metadata
  local semver_regex='^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?(\+[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?$'
  
  if [[ "$version" =~ $semver_regex ]]; then
    return 0
  else
    return 1
  fi
}

# File policy validation
validate_file_policies() {
  log_group "📁 Validating File Policies"
  
  local violations=0
  
  # Check for prohibited files
  log_info "Scanning for prohibited file patterns"
  
  for pattern in "${DEFAULT_FILE_PATTERNS[@]}"; do
    local found_files=()
    while IFS= read -r -d '' file; do
      found_files+=("$file")
    done < <(find . -type f -name "$pattern" -print0 2>/dev/null)
    
    if [[ ${#found_files[@]} -gt 0 ]]; then
      log_error "❌ Found prohibited files matching pattern '$pattern':"
      for file in "${found_files[@]}"; do
        log_error "  - $file"
      done
      violations=$((violations + ${#found_files[@]}))
    fi
  done
  
  # Check for required files based on language
  validate_required_files || violations=$((violations + 1))
  
  # Check file size limits
  validate_file_sizes || violations=$((violations + 1))
  
  GOVERNANCE_RESULTS["file-violations"]=$violations
  
  # Update global results
  if [[ $violations -gt 0 ]] && [[ "$MODE" == "strict" ]]; then
    RESULTS["status"]="failure"
  fi
  
  log_endgroup
}

# Validate required files
validate_required_files() {
  local violations=0
  
  case "$LANGUAGE" in
    "go")
      if [[ ! -f "go.mod" ]] && [[ ! -f "main.go" ]] && [[ ! -d "cmd" ]]; then
        log_warn "⚠️ No Go module or main file found"
        violations=1
      fi
      ;;
    "javascript"|"typescript")
      if [[ ! -f "package.json" ]]; then
        log_warn "⚠️ No package.json found"
        violations=1
      fi
      ;;
    "python")
      if [[ ! -f "requirements.txt" ]] && [[ ! -f "pyproject.toml" ]] && [[ ! -f "setup.py" ]]; then
        log_warn "⚠️ No Python dependency file found"
        violations=1
      fi
      ;;
    "java")
      if [[ ! -f "pom.xml" ]] && [[ ! -f "build.gradle" ]]; then
        log_warn "⚠️ No Java build file found"
        violations=1
      fi
      ;;
  esac
  
  return $violations
}

# Validate file sizes
validate_file_sizes() {
  local violations=0
  local max_size_mb=10
  
  log_info "Checking file sizes (max: ${max_size_mb}MB)"
  
  # Find files larger than size limit
  while IFS= read -r -d '' file; do
    local size_mb=$(du -m "$file" | cut -f1)
    if [[ $size_mb -gt $max_size_mb ]]; then
      log_warn "⚠️ Large file detected: $file (${size_mb}MB)"
      violations=1
    fi
  done < <(find . -type f -size +${max_size_mb}M -print0 2>/dev/null)
  
  return $violations
}

# Policy compliance validation
validate_policy_compliance() {
  log_group "📋 Validating Policy Compliance"
  
  local violations=0
  
  # Check for license file
  if [[ ! -f "LICENSE" ]] && [[ ! -f "LICENSE.md" ]] && [[ ! -f "COPYING" ]]; then
    log_warn "⚠️ No license file found"
    violations=$((violations + 1))
  else
    log_info "✅ License file found"
  fi
  
  # Check for README
  if [[ ! -f "README.md" ]] && [[ ! -f "README.rst" ]] && [[ ! -f "README.txt" ]]; then
    log_warn "⚠️ No README file found"
    violations=$((violations + 1))
  else
    log_info "✅ README file found"
  fi
  
  # Check for .gitignore
  if [[ ! -f ".gitignore" ]]; then
    log_warn "⚠️ No .gitignore file found"
    violations=$((violations + 1))
  else
    log_info "✅ .gitignore file found"
  fi
  
  # Check for security files
  if [[ -f ".github/workflows/"* ]]; then
    log_info "✅ GitHub workflows found"
  fi
  
  if [[ -f "SECURITY.md" ]]; then
    log_info "✅ Security documentation found"
  fi
  
  GOVERNANCE_RESULTS["policy-violations"]=$violations
  
  # Update global results
  if [[ $violations -gt 0 ]] && [[ "$MODE" == "strict" ]]; then
    RESULTS["status"]="failure"
  fi
  
  log_endgroup
}

# Calculate governance score
calculate_governance_score() {
  local total_violations=$((
    GOVERNANCE_RESULTS["branch-violations"] +
    GOVERNANCE_RESULTS["commit-violations"] +
    GOVERNANCE_RESULTS["version-violations"] +
    GOVERNANCE_RESULTS["file-violations"] +
    GOVERNANCE_RESULTS["policy-violations"]
  ))
  
  # Score calculation: start at 100, deduct points for violations
  local score=100
  
  # Deduct points for each type of violation
  score=$((score - (GOVERNANCE_RESULTS["branch-violations"] * 10)))
  score=$((score - (GOVERNANCE_RESULTS["commit-violations"] * 5)))
  score=$((score - (GOVERNANCE_RESULTS["version-violations"] * 8)))
  score=$((score - (GOVERNANCE_RESULTS["file-violations"] * 3)))
  score=$((score - (GOVERNANCE_RESULTS["policy-violations"] * 2)))
  
  # Ensure score doesn't go below 0
  [[ $score -lt 0 ]] && score=0
  
  RESULTS["governance-score"]=$score
  
  log_info "🏛️ Governance Score: $score/100"
  log_info "Violations: Branch=${GOVERNANCE_RESULTS["branch-violations"]}, Commit=${GOVERNANCE_RESULTS["commit-violations"]}, Version=${GOVERNANCE_RESULTS["version-violations"]}, File=${GOVERNANCE_RESULTS["file-violations"]}, Policy=${GOVERNANCE_RESULTS["policy-violations"]}"
}

# Main governance execution function
execute_governance_checks() {
  log_info "🏛️ Starting Governance Checks"
  
  # Reset governance results
  GOVERNANCE_RESULTS["branch-violations"]=0
  GOVERNANCE_RESULTS["commit-violations"]=0
  GOVERNANCE_RESULTS["version-violations"]=0
  GOVERNANCE_RESULTS["file-violations"]=0
  GOVERNANCE_RESULTS["policy-violations"]=0
  
  # Execute checks
  validate_branch_naming
  validate_commit_messages
  validate_versioning
  validate_file_policies
  validate_policy_compliance
  
  # Calculate final governance score
  calculate_governance_score
  
  log_info "✅ Governance checks completed"
}

# Execute main function if script is run directly
if [[ "${BASH_SOURCE[0]}" == "${0}" ]]; then
  execute_governance_checks
fi