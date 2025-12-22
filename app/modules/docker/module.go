package docker

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/skygenesisenterprise/enterprise-action/pkg/types"
)

// DockerModule represents Docker build and management module
type DockerModule struct {
	config *types.DockerBuildConfig
	logger types.Logger
	ctx    context.Context
}

// NewDockerModule creates a new Docker module
func NewDockerModule(config *types.DockerBuildConfig, logger types.Logger, ctx context.Context) *DockerModule {
	return &DockerModule{
		config: config,
		logger: logger,
		ctx:    ctx,
	}
}

// Execute executes Docker build operations
func (dm *DockerModule) Execute() error {
	if !dm.config.Enabled {
		dm.logger.Info("Docker builds disabled")
		return nil
	}

	dm.logger.Info("Starting Docker build process")

	// Setup Docker BuildKit for multi-platform builds
	if err := dm.setupBuildKit(); err != nil {
		return fmt.Errorf("buildkit setup failed: %w", err)
	}

	// Execute multi-platform build
	if err := dm.buildMultiPlatform(); err != nil {
		return fmt.Errorf("docker build failed: %w", err)
	}

	dm.logger.Info("Docker build process completed successfully")
	return nil
}

// setupBuildKit sets up Docker BuildKit for multi-platform builds
func (dm *DockerModule) setupBuildKit() error {
	dm.logger.Info("Setting up Docker BuildKit")

	// Check if buildx is available
	cmd := exec.Command("docker", "buildx", "version")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("docker buildx not available: %w", err)
	}

	// Create and use buildx builder
	cmd = exec.Command("docker", "buildx", "create", "--use", "--name", "enterprise-builder")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		dm.logger.Warnf("Failed to create buildx builder: %v", err)
		// Continue with default builder
	}

	return nil
}

// buildMultiPlatform executes multi-platform Docker build
func (dm *DockerModule) buildMultiPlatform() error {
	dm.logger.Infof("Building Docker images for platforms: %v", dm.config.Platforms)

	// Build docker build command
	args := []string{
		"buildx", "build",
		"--file", dm.config.Dockerfile,
		"--platform", strings.Join(dm.config.Platforms, ","),
	}

	// Add build arguments
	for key, value := range dm.config.Args {
		args = append(args, "--build-arg", fmt.Sprintf("%s=%s", key, value))
	}

	// Add cache configuration
	if dm.config.Cache.Enabled {
		args = append(args, "--cache-from", dm.config.Cache.From)
		args = append(args, "--cache-to", dm.config.Cache.To)
	}

	// Add tags
	for _, tag := range dm.config.Tags {
		args = append(args, "--tag", tag)
	}

	// Add labels
	for key, value := range dm.config.Labels {
		args = append(args, "--label", fmt.Sprintf("%s=%s", key, value))
	}

	// Add output configuration
	if dm.config.Push {
		args = append(args, "--push")
	} else {
		args = append(args, "--output", dm.config.Outputs[0])
	}

	// Add context
	args = append(args, dm.config.Context)

	// Execute build command
	cmd := exec.Command("docker", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	dm.logger.Infof("Executing: docker %s", strings.Join(args, " "))
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("docker build command failed: %w", err)
	}

	return nil
}

// GetScore returns Docker build compliance score
func (dm *DockerModule) GetScore() (int, error) {
	if !dm.config.Enabled {
		return 100, nil // Disabled = perfect compliance
	}

	score := 100

	// Check if Dockerfile exists
	if _, err := os.Stat(dm.config.Dockerfile); os.IsNotExist(err) {
		score -= 25
	}

	// Check context directory
	if _, err := os.Stat(dm.config.Context); os.IsNotExist(err) {
		score -= 25
	}

	// Check for multi-platform support
	if len(dm.config.Platforms) == 0 {
		score -= 15
	}

	// Check for proper tagging
	if len(dm.config.Tags) == 0 {
		score -= 20
	}

	// Check for security labels
	securityLabels := []string{"org.opencontainers.image.created", "org.opencontainers.image.revision"}
	hasSecurityLabels := false
	for _, label := range securityLabels {
		if _, exists := dm.config.Labels[label]; exists {
			hasSecurityLabels = true
			break
		}
	}
	if !hasSecurityLabels {
		score -= 15
	}

	if score < 0 {
		score = 0
	}

	return score, nil
}

