package workflow

import (
	"context"
	"fmt"
	"strings"

	"github.com/skygenesisenterprise/enterprise-action/pkg/types"
)

// WorkflowEngine represents the workflow execution engine
type WorkflowEngine struct {
	config *types.EnterpriseConfig
	logger types.Logger
	ctx    context.Context
}

// NewWorkflowEngine creates a new workflow engine
func NewWorkflowEngine(config *types.EnterpriseConfig, logger types.Logger, ctx context.Context) *WorkflowEngine {
	return &WorkflowEngine{
		config: config,
		logger: logger,
		ctx:    ctx,
	}
}

// Execute executes the appropriate workflow based on trigger
func (we *WorkflowEngine) Execute(trigger types.TriggerConfig, eventName string) error {
	// Determine which workflow to run
	workflow, err := we.selectWorkflow(trigger, eventName)
	if err != nil {
		return fmt.Errorf("workflow selection failed: %w", err)
	}

	if workflow == nil {
		we.logger.Info("No workflow matches trigger")
		return nil
	}

	we.logger.Infof("Executing workflow: %s", workflow.Name)

	// Create execution context
	var environment *types.EnvironmentConfig
	if envConfig, exists := we.config.Environments[workflow.Env]; exists {
		environment = &envConfig
	}

	execContext := &WorkflowExecutionContext{
		Workflow:    workflow,
		Trigger:     trigger,
		Environment: environment,
		Config:      we.config,
		Logger:      we.logger,
		Ctx:         we.ctx,
	}

	// Execute workflow jobs
	return we.executeJobs(execContext)
}

// selectWorkflow selects the appropriate workflow based on trigger
func (we *WorkflowEngine) selectWorkflow(trigger types.TriggerConfig, eventName string) (*Workflow, error) {
	switch eventName {
	case "push":
		if len(trigger.Push.Branches) > 0 {
			return we.getWorkflowByName("ci"), nil
		}
		if len(trigger.Push.Tags) > 0 && strings.HasPrefix(trigger.Push.Tags[0], "v") {
			return we.getWorkflowByName("release"), nil
		}
	case "pull_request":
		return we.getWorkflowByName("ci"), nil
	case "schedule":
		return we.getWorkflowByName("ci"), nil
	}

	return nil, nil
}

// getWorkflowByName retrieves workflow by name
func (we *WorkflowEngine) getWorkflowByName(name string) *Workflow {
	if workflow, exists := we.config.Workflows[name]; exists {
		return &Workflow{
			Name:    name,
			Trigger: workflow.Triggers,
			Env:     workflow.Environment,
			Timeout: workflow.Timeout,
			Jobs:    workflow.Jobs,
		}
	}
	return nil
}

// executeJobs executes all jobs in a workflow
func (we *WorkflowEngine) executeJobs(ctx *WorkflowExecutionContext) error {
	jobResults := make(map[string]*JobResult)

	// Execute jobs based on dependencies
	for len(ctx.Jobs) > 0 {
		// Find jobs that can be executed (all dependencies satisfied)
		readyJobs := we.findReadyJobs(ctx.Jobs, jobResults)

		if len(readyJobs) == 0 {
			return fmt.Errorf("circular dependency detected or unsatisfied dependencies")
		}

		// Execute ready jobs in parallel
		for _, job := range readyJobs {
			we.removeJobFromList(&ctx.Jobs, job.Name)

			go func(j types.JobConfig) {
				result := we.executeJob(ctx, j)
				jobResults[j.Name] = result
			}(job)
		}
	}

	// Check for failed jobs
	for name, result := range jobResults {
		if !result.Success {
			return fmt.Errorf("job '%s' failed: %s", name, result.Error)
		}
	}

	return nil
}

// findReadyJobs finds jobs whose dependencies are satisfied
func (we *WorkflowEngine) findReadyJobs(jobs []types.JobConfig, results map[string]*JobResult) []types.JobConfig {
	var readyJobs []types.JobConfig

	for _, job := range jobs {
		ready := true

		// Check if all dependencies are satisfied
		for _, dep := range job.Needs {
			if result, exists := results[dep]; !exists || !result.Success {
				ready = false
				break
			}
		}

		if ready {
			readyJobs = append(readyJobs, job)
		}
	}

	return readyJobs
}

// removeJobFromList removes a job from the list by name
func (we *WorkflowEngine) removeJobFromList(jobs *[]types.JobConfig, jobName string) {
	for i, job := range *jobs {
		if job.Name == jobName {
			*jobs = append((*jobs)[:i], (*jobs)[i+1:]...)
			break
		}
	}
}

// executeJob executes a single job
func (we *WorkflowEngine) executeJob(ctx *WorkflowExecutionContext, job types.JobConfig) *JobResult {
	result := &JobResult{
		JobName: job.Name,
		Success: false,
	}

	we.logger.Infof("Executing job: %s (type: %s)", job.Name, job.Type)

	// Create job executor based on type
	executor, err := we.createJobExecutor(job.Type)
	if err != nil {
		result.Error = fmt.Sprintf("Failed to create executor: %v", err)
		return result
	}

	// Create job context
	jobCtx := &JobExecutionContext{
		Job:         job,
		WorkflowCtx: ctx,
		Inputs:      make(map[string]interface{}),
		Outputs:     make(map[string]interface{}),
	}

	// Execute the job
	err = executor.Execute(jobCtx)
	if err != nil {
		result.Error = fmt.Sprintf("Job execution failed: %v", err)
		we.logger.Errorf("Job '%s' failed: %v", job.Name, err)
		return result
	}

	result.Success = true
	result.Outputs = jobCtx.Outputs
	we.logger.Infof("Job '%s' completed successfully", job.Name)

	return result
}

