# Governance Configuration Guide

This guide covers governance configuration options for Enterprise CI Orchestrator.

## Overview

Enterprise CI Orchestrator provides comprehensive governance capabilities including:
- Branch naming policies
- Commit message standards
- Version compliance
- File policies
- Repository standards

## Governance Configuration

### Basic Governance Setup

```yaml
# .enterprise-ci.yml
governance:
  enabled: true
  branch_policies:
    allowed_patterns:
      - "main"
      - "feature/.*"
      - "hotfix/.*"
  commit_policies:
    allowed_patterns:
      - "^(feat|fix|docs|style|refactor|test|chore)(\\(.+\\))?: .+"
```

### Advanced Governance Configuration

```yaml
governance:
  enabled: true
  
  branch_policies:
    allowed_patterns:
      - "main"
      - "master"
      - "develop"
      - "feature/.*"
      - "hotfix/.*"
      - "release/.*"
      - "bugfix/.*"
    exempt_branches:
      - "main"
      - "master"
      - "develop"
  
  commit_policies:
    allowed_patterns:
      - "^(feat|fix|docs|style|refactor|test|chore)(\\(.+\\))?: .+"
      - "^Merge .+"
      - "^Revert .+"
    max_commits: 20
  
  version_policies:
    require_semver: true
    allow_prerelease: true
    version_files: []
  
  file_policies:
    prohibited_patterns:
      - ".*\\.tmp$"
      - ".*\\.log$"
      - ".*~$"
    max_file_size_mb: 10
    required_files:
      go: ["go.mod", "main.go"]
      javascript: ["package.json"]
      python: ["requirements.txt", "pyproject.toml"]
  
  repository_policies:
    required_files:
      - "LICENSE"
      - "README.md"
      - ".gitignore"
    recommended_files:
      - "SECURITY.md"
      - "CONTRIBUTING.md"
      - "CHANGELOG.md"
```

## Branch Naming Policies

### Allowed Patterns

Configure allowed branch patterns using regex:

```yaml
governance:
  branch_policies:
    allowed_patterns:
      - "main"                    # Exact match
      - "master"                  # Exact match
      - "develop"                 # Exact match
      - "feature/.*"              # Starts with "feature/"
      - "hotfix/.*"               # Starts with "hotfix/"
      - "release/.*"              # Starts with "release/"
      - "bugfix/.*"               # Starts with "bugfix/"
      - "epic/.*"                 # Starts with "epic/"
      - "team/.*/.*"              # Team branches
```

### Exempt Branches

Skip validation for certain branches:

```yaml
governance:
  branch_policies:
    exempt_branches:
      - "main"
      - "master"
      - "develop"
```

### Branch Naming Best Practices

1. **Use descriptive names**: `feature/user-authentication`
2. **Include ticket numbers**: `feature/PROJ-123-user-auth`
3. **Keep names concise**: Maximum 50 characters
4. **Use consistent patterns**: Establish team conventions

## Commit Message Policies

### Conventional Commits

Default pattern supports Conventional Commits:

```yaml
governance:
  commit_policies:
    allowed_patterns:
      - "^(feat|fix|docs|style|refactor|test|chore)(\\(.+\\))?: .+"
      - "^Merge .+"
      - "^Revert .+"
```

### Commit Types

- **feat**: New feature
- **fix**: Bug fix
- **docs**: Documentation changes
- **style**: Code style changes (formatting, etc.)
- **refactor**: Code refactoring
- **test**: Test additions or changes
- **chore**: Maintenance tasks

### Commit Examples

✅ Valid commits:
```
feat(auth): add JWT token validation
fix(api): resolve null pointer exception
docs(readme): update installation instructions
```

❌ Invalid commits:
```
added new feature
fix bug
update docs
```

### Custom Commit Patterns

Add custom commit patterns:

```yaml
governance:
  commit_policies:
    allowed_patterns:
      - "^(feat|fix|docs|style|refactor|test|chore)(\\(.+\\))?: .+"
      - "^Merge .+"
      - "^Revert .+"
      - "^(HOTFIX|EMERGENCY)(\\(.+\\))?: .+"  # Custom hotfix pattern
```

## Version Policies

### Semantic Versioning

Enforce semantic versioning:

```yaml
governance:
  version_policies:
    require_semver: true
    allow_prerelease: true
```

### Supported Version Files

