package config

import (
	"fmt"
	"time"

	"github.com/skygenesisenterprise/enterprise-action/pkg/types"
	"gopkg.in/yaml.v3"
)

// Config represents the main configuration structure
type Config struct {
	// Global settings
	Mode     types.OperationMode `yaml:"mode" validate:"required,oneof=strict relaxed"`
	Language types.Language      `yaml:"language" validate:"required,oneof=auto go javascript typescript python java csharp ruby generic"`
	Timeout  time.Duration       `yaml:"timeout" validate:"min=1m,max=120m"`

	// Module configurations
	Security   SecurityConfig   `yaml:"security"`
	Governance GovernanceConfig `yaml:"governance"`
	Compliance ComplianceConfig `yaml:"compliance"`

	// Language-specific settings
	Go         *GoConfig         `yaml:"go,omitempty"`
	JavaScript *JavaScriptConfig `yaml:"javascript,omitempty"`
	TypeScript *TypeScriptConfig `yaml:"typescript,omitempty"`
	Python     *PythonConfig     `yaml:"python,omitempty"`
	Java       *JavaConfig       `yaml:"java,omitempty"`
	CSharp     *CSharpConfig     `yaml:"csharp,omitempty"`
	Ruby       *RubyConfig       `yaml:"ruby,omitempty"`

	// Environment overrides
	Environments map[string]EnvironmentConfig `yaml:"environments"`
}

// SecurityConfig defines security scanning configuration
type SecurityConfig struct {
	Enabled        bool       `yaml:"enabled"`
	SecretScan     bool       `yaml:"secret_scan"`
	FailOnCritical bool       `yaml:"fail_on_critical"`
	Tools          ToolConfig `yaml:"tools"`
	SecretPatterns []string   `yaml:"secret_patterns"`
}

// ToolConfig defines security tools configuration
type ToolConfig struct {
	Go         GoToolsConfig         `yaml:"go"`
	JavaScript JavaScriptToolsConfig `yaml:"javascript"`
	Python     PythonToolsConfig     `yaml:"python"`
	Java       JavaToolsConfig       `yaml:"java"`
}

// GoToolsConfig defines Go security tools
type GoToolsConfig struct {
	Govulncheck    bool `yaml:"govulncheck"`
	GoListFallback bool `yaml:"go_list_fallback"`
	Gosec          bool `yaml:"gosec"`
}

// JavaScriptToolsConfig defines JavaScript security tools
type JavaScriptToolsConfig struct {
	NpmAudit  bool `yaml:"npm_audit"`
	YarnAudit bool `yaml:"yarn_audit"`
}

// PythonToolsConfig defines Python security tools
type PythonToolsConfig struct {
	Safety   bool `yaml:"safety"`
	PipAudit bool `yaml:"pip_audit"`
	Bandit   bool `yaml:"bandit"`
}

// JavaToolsConfig defines Java security tools
type JavaToolsConfig struct {
	OWASPDepsCheck  bool `yaml:"owasp_dependency_check"`
	MavenDepsPlugin bool `yaml:"maven_dependency_plugin"`
	GradleDeps      bool `yaml:"gradle_dependencies"`
}

// GovernanceConfig defines governance checking configuration
type GovernanceConfig struct {
	Enabled            bool               `yaml:"enabled"`
	BranchPolicies     BranchPolicies     `yaml:"branch_policies"`
	CommitPolicies     CommitPolicies     `yaml:"commit_policies"`
	VersionPolicies    VersionPolicies    `yaml:"version_policies"`
	FilePolicies       FilePolicies       `yaml:"file_policies"`
	RepositoryPolicies RepositoryPolicies `yaml:"repository_policies"`
}

// BranchPolicies defines branch naming policies
type BranchPolicies struct {
	AllowedPatterns []string `yaml:"allowed_patterns"`
	ExemptBranches  []string `yaml:"exempt_branches"`
}

// CommitPolicies defines commit message policies
type CommitPolicies struct {
	AllowedPatterns []string `yaml:"allowed_patterns"`
	MaxCommits      int      `yaml:"max_commits"`
}

