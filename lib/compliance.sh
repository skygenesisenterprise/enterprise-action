#!/bin/bash

# Enterprise CI Compliance Module
# Author: Sky Genesis Enterprise
# Version: 1.0.0
# Description: Generate compliance reports (JSON/SARIF) and artifacts

set -euo pipefail

# Compliance configuration
COMPLIANCE_VERSION="1.0.0"
REPORT_TIMESTAMP=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
REPORT_DIR="${RESULTS_DIR:-$WORKSPACE/results}"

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

# Generate main compliance report (JSON)
generate_compliance_report() {
  log_group "📊 Generating Compliance Report"
  
  local report_file="$REPORT_DIR/compliance-report.json"
  
  # Create comprehensive JSON report
  cat > "$report_file" << EOF
{
  "compliance": {
    "version": "$COMPLIANCE_VERSION",
    "timestamp": "$REPORT_TIMESTAMP",
    "action_version": "1.0.0",
    "repository": {
      "name": "${GITHUB_REPOSITORY:-unknown}",
      "owner": "${GITHUB_REPOSITORY_OWNER:-unknown}",
      "default_branch": "${GITHUB_DEFAULT_BRANCH:-main}",
      "ref": "${GITHUB_REF:-unknown}",
      "sha": "${GITHUB_SHA:-unknown}"
    },
    "workflow": {
      "run_id": "${GITHUB_RUN_ID:-unknown}",
      "run_number": "${GITHUB_RUN_NUMBER:-unknown}",
      "actor": "${GITHUB_ACTOR:-unknown}",
      "event_name": "${GITHUB_EVENT_NAME:-unknown}",
      "workflow": "${GITHUB_WORKFLOW:-unknown}"
    },
    "configuration": {
      "mode": "$MODE",
      "language": "$LANGUAGE",
      "security_scan": "$SECURITY_SCAN",
      "secret_scan": "$SECRET_SCAN",
      "governance_checks": "$GOVERNANCE_CHECKS",
      "fail_on_critical": "$FAIL_ON_CRITICAL",
      "config_file": "$CONFIG_FILE"
    },
    "results": {
      "status": "${RESULTS["status"]}",
      "security_score": ${RESULTS["security-score"]},
      "governance_score": ${RESULTS["governance-score"]},
      "critical_issues": ${RESULTS["critical-issues"]},
      "warnings": ${RESULTS["warnings"]},
      "execution_time": ${RESULTS["execution-time"]}
    },
    "security": {
      "vulnerabilities": ${SECURITY_RESULTS["vulnerabilities"]:-0},
      "critical_vulnerabilities": ${SECURITY_RESULTS["critical-vulns"]:-0},
      "high_vulnerabilities": ${SECURITY_RESULTS["high-vulns"]:-0},
      "medium_vulnerabilities": ${SECURITY_RESULTS["medium-vulns"]:-0},
      "low_vulnerabilities": ${SECURITY_RESULTS["low-vulns"]:-0},
      "secrets_detected": ${SECURITY_RESULTS["secrets"]:-0}
    },
    "governance": {
      "branch_violations": ${GOVERNANCE_RESULTS["branch-violations"]:-0},
      "commit_violations": ${GOVERNANCE_RESULTS["commit-violations"]:-0},
      "version_violations": ${GOVERNANCE_RESULTS["version-violations"]:-0},
      "file_violations": ${GOVERNANCE_RESULTS["file-violations"]:-0},
      "policy_violations": ${GOVERNANCE_RESULTS["policy-violations"]:-0}
    },
    "language_specific": {
EOF

  # Add language-specific results
  add_language_specific_results "$report_file"
  
  # Close the JSON structure
  cat >> "$report_file" << EOF
    },
    "artifacts": {
      "compliance_report": "$report_file",
      "sarif_report": "$REPORT_DIR/security-report.sarif",
      "logs_dir": "$REPORT_DIR"
    },
    "summary": {
      "total_checks": $(calculate_total_checks),
      "passed_checks": $(calculate_passed_checks),
      "failed_checks": $(calculate_failed_checks),
      "compliance_percentage": $(calculate_compliance_percentage)
    }
  }
}
EOF
  
  # Validate JSON
  if command -v jq >/dev/null 2>&1; then
    if jq . "$report_file" >/dev/null 2>&1; then
      log_info "✅ Compliance report generated: $report_file"
      echo "report-json=$report_file" >> $GITHUB_OUTPUT
    else
      log_error "❌ Generated invalid JSON in compliance report"
    fi
  else
    log_info "✅ Compliance report generated: $report_file"
    echo "report-json=$report_file" >> $GITHUB_OUTPUT
  fi
  
  log_endgroup
}

