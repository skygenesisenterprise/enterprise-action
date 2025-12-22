package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/skygenesisenterprise/enterprise-action/app/config"
	"github.com/skygenesisenterprise/enterprise-action/app/core"
	"github.com/skygenesisenterprise/enterprise-action/app/logging"
	"github.com/skygenesisenterprise/enterprise-action/app/modules/security"
	"github.com/skygenesisenterprise/enterprise-action/pkg/interfaces"
	"github.com/skygenesisenterprise/enterprise-action/pkg/types"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle signals for graceful shutdown
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		cancel()
	}()

	logger := logging.NewGitHubLogger()

	if err := run(ctx, logger); err != nil {
		logger.Error("Application failed", err, nil)
		os.Exit(1)
	}
}

func run(ctx context.Context, logger interfaces.Logger) error {
	// Parse command line arguments
	configPath, command, err := parseArgs()
	if err != nil {
		return fmt.Errorf("failed to parse arguments: %w", err)
	}

	// Create engine
	engine := core.NewEngine(logger)

	// Register modules
	if err := registerModules(engine, logger); err != nil {
		return fmt.Errorf("failed to register modules: %w", err)
	}

	// Load configuration
	cfg, err := engine.LoadConfiguration(ctx, configPath)
	if err != nil {
		return fmt.Errorf("failed to load configuration: %w", err)
	}

	// Create GitHub context
	ghContext, err := engine.CreateContext(ctx)
	if err != nil {
		return fmt.Errorf("failed to create GitHub context: %w", err)
	}

	// Execute command based on input
	switch command {
	case "run":
		return executePipeline(ctx, engine, cfg, ghContext, logger)
	case "validate":
		return validateConfig(ctx, cfg, logger)
	case "help":
		showHelp()
		return nil
	default:
		return fmt.Errorf("unknown command: %s", command)
	}
}

func parseArgs() (string, string, error) {
	args := os.Args[1:]

	configPath := ".enterprise-ci.yml"
	command := "run"

	for i, arg := range args {
		switch {
		case arg == "--config" || arg == "-c":
			if i+1 < len(args) {
				configPath = args[i+1]
			}
		case arg == "--help" || arg == "-h":
			command = "help"
		case !strings.HasPrefix(arg, "-"):
			if command == "run" {
				command = arg
			}
		}
	}

	return configPath, command, nil
}

func registerModules(engine *core.Engine, logger interfaces.Logger) error {
	// Register security module
	securityModule := security.NewModule(logger)
	if err := engine.RegisterModule(securityModule); err != nil {
		return fmt.Errorf("failed to register security module: %w", err)
	}

	// TODO: Register governance module when implemented
	// governanceModule := governance.NewModule(logger)
	// if err := engine.RegisterModule(governanceModule); err != nil {
	// 	return fmt.Errorf("failed to register governance module: %w", err)
	// }

	return nil
}

func executePipeline(ctx context.Context, engine *core.Engine, cfg any, ghContext *types.GitHubContext, logger interfaces.Logger) error {
	result, err := engine.ExecutePipeline(ctx, cfg, ghContext)
	if err != nil {
		return fmt.Errorf("pipeline execution failed: %w", err)
	}

	// Set GitHub outputs
	logger.SetOutput("status", string(result.Status))
	logger.SetOutput("security-score", fmt.Sprintf("%d", result.SecurityScore))
	logger.SetOutput("governance-score", fmt.Sprintf("%d", result.GovernanceScore))
	logger.SetOutput("critical-issues", fmt.Sprintf("%d", result.CriticalIssues))
	logger.SetOutput("warnings", fmt.Sprintf("%d", result.Warnings))
	logger.SetOutput("execution-time", fmt.Sprintf("%.2f", result.Duration.Seconds()))

	// Save reports
	if err := saveReports(result, logger); err != nil {
		logger.Error("Failed to save reports", err, nil)
	}

	// Exit with appropriate code
	if result.Status == types.StatusFailure {
		return fmt.Errorf("pipeline failed")
	}

	return nil
}

func validateConfig(_ context.Context, cfg any, logger interfaces.Logger) error {
	config, ok := cfg.(*config.Config)
	if !ok {
		return fmt.Errorf("invalid configuration type")
	}

	if err := config.Validate(); err != nil {
		return fmt.Errorf("configuration validation failed: %w", err)
	}

	logger.Info("Configuration is valid", map[string]any{
		"mode":     config.Mode,
		"language": config.Language,
		"timeout":  config.Timeout,
	})

	return nil
}

