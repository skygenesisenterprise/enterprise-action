package registry

import (
	"context"
	"fmt"
	"os"
	"os/exec"

	"github.com/skygenesisenterprise/enterprise-action/pkg/types"
)

// RegistryManager manages multiple registries for different artifact types
type RegistryManager struct {
	config *types.RegistriesConfig
	logger types.Logger
	ctx    context.Context
}

// NewRegistryManager creates a new registry manager
func NewRegistryManager(config *types.RegistriesConfig, logger types.Logger, ctx context.Context) *RegistryManager {
	return &RegistryManager{
		config: config,
		logger: logger,
		ctx:    ctx,
	}
}

// DeployToRegistries deploys artifacts to all configured registries
func (rm *RegistryManager) DeployToRegistries(artifacts []string, registryType string) error {
	switch registryType {
	case "docker":
		return rm.deployToDockerRegistries(artifacts)
	case "mobile":
		return rm.deployToMobileRegistries(artifacts)
	default:
		return fmt.Errorf("unknown registry type: %s", registryType)
	}
}

// deployToDockerRegistries deploys Docker images to all configured registries
func (rm *RegistryManager) deployToDockerRegistries(images []string) error {
	for _, registry := range rm.config.Docker {
		rm.logger.Infof("Deploying to Docker registry: %s", registry.Name)

		// Login to registry
		if err := rm.loginToDockerRegistry(registry); err != nil {
			rm.logger.Errorf("Failed to login to registry %s: %v", registry.Name, err)
			continue
		}

		// Push images
		for _, image := range images {
			if err := rm.pushDockerImage(image, registry); err != nil {
				rm.logger.Errorf("Failed to push image %s to %s: %v", image, registry.Name, err)
				continue
			}
		}

		rm.logger.Infof("Successfully deployed to Docker registry: %s", registry.Name)
	}

	return nil
}

// loginToDockerRegistry logs in to a Docker registry
func (rm *RegistryManager) loginToDockerRegistry(registry types.DockerRegistryConfig) error {
	cmd := exec.Command("docker", "login", registry.URL, "-u", registry.Username, "--password-stdin")

	// Create pipe for password
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("failed to create stdin pipe: %w", err)
	}

	go func() {
		defer stdin.Close()
		stdin.Write([]byte(registry.Password))
	}()

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	rm.logger.Infof("Logging in to Docker registry: %s (%s)", registry.Name, registry.URL)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("docker login failed: %w", err)
	}

	return nil
}

// pushDockerImage pushes a Docker image to a registry
func (rm *RegistryManager) pushDockerImage(image string, registry types.DockerRegistryConfig) error {
	// Transform image name for registry
	registryImage := rm.transformImageForRegistry(image, registry)

	cmd := exec.Command("docker", "push", registryImage)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	rm.logger.Infof("Pushing image: %s -> %s", image, registryImage)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("docker push failed: %w", err)
	}

	return nil
}

// transformImageForRegistry transforms image name for specific registry
func (rm *RegistryManager) transformImageForRegistry(image string, registry types.DockerRegistryConfig) string {
	switch registry.Type {
	case "ghcr":
		// Convert to GitHub Container Registry format
		return fmt.Sprintf("ghcr.io/%s/%s", registry.Project, image)
	case "harbor":
		// Convert to Harbor format
		return fmt.Sprintf("%s/%s/%s", registry.URL, registry.Project, image)
	default:
		// Default Docker Hub format
		return fmt.Sprintf("%s/%s", registry.Project, image)
	}
}

// deployToMobileRegistries deploys mobile apps to stores
func (rm *RegistryManager) deployToMobileRegistries(artifacts []string) error {
	for _, registry := range rm.config.Mobile {
		rm.logger.Infof("Deploying to mobile store: %s", registry.Name)

		if err := rm.deployToMobileStore(artifacts, registry); err != nil {
			rm.logger.Errorf("Failed to deploy to %s: %v", registry.Name, err)
			continue
		}

		rm.logger.Infof("Successfully deployed to mobile store: %s", registry.Name)
	}

	return nil
}

// deployToMobileStore deploys mobile apps to a specific store
func (rm *RegistryManager) deployToMobileStore(artifacts []string, registry types.MobileRegistryConfig) error {
	switch registry.Type {
	case "apple":
		return rm.deployToAppStore(artifacts, registry)
	case "google":
		return rm.deployToPlayStore(artifacts, registry)
	default:
		return fmt.Errorf("unknown mobile store type: %s", registry.Type)
	}
}

// deployToAppStore deploys iOS apps to Apple App Store
func (rm *RegistryManager) deployToAppStore(artifacts []string, registry types.MobileRegistryConfig) error {
	rm.logger.Info("Deploying to Apple App Store")

	// Find IPA file
	var ipaPath string
	for _, artifact := range artifacts {
		if len(artifact) > 4 && artifact[len(artifact)-4:] == ".ipa" {
			ipaPath = artifact
			break
		}
	}

	if ipaPath == "" {
		return fmt.Errorf("no IPA file found in artifacts")
	}

	// Use altool or App Store Connect API to upload
	cmd := exec.Command("xcrun", "altool",
		"--upload-app",
		"--type", "ios",
		"--file", ipaPath,
		"--apiKey", registry.APIKey,
		"--apiIssuer", registry.IssuerID,
	)

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	rm.logger.Infof("Uploading IPA to App Store: %s", ipaPath)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("App Store upload failed: %w", err)
	}

	return nil
}

