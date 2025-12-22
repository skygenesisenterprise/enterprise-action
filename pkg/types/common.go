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
	DeploymentModule ModuleType = "deployment"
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

// Logger interface for logging
type Logger interface {
	Info(msg string)
	Infof(format string, args ...interface{})
	Warn(msg string)
	Warnf(format string, args ...interface{})
	Error(msg string)
	Errorf(format string, args ...interface{})
	Debug(msg string)
	Debugf(format string, args ...interface{})
}

// Violation represents a governance or compliance violation
type Violation struct {
	Type        string `json:"type"`
	Description string `json:"description"`
	Severity    string `json:"severity"`
	File        string `json:"file,omitempty"`
	Line        int    `json:"line,omitempty"`
}

// MobileConfig represents mobile build configuration
type MobileConfig struct {
	Enabled   bool                  `yaml:"enabled"`
	Platforms MobilePlatformsConfig `yaml:"platforms"`
	Capacitor MobileCapacitorConfig `yaml:"capacitor"`
}

// MobilePlatformsConfig represents mobile platforms configuration
type MobilePlatformsConfig struct {
	IOS     bool `yaml:"ios"`
	Android bool `yaml:"android"`
}

// MobileCapacitorConfig represents Capacitor-specific configuration
type MobileCapacitorConfig struct {
	ProjectDir string                     `yaml:"project_dir"`
	App        MobileCapacitorAppConfig   `yaml:"app"`
	Build      MobileCapacitorBuildConfig `yaml:"build"`
	IOS        MobileIOSConfig            `yaml:"ios"`
	Android    MobileAndroidConfig        `yaml:"android"`
	Plugins    MobilePluginsConfig        `yaml:"plugins"`
	Release    MobileReleaseConfig        `yaml:"release"`
	Testing    MobileTestingConfig        `yaml:"testing"`
}

// MobileCapacitorAppConfig represents Capacitor app configuration
type MobileCapacitorAppConfig struct {
	AppID          string `yaml:"app_id"`
	AppName        string `yaml:"app_name"`
	WebDir         string `yaml:"web_dir"`
	PackageManager string `yaml:"package_manager"`
}

// MobileCapacitorBuildConfig represents Capacitor build configuration
type MobileCapacitorBuildConfig struct {
	SyncBeforeBuild bool   `yaml:"sync_before_build"`
	Clean           bool   `yaml:"clean"`
	Type            string `yaml:"type"`
}

// MobileIOSConfig represents iOS-specific configuration
type MobileIOSConfig struct {
	DeploymentTarget string            `yaml:"deployment_target"`
	Configuration    string            `yaml:"configuration"`
	Signing          MobileIOSSigning  `yaml:"signing"`
	Xcode            MobileXcodeConfig `yaml:"xcode"`
}

// MobileIOSSigning represents iOS signing configuration
type MobileIOSSigning struct {
	Enabled             bool   `yaml:"enabled"`
	ProvisioningProfile string `yaml:"provisioning_profile"`
	Certificate         string `yaml:"certificate"`
	TeamID              string `yaml:"team_id"`
}

// MobileXcodeConfig represents Xcode configuration
type MobileXcodeConfig struct {
	Version       string            `yaml:"version"`
	BuildSettings map[string]string `yaml:"build_settings"`
}

// MobileAndroidConfig represents Android-specific configuration
type MobileAndroidConfig struct {
	CompileSDKVersion int                  `yaml:"compile_sdk_version"`
	MinSDKVersion     int                  `yaml:"min_sdk_version"`
	TargetSDKVersion  int                  `yaml:"target_sdk_version"`
	BuildType         string               `yaml:"build_type"`
	Signing           MobileAndroidSigning `yaml:"signing"`
	Gradle            MobileGradleConfig   `yaml:"gradle"`
}

// MobileAndroidSigning represents Android signing configuration
type MobileAndroidSigning struct {
	Enabled          bool   `yaml:"enabled"`
	KeystorePath     string `yaml:"keystore_path"`
	KeystorePassword string `yaml:"keystore_password"`
	KeyAlias         string `yaml:"key_alias"`
	KeyPassword      string `yaml:"key_password"`
}