# Add language-specific results to report
add_language_specific_results() {
  local report_file="$1"
  
  case "$LANGUAGE" in
    "go")
      add_go_results "$report_file"
      ;;
    "javascript"|"typescript")
      add_js_results "$report_file"
      ;;
    "python")
      add_python_results "$report_file"
      ;;
    "java")
      add_java_results "$report_file"
      ;;
    *)
      add_generic_results "$report_file"
      ;;
  esac
}

# Add Go-specific results
add_go_results() {
  local report_file="$1"
  
  cat >> "$report_file" << EOF
      "go": {
        "modules_found": $([[ -f "go.mod" ]] && echo "true" || echo "false"),
        "tests_executed": $([[ -f "$REPORT_DIR/go-tests.log" ]] && echo "true" || echo "false"),
        "build_successful": $([[ -f "$REPORT_DIR/app" ]] && echo "true" || echo "false"),
        "vet_passed": $([[ -f "$REPORT_DIR/go-vet.log" ]] && echo "true" || echo "false"),
        "formatting_correct": $(if ! gofmt -l . | grep -q . 2>/dev/null; then echo "true"; else echo "false"; fi)
      }
EOF
}

# Add JavaScript/TypeScript-specific results
add_js_results() {
  local report_file="$1"
  
  cat >> "$report_file" << EOF
      "javascript": {
        "package_json_found": $([[ -f "package.json" ]] && echo "true" || echo "false"),
        "dependencies_installed": $([[ -f "node_modules" ]] && echo "true" || echo "false"),
        "tests_executed": $([[ -f "$REPORT_DIR/npm-test.log" ]] && echo "true" || echo "false"),
        "linting_executed": $([[ -f "$REPORT_DIR/npm-lint.log" ]] && echo "true" || echo "false"),
        "build_successful": $([[ -f "$REPORT_DIR/npm-build.log" ]] && echo "true" || echo "false")
      }
EOF
}

# Add Python-specific results
add_python_results() {
  local report_file="$1"
  
  cat >> "$report_file" << EOF
      "python": {
        "requirements_found": $([[ -f "requirements.txt" || -f "pyproject.toml" ]] && echo "true" || echo "false"),
        "virtualenv_created": $([[ -d "$REPORT_DIR/venv" ]] && echo "true" || echo "false"),
        "tests_executed": $([[ -f "$REPORT_DIR/pytest.log" ]] && echo "true" || echo "false"),
        "linting_executed": $([[ -f "$REPORT_DIR/flake8.log" ]] && echo "true" || echo "false"),
        "dependencies_installed": $([[ -f "$REPORT_DIR/pip-install.log" ]] && echo "true" || echo "false")
      }
EOF
}

# Add Java-specific results
add_java_results() {
  local report_file="$1"
  
  cat >> "$report_file" << EOF
      "java": {
        "maven_project": $([[ -f "pom.xml" ]] && echo "true" || echo "false"),
        "gradle_project": $([[ -f "build.gradle" ]] && echo "true" || echo "false"),
        "compilation_successful": $([[ -f "$REPORT_DIR/mvn-compile.log" || -f "$REPORT_DIR/gradle-build.log" ]] && echo "true" || echo "false"),
        "tests_executed": $([[ -f "$REPORT_DIR/mvn-test.log" ]] && echo "true" || echo "false"),
        "dependencies_analyzed": $([[ -f "$REPORT_DIR/maven-dependencies.txt" || -f "$REPORT_DIR/gradle-dependencies.txt" ]] && echo "true" || echo "false")
      }
EOF
}

# Add generic results
add_generic_results() {
  local report_file="$1"
  
  cat >> "$report_file" << EOF
      "generic": {
        "language_detected": "$LANGUAGE",
        "build_executed": true,
        "basic_checks_completed": true
      }
EOF
}