func saveReports(result *types.PipelineResult, logger interfaces.Logger) error {
	// Create results directory
	resultsDir := getResultsDir()
	if err := os.MkdirAll(resultsDir, 0755); err != nil {
		return fmt.Errorf("failed to create results directory: %w", err)
	}

	// Save JSON report
	jsonReport := filepath.Join(resultsDir, "compliance-report.json")
	if err := saveJSONReport(result, jsonReport); err != nil {
		logger.Error("Failed to save JSON report", err, nil)
	} else {
		logger.SetOutput("report-json", jsonReport)
		logger.Info("JSON report saved", map[string]any{
			"file": jsonReport,
		})
	}

	// Save SARIF report
	sarifReport := filepath.Join(resultsDir, "security-report.sarif")
	if err := saveSARIFReport(result, sarifReport); err != nil {
		logger.Error("Failed to save SARIF report", err, nil)
	} else {
		logger.SetOutput("report-sarif", sarifReport)
		logger.Info("SARIF report saved", map[string]any{
			"file": sarifReport,
		})
	}

	return nil
}

func getResultsDir() string {
	if dir := os.Getenv("RESULTS_DIR"); dir != "" {
		return dir
	}
	workspace := os.Getenv("GITHUB_WORKSPACE")
	if workspace == "" {
		workspace = "/tmp/workspace"
	}
	return filepath.Join(workspace, ".enterprise-ci", "results")
}

func saveJSONReport(result *types.PipelineResult, filePath string) error {
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}
	return os.WriteFile(filePath, data, 0644)
}

func saveSARIFReport(result *types.PipelineResult, filePath string) error {
	sarif := map[string]any{
		"$schema": "https://json.schemastore.org/sarif-2.1.0",
		"version": "2.1.0",
		"runs": []map[string]any{
			{
				"tool": map[string]any{
					"driver": map[string]any{
						"name":    "Enterprise CI Security Scanner",
						"version": "1.0.0",
					},
				},
				"results": convertIssuesToSARIF(result),
			},
		},
	}

	data, err := json.MarshalIndent(sarif, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal SARIF: %w", err)
	}
	return os.WriteFile(filePath, data, 0644)
}

func convertIssuesToSARIF(result *types.PipelineResult) []map[string]any {
	var sarifResults []map[string]any

	for _, moduleResult := range result.Modules {
		for _, issue := range moduleResult.Issues {
			level := "note"
			switch issue.Severity {
			case types.SeverityCritical:
				level = "error"
			case types.SeverityHigh:
				level = "error"
			case types.SeverityMedium:
				level = "warning"
			case types.SeverityLow:
				level = "note"
			}

			sarifResult := map[string]any{
				"level": level,
				"message": map[string]any{
					"text": issue.Description,
				},
				"ruleId": issue.Rule,
				"locations": []map[string]any{
					{
						"physicalLocation": map[string]any{
							"artifactLocation": map[string]any{
								"uri": issue.File,
							},
						},
					},
				},
			}

			if issue.Line > 0 {
				location := sarifResult["locations"].([]map[string]any)[0]
				physicalLocation := location["physicalLocation"].(map[string]any)
				if physicalLocation["region"] == nil {
					physicalLocation["region"] = map[string]any{}
				}
				region := physicalLocation["region"].(map[string]any)
				region["startLine"] = issue.Line
			}

			sarifResults = append(sarifResults, sarifResult)
		}
	}

	return sarifResults
}

func showHelp() {
	fmt.Print(`Sky Genesis Enterprise CI v1.0.0

USAGE:
  enterprise-ci [OPTIONS] [COMMAND]

COMMANDS:
  run       Execute the full CI pipeline (default)
  validate  Validate configuration file
  help      Show this help message

OPTIONS:
  -c, --config PATH   Path to configuration file (default: .enterprise-ci.yml)
  -h, --help         Show this help message

EXAMPLES:
  enterprise-ci --config .enterprise-ci.yml run
  enterprise-ci validate
  enterprise-ci help

ENVIRONMENT VARIABLES:
  GITHUB_WORKSPACE   GitHub workspace directory
  GITHUB_REPOSITORY  Repository name
  GITHUB_REF        Git reference
  GITHUB_SHA         Commit SHA
  RESULTS_DIR        Directory for reports (default: .enterprise-ci/results)

`)
}