- **Go**: `go.mod`
- **JavaScript/TypeScript**: `package.json`
- **Python**: `pyproject.toml`
- **Java**: `pom.xml`, `build.gradle`
- **C#**: `*.csproj`, `*.sln`
- **Plain**: `VERSION`

### Version Examples

✅ Valid versions:
- `1.0.0`
- `2.1.3`
- `1.0.0-alpha`
- `1.0.0-beta.1`
- `1.0.0+build.123`

❌ Invalid versions:
- `1.0`
- `v1.0.0`
- `1.0.0.0`
- `latest`

## File Policies

### Prohibited Files

Prevent certain file patterns:

```yaml
governance:
  file_policies:
    prohibited_patterns:
      - ".*\\.tmp$"        # Temporary files
      - ".*\\.log$"        # Log files
      - ".*~$"             # Backup files
      - "^Thumbs\\.db$"    # Windows thumbnail cache
      - "^\\.DS_Store$"    # macOS metadata
      - "^\\.#.*$"         # Emacs lock files
```

### File Size Limits

Set maximum file sizes:

```yaml
governance:
  file_policies:
    max_file_size_mb: 10
```

### Required Files by Language

```yaml
governance:
  file_policies:
    required_files:
      go: ["go.mod", "main.go"]
      javascript: ["package.json"]
      typescript: ["package.json", "tsconfig.json"]
      python: ["requirements.txt", "pyproject.toml"]
      java: ["pom.xml", "build.gradle"]
      csharp: ["*.csproj", "*.sln"]
      ruby: ["Gemfile"]
```

## Repository Policies

### Required Files

Ensure essential files are present:

```yaml
governance:
  repository_policies:
    required_files:
      - "LICENSE"
      - "README.md"
      - ".gitignore"
```

### Recommended Files

Suggest additional files:

```yaml
governance:
  repository_policies:
    recommended_files:
      - "SECURITY.md"
      - "CONTRIBUTING.md"
      - "CHANGELOG.md"
      - ".github/workflows/"
      - "CODE_OF_CONDUCT.md"
```

## Governance Scoring

### Score Calculation

Governance score is calculated as:
- **Start**: 100 points
- **Branch violations**: -10 points each
- **Commit violations**: -5 points each
- **Version violations**: -8 points each
- **File violations**: -3 points each
- **Policy violations**: -2 points each

### Score Thresholds

```yaml
compliance:
  thresholds:
    min_governance_score: 80
```

## Governance Best Practices

### 1. Start with Relaxed Mode

```yaml
mode: relaxed  # Warnings only, no failures
```

### 2. Gradually Increase Strictness

- Begin with essential policies only
- Add more policies over time
- Monitor team feedback

### 3. Provide Clear Documentation

- Document branch naming conventions
- Provide commit message examples
- Share version guidelines

### 4. Use Environment-Specific Policies

```yaml
environments:
  development:
    mode: relaxed
    governance:
      enabled: false
  
  production:
    mode: strict
    governance:
      enabled: true
```

## Integration Examples

### Strict Governance

```yaml
- name: Governance Check
  uses: sky-genesis-enterprise/enterprise-action@v1
  with:
    mode: strict
    security-scan: false
    governance-checks: true
    fail-on-critical: true
```

### Gradual Adoption

```yaml
- name: Basic Governance
  uses: sky-genesis-enterprise/enterprise-action@v1
  with:
    mode: relaxed
    governance-checks: true
    config-file: ".enterprise-ci-basic.yml"
```

## Troubleshooting

### Common Governance Issues

#### "Branch name not allowed"
Check branch naming patterns and update accordingly.

#### "Invalid commit format"
Review commit message and follow Conventional Commits.

#### "Version format invalid"
Update version to follow semantic versioning.

#### "Required file missing"
Add missing files or update configuration.

### Debug Governance Checks

Enable debug mode:
```yaml
advanced:
  debug:
    enabled: true
    verbose: true
```

## Compliance Standards

Enterprise CI Orchestrator helps with compliance to:
- **ISO 9001**: Quality management systems
- **CMMI**: Capability maturity model integration
- **ITIL**: IT service management
- **SOX**: Sarbanes-Oxley Act (for public companies)

## Additional Resources

- [Conventional Commits](https://www.conventionalcommits.org/)
- [Semantic Versioning](https://semver.org/)
- [Git Branching Model](https://nvie.com/posts/a-successful-git-branching-model/)
- [Repository Management Best Practices](https://docs.github.com/en/repositories)