package governance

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

// Module implements governance checking module
type Module struct {
	config          *config.GovernanceConfig
	logger          interfaces.Logger
	policyValidator interfaces.PolicyValidator
}

// NewModule creates a new governance module
func NewModule(logger interfaces.Logger) *Module {
	return &Module{
		logger:          logger,
		policyValidator: NewPolicyValidator(logger),
	}
}

// Name returns module name
func (m *Module) Name() string {
	return "governance"
}

// Type returns module type
func (m *Module) Type() types.ModuleType {
	return types.GovernanceModule
}

// Init initializes the module with configuration
func (m *Module) Init(ctx context.Context, cfg any) error {
	config, ok := cfg.(*config.Config)
	if !ok {
		return fmt.Errorf("invalid configuration type")
	}

	m.config = &config.Governance

	m.logger.Info("Governance module initialized", map[string]any{
		"enabled": m.config.Enabled,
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
		return fmt.Errorf("timeout too short for governance checks")
	}

	return nil
}

// Execute runs governance checking logic
func (m *Module) Execute(ctx context.Context, ghContext *types.GitHubContext) (*types.ModuleResult, error) {
	startTime := time.Now()

	result := &types.ModuleResult{
		Module:  m.Name(),
		Status:  types.StatusSuccess,
		Metrics: make(map[string]any),
		Issues:  make([]types.Issue, 0),
	}

	if !m.config.Enabled {
		m.logger.Info("Governance checks disabled")
		return result, nil
	}

	m.logger.Group("🏛️ Starting Governance Checks")
	defer m.logger.EndGroup()

	// Validate branch naming
	branchViolations := m.validateBranch(ghContext.Branch)

	// Validate commit messages
	commitViolations := m.validateCommits(ghContext.Workspace)

	// Validate version files
	versionViolations := m.validateVersions(ghContext.Workspace)

	// Validate file policies
	fileViolations := m.validateFiles(ghContext.Workspace)

	// Combine all violations
	allViolations := append(branchViolations, commitViolations...)
	allViolations = append(allViolations, versionViolations...)
	allViolations = append(allViolations, fileViolations...)

	// Convert to issues
	for _, violation := range allViolations {
		issue := types.Issue{
			Type:        "governance",
			Severity:    types.SeverityMedium,
			Title:       violation.Title,
			Description: violation.Description,
			File:        violation.File,
			Line:        violation.Line,
			Rule:        violation.Rule,
		}
		result.Issues = append(result.Issues, issue)
	}

	// Calculate metrics
	result.Metrics["branch_violations"] = len(branchViolations)
	result.Metrics["commit_violations"] = len(commitViolations)
	result.Metrics["version_violations"] = len(versionViolations)
	result.Metrics["file_violations"] = len(fileViolations)
	result.Metrics["total_violations"] = len(allViolations)

	// Calculate governance score
	governanceScore := m.calculateGovernanceScore(allViolations)
	result.Metrics["governance_score"] = governanceScore

	// Determine status
	if len(allViolations) > 10 {
		result.Status = types.StatusFailure
	} else if len(allViolations) > 0 {
		result.Status = types.StatusWarning
	}

	result.Duration = time.Since(startTime)

	m.logger.Info("Governance checks completed", map[string]any{
		"branch_violations":  len(branchViolations),
		"commit_violations":  len(commitViolations),
		"version_violations": len(versionViolations),
		"file_violations":    len(fileViolations),
		"governance_score":   governanceScore,
		"status":             result.Status,
	})

	return result, nil
}

// Cleanup performs cleanup operations
func (m *Module) Cleanup(ctx context.Context) error {
	m.logger.Debug("Governance module cleanup")
	return nil
}

// Dependencies returns required modules
func (m *Module) Dependencies() []string {
	return []string{}
}

// Helper methods
func (m *Module) validateBranch(branch string) []interfaces.Violation {
	var violations []interfaces.Violation

	policies := m.config.BranchPolicies.AllowedPatterns
	if len(policies) == 0 {
		policies = []string{"main", "master", "develop", "feature/.*", "hotfix/.*", "release/.*"}
	}

	// Check if branch is exempt
	exempt := false
	for _, exemptBranch := range m.config.BranchPolicies.ExemptBranches {
		if branch == exemptBranch {
			exempt = true
			break
		}
	}

	if !exempt && !m.matchesPatterns(branch, policies) {
		violations = append(violations, interfaces.Violation{
			Type:        "branch",
			Title:       "Invalid branch name",
			Description: fmt.Sprintf("Branch '%s' does not match allowed patterns: %v", branch, policies),
			Rule:        "branch-naming-policy",
		})
	}

	return violations
}

func (m *Module) validateCommits(workspace string) []interfaces.Violation {
	var violations []interfaces.Violation

	policies := m.config.CommitPolicies.AllowedPatterns
	if len(policies) == 0 {
		policies = []string{"^(feat|fix|docs|style|refactor|test|chore)(\\(.+\\))?: .+", "^Merge .+", "^Revert .+"}
	}

	// Get recent commits
	maxCommits := m.config.CommitPolicies.MaxCommits
	if maxCommits <= 0 {
		maxCommits = 20
	}

	cmd := exec.Command("git", "log", "--format=%H %s", fmt.Sprintf("-%d", maxCommits))
	cmd.Dir = workspace
	output, err := cmd.Output()
	if err != nil {
		m.logger.Warn("Failed to get commit history", map[string]any{
			"error": err.Error(),
		})
		return violations
	}

	commits := strings.Split(string(output), "\n")
	for i := 0; i < len(commits)-1; i += 2 {
		if i+1 < len(commits) {
			commitMsg := commits[i+1]
			if !m.matchesPatterns(commitMsg, policies) {
				violations = append(violations, interfaces.Violation{
					Type:        "commit",
					Title:       "Invalid commit message",
					Description: fmt.Sprintf("Commit message '%s' does not match allowed patterns", commitMsg),
					Rule:        "commit-message-policy",
				})
			}
		}
	}

	return violations
}

func (m *Module) validateVersions(workspace string) []interfaces.Violation {
	var violations []interfaces.Violation

	versionFiles := m.config.VersionPolicies.VersionFiles
	if len(versionFiles) == 0 {
		versionFiles = []string{"VERSION", "version.txt", "package.json", "Cargo.toml"}
	}

	for _, versionFile := range versionFiles {
		fullPath := filepath.Join(workspace, versionFile)
		if exists, _ := m.fileExists(fullPath); exists {
			content, err := os.ReadFile(fullPath)
			if err != nil {
				continue
			}

			version := strings.TrimSpace(string(content))
			if m.config.VersionPolicies.RequireSemver && !m.isValidSemver(version) {
				violations = append(violations, interfaces.Violation{
					Type:        "version",
					Title:       "Invalid semantic version",
					Description: fmt.Sprintf("Version '%s' in file '%s' is not valid semantic version", version, versionFile),
					File:        versionFile,
					Rule:        "semantic-versioning-policy",
				})
			}
		}
	}

	return violations
}

func (m *Module) validateFiles(workspace string) []interfaces.Violation {
	var violations []interfaces.Violation

	// Check for prohibited files
	prohibitedPatterns := m.config.FilePolicies.ProhibitedPatterns
	if len(prohibitedPatterns) == 0 {
		prohibitedPatterns = []string{".*\\.tmp$", ".*\\.log$", ".*~$", "^Thumbs\\.db$", "^\\.DS_Store$"}
	}

	err := filepath.Walk(workspace, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}

		relPath, _ := filepath.Rel(workspace, path)

		// Check file size
		maxSize := m.config.FilePolicies.MaxFileSizeMB
		if maxSize <= 0 {
			maxSize = 10
		}
		if info.Size() > int64(maxSize*1024*1024) {
			violations = append(violations, interfaces.Violation{
				Type:        "file",
				Title:       "File too large",
				Description: fmt.Sprintf("File '%s' exceeds maximum size of %d MB", relPath, maxSize),
				File:        relPath,
				Rule:        "file-size-policy",
			})
		}

		// Check prohibited patterns
		for _, pattern := range prohibitedPatterns {
			if matched, _ := regexp.MatchString(pattern, filepath.Base(path)); matched {
				violations = append(violations, interfaces.Violation{
					Type:        "file",
					Title:       "Prohibited file type",
					Description: fmt.Sprintf("File '%s' matches prohibited pattern '%s'", relPath, pattern),
					File:        relPath,
					Rule:        "prohibited-files-policy",
				})
			}
		}

		return nil
	})

	return violations
}