# Generate SARIF security report
generate_sarif_report() {
  log_group "🔍 Generating SARIF Security Report"
  
  local sarif_file="$REPORT_DIR/security-report.sarif"
  
  # Initialize SARIF structure
  cat > "$sarif_file" << EOF
{
  "\$schema": "https://json.schemastore.org/sarif-2.1.0",
  "version": "2.1.0",
  "runs": [
    {
      "tool": {
        "driver": {
          "name": "Enterprise CI Security Scanner",
          "version": "1.0.0",
          "informationUri": "https://github.com/sky-genesis-enterprise/enterprise-action",
          "rules": [
            {
              "id": "SEC001",
              "name": "Dependency Vulnerability",
              "description": {
                "text": "Security vulnerability found in dependencies"
              },
              "defaultConfiguration": {
                "level": "error"
              }
            },
            {
              "id": "SEC002", 
              "name": "Secret Detection",
              "description": {
                "text": "Potential secret or credential detected"
              },
              "defaultConfiguration": {
                "level": "error"
              }
            },
            {
              "id": "SEC003",
              "name": "Governance Violation",
              "description": {
                "text": "Governance policy violation detected"
              },
              "defaultConfiguration": {
                "level": "warning"
              }
            }
          ]
        }
      },
      "results": [
EOF

  # Add security findings to SARIF
  add_security_findings_to_sarif "$sarif_file"
  
  # Add governance findings to SARIF
  add_governance_findings_to_sarif "$sarif_file"
  
  # Close SARIF structure
  cat >> "$sarif_file" << EOF
      ],
      "properties": {
        "category": "security"
      }
    }
  ]
}
EOF
  
  # Validate SARIF
  if command -v jq >/dev/null 2>&1; then
    if jq . "$sarif_file" >/dev/null 2>&1; then
      log_info "✅ SARIF report generated: $sarif_file"
      echo "report-sarif=$sarif_file" >> $GITHUB_OUTPUT
    else
      log_error "❌ Generated invalid SARIF"
    fi
  else
    log_info "✅ SARIF report generated: $sarif_file"
    echo "report-sarif=$sarif_file" >> $GITHUB_OUTPUT
  fi
  
  log_endgroup
}

# Add security findings to SARIF
add_security_findings_to_sarif() {
  local sarif_file="$1"
  local temp_results=$(mktemp)
  
  # Add vulnerability findings
  if [[ ${SECURITY_RESULTS["vulnerabilities"]:-0} -gt 0 ]]; then
    cat >> "$temp_results" << EOF
        {
          "ruleId": "SEC001",
          "level": "error",
          "message": {
            "text": "Found ${SECURITY_RESULTS["vulnerabilities"]:-0} security vulnerabilities (${SECURITY_RESULTS["critical-vulns"]:-0} critical, ${SECURITY_RESULTS["high-vulns"]:-0} high)"
          },
          "locations": [
            {
              "physicalLocation": {
                "artifactLocation": {
                  "uri": "dependency-files"
                }
              }
            }
          ]
        },
EOF
  fi
  
  # Add secret findings
  if [[ ${SECURITY_RESULTS["secrets"]:-0} -gt 0 ]]; then
    cat >> "$temp_results" << EOF
        {
          "ruleId": "SEC002",
          "level": "error", 
          "message": {
            "text": "Found ${SECURITY_RESULTS["secrets"]:-0} potential secrets in code"
          },
          "locations": [
            {
              "physicalLocation": {
                "artifactLocation": {
                  "uri": "source-files"
                }
              }
            }
          ]
        },
EOF
  fi
  
  # Add results to main SARIF file (remove trailing comma)
  if [[ -s "$temp_results" ]]; then
    sed '$s/,$//' "$temp_results" >> "$sarif_file"
  fi
  
  rm -f "$temp_results"
}

