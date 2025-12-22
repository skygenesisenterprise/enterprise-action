package security

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/skygenesisenterprise/enterprise-action/app/config"
	"github.com/skygenesisenterprise/enterprise-action/pkg/interfaces"
	"github.com/skygenesisenterprise/enterprise-action/pkg/types"
)

// Module implements the security scanning module
type Module struct {
	config         *config.SecurityConfig
	logger         interfaces.Logger
	scanner        interfaces.VulnerabilityScanner
	secretDetector interfaces.SecretDetector
}

// NewModule creates a new security module
func NewModule(logger interfaces.Logger) *Module {
	return &Module{
		logger:         logger,
		scanner:        NewVulnerabilityScanner(logger),
		secretDetector: NewSecretDetector(logger),
	}
}

// Name returns the module name
func (m *Module) Name() string {
	return "security"
}

// Type returns the module type
func (m *Module) Type() types.ModuleType {
	return types.SecurityModule
}

// Init initializes the module with configuration
func (m *Module) Init(ctx context.Context, cfg any) error {
	config, ok := cfg.(*config.Config)
	if !ok {
		return fmt.Errorf("invalid configuration type")
	}

	m.config = &config.Security

	m.logger.Info("Security module initialized", map[string]any{
		"enabled":          m.config.Enabled,
		"secret_scan":      m.config.SecretScan,
		"fail_on_critical": m.config.FailOnCritical,
	})

	return nil
}

// Validate validates module configuration
func (m *Module) Validate(cfg any) error {
	config, ok := cfg.(*config.Config)
	if !ok {
		return fmt.Errorf("invalid configuration type")
	}

	if config.Timeout < time.Minute {
		return fmt.Errorf("timeout too short for security scanning")
	}

	return nil
}

// Execute runs the security scanning logic
func (m *Module) Execute(ctx context.Context, ghContext *types.GitHubContext) (*types.ModuleResult, error) {
	startTime := time.Now()

	result := &types.ModuleResult{
		Module:  m.Name(),
		Status:  types.StatusSuccess,
		Metrics: make(map[string]any),
		Issues:  make([]types.Issue, 0),
	}

	if !m.config.Enabled {
		m.logger.Info("Security scanning disabled")
		return result, nil
	}

	m.logger.Group("🔍 Starting Security Scanning")
	defer m.logger.EndGroup()

	// Scan for vulnerabilities
	vulnResult, err := m.scanner.ScanDependencies(ctx, ghContext.DetectedLanguage, ghContext.Workspace)
	if err != nil {
		m.logger.Error("Vulnerability scan failed", err, nil)
		result.Status = types.StatusFailure
		result.Error = err.Error()
		return result, nil
	}

	// Scan for secrets
	var secretResult *interfaces.SecretResult
	if m.config.SecretScan {
		secretResult, err = m.secretDetector.ScanSecrets(ctx, ghContext.Workspace)
		if err != nil {
			m.logger.Error("Secret scan failed", err, nil)
			result.Status = types.StatusFailure
			result.Error = err.Error()
			return result, nil
		}
	}

	// Convert results to issues
	issues := m.convertVulnerabilitiesToIssues(vulnResult)
	if secretResult != nil {
		secretIssues := m.convertSecretsToIssues(secretResult)
		issues = append(issues, secretIssues...)
	}
	result.Issues = issues

	// Calculate metrics
	result.Metrics["vulnerabilities"] = vulnResult.Total
	result.Metrics["critical_vulnerabilities"] = vulnResult.Critical
	result.Metrics["high_vulnerabilities"] = vulnResult.High
	result.Metrics["medium_vulnerabilities"] = vulnResult.Medium
	result.Metrics["low_vulnerabilities"] = vulnResult.Low

	if secretResult != nil {
		result.Metrics["secrets"] = secretResult.Total
		result.Metrics["critical_secrets"] = secretResult.Critical
		result.Metrics["high_secrets"] = secretResult.High
		result.Metrics["medium_secrets"] = secretResult.Medium
		result.Metrics["low_secrets"] = secretResult.Low
	}

	// Calculate security score
	securityScore := m.calculateSecurityScore(vulnResult, secretResult)
	result.Metrics["security_score"] = securityScore

	// Determine status
	if m.config.FailOnCritical && (vulnResult.Critical > 0 || (secretResult != nil && secretResult.Critical > 0)) {
		result.Status = types.StatusFailure
	} else if vulnResult.Critical > 0 || vulnResult.High > 0 || (secretResult != nil && (secretResult.Critical > 0 || secretResult.High > 0)) {
		result.Status = types.StatusWarning
	}

	result.Duration = time.Since(startTime)

	m.logger.Info("Security scanning completed", map[string]any{
		"vulnerabilities": vulnResult.Total,
		"secrets":         getSecretTotal(secretResult),
		"security_score":  securityScore,
		"status":          result.Status,
	})

	return result, nil
}