// MobileGradleConfig represents Gradle configuration
type MobileGradleConfig struct {
	UseWrapper bool              `yaml:"use_wrapper"`
	Tasks      []string          `yaml:"tasks"`
	Properties map[string]string `yaml:"properties"`
}

// MobilePluginsConfig represents plugin configuration
type MobilePluginsConfig struct {
	SplashScreen MobileSplashScreenConfig `yaml:"splash_screen"`
	StatusBar    MobileStatusBarConfig    `yaml:"status_bar"`
	App          MobileAppPluginConfig    `yaml:"app"`
	Device       MobileDeviceConfig       `yaml:"device"`
	Network      MobileNetworkConfig      `yaml:"network"`
}

// MobileSplashScreenConfig represents splash screen configuration
type MobileSplashScreenConfig struct {
	Enabled      bool `yaml:"enabled"`
	ShowDuration int  `yaml:"show_duration"`
	AutoHide     bool `yaml:"auto_hide"`
}

// MobileStatusBarConfig represents status bar configuration
type MobileStatusBarConfig struct {
	Enabled bool   `yaml:"enabled"`
	Style   string `yaml:"style"`
}

// MobileAppPluginConfig represents app plugin configuration
type MobileAppPluginConfig struct {
	Enabled bool `yaml:"enabled"`
}

// MobileDeviceConfig represents device plugin configuration
type MobileDeviceConfig struct {
	Enabled bool `yaml:"enabled"`
}

// MobileNetworkConfig represents network plugin configuration
type MobileNetworkConfig struct {
	Enabled bool `yaml:"enabled"`
}

// MobileReleaseConfig represents release configuration
type MobileReleaseConfig struct {
	CreateArtifacts bool                `yaml:"create_artifacts"`
	Formats         MobileFormatsConfig `yaml:"formats"`
	ExportDir       string              `yaml:"export_dir"`
	GitHub          MobileGitHubConfig  `yaml:"github"`
}

// MobileFormatsConfig represents artifact formats configuration
type MobileFormatsConfig struct {
	IOS     []string `yaml:"ios"`
	Android []string `yaml:"android"`
}

// MobileGitHubConfig represents GitHub release configuration
type MobileGitHubConfig struct {
	Enabled       bool `yaml:"enabled"`
	CreateRelease bool `yaml:"create_release"`
	UploadAssets  bool `yaml:"upload_assets"`
}

// MobileTestingConfig represents testing configuration
type MobileTestingConfig struct {
	Enabled bool                    `yaml:"enabled"`
	IOS     MobileIOSTestConfig     `yaml:"ios"`
	Android MobileAndroidTestConfig `yaml:"android"`
}

// MobileIOSTestConfig represents iOS testing configuration
type MobileIOSTestConfig struct {
	UnitTests bool   `yaml:"unit_tests"`
	UITests   bool   `yaml:"ui_tests"`
	Target    string `yaml:"target"`
}

// MobileAndroidTestConfig represents Android testing configuration
type MobileAndroidTestConfig struct {
	UnitTests            bool   `yaml:"unit_tests"`
	InstrumentationTests bool   `yaml:"instrumentation_tests"`
	Variant              string `yaml:"variant"`
}

// =============================================================================
// WORKFLOW CONFIGURATION TYPES
// =============================================================================

// =============================================================================
// MOBILE & DESKTOP BUILD CONFIGURATION TYPES
// =============================================================================

// IOSBuildConfig represents iOS build configuration
type IOSBuildConfig struct {
	Enabled          bool              `yaml:"enabled"`
	DeploymentTarget string            `yaml:"deployment_target"`
	Configuration    []string          `yaml:"configuration"`
	Signing          IOSSigningConfig  `yaml:"signing"`
	Xcode            XcodeBuildConfig  `yaml:"xcode"`
	AppStore         IOSAppStoreConfig `yaml:"app_store"`
}

// IOSSigningConfig represents iOS signing configuration
type IOSSigningConfig struct {
	Enabled             bool   `yaml:"enabled"`
	Certificate         string `yaml:"certificate"`
	ProvisioningProfile string `yaml:"provisioning_profile"`
	TeamID              string `yaml:"team_id"`
}

// XcodeBuildConfig represents Xcode build configuration
type XcodeBuildConfig struct {
	Version       string            `yaml:"version"`
	BuildSettings map[string]string `yaml:"build_settings"`
}

