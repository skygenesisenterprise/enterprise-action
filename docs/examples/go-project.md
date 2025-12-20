# Basic Go Project Example

This example shows how to configure Enterprise CI Orchestrator for a basic Go project.

## Repository Structure

```
my-go-project/
├── .enterprise-ci.yml
├── go.mod
├── go.sum
├── main.go
├── internal/
│   └── app/
│       └── app.go
├── pkg/
│   └── utils/
│       └── utils.go
├── README.md
├── LICENSE
└── .gitignore
```

## Configuration

### .enterprise-ci.yml

```yaml
# Enterprise CI Configuration for Go Project
mode: strict
language: go

# Security Configuration
security:
  enabled: true
  secret_scan: true
  fail_on_critical: true
  
  tools:
    go:
      govulncheck: true
      go_list_fallback: true

# Governance Configuration
governance:
  enabled: true
  
  branch_policies:
    allowed_patterns:
      - "main"
      - "develop"
      - "feature/.*"
      - "hotfix/.*"
      - "release/.*"
  
  commit_policies:
    allowed_patterns:
      - "^(feat|fix|docs|style|refactor|test|chore)(\\(.+\\))?: .+"
      - "^Merge .+"
  
  version_policies:
    require_semver: true
    allow_prerelease: true
  
  repository_policies:
    required_files:
      - "LICENSE"
      - "README.md"
      - ".gitignore"

# Go-Specific Configuration
go:
  build:
    command: "build"
    output_dir: "bin"
    flags: ["-v", "-race"]
  
  test:
    command: "test"
    flags: ["-v", "-race", "-cover"]
    coverage_threshold: 80
  
  lint:
    go_vet: true
    gofmt_check: true
    golint: false

# Compliance Configuration
compliance:
  reports: true
  export_artifacts: true
  
  thresholds:
    min_security_score: 85
    min_governance_score: 90
    max_critical_issues: 0
    max_warnings: 5
```

## GitHub Workflow

### .github/workflows/ci.yml

```yaml
name: CI

on:
  push:
    branches: [ main, develop ]
  pull_request:
    branches: [ main, develop ]

jobs:
  enterprise-ci:
    runs-on: ubuntu-latest
    
    steps:
      - name: Checkout code
        uses: actions/checkout@v4
      
      - name: Setup Go
        uses: actions/setup-go@v4
        with:
          go-version: '1.21'
      
      - name: Run Enterprise CI
        uses: sky-genesis-enterprise/enterprise-action@v1
        with:
          mode: strict
          language: go
          security-scan: true
          governance-checks: true
          compliance-report: true
        permissions:
          contents: read
          security-events: write
          pull-requests: write
```

## Example Files

### go.mod

```go
module github.com/username/my-go-project

go 1.21

require (
    github.com/stretchr/testify v1.8.4
)
```

### main.go

```go
package main

import (
    "fmt"
    "log"
    
    "github.com/username/my-go-project/internal/app"
)

func main() {
    application := app.New()
    
    if err := application.Run(); err != nil {
        log.Fatalf("Application failed: %v", err)
    }
    
    fmt.Println("Application started successfully")
}
```

### internal/app/app.go

```go
package app

import (
    "fmt"
)

type App struct {
    // Add application fields here
}

func New() *App {
    return &App{}
}

func (a *App) Run() error {
    fmt.Println("Running application...")
    // Add application logic here
    return nil
}
```

### pkg/utils/utils.go

```go
package utils

import "strings"

// ToUpper converts string to uppercase
func ToUpper(s string) string {
    return strings.ToUpper(s)
}

// IsValid checks if string is valid
func IsValid(s string) bool {
    return len(s) > 0
}
```

### pkg/utils/utils_test.go

```go
package utils

import (
    "testing"
)

func TestToUpper(t *testing.T) {
    tests := []struct {
        input    string
        expected string
    }{
        {"hello", "HELLO"},
        {"World", "WORLD"},
        {"", ""},
    }
    
    for _, test := range tests {
        result := ToUpper(test.input)
        if result != test.expected {
            t.Errorf("ToUpper(%q) = %q; expected %q", test.input, result, test.expected)
        }
    }
}

func TestIsValid(t *testing.T) {
    tests := []struct {
        input    string
        expected bool
    }{
        {"hello", true},
        {"", false},
        {"a", true},
    }
    
    for _, test := range tests {
        result := IsValid(test.input)
        if result != test.expected {
            t.Errorf("IsValid(%q) = %v; expected %v", test.input, result, test.expected)
        }
    }
}
```

## Usage Examples

### Valid Commits

✅ Good commit messages:
```
feat(app): add application initialization
fix(utils): resolve string validation issue
test(utils): add comprehensive unit tests
docs(readme): update installation instructions
```

### Valid Branch Names

✅ Good branch names:
```
feature/user-authentication
hotfix/memory-leak-fix
release/v1.2.0
develop
```

### Version Updates

✅ Good version updates:
```bash
# Update go.mod version
go mod edit -module=github.com/username/my-go-project@v1.2.3

# Or update manually in go.mod
module github.com/username/my-go-project/v1.2.3
```

## Expected Results

When you run this configuration, Enterprise CI Orchestrator will:

### Security Checks
- Scan Go dependencies for vulnerabilities using govulncheck
- Detect any secrets in the codebase
- Generate SARIF report for GitHub Security

### Governance Checks
- Validate branch naming patterns
- Check commit message format
- Verify semantic versioning
- Ensure required files are present

### Go-Specific Checks
- Run `go build` with race detection
- Execute tests with coverage
- Run `go vet` for static analysis
- Check code formatting with gofmt

### Compliance Reports
- Generate JSON compliance report
- Create SARIF security report
- Export artifacts for audit trail

## Troubleshooting

### Common Issues

#### "govulncheck not found"
Install govulncheck:
```bash
go install golang.org/x/vuln/cmd/govulncheck@latest
```

#### "Test coverage below threshold"
Add more tests or adjust coverage threshold in configuration.

#### "gofmt check failed"
Run gofmt on your code:
```bash
gofmt -w .
```

#### "Branch name not allowed"
Rename your branch to match allowed patterns.

### Debug Mode

Enable debug logging:
```yaml
advanced:
  debug:
    enabled: true
    verbose: true
```

## Best Practices

1. **Keep go.mod updated**: Regularly run `go mod tidy`
2. **Write comprehensive tests**: Aim for high test coverage
3. **Use conventional commits**: Follow the commit message format
4. **Version properly**: Use semantic versioning
5. **Document your code**: Maintain good documentation

## Integration with Other Tools

This configuration works well with:
- **GitHub Dependabot**: For automated dependency updates
- **CodeQL**: For additional code analysis
- **SonarCloud**: For code quality metrics
- **Codecov**: For coverage reporting

## Next Steps

- Add more comprehensive test coverage
- Integrate with additional security tools
- Set up automated releases
- Add performance benchmarking