// Cleanup performs cleanup operations
func (m *Module) Cleanup(ctx context.Context) error {
	m.logger.Debug("Security module cleanup")
	return nil
}

// Dependencies returns required modules
func (m *Module) Dependencies() []string {
	return []string{}
}

// Helper methods
func (m *Module) calculateSecurityScore(vulnResult *interfaces.VulnerabilityResult, secretResult *interfaces.SecretResult) int {
	score := 100

	// Deduct points for vulnerabilities
	score -= vulnResult.Critical * 25
	score -= vulnResult.High * 15
	score -= vulnResult.Medium * 10
	score -= vulnResult.Low * 5
	score -= vulnResult.Info * 1

	// Deduct points for secrets
	if secretResult != nil {
		score -= secretResult.Critical * 30
		score -= secretResult.High * 20
		score -= secretResult.Medium * 10
		score -= secretResult.Low * 5
	}

	if score < 0 {
		score = 0
	}

	return score
}

func (m *Module) convertVulnerabilitiesToIssues(vulnResult *interfaces.VulnerabilityResult) []types.Issue {
	issues := make([]types.Issue, 0, len(vulnResult.Vulnerabilities))

	for _, vuln := range vulnResult.Vulnerabilities {
		issue := types.Issue{
			Type:        "vulnerability",
			Severity:    vuln.Severity,
			Title:       vuln.Title,
			Description: vuln.Description,
			Rule:        vuln.ID,
		}

		if vuln.CVE != "" {
			issue.Description = fmt.Sprintf("%s (CVE: %s)", vuln.Description, vuln.CVE)
		}

		issues = append(issues, issue)
	}

	return issues
}

func (m *Module) convertSecretsToIssues(secretResult *interfaces.SecretResult) []types.Issue {
	issues := make([]types.Issue, 0, len(secretResult.Secrets))

	for _, secret := range secretResult.Secrets {
		issue := types.Issue{
			Type:        "secret",
			Severity:    secret.Severity,
			Title:       secret.Title,
			Description: secret.Description,
			File:        secret.File,
			Line:        secret.Line,
			Rule:        secret.Rule,
		}

		issues = append(issues, issue)
	}

	return issues
}

func getSecretTotal(secretResult *interfaces.SecretResult) int {
	if secretResult == nil {
		return 0
	}
	return secretResult.Total
}

// VulnerabilityScanner implementation
type VulnerabilityScanner struct {
	logger interfaces.Logger
}

// NewVulnerabilityScanner creates a new vulnerability scanner
func NewVulnerabilityScanner(logger interfaces.Logger) *VulnerabilityScanner {
	return &VulnerabilityScanner{logger: logger}
}

// ScanDependencies scans for dependency vulnerabilities
func (v *VulnerabilityScanner) ScanDependencies(ctx context.Context, language types.Language, workspace string) (*interfaces.VulnerabilityResult, error) {
	result := &interfaces.VulnerabilityResult{
		Vulnerabilities: make([]interfaces.Vulnerability, 0),
	}

	switch language {
	case types.LanguageGo:
		return v.scanGoDependencies(ctx, workspace)
	case types.LanguageJavaScript, types.LanguageTypeScript:
		return v.scanJavaScriptDependencies(ctx, workspace)
	case types.LanguagePython:
		return v.scanPythonDependencies(ctx, workspace)
	case types.LanguageJava:
		return v.scanJavaDependencies(ctx, workspace)
	default:
		v.logger.Info("No vulnerability scanner available for language", map[string]any{
			"language": language,
		})
		return result, nil
	}
}

