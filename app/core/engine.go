package core

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/skygenesisenterprise/enterprise-action/app/config"
	"github.com/skygenesisenterprise/enterprise-action/app/modules"
	"github.com/skygenesisenterprise/enterprise-action/pkg/interfaces"
	"github.com/skygenesisenterprise/enterprise-action/pkg/types"
)

// Engine implements the orchestration engine
type Engine struct {
	registry *modules.Registry
	logger   interfaces.Logger
	config   *config.Config
}

// NewEngine creates a new orchestration engine
func NewEngine(logger interfaces.Logger) *Engine {
	return &Engine{
		registry: modules.NewRegistry(),
		logger:   logger,
	}
}

// RegisterModule registers a module with the engine
func (e *Engine) RegisterModule(module interfaces.Module) error {
	if err := e.registry.Register(module); err != nil {
		return fmt.Errorf("failed to register module %s: %w", module.Name(), err)
	}

	e.logger.Info("Module registered", map[string]any{
		"module": module.Name(),
		"type":   module.Type(),
	})

	return nil
}

// LoadConfiguration loads and validates configuration
func (e *Engine) LoadConfiguration(ctx context.Context, configPath string) (any, error) {
	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load configuration: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("configuration validation failed: %w", err)
	}

	e.config = cfg
	e.logger.Info("Configuration loaded", map[string]any{
		"mode":     cfg.Mode,
		"language": cfg.Language,
		"timeout":  cfg.Timeout,
	})

	return cfg, nil
}

// CreateContext creates GitHub execution context
func (e *Engine) CreateContext(ctx context.Context) (*types.GitHubContext, error) {
	ghContext := &types.GitHubContext{
		Workspace:   getEnvOrDefault("GITHUB_WORKSPACE", "/tmp/workspace"),
		Repository:  getEnvOrDefault("GITHUB_REPOSITORY", ""),
		Owner:       getEnvOrDefault("GITHUB_REPOSITORY_OWNER", ""),
		Ref:         getEnvOrDefault("GITHUB_REF", ""),
		Sha:         getEnvOrDefault("GITHUB_SHA", ""),
		Branch:      extractBranchFromRef(getEnvOrDefault("GITHUB_REF", "")),
		EventName:   getEnvOrDefault("GITHUB_EVENT_NAME", ""),
		Workflow:    getEnvOrDefault("GITHUB_WORKFLOW", ""),
		Job:         getEnvOrDefault("GITHUB_JOB", ""),
		RunID:       getEnvOrDefault("GITHUB_RUN_ID", ""),
		RunNumber:   getEnvOrDefault("GITHUB_RUN_NUMBER", ""),
		Actor:       getEnvOrDefault("GITHUB_ACTOR", ""),
		Environment: make(map[string]string),
		Secrets:     make(map[string]string),
	}

	// Detect language if auto
	if e.config != nil && e.config.Language == types.LanguageAuto {
		ghContext.DetectedLanguage = detectLanguage(ghContext.Workspace)
	} else if e.config != nil {
		ghContext.DetectedLanguage = e.config.Language
	}

	// Load environment variables
	for _, env := range os.Environ() {
		if strings.HasPrefix(env, "ENTERPRISE_CI_") {
			parts := strings.SplitN(env, "=", 2)
			if len(parts) == 2 {
				key := strings.TrimPrefix(parts[0], "ENTERPRISE_CI_")
				ghContext.Environment[key] = parts[1]
			}
		}
	}

	e.logger.Info("GitHub context created", map[string]any{
		"repository": ghContext.Repository,
		"branch":     ghContext.Branch,
		"language":   ghContext.DetectedLanguage,
	})

	return ghContext, nil
}