// IOSAppStoreConfig represents App Store configuration
type IOSAppStoreConfig struct {
	Enabled  bool   `yaml:"enabled"`
	AppID    string `yaml:"app_id"`
	APIKey   string `yaml:"api_key"`
	IssuerID string `yaml:"issuer_id"`
}

// AndroidBuildConfig represents Android build configuration
type AndroidBuildConfig struct {
	Enabled           bool                   `yaml:"enabled"`
	CompileSDKVersion int                    `yaml:"compile_sdk_version"`
	MinSDKVersion     int                    `yaml:"min_sdk_version"`
	TargetSDKVersion  int                    `yaml:"target_sdk_version"`
	BuildTypes        []string               `yaml:"build_types"`
	Signing           AndroidSigningConfig   `yaml:"signing"`
	Gradle            AndroidGradleConfig    `yaml:"gradle"`
	PlayStore         AndroidPlayStoreConfig `yaml:"play_store"`
}

// AndroidSigningConfig represents Android signing configuration
type AndroidSigningConfig struct {
	Enabled          bool   `yaml:"enabled"`
	Keystore         string `yaml:"keystore"`
	KeystorePassword string `yaml:"keystore_password"`
	KeyAlias         string `yaml:"key_alias"`
	KeyPassword      string `yaml:"key_password"`
}

// AndroidGradleConfig represents Gradle configuration
type AndroidGradleConfig struct {
	UseWrapper bool                `yaml:"use_wrapper"`
	Tasks      map[string][]string `yaml:"tasks"`
	Properties map[string]string   `yaml:"properties"`
}

// AndroidPlayStoreConfig represents Play Store configuration
type AndroidPlayStoreConfig struct {
	Enabled        bool   `yaml:"enabled"`
	ServiceAccount string `yaml:"service_account"`
	PackageName    string `yaml:"package_name"`
	Track          string `yaml:"track"`
}

// WindowsSigningConfig represents Windows code signing configuration
type WindowsSigningConfig struct {
	Enabled         bool   `yaml:"enabled"`
	Certificate     string `yaml:"certificate"`
	TimestampServer string `yaml:"timestamp_server"`
}

// MSBuildConfig represents MSBuild configuration
type MSBuildConfig struct {
	Configuration []string `yaml:"configuration"`
	Platform      []string `yaml:"platform"`
	Restore       bool     `yaml:"restore"`
	SelfContained bool     `yaml:"self_contained"`
}

// MacOSSigningConfig represents macOS code signing configuration
type MacOSSigningConfig struct {
	Enabled     bool   `yaml:"enabled"`
	Identity    string `yaml:"identity"`
	Certificate string `yaml:"certificate"`
}

// FPMConfig represents FPM configuration for Linux packages
type FPMConfig struct {
	Maintainer string `yaml:"maintainer"`
	License    string `yaml:"license"`
	Vendor     string `yaml:"vendor"`
	URL        string `yaml:"url"`
}

// =============================================================================
// CODE SIGNING CONFIGURATION TYPES
// =============================================================================

// CodeSigningConfig represents code signing configuration
type CodeSigningConfig struct {
	Enabled   bool                           `yaml:"enabled"`
	Providers map[string]CodeSigningProvider `yaml:"providers"`
}

// CodeSigningProvider represents a code signing provider
type CodeSigningProvider struct {
	Type    string `yaml:"type"`
	KeyRef  string `yaml:"key_ref"`
	Timeout string `yaml:"timeout"`
}

// EnterpriseConfig represents the complete enterprise CI/CD configuration
type EnterpriseConfig struct {
	Version    string              `yaml:"version"`
	Workflows  map[string]Workflow `yaml:"workflows"`
	Build      BuildConfig         `yaml:"build"`
	Registries RegistriesConfig    `yaml:"registries"`
	Security   SecurityConfig      `yaml:"security"`
	Deployment DeploymentConfig    `yaml:"deployment"`
	Artifacts  ArtifactsConfig     `yaml:"artifacts"`

	// Legacy configuration sections for backward compatibility
	Mode           string   `yaml:"mode"`
	Language       Language `yaml:"language"`
	TimeoutMinutes int      `yaml:"timeout_minutes"`

	// Original sections
	Compliance    ComplianceConfig             `yaml:"compliance"`
	Governance    GovernanceConfig             `yaml:"governance"`
	Notifications NotificationConfig           `yaml:"notifications"`
	Advanced      AdvancedConfig               `yaml:"advanced"`
	Environments  map[string]EnvironmentConfig `yaml:"environments"`
}