// deployToPlayStore deploys Android apps to Google Play Store
func (rm *RegistryManager) deployToPlayStore(artifacts []string, registry types.MobileRegistryConfig) error {
	rm.logger.Info("Deploying to Google Play Store")

	// Find AAB file
	var aabPath string
	for _, artifact := range artifacts {
		if len(artifact) > 4 && artifact[len(artifact)-4:] == ".aab" {
			aabPath = artifact
			break
		}
	}

	if aabPath == "" {
		return fmt.Errorf("no AAB file found in artifacts")
	}

	// Use Google Play Developer API to upload
	cmd := exec.Command("java", "-jar", "google-play-cli.jar",
		"upload",
		"--package", registry.PackageName,
		"--apk", aabPath,
		"--track", "internal", // or use config
		"--service-account", registry.ServiceAccount,
	)

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	rm.logger.Infof("Uploading AAB to Play Store: %s", aabPath)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("Play Store upload failed: %w", err)
	}

	return nil
}

// GetRegistryStatus returns status of all registries
func (rm *RegistryManager) GetRegistryStatus() map[string]RegistryStatus {
	status := make(map[string]RegistryStatus)

	// Check Docker registries
	for _, registry := range rm.config.Docker {
		registryStatus := rm.checkDockerRegistry(registry)
		status[registry.Name] = registryStatus
	}

	// Check mobile registries
	for _, registry := range rm.config.Mobile {
		registryStatus := rm.checkMobileRegistry(registry)
		status[registry.Name] = registryStatus
	}

	return status
}

// checkDockerRegistry checks Docker registry connectivity
func (rm *RegistryManager) checkDockerRegistry(registry types.DockerRegistryConfig) RegistryStatus {
	// Simple connectivity check
	cmd := exec.Command("docker", "info", fmt.Sprintf("--format={{.RegistryConfig.%s}}", registry.URL))
	output, err := cmd.Output()

	if err != nil {
		return RegistryStatus{
			Name:    registry.Name,
			Type:    "docker",
			Status:  "error",
			Message: fmt.Sprintf("Connection failed: %v", err),
		}
	}

	return RegistryStatus{
		Name:    registry.Name,
		Type:    "docker",
		Status:  "connected",
		Message: "Registry accessible",
		Details: string(output),
	}
}

// checkMobileRegistry checks mobile store connectivity
func (rm *RegistryManager) checkMobileRegistry(registry types.MobileRegistryConfig) RegistryStatus {
	// Simple API connectivity check
	switch registry.Type {
	case "apple":
		return rm.checkAppStoreConnect(registry)
	case "google":
		return rm.checkGooglePlayConsole(registry)
	default:
		return RegistryStatus{
			Name:    registry.Name,
			Type:    "mobile",
			Status:  "error",
			Message: fmt.Sprintf("Unknown store type: %s", registry.Type),
		}
	}
}

// checkAppStoreConnect checks App Store Connect API connectivity
func (rm *RegistryManager) checkAppStoreConnect(registry types.MobileRegistryConfig) RegistryStatus {
	cmd := exec.Command("curl", "-s", "-o", "/dev/null", "-w", "%{http_code}",
		"https://appstoreconnect.apple.com/")

	output, err := cmd.Output()
	if err != nil {
		return RegistryStatus{
			Name:    registry.Name,
			Type:    "mobile",
			Status:  "error",
			Message: fmt.Sprintf("Connection failed: %v", err),
		}
	}

	if string(output) == "200" {
		return RegistryStatus{
			Name:    registry.Name,
			Type:    "mobile",
			Status:  "connected",
			Message: "App Store Connect accessible",
		}
	}

	return RegistryStatus{
		Name:    registry.Name,
		Type:    "mobile",
		Status:  "error",
		Message: fmt.Sprintf("HTTP %s", string(output)),
	}
}

// checkGooglePlayConsole checks Google Play Developer API connectivity
func (rm *RegistryManager) checkGooglePlayConsole(registry types.MobileRegistryConfig) RegistryStatus {
	cmd := exec.Command("curl", "-s", "-o", "/dev/null", "-w", "%{http_code}",
		"https://developers.google.com/android-publisher/")

	output, err := cmd.Output()
	if err != nil {
		return RegistryStatus{
			Name:    registry.Name,
			Type:    "mobile",
			Status:  "error",
			Message: fmt.Sprintf("Connection failed: %v", err),
		}
	}

	if string(output) == "200" {
		return RegistryStatus{
			Name:    registry.Name,
			Type:    "mobile",
			Status:  "connected",
			Message: "Google Play Developer API accessible",
		}
	}

	return RegistryStatus{
		Name:    registry.Name,
		Type:    "mobile",
		Status:  "error",
		Message: fmt.Sprintf("HTTP %s", string(output)),
	}
}

// RegistryStatus represents registry connectivity status
type RegistryStatus struct {
	Name    string `json:"name"`
	Type    string `json:"type"`
	Status  string `json:"status"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}
