package logging

import (
	"fmt"
	"os"
	"strings"

	"github.com/skygenesisenterprise/enterprise-action/pkg/interfaces"
)

// GitHubLogger implements structured logging for GitHub Actions
type GitHubLogger struct {
	debugEnabled bool
}

// NewGitHubLogger creates a new GitHub Actions logger
func NewGitHubLogger() *GitHubLogger {
	return &GitHubLogger{
		debugEnabled: os.Getenv("RUNNER_DEBUG") == "1",
	}
}

// Info logs an info message
func (l *GitHubLogger) Info(message string, fields ...map[string]any) {
	l.log("info", message, "", fields...)
}

// Warn logs a warning message
func (l *GitHubLogger) Warn(message string, fields ...map[string]any) {
	l.log("warn", message, "", fields...)
}

// Error logs an error message
func (l *GitHubLogger) Error(message string, err error, fields ...map[string]any) {
	errorMsg := message
	if err != nil {
		errorMsg = fmt.Sprintf("%s: %v", message, err)
	}
	l.log("error", errorMsg, "", fields...)
}

// Debug logs a debug message
func (l *GitHubLogger) Debug(message string, fields ...map[string]any) {
	if l.debugEnabled {
		l.log("debug", message, "", fields...)
	}
}

// Group starts a log group
func (l *GitHubLogger) Group(title string) {
	fmt.Printf("::group::%s\n", title)
}

// EndGroup ends a log group
func (l *GitHubLogger) EndGroup() {
	fmt.Println("::endgroup::")
}

// Annotation adds GitHub Actions annotations
func (l *GitHubLogger) Annotation(level, message, file string, line int, title string) {
	var annotationType string
	switch level {
	case "error":
		annotationType = "error"
	case "warning":
		annotationType = "warning"
	case "notice":
		annotationType = "notice"
	default:
		annotationType = "notice"
	}

	// Build annotation
	annotation := fmt.Sprintf("::%s", annotationType)
	if file != "" {
		annotation += fmt.Sprintf(" file=%s", file)
		if line > 0 {
			annotation += fmt.Sprintf(",line=%d", line)
		}
	}
	if title != "" {
		annotation += fmt.Sprintf(",title=%s", title)
	}
	annotation += fmt.Sprintf("::%s", message)

	fmt.Println(annotation)
}

// SetOutput sets an output variable
func (l *GitHubLogger) SetOutput(name, value string) {
	fmt.Printf("::set-output name=%s::%s\n", name, value)
}

// AddMask adds a secret mask
func (l *GitHubLogger) AddMask(secret string) {
	fmt.Printf("::add-mask::%s\n", secret)
}

// StopCommands stops command processing
func (l *GitHubLogger) StopCommands(token string) {
	fmt.Printf("::stop-commands::%s\n", token)
}

// ContinueCommands continues command processing
func (l *GitHubLogger) ContinueCommands(token string) {
	fmt.Printf("::%s::\n", token)
}

// SaveState saves state
func (l *GitHubLogger) SaveState(name, value string) {
	fmt.Printf("::save-state name=%s::%s\n", name, value)
}

// GetEnvironmentVariable gets an environment variable
func (l *GitHubLogger) GetEnvironmentVariable(name string) string {
	return os.Getenv(name)
}

// log is the internal logging method
func (l *GitHubLogger) log(level, message string, file string, fields ...map[string]any) {
	// Build message with fields
	fullMessage := message

	// Add fields as context
	if len(fields) > 0 {
		var fieldStrings []string
		for _, fieldMap := range fields {
			for key, value := range fieldMap {
				fieldStrings = append(fieldStrings, fmt.Sprintf("%s=%v", key, value))
			}
		}
		if len(fieldStrings) > 0 {
			fullMessage = fmt.Sprintf("%s [%s]", message, strings.Join(fieldStrings, ", "))
		}
	}

	// Output based on level
	switch level {
	case "error":
		fmt.Printf("::error::%s\n", fullMessage)
	case "warn":
		fmt.Printf("::warn::%s\n", fullMessage)
	case "debug":
		fmt.Printf("::debug::%s\n", fullMessage)
	default:
		fmt.Printf("::info::%s\n", fullMessage)
	}
}

// Ensure interfaces are implemented
var _ interfaces.Logger = (*GitHubLogger)(nil)