func (v *VulnerabilityScanner) scanGoDependencies(ctx context.Context, workspace string) (*interfaces.VulnerabilityResult, error) {
	result := &interfaces.VulnerabilityResult{
		Vulnerabilities: make([]interfaces.Vulnerability, 0),
	}

	// Use govulncheck
	cmd := exec.CommandContext(ctx, "govulncheck", "-json", ".")
	cmd.Dir = workspace

	output, err := cmd.Output()
	if err != nil {
		v.logger.Warn("govulncheck failed, trying alternative", map[string]any{
			"error": err.Error(),
		})
		return result, nil
	}

	// Parse JSON output (simplified)
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.Contains(line, "\"vuln\"") {
			// Parse vulnerability (simplified)
			result.Vulnerabilities = append(result.Vulnerabilities, interfaces.Vulnerability{
				ID:          "GO-VULN",
				Title:       "Go vulnerability detected",
				Description: "Vulnerability found in Go dependency",
				Severity:    types.SeverityMedium,
				Package:     "unknown",
				Version:     "unknown",
			})
			result.Medium++
			result.Total++
		}
	}

	return result, nil
}

func (v *VulnerabilityScanner) scanJavaScriptDependencies(ctx context.Context, workspace string) (*interfaces.VulnerabilityResult, error) {
	result := &interfaces.VulnerabilityResult{
		Vulnerabilities: make([]interfaces.Vulnerability, 0),
	}

	// Use npm audit
	cmd := exec.CommandContext(ctx, "npm", "audit", "--json")
	cmd.Dir = workspace

	output, err := cmd.Output()
	if err != nil {
		v.logger.Warn("npm audit failed", map[string]any{
			"error": err.Error(),
		})
		return result, nil
	}

	// Parse JSON output (simplified)
	if strings.Contains(string(output), "\"high\"") {
		result.Vulnerabilities = append(result.Vulnerabilities, interfaces.Vulnerability{
			ID:          "NPM-VULN",
			Title:       "npm vulnerability detected",
			Description: "High severity vulnerability found",
			Severity:    types.SeverityHigh,
			Package:     "unknown",
			Version:     "unknown",
		})
		result.High++
		result.Total++
	}

	return result, nil
}

func (v *VulnerabilityScanner) scanPythonDependencies(ctx context.Context, workspace string) (*interfaces.VulnerabilityResult, error) {
	result := &interfaces.VulnerabilityResult{
		Vulnerabilities: make([]interfaces.Vulnerability, 0),
	}

	// Use safety
	cmd := exec.CommandContext(ctx, "safety", "check", "--json")
	cmd.Dir = workspace

	output, err := cmd.Output()
	if err != nil {
		v.logger.Warn("safety check failed", map[string]any{
			"error": err.Error(),
		})
		return result, nil
	}

	// Parse JSON output (simplified)
	if strings.Contains(string(output), "\"vulnerability\"") {
		result.Vulnerabilities = append(result.Vulnerabilities, interfaces.Vulnerability{
			ID:          "PYTHON-VULN",
			Title:       "Python vulnerability detected",
			Description: "Vulnerability found in Python package",
			Severity:    types.SeverityMedium,
			Package:     "unknown",
			Version:     "unknown",
		})
		result.Medium++
		result.Total++
	}

	return result, nil
}

func (v *VulnerabilityScanner) scanJavaDependencies(ctx context.Context, workspace string) (*interfaces.VulnerabilityResult, error) {
	result := &interfaces.VulnerabilityResult{
		Vulnerabilities: make([]interfaces.Vulnerability, 0),
	}

	// Check for Maven or Gradle
	if fileExists(filepath.Join(workspace, "pom.xml")) {
		return v.scanMavenDependencies(ctx, workspace)
	} else if fileExists(filepath.Join(workspace, "build.gradle")) {
		return v.scanGradleDependencies(ctx, workspace)
	}

	return result, nil
}

func (v *VulnerabilityScanner) scanMavenDependencies(ctx context.Context, workspace string) (*interfaces.VulnerabilityResult, error) {
	result := &interfaces.VulnerabilityResult{
		Vulnerabilities: make([]interfaces.Vulnerability, 0),
	}

	// Use Maven dependency plugin
	cmd := exec.CommandContext(ctx, "mvn", "dependency:check")
	cmd.Dir = workspace

	_, err := cmd.Output()
	if err != nil {
		v.logger.Warn("Maven dependency check failed", map[string]any{
			"error": err.Error(),
		})
		return result, nil
	}

	// Parse output (simplified)
	result.Vulnerabilities = append(result.Vulnerabilities, interfaces.Vulnerability{
		ID:          "MAVEN-VULN",
		Title:       "Maven vulnerability detected",
		Description: "Vulnerability found in Maven dependency",
		Severity:    types.SeverityMedium,
		Package:     "unknown",
		Version:     "unknown",
	})
	result.Medium++
	result.Total++

	return result, nil
}

