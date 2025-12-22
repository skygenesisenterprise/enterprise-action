package types

import "time"

// OperationMode defines the operation mode
type OperationMode string

const (
	ModeStrict  OperationMode = "strict"
	ModeRelaxed OperationMode = "relaxed"
)

// ModuleType defines the type of module
type ModuleType string

const (
	SecurityModule   ModuleType = "security"
	GovernanceModule ModuleType = "governance"
	ComplianceModule ModuleType = "compliance"
)

// Status defines execution status
type Status string

const (
	StatusSuccess Status = "success"
	StatusFailure Status = "failure"
	StatusWarning Status = "warning"
)

// Language defines supported programming languages
type Language string

const (
	LanguageAuto       Language = "auto"
	LanguageGo         Language = "go"
	LanguageJavaScript Language = "javascript"
	LanguageTypeScript Language = "typescript"
	LanguagePython     Language = "python"
	LanguageJava       Language = "java"
	LanguageCSharp     Language = "csharp"
	LanguageRuby       Language = "ruby"
	LanguageGeneric    Language = "generic"
)

// Severity defines vulnerability severity
type Severity string

const (
	SeverityCritical Severity = "critical"
	SeverityHigh     Severity = "high"
	SeverityMedium   Severity = "medium"
	SeverityLow      Severity = "low"
	SeverityInfo     Severity = "info"
)

// ModuleResult represents the result of a module execution
type ModuleResult struct {
	Module   string         `json:"module"`
	Status   Status         `json:"status"`
	Metrics  map[string]any `json:"metrics"`
	Issues   []Issue        `json:"issues,omitempty"`
	Duration time.Duration  `json:"duration"`
	Error    string         `json:"error,omitempty"`
}

// Issue represents a security or governance issue
type Issue struct {
	Type        string   `json:"type"`
	Severity    Severity `json:"severity"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	File        string   `json:"file,omitempty"`
	Line        int      `json:"line,omitempty"`
	Rule        string   `json:"rule,omitempty"`
}

// PipelineResult represents the overall pipeline result
type PipelineResult struct {
	Status          Status                   `json:"status"`
	Modules         map[string]*ModuleResult `json:"modules"`
	SecurityScore   int                      `json:"security_score"`
	GovernanceScore int                      `json:"governance_score"`
	CriticalIssues  int                      `json:"critical_issues"`
	Warnings        int                      `json:"warnings"`
	Duration        time.Duration            `json:"duration"`
	Reports         map[string]string        `json:"reports"`
}

// GitHubContext represents GitHub Actions context
type GitHubContext struct {
	Workspace        string            `json:"workspace"`
	Repository       string            `json:"repository"`
	Owner            string            `json:"owner"`
	Ref              string            `json:"ref"`
	Sha              string            `json:"sha"`
	Branch           string            `json:"branch"`
	EventName        string            `json:"event_name"`
	Workflow         string            `json:"workflow"`
	Job              string            `json:"job"`
	RunID            string            `json:"run_id"`
	RunNumber        string            `json:"run_number"`
	Actor            string            `json:"actor"`
	DetectedLanguage Language          `json:"detected_language"`
	Environment      map[string]string `json:"environment"`
	Secrets          map[string]string `json:"secrets,omitempty"`
}