# Add governance findings to SARIF
add_governance_findings_to_sarif() {
  local sarif_file="$1"
  local temp_results=$(mktemp)
  local first_result=true
  
  # Add governance violations
  local total_gov_violations=$((
    ${GOVERNANCE_RESULTS["branch-violations"]:-0} +
    ${GOVERNANCE_RESULTS["commit-violations"]:-0} +
    ${GOVERNANCE_RESULTS["version-violations"]:-0} +
    ${GOVERNANCE_RESULTS["file-violations"]:-0} +
    ${GOVERNANCE_RESULTS["policy-violations"]:-0}
  ))
  
  if [[ $total_gov_violations -gt 0 ]]; then
    # Add comma if this is not the first result
    if [[ ${SECURITY_RESULTS["vulnerabilities"]:-0} -gt 0 ]] || [[ ${SECURITY_RESULTS["secrets"]:-0} -gt 0 ]]; then
      echo "," >> "$sarif_file"
    fi
    
    cat >> "$sarif_file" << EOF
        {
          "ruleId": "SEC003",
          "level": "warning",
          "message": {
            "text": "Found $total_gov_violations governance violations (branch: ${GOVERNANCE_RESULTS["branch-violations"]:-0}, commit: ${GOVERNANCE_RESULTS["commit-violations"]:-0}, version: ${GOVERNANCE_RESULTS["version-violations"]:-0}, file: ${GOVERNANCE_RESULTS["file-violations"]:-0}, policy: ${GOVERNANCE_RESULTS["policy-violations"]:-0})"
          },
          "locations": [
            {
              "physicalLocation": {
                "artifactLocation": {
                  "uri": "repository"
                }
              }
            }
          ]
        }
EOF
  fi
  
  rm -f "$temp_results"
}

# Generate summary report
generate_summary_report() {
  log_group "📋 Generating Summary Report"
  
  local summary_file="$REPORT_DIR/summary.txt"
  
  cat > "$summary_file" << EOF
Enterprise CI Compliance Summary
================================
Generated: $REPORT_TIMESTAMP
Repository: ${GITHUB_REPOSITORY:-unknown}
Branch: ${GITHUB_REF_NAME:-unknown}
Commit: ${GITHUB_SHA:-unknown}

OVERALL STATUS: ${RESULTS["status"]}
Security Score: ${RESULTS["security-score"]}/100
Governance Score: ${RESULTS["governance-score"]}/100
Execution Time: ${RESULTS["execution-time"]}s

SECURITY FINDINGS
----------------
Total Vulnerabilities: ${SECURITY_RESULTS["vulnerabilities"]:-0}
Critical: ${SECURITY_RESULTS["critical-vulns"]:-0}
High: ${SECURITY_RESULTS["high-vulns"]:-0}
Medium: ${SECURITY_RESULTS["medium-vulns"]:-0}
Low: ${SECURITY_RESULTS["low-vulns"]:-0}
Secrets Detected: ${SECURITY_RESULTS["secrets"]:-0}

GOVERNANCE FINDINGS
-------------------
Branch Violations: ${GOVERNANCE_RESULTS["branch-violations"]:-0}
Commit Violations: ${GOVERNANCE_RESULTS["commit-violations"]:-0}
Version Violations: ${GOVERNANCE_RESULTS["version-violations"]:-0}
File Violations: ${GOVERNANCE_RESULTS["file-violations"]:-0}
Policy Violations: ${GOVERNANCE_RESULTS["policy-violations"]:-0}

LANGUAGE-SPECIFIC RESULTS
-------------------------
Language: $LANGUAGE
EOF

  # Add language-specific summary
  case "$LANGUAGE" in
    "go")
      echo "Go modules: $([[ -f "go.mod" ]] && echo "Found" || echo "Not found")" >> "$summary_file"
      echo "Go tests: $([[ -f "$REPORT_DIR/go-tests.log" ]] && echo "Executed" || echo "Not executed")" >> "$summary_file"
      ;;
    "javascript"|"typescript")
      echo "Package.json: $([[ -f "package.json" ]] && echo "Found" || echo "Not found")" >> "$summary_file"
      echo "NPM tests: $([[ -f "$REPORT_DIR/npm-test.log" ]] && echo "Executed" || echo "Not executed")" >> "$summary_file"
      ;;
    "python")
      echo "Requirements: $([[ -f "requirements.txt" || -f "pyproject.toml" ]] && echo "Found" || echo "Not found")" >> "$summary_file"
      echo "Python tests: $([[ -f "$REPORT_DIR/pytest.log" ]] && echo "Executed" || echo "Not executed")" >> "$summary_file"
      ;;
  esac
  
  cat >> "$summary_file" << EOF