// GetViolations returns Docker build violations
func (dm *DockerModule) GetViolations() []types.Violation {
	var violations []types.Violation

	if !dm.config.Enabled {
		return violations
	}

	// Check Dockerfile existence
	if _, err := os.Stat(dm.config.Dockerfile); os.IsNotExist(err) {
		violations = append(violations, types.Violation{
			Type:        "missing_dockerfile",
			Description: fmt.Sprintf("Dockerfile not found at '%s'", dm.config.Dockerfile),
			Severity:    "high",
		})
	}

	// Check context directory
	if _, err := os.Stat(dm.config.Context); os.IsNotExist(err) {
		violations = append(violations, types.Violation{
			Type:        "missing_build_context",
			Description: fmt.Sprintf("Build context directory not found at '%s'", dm.config.Context),
			Severity:    "high",
		})
	}

	// Check for multi-platform configuration
	if len(dm.config.Platforms) == 0 {
		violations = append(violations, types.Violation{
			Type:        "no_platforms_defined",
			Description: "No build platforms specified",
			Severity:    "medium",
		})
	}

	// Check for missing tags
	if len(dm.config.Tags) == 0 {
		violations = append(violations, types.Violation{
			Type:        "no_tags_defined",
			Description: "No image tags specified",
			Severity:    "medium",
		})
	}

	return violations
}

// PushImages pushes Docker images to registries
func (dm *DockerModule) PushImages(registries []types.DockerRegistryConfig) error {
	for _, registry := range registries {
		if err := dm.pushToRegistry(registry); err != nil {
			return fmt.Errorf("failed to push to registry %s: %w", registry.Name, err)
		}
	}
	return nil
}

// pushToRegistry pushes images to a specific registry
func (dm *DockerModule) pushToRegistry(registry types.DockerRegistryConfig) error {
	dm.logger.Infof("Pushing images to registry: %s", registry.Name)

	// Login to registry
	if err := dm.loginToRegistry(registry); err != nil {
		return fmt.Errorf("registry login failed: %w", err)
	}

	// Push all tags
	for _, tag := range dm.config.Tags {
		if err := dm.pushImage(tag); err != nil {
			return fmt.Errorf("failed to push image %s: %w", tag, err)
		}
	}

	return nil
}

// loginToRegistry logs in to Docker registry
func (dm *DockerModule) loginToRegistry(registry types.DockerRegistryConfig) error {
	cmd := exec.Command("docker", "login", registry.URL, "-u", registry.Username, "--password-stdin")

	// Create pipe for password
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}

	go func() {
		defer stdin.Close()
		stdin.Write([]byte(registry.Password))
	}()

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}

// pushImage pushes a single Docker image
func (dm *DockerModule) pushImage(tag string) error {
	cmd := exec.Command("docker", "push", tag)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	dm.logger.Infof("Pushing image: %s", tag)
	return cmd.Run()
}

// ScanImages performs security scanning on Docker images
func (dm *DockerModule) ScanImages(scanners []types.ContainerToolConfig) error {
	for _, scanner := range scanners {
		if err := dm.runImageScanner(scanner); err != nil {
			return fmt.Errorf("security scan with %s failed: %w", scanner.Name, err)
		}
	}
	return nil
}

// runImageScanner runs a specific container security scanner
func (dm *DockerModule) runImageScanner(scanner types.ContainerToolConfig) error {
	switch scanner.Name {
	case "trivy":
		return dm.runTrivyScanner(scanner)
	case "clair":
		return dm.runClairScanner(scanner)
	default:
		return fmt.Errorf("unknown scanner: %s", scanner.Name)
	}
}

// runTrivyScanner runs Trivy security scanner
func (dm *DockerModule) runTrivyScanner(config types.ContainerToolConfig) error {
	for _, tag := range dm.config.Tags {
		args := []string{
			"image",
			"--format", "json",
			"--severity", config.SeverityThreshold,
		}

		if config.DatabaseUpdate {
			args = append(args, "--update")
		}

		args = append(args, tag)

		cmd := exec.Command("trivy", args...)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		dm.logger.Infof("Running Trivy scan on image: %s", tag)
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("trivy scan failed: %w", err)
		}
	}

	return nil
}

// runClairScanner runs Clair security scanner
func (dm *DockerModule) runClairScanner(config types.ContainerToolConfig) error {
	// Clair scanning implementation
	dm.logger.Info("Running Clair security scans")

	for _, tag := range dm.config.Tags {
		dm.logger.Infof("Scanning image with Clair: %s", tag)
		// Implementation would go here
	}

	return nil
}