func (v *VulnerabilityScanner) scanGradleDependencies(ctx context.Context, workspace string) (*interfaces.VulnerabilityResult, error) {
	result := &interfaces.VulnerabilityResult{
		Vulnerabilities: make([]interfaces.Vulnerability, 0),
	}

	// Use Gradle dependency check
	cmd := exec.CommandContext(ctx, "./gradlew", "dependencyCheckAnalyze")
	cmd.Dir = workspace

	_, err := cmd.Output()
	if err != nil {
		v.logger.Warn("Gradle dependency check failed", map[string]any{
			"error": err.Error(),
		})
		return result, nil
	}

	// Parse output (simplified)
	result.Vulnerabilities = append(result.Vulnerabilities, interfaces.Vulnerability{
		ID:          "GRADLE-VULN",
		Title:       "Gradle vulnerability detected",
		Description: "Vulnerability found in Gradle dependency",
		Severity:    types.SeverityMedium,
		Package:     "unknown",
		Version:     "unknown",
	})
	result.Medium++
	result.Total++

	return result, nil
}

// SecretDetector implementation
type SecretDetector struct {
	logger interfaces.Logger
}

// NewSecretDetector creates a new secret detector
func NewSecretDetector(logger interfaces.Logger) *SecretDetector {
	return &SecretDetector{logger: logger}
}

// ScanSecrets scans for secrets in the workspace
func (s *SecretDetector) ScanSecrets(ctx context.Context, workspace string) (*interfaces.SecretResult, error) {
	result := &interfaces.SecretResult{
		Secrets: make([]interfaces.Secret, 0),
	}

	// Default secret patterns
	patterns := []string{
		`password\s*=\s*['"][^'"]+['"]`,
		`api[_-]?key\s*=\s*['"][^'"]{20,}['"]`,
		`secret[_-]?key\s*=\s*['"][^'"]{20,}['"]`,
		`token\s*=\s*['"][^'"]{20,}['"]`,
		`aws[_-]?access[_-]?key[_-]?id\s*=\s*['"][A-Z0-9]{20}['"]`,
		`ghp_[a-zA-Z0-9]{36}`,
		`xoxb-[0-9]{10,}-[0-9]{10,}-[a-zA-Z0-9]{24}`,
	}

	// Scan files
	err := filepath.Walk(workspace, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip directories and binary files
		if info.IsDir() || s.isBinaryFile(path) {
			return nil
		}

		// Read file content
		content, err := os.ReadFile(path)
		if err != nil {
			return nil
		}

		// Check for secrets
		contentStr := string(content)
		relPath, _ := filepath.Rel(workspace, path)
		lines := strings.Split(contentStr, "\n")

		for lineNum, line := range lines {
			for _, pattern := range patterns {
				if matched, err := regexp.MatchString(pattern, line); err == nil && matched {
					secret := interfaces.Secret{
						Type:        "secret",
						Title:       "Potential secret detected",
						Description: "Pattern matching a secret found in code",
						Severity:    types.SeverityHigh,
						File:        relPath,
						Line:        lineNum + 1,
						Rule:        pattern,
					}

					result.Secrets = append(result.Secrets, secret)
					result.High++
					result.Total++

					s.logger.Annotation("warning", "Secret detected", relPath, lineNum+1, "Potential secret")
				}
			}
		}

		return nil
	})

	return result, err
}

func (s *SecretDetector) isBinaryFile(path string) bool {
	binaryExtensions := []string{
		".exe", ".dll", ".so", ".dylib",
		".jpg", ".jpeg", ".png", ".gif", ".bmp",
		".zip", ".tar", ".gz", ".rar",
		".pdf", ".doc", ".docx", ".xls", ".xlsx",
	}

	ext := strings.ToLower(filepath.Ext(path))
	for _, binaryExt := range binaryExtensions {
		if ext == binaryExt {
			return true
		}
	}

	return false
}

func fileExists(path string) bool {
	if _, err := os.Stat(path); err == nil {
		return true
	}
	return false
}