func (m *Module) calculateGovernanceScore(violations []interfaces.Violation) int {
	score := 100

	// Deduct points for violations
	score -= len(violations) * 5

	if score < 0 {
		score = 0
	}

	return score
}

func (m *Module) matchesPatterns(text string, patterns []string) bool {
	for _, pattern := range patterns {
		if matched, _ := regexp.MatchString(pattern, text); matched {
			return true
		}
	}
	return false
}

func (m *Module) isValidSemver(version string) bool {
	// Simple semver validation
	semverPattern := `^v?(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(?:-((?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*)(?:\.(?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*))*))?(?:\+([0-9a-zA-Z-]+(?:\.[0-9a-zA-Z-]+)*))?$`
	matched, _ := regexp.MatchString(semverPattern, version)
	return matched
}

func (m *Module) fileExists(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

// PolicyValidator implementation
type PolicyValidator struct {
	logger interfaces.Logger
}

// NewPolicyValidator creates a new policy validator
func NewPolicyValidator(logger interfaces.Logger) *PolicyValidator {
	return &PolicyValidator{logger: logger}
}

// ValidateBranch validates branch name against policies
func (p *PolicyValidator) ValidateBranch(branch string, policies []string) *interfaces.PolicyResult {
	result := &interfaces.PolicyResult{
		Valid:      true,
		Violations: make([]interfaces.Violation, 0),
	}

	for _, pattern := range policies {
		if matched, _ := regexp.MatchString(pattern, branch); matched {
			return result
		}
	}

	result.Valid = false
	result.Violations = append(result.Violations, interfaces.Violation{
		Type:        "branch",
		Title:       "Branch policy violation",
		Description: fmt.Sprintf("Branch '%s' does not match allowed patterns", branch),
		Rule:        "branch-naming-policy",
	})

	return result
}

// ValidateCommit validates commit message against policies
func (p *PolicyValidator) ValidateCommit(message string, policies []string) *interfaces.PolicyResult {
	result := &interfaces.PolicyResult{
		Valid:      true,
		Violations: make([]interfaces.Violation, 0),
	}

	for _, pattern := range policies {
		if matched, _ := regexp.MatchString(pattern, message); matched {
			return result
		}
	}

	result.Valid = false
	result.Violations = append(result.Violations, interfaces.Violation{
		Type:        "commit",
		Title:       "Commit policy violation",
		Description: fmt.Sprintf("Commit message '%s' does not match allowed patterns", message),
		Rule:        "commit-message-policy",
	})

	return result
}

// ValidateVersion validates version format
func (p *PolicyValidator) ValidateVersion(version string, requireSemver bool) *interfaces.PolicyResult {
	result := &interfaces.PolicyResult{
		Valid:      true,
		Violations: make([]interfaces.Violation, 0),
	}

	if requireSemver {
		semverPattern := `^v?(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(?:-((?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*)(?:\.(?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*))*))?(?:\+([0-9a-zA-Z-]+(?:\.[0-9a-zA-Z-]+)*))?$`
		if matched, _ := regexp.MatchString(semverPattern, version); !matched {
			result.Valid = false
			result.Violations = append(result.Violations, interfaces.Violation{
				Type:        "version",
				Title:       "Semantic version policy violation",
				Description: fmt.Sprintf("Version '%s' is not valid semantic version", version),
				Rule:        "semantic-versioning-policy",
			})
		}
	}

	return result
}