// ExecutePipeline runs the complete CI pipeline
func (e *Engine) ExecutePipeline(ctx context.Context, cfg any, ghContext *types.GitHubContext) (*types.PipelineResult, error) {
	config, ok := cfg.(*config.Config)
	if !ok {
		return nil, fmt.Errorf("invalid configuration type")
	}

	startTime := time.Now()

	result := &types.PipelineResult{
		Status:          types.StatusSuccess,
		Modules:         make(map[string]*types.ModuleResult),
		Reports:         make(map[string]string),
		SecurityScore:   100,
		GovernanceScore: 100,
		CriticalIssues:  0,
		Warnings:        0,
	}

	e.logger.Group("🚀 Starting Enterprise CI Pipeline")
	defer e.logger.EndGroup()

	// Determine which modules to run
	moduleNames := e.getEnabledModules(config)

	// Resolve dependencies
	orderedModules, err := e.registry.ResolveDependencies(moduleNames)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve module dependencies: %w", err)
	}

	// Execute modules
	for _, moduleName := range orderedModules {
		module, exists := e.registry.Get(moduleName)
		if !exists {
			e.logger.Error("Module not found", fmt.Errorf("module %s not found", moduleName), nil)
			continue
		}

		e.logger.Group(fmt.Sprintf("🔧 Running %s module", module.Name()))

		// Initialize module
		if err := module.Init(ctx, config); err != nil {
			e.logger.Error("Module initialization failed", err, map[string]any{
				"module": module.Name(),
			})
			result.Modules[module.Name()] = &types.ModuleResult{
				Module: module.Name(),
				Status: types.StatusFailure,
				Error:  err.Error(),
			}
			result.Status = types.StatusFailure
			e.logger.EndGroup()
			continue
		}

		// Execute module
		moduleResult, err := module.Execute(ctx, ghContext)
		if err != nil {
			e.logger.Error("Module execution failed", err, map[string]any{
				"module": module.Name(),
			})
			result.Modules[module.Name()] = &types.ModuleResult{
				Module: module.Name(),
				Status: types.StatusFailure,
				Error:  err.Error(),
			}
			result.Status = types.StatusFailure
		} else {
			result.Modules[module.Name()] = moduleResult

			// Update overall metrics
			e.updatePipelineMetrics(result, moduleResult)

			e.logger.Info("Module completed", map[string]any{
				"module": module.Name(),
				"status": moduleResult.Status,
				"issues": len(moduleResult.Issues),
			})
		}

		// Cleanup module
		if err := module.Cleanup(ctx); err != nil {
			e.logger.Error("Module cleanup failed", err, map[string]any{
				"module": module.Name(),
			})
		}

		e.logger.EndGroup()
	}

	// Calculate final scores
	e.calculateFinalScores(result)

	result.Duration = time.Since(startTime)

	e.logger.Info("Pipeline completed", map[string]any{
		"status":           result.Status,
		"security_score":   result.SecurityScore,
		"governance_score": result.GovernanceScore,
		"critical_issues":  result.CriticalIssues,
		"warnings":         result.Warnings,
		"duration":         result.Duration,
	})

	return result, nil
}

// getEnabledModules returns list of enabled modules based on configuration
func (e *Engine) getEnabledModules(config *config.Config) []string {
	var modules []string

	if config.Security.Enabled {
		modules = append(modules, "security")
	}

	if config.Governance.Enabled {
		modules = append(modules, "governance")
	}

	if config.Compliance.Reports {
		modules = append(modules, "compliance")
	}

	return modules
}

// updatePipelineMetrics updates pipeline metrics with module results
func (e *Engine) updatePipelineMetrics(result *types.PipelineResult, moduleResult *types.ModuleResult) {
	// Count issues
	for _, issue := range moduleResult.Issues {
		if issue.Severity == types.SeverityCritical {
			result.CriticalIssues++
		} else {
			result.Warnings++
		}
	}

	// Update status
	if moduleResult.Status == types.StatusFailure {
		result.Status = types.StatusFailure
	} else if moduleResult.Status == types.StatusWarning && result.Status == types.StatusSuccess {
		result.Status = types.StatusWarning
	}
}

// calculateFinalScores calculates final security and governance scores
func (e *Engine) calculateFinalScores(result *types.PipelineResult) {
	// Security score calculation
	if securityResult, exists := result.Modules["security"]; exists {
		if score, ok := securityResult.Metrics["security_score"].(int); ok {
			result.SecurityScore = score
		}
	}

	// Governance score calculation
	if governanceResult, exists := result.Modules["governance"]; exists {
		if score, ok := governanceResult.Metrics["governance_score"].(int); ok {
			result.GovernanceScore = score
		}
	}
}

// Helper functions
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func extractBranchFromRef(ref string) string {
	if strings.HasPrefix(ref, "refs/heads/") {
		return strings.TrimPrefix(ref, "refs/heads/")
	}
	if strings.HasPrefix(ref, "refs/tags/") {
		return strings.TrimPrefix(ref, "refs/tags/")
	}
	return ref
}

func detectLanguage(workspace string) types.Language {
	// Check for Go
	if fileExists(workspace, "go.mod") || fileExists(workspace, "main.go") {
		return types.LanguageGo
	}

	// Check for JavaScript/TypeScript
	if fileExists(workspace, "package.json") {
		if fileExists(workspace, "tsconfig.json") {
			return types.LanguageTypeScript
		}
		return types.LanguageJavaScript
	}

	// Check for Python
	if fileExists(workspace, "requirements.txt") || fileExists(workspace, "pyproject.toml") {
		return types.LanguagePython
	}

	// Check for Java
	if fileExists(workspace, "pom.xml") || fileExists(workspace, "build.gradle") {
		return types.LanguageJava
	}

	// Check for C#
	if fileExists(workspace, "*.csproj") || fileExists(workspace, "*.sln") {
		return types.LanguageCSharp
	}

	// Check for Ruby
	if fileExists(workspace, "Gemfile") {
		return types.LanguageRuby
	}

	return types.LanguageGeneric
}

func fileExists(workspace, filename string) bool {
	fullPath := fmt.Sprintf("%s/%s", workspace, filename)
	if _, err := os.Stat(fullPath); err == nil {
		return true
	}

	// Check for glob patterns
	if strings.Contains(filename, "*") {
		matches, _ := filepath.Glob(fullPath)
		return len(matches) > 0
	}

	return false
}
