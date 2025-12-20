# Security Configuration Guide

This guide covers security configuration options for Enterprise CI Orchestrator.

## Overview

Enterprise CI Orchestrator provides comprehensive security scanning capabilities including:
- Dependency vulnerability scanning
- Secret detection
- Security policy enforcement
- SARIF report generation

## Security Configuration

### Basic Security Setup

```yaml
# .enterprise-ci.yml
security:
  enabled: true
  secret_scan: true
  fail_on_critical: true
```

### Advanced Security Configuration

```yaml
security:
  enabled: true
  secret_scan: true
  fail_on_critical: true
  
  tools:
    go:
      govulncheck: true
      go_list_fallback: true
    
    javascript:
      npm_audit: true
      yarn_audit: true
    
    python:
      safety: true
      pip_audit: true
    
    java:
      owasp_dependency_check: false
      maven_dependency_plugin: true
      gradle_dependencies: true
  
  secret_patterns:
    - "password\\s*=\\s*['\"][^'\"]+['\"]"
    - "api[_-]?key\\s*=\\s*['\"][^'\"]{20,}['\"]"
    - "ghp_[a-zA-Z0-9]{36}"
    - "xoxb-[0-9]{10,}-[0-9]{10,}-[a-zA-Z0-9]{24}"
```

## Language-Specific Security Tools

### Go Security Tools

- **govulncheck**: Official Go vulnerability database scanner
- **go list**: Fallback dependency analysis
- **Configuration**:
  ```yaml
  security:
    tools:
      go:
        govulncheck: true
        go_list_fallback: true
  ```

### JavaScript/TypeScript Security Tools

- **npm audit**: Node.js vulnerability scanner
- **yarn audit**: Yarn package vulnerability scanner
- **Configuration**:
  ```yaml
  security:
    tools:
      javascript:
        npm_audit: true
        yarn_audit: true
  ```

### Python Security Tools

- **safety**: Python package vulnerability scanner
- **pip-audit**: Official pip vulnerability scanner
- **Configuration**:
  ```yaml
  security:
    tools:
      python:
        safety: true
        pip_audit: true
  ```

### Java Security Tools

- **OWASP Dependency-Check**: Comprehensive vulnerability scanner
- **Maven Dependency Plugin**: Maven dependency analysis
- **Gradle Dependencies**: Gradle dependency analysis
- **Configuration**:
  ```yaml
  security:
    tools:
      java:
        owasp_dependency_check: false  # Requires installation
        maven_dependency_plugin: true
        gradle_dependencies: true
  ```

## Secret Detection

### Default Secret Patterns

The action includes default patterns for common secrets:
- API keys
- Passwords
- Tokens
- AWS credentials
- GitHub personal access tokens
- Slack tokens

### Custom Secret Patterns

Add custom secret patterns:

```yaml
security:
  secret_patterns:
    - "custom_api_key\\s*=\\s*['\"][^'\"]{20,}['\"]"
    - "database_url\\s*=\\s*['\"][^'\"]+['\"]"
    - "private_key\\s*=\\s*['\"][A-Za-z0-9+/=]{50,}['\"]"
```

### Secret Detection Best Practices

1. **Use environment variables** for secrets
2. **Never commit secrets** to repository
3. **Rotate exposed secrets** immediately
4. **Use secret scanning** in all environments

## Security Scoring

### Score Calculation

Security score is calculated as:
- **Start**: 100 points
- **Critical vulnerabilities**: -20 points each
- **High vulnerabilities**: -10 points each
- **Medium vulnerabilities**: -3 points each
- **Low vulnerabilities**: -1 point each
- **Secrets detected**: -15 points each

### Score Thresholds

Configure minimum security scores:

```yaml
compliance:
  thresholds:
    min_security_score: 80  # Fail if score < 80
```

## SARIF Reports

### SARIF Integration

The action generates SARIF reports that integrate with:
- GitHub Security tab
- GitHub Advanced Security
- Third-party security tools

### SARIF Configuration

```yaml
compliance:
  reports: true
  formats:
    - "sarif"
    - "json"
    - "summary"
```

## Security Best Practices

### 1. Enable All Security Scans

```yaml
security:
  enabled: true
  secret_scan: true
  fail_on_critical: true
```

### 2. Use Strict Mode

```yaml
mode: strict
```

### 3. Set Appropriate Thresholds

```yaml
compliance:
  thresholds:
    min_security_score: 90
    max_critical_issues: 0
```

### 4. Regular Updates

- Keep security tools updated
- Review vulnerability reports regularly
- Update dependencies promptly

### 5. Monitor Trends

- Track security scores over time
- Monitor vulnerability trends
- Address recurring issues

## Troubleshooting

### Common Security Issues

#### "govulncheck not found"
Install govulncheck:
```bash
go install golang.org/x/vuln/cmd/govulncheck@latest
```

#### "npm audit failed"
Check npm configuration and update package-lock.json.

#### "safety scan failed"
Install safety:
```bash
pip install safety
```

### Debug Security Scans

Enable debug mode:
```yaml
advanced:
  debug:
    enabled: true
    verbose: true
```

## Integration Examples

### GitHub Security Integration

```yaml
- name: Enterprise CI Security
  uses: sky-genesis-enterprise/enterprise-action@v1
  with:
    mode: strict
    security-scan: true
    secret-scan: true
    fail-on-critical: true
  permissions:
    contents: read
    security-events: write
```

### Security-Only Pipeline

```yaml
name: Security Scan
on: [push, pull_request]

jobs:
  security:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      
      - name: Security Scan
        uses: sky-genesis-enterprise/enterprise-action@v1
        with:
          mode: strict
          security-scan: true
          secret-scan: true
          governance-checks: false
          compliance-report: true
```

## Compliance Standards

Enterprise CI Orchestrator helps with compliance to:
- **SOC 2**: Security monitoring and vulnerability management
- **ISO 27001**: Information security management
- **PCI DSS**: Payment card industry security standards
- **GDPR**: Data protection and privacy

## Additional Resources

- [OWASP Top 10](https://owasp.org/www-project-top-ten/)
- [GitHub Security Documentation](https://docs.github.com/en/code-security)
- [NIST Cybersecurity Framework](https://www.nist.gov/cyberframework)