// VersionPolicies defines versioning policies
type VersionPolicies struct {
	RequireSemver   bool     `yaml:"require_semver"`
	VersionFiles    []string `yaml:"version_files"`
	AllowPrerelease bool     `yaml:"allow_prerelease"`
}

// FilePolicies defines file policies
type FilePolicies struct {
	ProhibitedPatterns []string                    `yaml:"prohibited_patterns"`
	MaxFileSizeMB      int                         `yaml:"max_file_size_mb"`
	RequiredFiles      map[types.Language][]string `yaml:"required_files"`
}

// RepositoryPolicies defines repository-level policies
type RepositoryPolicies struct {
	RequiredFiles    []string `yaml:"required_files"`
	RecommendedFiles []string `yaml:"recommended_files"`
}

// ComplianceConfig defines compliance reporting configuration
type ComplianceConfig struct {
	Reports         bool                 `yaml:"reports"`
	ExportArtifacts bool                 `yaml:"export_artifacts"`
	Formats         []string             `yaml:"formats"`
	Thresholds      ComplianceThresholds `yaml:"thresholds"`
}

// ComplianceThresholds defines compliance thresholds
type ComplianceThresholds struct {
	MinSecurityScore   int `yaml:"min_security_score" validate:"min=0,max=100"`
	MinGovernanceScore int `yaml:"min_governance_score" validate:"min=0,max=100"`
	MaxCriticalIssues  int `yaml:"max_critical_issues" validate:"min=0"`
	MaxWarnings        int `yaml:"max_warnings" validate:"min=0"`
}

// GoConfig defines Go-specific configuration
type GoConfig struct {
	Build GoBuildConfig `yaml:"build"`
	Test  GoTestConfig  `yaml:"test"`
	Lint  GoLintConfig  `yaml:"lint"`
}

// GoBuildConfig defines Go build configuration
type GoBuildConfig struct {
	Command   string   `yaml:"command"`
	OutputDir string   `yaml:"output_dir"`
	Flags     []string `yaml:"flags"`
}

// GoTestConfig defines Go test configuration
type GoTestConfig struct {
	Command           string   `yaml:"command"`
	Flags             []string `yaml:"flags"`
	CoverageThreshold int      `yaml:"coverage_threshold" validate:"min=0,max=100"`
}

// GoLintConfig defines Go linting configuration
type GoLintConfig struct {
	GoVet      bool `yaml:"go_vet"`
	GofmtCheck bool `yaml:"gofmt_check"`
	Golint     bool `yaml:"golint"`
}

// JavaScriptConfig defines JavaScript-specific configuration
type JavaScriptConfig struct {
	Build JavaScriptBuildConfig `yaml:"build"`
	Test  JavaScriptTestConfig  `yaml:"test"`
	Lint  JavaScriptLintConfig  `yaml:"lint"`
}

// JavaScriptBuildConfig defines JavaScript build configuration
type JavaScriptBuildConfig struct {
	Script     string `yaml:"script"`
	Production bool   `yaml:"production"`
}

// JavaScriptTestConfig defines JavaScript test configuration
type JavaScriptTestConfig struct {
	Script   string `yaml:"script"`
	Coverage bool   `yaml:"coverage"`
}

// JavaScriptLintConfig defines JavaScript linting configuration
type JavaScriptLintConfig struct {
	Script   string `yaml:"script"`
	ESLint   bool   `yaml:"eslint"`
	Prettier bool   `yaml:"prettier"`
}

// TypeScriptConfig defines TypeScript-specific configuration
type TypeScriptConfig struct {
	JavaScriptConfig
	TSConfig bool `yaml:"tsconfig"`
}

// PythonConfig defines Python-specific configuration
type PythonConfig struct {
	Venv PythonVenvConfig `yaml:"venv"`
	Test PythonTestConfig `yaml:"test"`
	Lint PythonLintConfig `yaml:"lint"`
}

// PythonVenvConfig defines Python virtual environment configuration
type PythonVenvConfig struct {
	Create  bool   `yaml:"create"`
	Version string `yaml:"version"`
}

// PythonTestConfig defines Python test configuration
type PythonTestConfig struct {
	Framework string `yaml:"framework"`
	Coverage  bool   `yaml:"coverage"`
}