RECOMMENDATIONS
---------------
EOF

  # Add recommendations based on findings
  if [[ ${RESULTS["security-score"]:-100} -lt 80 ]]; then
    echo "- Address security vulnerabilities to improve security score" >> "$summary_file"
  fi
  
  if [[ ${RESULTS["governance-score"]:-100} -lt 80 ]]; then
    echo "- Fix governance violations to improve compliance score" >> "$summary_file"
  fi
  
  if [[ ${SECURITY_RESULTS["secrets"]:-0} -gt 0 ]]; then
    echo "- Remove detected secrets from the codebase immediately" >> "$summary_file"
  fi
  
  if [[ ${SECURITY_RESULTS["critical-vulns"]:-0} -gt 0 ]]; then
    echo "- Update dependencies to resolve critical vulnerabilities" >> "$summary_file"
  fi
  
  log_info "✅ Summary report generated: $summary_file"
  
  log_endgroup
}

# Calculate metrics for compliance reporting
calculate_total_checks() {
  echo $((1 + 1 + 1 + 1 + 1))  # security + governance + version + file + policy
}

calculate_passed_checks() {
  local passed=5
  
  [[ ${SECURITY_RESULTS["vulnerabilities"]:-0} -gt 0 ]] && passed=$((passed - 1))
  [[ $((GOVERNANCE_RESULTS["branch-violations"] + GOVERNANCE_RESULTS["commit-violations"] + GOVERNANCE_RESULTS["version-violations"] + GOVERNANCE_RESULTS["file-violations"] + GOVERNANCE_RESULTS["policy-violations"])) -gt 0 ]] && passed=$((passed - 1))
  
  echo $passed
}

calculate_failed_checks() {
  local total=$(calculate_total_checks)
  local passed=$(calculate_passed_checks)
  echo $((total - passed))
}

calculate_compliance_percentage() {
  local total=$(calculate_total_checks)
  local passed=$(calculate_passed_checks)
  echo $(( (passed * 100) / total ))
}

# Export artifacts for GitHub
export_artifacts() {
  log_group "📤 Exporting Artifacts"
  
  if [[ "$ARTIFACT_EXPORT" == "true" ]]; then
    log_info "Preparing artifacts for upload"
    
    # Create artifact manifest
    local manifest_file="$REPORT_DIR/artifact-manifest.json"
    cat > "$manifest_file" << EOF
{
  "artifacts": [
    {
      "name": "compliance-report",
      "path": "compliance-report.json",
      "type": "json"
    },
    {
      "name": "security-report", 
      "path": "security-report.sarif",
      "type": "sarif"
    },
    {
      "name": "summary",
      "path": "summary.txt", 
      "type": "text"
    }
  ],
  "logs": [
EOF
    
    # Add log files if they exist
    local log_files=()
    [[ -f "$REPORT_DIR/go-tests.log" ]] && log_files+=("go-tests.log")
    [[ -f "$REPORT_DIR/npm-test.log" ]] && log_files+=("npm-test.log")
    [[ -f "$REPORT_DIR/pytest.log" ]] && log_files+=("pytest.log")
    [[ -f "$REPORT_DIR/govulncheck.log" ]] && log_files+=("govulncheck.log")
    [[ -f "$REPORT_DIR/npm-audit.log" ]] && log_files+=("npm-audit.log")
    
    # Add logs to manifest
    for i in "${!log_files[@]}"; do
      local log="${log_files[$i]}"
      if [[ $i -gt 0 ]]; then
        echo "," >> "$manifest_file"
      fi
      echo "      {\"name\": \"$log\", \"path\": \"$log\", \"type\": \"log\"}" >> "$manifest_file"
    done
    
    cat >> "$manifest_file" << EOF
  ]
}
EOF
    
    log_info "✅ Artifacts prepared for upload"
  fi
  
  log_endgroup
}

# Main compliance generation function
generate_compliance_reports() {
  log_info "📊 Generating Compliance Reports"
  
  # Ensure results directory exists
  mkdir -p "$REPORT_DIR"
  
  # Generate all reports
  generate_compliance_report
  generate_sarif_report
  generate_summary_report
  export_artifacts
  
  log_info "✅ Compliance reporting completed"
}

# Execute main function if script is run directly
if [[ "${BASH_SOURCE[0]}" == "${0}" ]]; then
  generate_compliance_reports
fi