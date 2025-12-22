package mobile

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/skygenesisenterprise/enterprise-action/pkg/types"
)

// Module represents the mobile build module
type Module struct {
	config *types.MobileConfig
	logger types.Logger
}

// NewMobileModule creates a new mobile build module
func NewMobileModule(config *types.MobileConfig, logger types.Logger) *Module {
	return &Module{
		config: config,
		logger: logger,
	}
}

// Execute runs the mobile build process
func (m *Module) Execute() error {
	if !m.config.Enabled {
		m.logger.Info("Mobile builds disabled")
		return nil
	}

	m.logger.Info("Starting mobile build process")

	// Validate Capacitor project
	if err := m.validateCapacitorProject(); err != nil {
		return fmt.Errorf("capacitor project validation failed: %w", err)
	}

	// Build iOS if enabled
	if m.config.Platforms.IOS {
		if err := m.buildIOS(); err != nil {
			return fmt.Errorf("iOS build failed: %w", err)
		}
	}

	// Build Android if enabled
	if m.config.Platforms.Android {
		if err := m.buildAndroid(); err != nil {
			return fmt.Errorf("Android build failed: %w", err)
		}
	}

	m.logger.Info("Mobile build process completed successfully")
	return nil
}

// validateCapacitorProject checks if the Capacitor project exists and is valid
func (m *Module) validateCapacitorProject() error {
	projectDir := m.config.Capacitor.ProjectDir
	if projectDir == "" {
		projectDir = "webapp"
	}

	// Check if project directory exists
	if _, err := os.Stat(projectDir); os.IsNotExist(err) {
		return fmt.Errorf("Capacitor project directory '%s' does not exist", projectDir)
	}

	// Check for capacitor.config.json
	configPath := filepath.Join(projectDir, "capacitor.config.json")
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return fmt.Errorf("capacitor.config.json not found in '%s'", projectDir)
	}

	// Check for package.json
	packagePath := filepath.Join(projectDir, "package.json")
	if _, err := os.Stat(packagePath); os.IsNotExist(err) {
		return fmt.Errorf("package.json not found in '%s'", projectDir)
	}

	return nil
}

// buildIOS builds the iOS application
func (m *Module) buildIOS() error {
	m.logger.Info("Building iOS application")

	projectDir := m.config.Capacitor.ProjectDir
	if projectDir == "" {
		projectDir = "webapp"
	}

	// Change to project directory
	if err := os.Chdir(projectDir); err != nil {
		return fmt.Errorf("failed to change to project directory: %w", err)
	}

	// Sync Capacitor
	if m.config.Capacitor.Build.SyncBeforeBuild {
		if err := m.runCapacitorSync(); err != nil {
			return fmt.Errorf("capacitor sync failed: %w", err)
		}
	}

	// Clean build if requested
	if m.config.Capacitor.Build.Clean {
		if err := m.runCapacitorClean("ios"); err != nil {
			return fmt.Errorf("capacitor clean failed: %w", err)
		}
	}

	// Build iOS
	if err := m.buildIOSApp(); err != nil {
		return err
	}

	// Create release artifacts if requested
	if m.config.Capacitor.Release.CreateArtifacts {
		if err := m.createIOSArtifacts(); err != nil {
			return fmt.Errorf("failed to create iOS artifacts: %w", err)
		}
	}

	return nil
}

// buildAndroid builds the Android application
func (m *Module) buildAndroid() error {
	m.logger.Info("Building Android application")

	projectDir := m.config.Capacitor.ProjectDir
	if projectDir == "" {
		projectDir = "webapp"
	}

	// Change to project directory
	if err := os.Chdir(projectDir); err != nil {
		return fmt.Errorf("failed to change to project directory: %w", err)
	}

	// Sync Capacitor
	if m.config.Capacitor.Build.SyncBeforeBuild {
		if err := m.runCapacitorSync(); err != nil {
			return fmt.Errorf("capacitor sync failed: %w", err)
		}
	}

	// Clean build if requested
	if m.config.Capacitor.Build.Clean {
		if err := m.runCapacitorClean("android"); err != nil {
			return fmt.Errorf("capacitor clean failed: %w", err)
		}
	}

	// Build Android
	if err := m.buildAndroidApp(); err != nil {
		return err
	}

	// Create release artifacts if requested
	if m.config.Capacitor.Release.CreateArtifacts {
		if err := m.createAndroidArtifacts(); err != nil {
			return fmt.Errorf("failed to create Android artifacts: %w", err)
		}
	}

	return nil
}