// PythonLintConfig defines Python linting configuration
type PythonLintConfig struct {
	Flake8 bool `yaml:"flake8"`
	Black  bool `yaml:"black"`
	MyPy   bool `yaml:"mypy"`
}

// JavaConfig defines Java-specific configuration
type JavaConfig struct {
	Build JavaBuildConfig `yaml:"build"`
	Test  JavaTestConfig  `yaml:"test"`
}

// JavaBuildConfig defines Java build configuration
type JavaBuildConfig struct {
	Tool string `yaml:"tool" validate:"oneof=maven gradle"`
}

// JavaTestConfig defines Java test configuration
type JavaTestConfig struct {
	Framework string `yaml:"framework"`
	Coverage  bool   `yaml:"coverage"`
}

// CSharpConfig defines C#-specific configuration
type CSharpConfig struct {
	Build CSharpBuildConfig `yaml:"build"`
	Test  CSharpTestConfig  `yaml:"test"`
}

// CSharpBuildConfig defines C# build configuration
type CSharpBuildConfig struct {
	Tool string `yaml:"tool" validate:"oneof=dotnet"`
}

// CSharpTestConfig defines C# test configuration
type CSharpTestConfig struct {
	Framework string `yaml:"framework"`
	Coverage  bool   `yaml:"coverage"`
}

// RubyConfig defines Ruby-specific configuration
type RubyConfig struct {
	Build RubyBuildConfig `yaml:"build"`
	Test  RubyTestConfig  `yaml:"test"`
}

// RubyBuildConfig defines Ruby build configuration
type RubyBuildConfig struct {
	Tool string `yaml:"tool" validate:"oneof=bundler rake"`
}

// RubyTestConfig defines Ruby test configuration
type RubyTestConfig struct {
	Framework string `yaml:"framework"`
	Coverage  bool   `yaml:"coverage"`
}

// EnvironmentConfig defines environment-specific overrides
type EnvironmentConfig struct {
	Mode       *types.OperationMode `yaml:"mode"`
	Security   *SecurityConfig      `yaml:"security"`
	Governance *GovernanceConfig    `yaml:"governance"`
	Compliance *ComplianceConfig    `yaml:"compliance"`
	Timeout    *time.Duration       `yaml:"timeout"`
}

// LoadConfig loads configuration from file
func LoadConfig(configPath string) (*Config, error) {
	data, err := readFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	// Set defaults
	if config.Mode == "" {
		config.Mode = types.ModeStrict
	}
	if config.Language == "" {
		config.Language = types.LanguageAuto
	}
	if config.Timeout == 0 {
		config.Timeout = 30 * time.Minute
	}

	// Apply environment overrides
	if env := getEnvironment(); env != "" {
		if envConfig, exists := config.Environments[env]; exists {
			config.applyEnvironmentOverrides(envConfig)
		}
	}

	return &config, nil
}

// Validate validates the configuration
func (c *Config) Validate() error {
	if c.Mode != types.ModeStrict && c.Mode != types.ModeRelaxed {
		return fmt.Errorf("invalid mode: %s", c.Mode)
	}

	if c.Timeout < time.Minute || c.Timeout > 120*time.Minute {
		return fmt.Errorf("timeout must be between 1 and 120 minutes")
	}

	return nil
}

// applyEnvironmentOverrides applies environment-specific overrides
func (c *Config) applyEnvironmentOverrides(envConfig EnvironmentConfig) {
	if envConfig.Mode != nil {
		c.Mode = *envConfig.Mode
	}
	if envConfig.Timeout != nil {
		c.Timeout = *envConfig.Timeout
	}
	if envConfig.Security != nil {
		c.Security = *envConfig.Security
	}
	if envConfig.Governance != nil {
		c.Governance = *envConfig.Governance
	}
	if envConfig.Compliance != nil {
		c.Compliance = *envConfig.Compliance
	}
}

// Helper functions
func readFile(path string) ([]byte, error) {
	// Implementation would read file from filesystem
	return nil, nil
}

func getEnvironment() string {
	// Implementation would get environment from GitHub context
	return ""
}