// Workflow represents a CI/CD workflow
type Workflow struct {
	Triggers    TriggerConfig `yaml:"triggers"`
	Environment string        `yaml:"environment"`
	Timeout     string        `yaml:"timeout"`
	Jobs        []JobConfig   `yaml:"jobs"`
}

// TriggerConfig represents workflow triggers
type TriggerConfig struct {
	Push        PushTriggerConfig `yaml:"push"`
	PullRequest PullRequestConfig `yaml:"pull_request"`
	Schedule    []string          `yaml:"schedule"`
}

// PushTriggerConfig represents push triggers
type PushTriggerConfig struct {
	Branches []string `yaml:"branches"`
	Paths    []string `yaml:"paths"`
	Tags     []string `yaml:"tags"`
}

// PullRequestConfig represents PR triggers
type PullRequestConfig struct {
	Branches []string `yaml:"branches"`
	Paths    []string `yaml:"paths"`
}

// JobConfig represents a workflow job
type JobConfig struct {
	Name      string         `yaml:"name"`
	Type      string         `yaml:"type"`
	Action    string         `yaml:"action"`
	Needs     []string       `yaml:"needs"`
	Condition string         `yaml:"condition"`
	Timeout   string         `yaml:"timeout"`
	Outputs   []string       `yaml:"outputs"`
	Scope     string         `yaml:"scope"`
	Strategy  MatrixStrategy `yaml:"strategy"`
}

// MatrixStrategy represents matrix build strategy
type MatrixStrategy struct {
	Matrix map[string][]string `yaml:"matrix"`
}

// =============================================================================
// BUILD CONFIGURATION TYPES
// =============================================================================

// BuildConfig represents build configuration for all targets
type BuildConfig struct {
	Docker  DockerBuildConfig  `yaml:"docker"`
	Mobile  MobileBuildConfig  `yaml:"mobile"`
	Desktop DesktopBuildConfig `yaml:"desktop"`
}

// DockerBuildConfig represents Docker build configuration
type DockerBuildConfig struct {
	Enabled    bool              `yaml:"enabled"`
	Context    string            `yaml:"context"`
	Dockerfile string            `yaml:"dockerfile"`
	Platforms  []string          `yaml:"platforms"`
	Args       map[string]string `yaml:"args"`
	Cache      DockerCacheConfig `yaml:"cache"`
	Tags       []string          `yaml:"tags"`
	Labels     map[string]string `yaml:"labels"`
	Push       bool              `yaml:"push"`
	Load       bool              `yaml:"load"`
	Outputs    []string          `yaml:"outputs"`
}

// DockerCacheConfig represents Docker cache configuration
type DockerCacheConfig struct {
	Enabled bool   `yaml:"enabled"`
	Type    string `yaml:"type"`
	From    string `yaml:"from"`
	To      string `yaml:"to"`
}

// MobileBuildConfig represents mobile build configuration
type MobileBuildConfig struct {
	Enabled   bool                  `yaml:"enabled"`
	Capacitor MobileCapacitorConfig `yaml:"capacitor"`
	IOS       IOSBuildConfig        `yaml:"ios"`
	Android   AndroidBuildConfig    `yaml:"android"`
}

// DesktopBuildConfig represents desktop build configuration
type DesktopBuildConfig struct {
	Enabled bool               `yaml:"enabled"`
	Windows WindowsBuildConfig `yaml:"windows"`
	MacOS   MacOSBuildConfig   `yaml:"macos"`
	Linux   LinuxBuildConfig   `yaml:"linux"`
}

// WindowsBuildConfig represents Windows build configuration
type WindowsBuildConfig struct {
	Enabled      bool                 `yaml:"enabled"`
	Architecture []string             `yaml:"architecture"`
	Installer    string               `yaml:"installer"`
	Framework    string               `yaml:"framework"`
	Signing      WindowsSigningConfig `yaml:"signing"`
	MSBuild      MSBuildConfig        `yaml:"msbuild"`
}

