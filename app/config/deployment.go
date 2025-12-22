package config

// DeploymentConfig defines deployment management configuration
type DeploymentConfig struct {
	Enabled bool `yaml:"enabled"`
}

// PagesConfig defines GitHub Pages deployment configuration
type PagesConfig struct {
	Enabled bool             `yaml:"enabled"`
	Source  string           `yaml:"source"`
	Branch  string           `yaml:"branch"`
	Build   PagesBuildConfig `yaml:"build"`
}

// PagesBuildConfig defines Pages build configuration
type PagesBuildConfig struct {
	Enabled bool     `yaml:"enabled"`
	Command string   `yaml:"command"`
	Args    []string `yaml:"args"`
}

// ReleasesConfig defines GitHub Releases configuration
type ReleasesConfig struct {
	Enabled    bool           `yaml:"enabled"`
	Tag        string         `yaml:"tag"`
	Name       string         `yaml:"name"`
	Draft      bool           `yaml:"draft"`
	PreRelease bool           `yaml:"prerelease"`
	Assets     []ReleaseAsset `yaml:"assets"`
}

// ReleaseAsset defines a release asset
type ReleaseAsset struct {
	Path string `yaml:"path"`
	Name string `yaml:"name"`
}

// EnvironmentsConfig defines GitHub Environments configuration
type EnvironmentsConfig struct {
	Enabled         bool               `yaml:"enabled"`
	Name            string             `yaml:"name"`
	URL             string             `yaml:"url"`
	ProtectionRules EnvProtectionRules `yaml:"protection"`
	Steps           []EnvStep          `yaml:"steps"`
}

// EnvProtectionRules defines environment protection rules
type EnvProtectionRules struct {
	RequiredReviewers int `yaml:"required_reviewers"`
	WaitTimer         int `yaml:"wait_timer"`
}

// EnvStep defines a deployment step
type EnvStep struct {
	Name string `yaml:"name"`
	Run  string `yaml:"run"`
}

// DeploymentModuleConfig defines deployment module configuration
type DeploymentModuleConfig struct {
	Pages        PagesConfig        `yaml:"pages"`
	Releases     ReleasesConfig     `yaml:"releases"`
	Environments EnvironmentsConfig `yaml:"environments"`
}

// DeploymentMethodsConfig defines deployment methods configuration
type DeploymentMethodsConfig struct {
	Pages        DeploymentModuleConfig `yaml:"pages"`
	Releases     DeploymentModuleConfig `yaml:"releases"`
	Environments DeploymentModuleConfig `yaml:"environments"`
}