// runCapacitorSync executes capacitor sync
func (m *Module) runCapacitorSync() error {
	m.logger.Info("Running capacitor sync")

	cmd := exec.Command("npx", "cap", "sync")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("capacitor sync command failed: %w", err)
	}

	return nil
}

// runCapacitorClean executes capacitor clean for a platform
func (m *Module) runCapacitorClean(platform string) error {
	m.logger.Infof("Running capacitor clean for %s", platform)

	cmd := exec.Command("npx", "cap", "clean", platform)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("capacitor clean command failed: %w", err)
	}

	return nil
}

// buildIOSApp builds the iOS application using Xcode
func (m *Module) buildIOSApp() error {
	m.logger.Info("Building iOS app with Xcode")

	// Check for iOS platform directory
	if _, err := os.Stat("ios"); os.IsNotExist(err) {
		return fmt.Errorf("iOS platform not found. Run 'npx cap add ios' first")
	}

	// Build configuration
	configuration := m.config.Capacitor.IOS.Configuration
	if configuration == "" {
		configuration = "Release"
	}

	// Build command
	workspacePath := "ios/App/App.xcworkspace"
	scheme := "App"

	// Check if workspace exists
	if _, err := os.Stat(workspacePath); os.IsNotExist(err) {
		// Fallback to project file
		workspacePath = "ios/App/App.xcodeproj"
	}

	args := []string{
		"-workspace", workspacePath,
		"-scheme", scheme,
		"-configuration", configuration,
		"-destination", "generic/platform=iOS",
		"archive",
		"-archivePath", "ios/build/App.xcarchive",
	}

	cmd := exec.Command("xcodebuild", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("xcodebuild failed: %w", err)
	}

	return nil
}

// buildAndroidApp builds the Android application using Gradle
func (m *Module) buildAndroidApp() error {
	m.logger.Info("Building Android app with Gradle")

	// Check for Android platform directory
	if _, err := os.Stat("android"); os.IsNotExist(err) {
		return fmt.Errorf("Android platform not found. Run 'npx cap add android' first")
	}

	// Change to Android directory
	if err := os.Chdir("android"); err != nil {
		return fmt.Errorf("failed to change to android directory: %w", err)
	}

	// Gradle command
	gradleCmd := "./gradlew"
	if !m.config.Capacitor.Android.Gradle.UseWrapper {
		gradleCmd = "gradle"
	}

	// Build tasks
	tasks := m.config.Capacitor.Android.Gradle.Tasks
	if len(tasks) == 0 {
		tasks = []string{"assembleRelease"}
	}

	args := append([]string{}, tasks...)
	cmd := exec.Command(gradleCmd, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("gradle build failed: %w", err)
	}

	// Change back to project directory
	if err := os.Chdir(".."); err != nil {
		return fmt.Errorf("failed to return to project directory: %w", err)
	}

	return nil
}

// createIOSArtifacts creates iOS build artifacts
func (m *Module) createIOSArtifacts() error {
	m.logger.Info("Creating iOS artifacts")

	// Export directory
	exportDir := m.config.Capacitor.Release.ExportDir
	if exportDir == "" {
		exportDir = "dist/mobile"
	}

	// Create export directory
	if err := os.MkdirAll(exportDir, 0755); err != nil {
		return fmt.Errorf("failed to create export directory: %w", err)
	}

	// Copy IPA file if it exists
	ipaPath := "ios/build/App.xcarchive"
	if _, err := os.Stat(ipaPath + ".ipa"); err == nil {
		destPath := filepath.Join(exportDir, "App.ipa")
		if err := copyFile(ipaPath+".ipa", destPath); err != nil {
			return fmt.Errorf("failed to copy IPA file: %w", err)
		}
	}

	return nil
}