// MacOSBuildConfig represents macOS build configuration
type MacOSBuildConfig struct {
	Enabled      bool               `yaml:"enabled"`
	Architecture []string           `yaml:"architecture"`
	Package      string             `yaml:"package"`
	Notarization bool               `yaml:"notarization"`
	Signing      MacOSSigningConfig `yaml:"signing"`
	Xcode        XcodeBuildConfig   `yaml:"xcode"`
}

// LinuxBuildConfig represents Linux build configuration
type LinuxBuildConfig struct {
	Enabled      bool      `yaml:"enabled"`
	Architecture []string  `yaml:"architecture"`
	Packages     []string  `yaml:"packages"`
	FPM          FPMConfig `yaml:"fpm"`
}

// =============================================================================
// REGISTRY CONFIGURATION TYPES
// =============================================================================

// RegistriesConfig represents all registry configurations
type RegistriesConfig struct {
	Docker []DockerRegistryConfig `yaml:"docker"`
	Mobile []MobileRegistryConfig `yaml:"mobile"`
}

// DockerRegistryConfig represents Docker registry configuration
type DockerRegistryConfig struct {
	Name     string `yaml:"name"`
	Type     string `yaml:"type"`
	URL      string `yaml:"url"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	Project  string `yaml:"project"`
}

// MobileRegistryConfig represents mobile store configuration
type MobileRegistryConfig struct {
	Name           string `yaml:"name"`
	Type           string `yaml:"type"`
	APIKey         string `yaml:"api_key"`
	IssuerID       string `yaml:"issuer_id"`
	ServiceAccount string `yaml:"service_account"`
	PackageName    string `yaml:"package_name"`
}

// =============================================================================
// DEPLOYMENT CONFIGURATION TYPES
// =============================================================================

// DeploymentConfig represents deployment configuration
type DeploymentConfig struct {
	Environments map[string]EnvironmentDeploymentConfig `yaml:"environments"`
}

// EnvironmentDeploymentConfig represents environment-specific deployment configuration
type EnvironmentDeploymentConfig struct {
	Type              string              `yaml:"type"`
	Strategy          string              `yaml:"strategy"`
	AutoDeploy        bool                `yaml:"auto_deploy"`
	RequireApproval   bool                `yaml:"require_approval"`
	RequiredApprovers int                 `yaml:"required_approvers"`
	DockerCompose     DockerComposeConfig `yaml:"docker_compose"`
	Kubernetes        KubernetesConfig    `yaml:"kubernetes"`
	HealthChecks      []HealthCheckConfig `yaml:"health_checks"`
	Rollback          RollbackConfig      `yaml:"rollback"`
	Regions           []RegionConfig      `yaml:"regions"`
	Variables         map[string]string   `yaml:"variables"`
}

// DockerComposeConfig represents Docker Compose configuration
type DockerComposeConfig struct {
	File        string   `yaml:"file"`
	Services    []string `yaml:"services"`
	HealthCheck bool     `yaml:"health_check"`
	Timeout     string   `yaml:"timeout"`
}

// KubernetesConfig represents Kubernetes deployment configuration
type KubernetesConfig struct {
	Namespace  string   `yaml:"namespace"`
	Context    string   `yaml:"context"`
	Manifests  []string `yaml:"manifests"`
	HelmChart  string   `yaml:"helm_chart"`
	HelmValues []string `yaml:"helm_values"`
}

// HealthCheckConfig represents health check configuration
type HealthCheckConfig struct {
	Endpoint       string `yaml:"endpoint"`
	ExpectedStatus int    `yaml:"expected_status"`
	Timeout        string `yaml:"timeout"`
	Interval       string `yaml:"interval"`
}

// RollbackConfig represents rollback configuration
type RollbackConfig struct {
	Enabled             bool   `yaml:"enabled"`
	OnFailure           bool   `yaml:"on_failure"`
	Timeout             string `yaml:"timeout"`
	Cleanup             bool   `yaml:"cleanup"`
	InvestigationPeriod string `yaml:"investigation_period"`
}

// RegionConfig represents multi-region deployment configuration
type RegionConfig struct {
	Name    string `yaml:"name"`
	Cluster string `yaml:"cluster"`
	Primary bool   `yaml:"primary"`
}

// =============================================================================
// ARTIFACTS CONFIGURATION TYPES
// =============================================================================

// ArtifactsConfig represents artifact management configuration
type ArtifactsConfig struct {
	Storage   ArtifactStorageConfig   `yaml:"storage"`
	Lifecycle ArtifactLifecycleConfig `yaml:"lifecycle"`
	Metadata  ArtifactMetadataConfig  `yaml:"metadata"`
}

// ArtifactStorageConfig represents artifact storage configuration
type ArtifactStorageConfig struct {
	Primary   StorageConfig `yaml:"primary"`
	Secondary StorageConfig `yaml:"secondary"`
	Cache     CacheConfig   `yaml:"cache"`
}

// StorageConfig represents storage configuration
type StorageConfig struct {
	Type          string `yaml:"type"`
	Bucket        string `yaml:"bucket"`
	Region        string `yaml:"region"`
	Encryption    bool   `yaml:"encryption"`
	RetentionDays int    `yaml:"retention_days"`
	Path          string `yaml:"path"`
	MaxSize       string `yaml:"max_size"`
	CleanupAfter  string `yaml:"cleanup_after"`
}

// CacheConfig represents cache configuration
type CacheConfig struct {
	Type         string `yaml:"type"`
	Path         string `yaml:"path"`
	MaxSize      string `yaml:"max_size"`
	CleanupAfter string `yaml:"cleanup_after"`
}

// ArtifactLifecycleConfig represents artifact lifecycle configuration
type ArtifactLifecycleConfig struct {
	Promotion []PromotionConfig `yaml:"promotion"`
	Retention RetentionConfig   `yaml:"retention"`
}

// PromotionConfig represents artifact promotion configuration
type PromotionConfig struct {
	From      string `yaml:"from"`
	To        string `yaml:"to"`
	Condition string `yaml:"condition"`
}

// RetentionConfig represents artifact retention configuration
type RetentionConfig struct {
	Builds    map[string]string `yaml:"builds"`
	Releases  string            `yaml:"releases"`
	Snapshots string            `yaml:"snapshots"`
}

// ArtifactMetadataConfig represents artifact metadata configuration
type ArtifactMetadataConfig struct {
	Extract    MetadataExtractConfig `yaml:"extract"`
	Custom     map[string]string     `yaml:"custom"`
	Compliance ComplianceMetadata    `yaml:"compliance"`
}

// MetadataExtractConfig represents metadata extraction configuration
type MetadataExtractConfig struct {
	Git          bool `yaml:"git"`
	BuildInfo    bool `yaml:"build_info"`
	Dependencies bool `yaml:"dependencies"`
	SecurityScan bool `yaml:"security_scans"`
}

// ComplianceMetadata represents compliance metadata configuration
type ComplianceMetadata struct {
	SBOM         bool `yaml:"sbom"`
	CVEScan      bool `yaml:"cve_scan"`
	LicenseCheck bool `yaml:"license_check"`
	Provenance   bool `yaml:"provenance"`
}

// =============================================================================
// ENHANCED SECURITY CONFIGURATION TYPES
// =============================================================================

// SecurityConfig represents comprehensive security configuration
type SecurityConfig struct {
	Enabled        bool              `yaml:"enabled"`
	FailOnCritical bool              `yaml:"fail_on_critical"`
	SecretScan     bool              `yaml:"secret_scan"`
	SCA            SCAConfig         `yaml:"sca"`
	SAST           SASTConfig        `yaml:"sast"`
	Secrets        SecretConfig      `yaml:"secrets"`
	IaC            IaCConfig         `yaml:"iac"`
	Container      ContainerConfig   `yaml:"container"`
	CodeSigning    CodeSigningConfig `yaml:"code_signing"`
}

// SCAConfig represents Software Composition Analysis configuration
type SCAConfig struct {
	Enabled  bool               `yaml:"enabled"`
	Tools    []SCAToolConfig    `yaml:"tools"`
	CustomDB CustomVulnDBConfig `yaml:"custom_db"`
}

// SCAToolConfig represents SCA tool configuration
type SCAToolConfig struct {
	Name       string   `yaml:"name"`
	FailOn     []string `yaml:"fail_on"`
	Severities []string `yaml:"severities"`
	Monitor    bool     `yaml:"monitor"`
	Format     []string `yaml:"format"`
	DBUpdate   bool     `yaml:"db_update"`
	Timeout    string   `yaml:"timeout"`
}

// CustomVulnDBConfig represents custom vulnerability database configuration
type CustomVulnDBConfig struct {
	Enabled         bool   `yaml:"enabled"`
	URL             string `yaml:"url"`
	UpdateFrequency string `yaml:"update_frequency"`
}

// SASTConfig represents Static Application Security Testing configuration
type SASTConfig struct {
	Enabled bool             `yaml:"enabled"`
	Tools   []SASTToolConfig `yaml:"tools"`
}

// SASTToolConfig represents SAST tool configuration
type SASTToolConfig struct {
	Name        string   `yaml:"name"`
	Server      string   `yaml:"server"`
	Token       string   `yaml:"token"`
	Username    string   `yaml:"username"`
	Password    string   `yaml:"password"`
	Config      []string `yaml:"config"`
	Preset      string   `yaml:"preset"`
	QualityGate bool     `yaml:"quality_gate"`
	Timeout     string   `yaml:"timeout"`
}

// SecretConfig represents secret detection configuration
type SecretConfig struct {
	Enabled            bool            `yaml:"enabled"`
	PredefinedPatterns []string        `yaml:"predefined_patterns"`
	CustomPatterns     []CustomPattern `yaml:"custom_patterns"`
	ExcludePaths       []string        `yaml:"exclude_paths"`
}

// CustomPattern represents custom secret detection pattern
type CustomPattern struct {
	Name     string `yaml:"name"`
	Pattern  string `yaml:"pattern"`
	Severity string `yaml:"severity"`
}

// IaCConfig represents Infrastructure as Code scanning configuration
type IaCConfig struct {
	Enabled bool            `yaml:"enabled"`
	Tools   []IaCToolConfig `yaml:"tools"`
}

// IaCToolConfig represents IaC scanning tool configuration
type IaCToolConfig struct {
	Name        string   `yaml:"name"`
	Directories []string `yaml:"directories"`
	Frameworks  []string `yaml:"frameworks"`
	Config      string   `yaml:"config"`
}

// ContainerConfig represents container security configuration
type ContainerConfig struct {
	Enabled bool                   `yaml:"enabled"`
	Tools   []ContainerToolConfig  `yaml:"tools"`
	Runtime ContainerRuntimeConfig `yaml:"runtime"`
}

// ContainerToolConfig represents container security tool configuration
type ContainerToolConfig struct {
	Name              string   `yaml:"name"`
	ScanTypes         []string `yaml:"scan_types"`
	SeverityThreshold string   `yaml:"severity_threshold"`
	DatabaseUpdate    bool     `yaml:"database_update"`
	IgnoreUnfixed     bool     `yaml:"ignore_unfixed"`
}

// ContainerRuntimeConfig represents container runtime security configuration
type ContainerRuntimeConfig struct {
	Enabled bool                   `yaml:"enabled"`
	Tools   []ContainerRuntimeTool `yaml:"tools"`
}

// ContainerRuntimeTool represents container runtime security tool
type ContainerRuntimeTool struct {
	Name   string `yaml:"name"`
	Config string `yaml:"config"`
	Output string `yaml:"output"`
}

// =============================================================================
// LEGACY CONFIGURATION TYPES (for backward compatibility)
// =============================================================================

// ComplianceConfig represents compliance configuration
type ComplianceConfig struct {
	Reports         bool                 `yaml:"reports"`
	ExportArtifacts bool                 `yaml:"export_artifacts"`
	Formats         []string             `yaml:"formats"`
	Thresholds      ComplianceThresholds `yaml:"thresholds"`
}

// ComplianceThresholds represents compliance thresholds
type ComplianceThresholds struct {
	MinSecurityScore   int `yaml:"min_security_score"`
	MinGovernanceScore int `yaml:"min_governance_score"`
	MaxCriticalIssues  int `yaml:"max_critical_issues"`
	MaxWarnings        int `yaml:"max_warnings"`
}

// GovernanceConfig represents governance configuration
type GovernanceConfig struct {
	Enabled            bool                         `yaml:"enabled"`
	BranchPolicies     GovernanceBranchPolicies     `yaml:"branch_policies"`
	CommitPolicies     GovernanceCommitPolicies     `yaml:"commit_policies"`
	VersionPolicies    GovernanceVersionPolicies    `yaml:"version_policies"`
	FilePolicies       GovernanceFilePolicies       `yaml:"file_policies"`
	RepositoryPolicies GovernanceRepositoryPolicies `yaml:"repository_policies"`
}

// GovernanceBranchPolicies represents branch policies
type GovernanceBranchPolicies struct {
	AllowedPatterns []string `yaml:"allowed_patterns"`
	ExemptBranches  []string `yaml:"exempt_branches"`
}

// GovernanceCommitPolicies represents commit policies
type GovernanceCommitPolicies struct {
	AllowedPatterns []string `yaml:"allowed_patterns"`
	MaxCommits      int      `yaml:"max_commits"`
}

// GovernanceVersionPolicies represents version policies
type GovernanceVersionPolicies struct {
	RequireSemver   bool     `yaml:"require_semver"`
	VersionFiles    []string `yaml:"version_files"`
	AllowPrerelease bool     `yaml:"allow_prerelease"`
}

// GovernanceFilePolicies represents file policies
type GovernanceFilePolicies struct {
	ProhibitedPatterns []string            `yaml:"prohibited_patterns"`
	MaxFileSizeMB      int                 `yaml:"max_file_size_mb"`
	RequiredFiles      map[string][]string `yaml:"required_files"`
}

// GovernanceRepositoryPolicies represents repository policies
type GovernanceRepositoryPolicies struct {
	RequiredFiles    []string `yaml:"required_files"`
	RecommendedFiles []string `yaml:"recommended_files"`
}

// NotificationConfig represents notification configuration
type NotificationConfig struct {
	Enabled  bool                 `yaml:"enabled"`
	Channels NotificationChannels `yaml:"channels"`
}

// NotificationChannels represents notification channels
type NotificationChannels struct {
	GitHubStatus bool              `yaml:"github_status"`
	Slack        NotificationSlack `yaml:"slack"`
	Email        NotificationEmail `yaml:"email"`
}

// NotificationSlack represents Slack notification configuration
type NotificationSlack struct {
	Enabled    bool   `yaml:"enabled"`
	WebhookURL string `yaml:"webhook_url"`
	Channel    string `yaml:"channel"`
}

// NotificationEmail represents email notification configuration
type NotificationEmail struct {
	Enabled    bool     `yaml:"enabled"`
	SMTPServer string   `yaml:"smtp_server"`
	SMTPPort   int      `yaml:"smtp_port"`
	Username   string   `yaml:"username"`
	Password   string   `yaml:"password"`
	Recipients []string `yaml:"recipients"`
}

// AdvancedConfig represents advanced configuration
type AdvancedConfig struct {
	Cache    AdvancedCacheConfig    `yaml:"cache"`
	Parallel AdvancedParallelConfig `yaml:"parallel"`
	Debug    AdvancedDebugConfig    `yaml:"debug"`
}

// AdvancedCacheConfig represents advanced cache configuration
type AdvancedCacheConfig struct {
	Enabled     bool   `yaml:"enabled"`
	KeyStrategy string `yaml:"key_strategy"`
	TTLHours    int    `yaml:"ttl_hours"`
}

// AdvancedParallelConfig represents parallel execution configuration
type AdvancedParallelConfig struct {
	Enabled bool `yaml:"enabled"`
	MaxJobs int  `yaml:"max_jobs"`
}

// AdvancedDebugConfig represents debug configuration
type AdvancedDebugConfig struct {
	Enabled      bool `yaml:"enabled"`
	Verbose      bool `yaml:"verbose"`
	PreserveTemp bool `yaml:"preserve_temp"`
}

// EnvironmentConfig represents environment-specific configuration
type EnvironmentConfig struct {
	Mode       string           `yaml:"mode"`
	Security   SecurityConfig   `yaml:"security"`
	Governance GovernanceConfig `yaml:"governance"`
	Advanced   AdvancedConfig   `yaml:"advanced"`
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