// createJobExecutor creates appropriate job executor based on job type
func (we *WorkflowEngine) createJobExecutor(jobType string) (JobExecutor, error) {
	switch jobType {
	case "security":
		return NewSecurityExecutor(), nil
	case "governance":
		return NewGovernanceExecutor(), nil
	case "build":
		return NewBuildExecutor(), nil
	case "test":
		return NewTestExecutor(), nil
	case "package":
		return NewPackageExecutor(), nil
	case "deployment":
		return NewDeploymentExecutor(), nil
	case "matrix":
		return NewMatrixExecutor(we.logger), nil
	case "release":
		return NewReleaseExecutor(), nil
	default:
		return nil, fmt.Errorf("unknown job type: %s", jobType)
	}
}

// WorkflowExecutionContext represents workflow execution context
type WorkflowExecutionContext struct {
	Workflow    *Workflow
	Trigger     types.TriggerConfig
	Environment *types.EnvironmentConfig
	Config      *types.EnterpriseConfig
	Logger      types.Logger
	Ctx         context.Context
	Jobs        []types.JobConfig
}

// JobExecutionContext represents job execution context
type JobExecutionContext struct {
	Job         types.JobConfig
	WorkflowCtx *WorkflowExecutionContext
	Inputs      map[string]interface{}
	Outputs     map[string]interface{}
}

// JobResult represents job execution result
type JobResult struct {
	JobName string
	Success bool
	Error   string
	Outputs map[string]interface{}
}

// Workflow represents a workflow
type Workflow struct {
	Name    string
	Trigger types.TriggerConfig
	Env     string
	Timeout string
	Jobs    []types.JobConfig
}

// JobExecutor interface for job execution
type JobExecutor interface {
	Execute(ctx *JobExecutionContext) error
}

// SecurityExecutor for security-related jobs
type SecurityExecutor struct{}

func NewSecurityExecutor() *SecurityExecutor {
	return &SecurityExecutor{}
}

func (se *SecurityExecutor) Execute(ctx *JobExecutionContext) error {
	// Security execution logic
	ctx.WorkflowCtx.Logger.Info("Executing security job")
	return nil
}

// GovernanceExecutor for governance-related jobs
type GovernanceExecutor struct{}

func NewGovernanceExecutor() *GovernanceExecutor {
	return &GovernanceExecutor{}
}

func (ge *GovernanceExecutor) Execute(ctx *JobExecutionContext) error {
	// Governance execution logic
	ctx.WorkflowCtx.Logger.Info("Executing governance job")
	return nil
}

// BuildExecutor for build jobs
type BuildExecutor struct{}

func NewBuildExecutor() *BuildExecutor {
	return &BuildExecutor{}
}

func (be *BuildExecutor) Execute(ctx *JobExecutionContext) error {
	// Build execution logic
	ctx.WorkflowCtx.Logger.Infof("Executing build job for target: %s", ctx.Job.Type)
	return nil
}

// TestExecutor for test jobs
type TestExecutor struct{}

func NewTestExecutor() *TestExecutor {
	return &TestExecutor{}
}

func (te *TestExecutor) Execute(ctx *JobExecutionContext) error {
	// Test execution logic
	ctx.WorkflowCtx.Logger.Info("Executing test job")
	return nil
}

// PackageExecutor for packaging jobs
type PackageExecutor struct{}

func NewPackageExecutor() *PackageExecutor {
	return &PackageExecutor{}
}

func (pe *PackageExecutor) Execute(ctx *JobExecutionContext) error {
	// Package execution logic
	ctx.WorkflowCtx.Logger.Info("Executing package job")
	return nil
}

// DeploymentExecutor for deployment jobs
type DeploymentExecutor struct{}

func NewDeploymentExecutor() *DeploymentExecutor {
	return &DeploymentExecutor{}
}

func (de *DeploymentExecutor) Execute(ctx *JobExecutionContext) error {
	// Deployment execution logic
	ctx.WorkflowCtx.Logger.Infof("Executing deployment job: %s", ctx.Job.Action)
	return nil
}

// MatrixExecutor for matrix build jobs
type MatrixExecutor struct {
	logger types.Logger
}

func NewMatrixExecutor(logger types.Logger) *MatrixExecutor {
	return &MatrixExecutor{logger: logger}
}

func (me *MatrixExecutor) Execute(ctx *JobExecutionContext) error {
	// Matrix execution logic
	me.logger.Infof("Executing matrix job with strategy: %+v", ctx.Job.Strategy)
	return nil
}

// ReleaseExecutor for release jobs
type ReleaseExecutor struct{}

func NewReleaseExecutor() *ReleaseExecutor {
	return &ReleaseExecutor{}
}

func (re *ReleaseExecutor) Execute(ctx *JobExecutionContext) error {
	// Release execution logic
	ctx.WorkflowCtx.Logger.Infof("Executing release job: %s", ctx.Job.Action)
	return nil
}