// createAndroidArtifacts creates Android build artifacts
func (m *Module) createAndroidArtifacts() error {
	m.logger.Info("Creating Android artifacts")

	// Export directory
	exportDir := m.config.Capacitor.Release.ExportDir
	if exportDir == "" {
		exportDir = "dist/mobile"
	}

	// Create export directory
	if err := os.MkdirAll(exportDir, 0755); err != nil {
		return fmt.Errorf("failed to create export directory: %w", err)
	}

	// Copy APK files
	apkGlob := "android/app/build/outputs/apk/release/*.apk"
	apkFiles, err := filepath.Glob(apkGlob)
	if err != nil {
		return fmt.Errorf("failed to find APK files: %w", err)
	}

	for _, apkFile := range apkFiles {
		filename := filepath.Base(apkFile)
		destPath := filepath.Join(exportDir, filename)
		if err := copyFile(apkFile, destPath); err != nil {
			return fmt.Errorf("failed to copy APK file %s: %w", apkFile, err)
		}
	}

	// Copy AAB files if they exist
	aabGlob := "android/app/build/outputs/bundle/release/*.aab"
	aabFiles, err := filepath.Glob(aabGlob)
	if err != nil {
		return fmt.Errorf("failed to find AAB files: %w", err)
	}

	for _, aabFile := range aabFiles {
		filename := filepath.Base(aabFile)
		destPath := filepath.Join(exportDir, filename)
		if err := copyFile(aabFile, destPath); err != nil {
			return fmt.Errorf("failed to copy AAB file %s: %w", aabFile, err)
		}
	}

	return nil
}

// copyFile copies a file from src to dst
func copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = destFile.ReadFrom(sourceFile)
	return err
}

// GetScore returns the mobile build compliance score
func (m *Module) GetScore() (int, error) {
	if !m.config.Enabled {
		return 100, nil // Disabled = perfect compliance
	}

	score := 100

	// Check iOS requirements
	if m.config.Platforms.IOS {
		if _, err := os.Stat(filepath.Join(m.config.Capacitor.ProjectDir, "ios")); os.IsNotExist(err) {
			score -= 25
		}
	}

	// Check Android requirements
	if m.config.Platforms.Android {
		if _, err := os.Stat(filepath.Join(m.config.Capacitor.ProjectDir, "android")); os.IsNotExist(err) {
			score -= 25
		}
	}

	// Check Capacitor configuration
	configPath := filepath.Join(m.config.Capacitor.ProjectDir, "capacitor.config.json")
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		score -= 25
	}

	// Check package.json
	packagePath := filepath.Join(m.config.Capacitor.ProjectDir, "package.json")
	if _, err := os.Stat(packagePath); os.IsNotExist(err) {
		score -= 25
	}

	if score < 0 {
		score = 0
	}

	return score, nil
}

// GetViolations returns mobile build violations
func (m *Module) GetViolations() []types.Violation {
	var violations []types.Violation

	if !m.config.Enabled {
		return violations
	}

	// Check iOS platform
	if m.config.Platforms.IOS {
		iosPath := filepath.Join(m.config.Capacitor.ProjectDir, "ios")
		if _, err := os.Stat(iosPath); os.IsNotExist(err) {
			violations = append(violations, types.Violation{
				Type:        "missing_ios_platform",
				Description: "iOS platform not found. Run 'npx cap add ios'",
				Severity:    "high",
			})
		}
	}

	// Check Android platform
	if m.config.Platforms.Android {
		androidPath := filepath.Join(m.config.Capacitor.ProjectDir, "android")
		if _, err := os.Stat(androidPath); os.IsNotExist(err) {
			violations = append(violations, types.Violation{
				Type:        "missing_android_platform",
				Description: "Android platform not found. Run 'npx cap add android'",
				Severity:    "high",
			})
		}
	}

	return violations
}
