package interfaces

import (
	"context"

	"github.com/skygenesisenterprise/enterprise-action/pkg/types"
)

// Module defines the interface for all CI modules
type Module interface {
	Name() string
	Type() types.ModuleType
	Init(ctx context.Context, config any) error
	Validate(config any) error
	Execute(ctx context.Context, ghContext *types.GitHubContext) (*types.ModuleResult, error)
	Cleanup(ctx context.Context) error
	Dependencies() []string
}

// Engine defines the interface for the orchestration engine
type Engine interface {
	RegisterModule(module Module) error
	LoadConfiguration(ctx context.Context, configPath string) (any, error)
	CreateContext(ctx context.Context) (*types.GitHubContext, error)
	ExecutePipeline(ctx context.Context, config any, ghContext *types.GitHubContext) (*types.PipelineResult, error)
}

// Logger defines the logging interface
type Logger interface {
	Info(message string, fields ...map[string]any)
	Warn(message string, fields ...map[string]any)
	Error(message string, err error, fields ...map[string]any)
	Debug(message string, fields ...map[string]any)
	Group(title string)
	EndGroup()
	Annotation(level, message, file string, line int, title string)
	SetOutput(name, value string)
	AddMask(secret string)
	StopCommands(token string)
	ContinueCommands(token string)
	SaveState(name, value string)
	GetEnvironmentVariable(name string) string
}

// VulnerabilityScanner defines the interface for vulnerability scanning
type VulnerabilityScanner interface {
	ScanDependencies(ctx context.Context, language types.Language, workspace string) (*VulnerabilityResult, error)
}

// SecretDetector defines the interface for secret detection
type SecretDetector interface {
	ScanSecrets(ctx context.Context, workspace string) (*SecretResult, error)
}

// PolicyValidator defines the interface for policy validation
type PolicyValidator interface {
	ValidateBranch(branch string, policies []string) *PolicyResult
	ValidateCommit(message string, policies []string) *PolicyResult
	ValidateVersion(version string, requireSemver bool) *PolicyResult
}

// ReportGenerator defines the interface for report generation
type ReportGenerator interface {
	GenerateJSON(result *types.PipelineResult) ([]byte, error)
	GenerateSARIF(result *types.PipelineResult) ([]byte, error)
	GenerateSummary(result *types.PipelineResult) (string, error)
}

// VulnerabilityResult represents vulnerability scan results
type VulnerabilityResult struct {
	Total           int             `json:"total"`
	Critical        int             `json:"critical"`
	High            int             `json:"high"`
	Medium          int             `json:"medium"`
	Low             int             `json:"low"`
	Info            int             `json:"info"`
	Vulnerabilities []Vulnerability `json:"vulnerabilities"`
}

// Vulnerability represents a single vulnerability
type Vulnerability struct {
	ID          string         `json:"id"`
	Title       string         `json:"title"`
	Description string         `json:"description"`
	Severity    types.Severity `json:"severity"`
	Package     string         `json:"package"`
	Version     string         `json:"version"`
	FixedIn     string         `json:"fixed_in,omitempty"`
	CVE         string         `json:"cve,omitempty"`
	URL         string         `json:"url,omitempty"`
}

// SecretResult represents secret scan results
type SecretResult struct {
	Total    int      `json:"total"`
	Critical int      `json:"critical"`
	High     int      `json:"high"`
	Medium   int      `json:"medium"`
	Low      int      `json:"low"`
	Secrets  []Secret `json:"secrets"`
}

// Secret represents a detected secret
type Secret struct {
	Type        string         `json:"type"`
	Title       string         `json:"title"`
	Description string         `json:"description"`
	Severity    types.Severity `json:"severity"`
	File        string         `json:"file"`
	Line        int            `json:"line"`
	Content     string         `json:"content,omitempty"`
	Rule        string         `json:"rule"`
}

// PolicyResult represents policy validation results
type PolicyResult struct {
	Valid      bool        `json:"valid"`
	Violations []Violation `json:"violations,omitempty"`
}

// Violation represents a policy violation
type Violation struct {
	Type        string `json:"type"`
	Title       string `json:"title"`
	Description string `json:"description"`
	File        string `json:"file,omitempty"`
	Line        int    `json:"line,omitempty"`
	Rule        string `json:"rule"`
}

// PagesDeployer defines the interface for GitHub Pages deployment
type PagesDeployer interface {
	Deploy(ctx context.Context, ghContext *types.GitHubContext, config any) (*PagesResult, error)
}

// ReleaseDeployer defines the interface for GitHub Release deployment
type ReleaseDeployer interface {
	Deploy(ctx context.Context, ghContext *types.GitHubContext, config any) (*ReleaseResult, error)
}

// EnvironmentManager defines the interface for GitHub Environment management
type EnvironmentManager interface {
	Manage(ctx context.Context, ghContext *types.GitHubContext, config any) (*EnvironmentResult, error)
}

// PagesResult represents GitHub Pages deployment result
type PagesResult struct {
	Deployed bool   `json:"deployed"`
	URL      string `json:"url"`
}

// ReleaseResult represents GitHub Release deployment result
type ReleaseResult struct {
	Created bool   `json:"created"`
	URL     string `json:"url"`
}

// EnvironmentResult represents GitHub Environment deployment result
type EnvironmentResult struct {
	Deployed bool   `json:"deployed"`
	Name     string `json:"name"`
}
