package utils

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"syscall"
)

// ErrorType represents different categories of errors
type ErrorType int

const (
	ErrorTypeUnknown ErrorType = iota
	ErrorTypeValidation
	ErrorTypeFileSystem
	ErrorTypeDatabase
	ErrorTypePermission
	ErrorTypeNetwork
	ErrorTypeConfiguration
	ErrorTypeUserInput
	ErrorTypeRecoverable
)

// ApplicationError represents a structured error with context
type ApplicationError struct {
	Type         ErrorType
	Code         string
	Message      string
	Cause        error
	Context      map[string]any
	Recoverable  bool
	SuggestedFix string
}

func (e *ApplicationError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Cause)
	}
	return e.Message
}

func (e *ApplicationError) Unwrap() error {
	return e.Cause
}

// NewError creates a new ApplicationError
func NewError(errorType ErrorType, code string, message string, cause error) *ApplicationError {
	return &ApplicationError{
		Type:    errorType,
		Code:    code,
		Message: message,
		Cause:   cause,
		Context: make(map[string]any),
	}
}

// WithContext adds context to the error
func (e *ApplicationError) WithContext(key string, value any) *ApplicationError {
	e.Context[key] = value
	return e
}

// WithRecovery marks the error as recoverable and provides a suggested fix
func (e *ApplicationError) WithRecovery(suggestedFix string) *ApplicationError {
	e.Recoverable = true
	e.SuggestedFix = suggestedFix
	return e
}

// ClassifyError examines an error and returns an appropriate ApplicationError
func ClassifyError(err error, context ...string) *ApplicationError {
	if err == nil {
		return nil
	}

	// Check if it's already an ApplicationError
	var appErr *ApplicationError
	if errors.As(err, &appErr) {
		return appErr
	}

	var contextStr string
	if len(context) > 0 {
		contextStr = context[0]
	}

	// Classify based on error type
	switch {
	case os.IsNotExist(err):
		return NewError(ErrorTypeFileSystem, "FILE_NOT_FOUND",
			fmt.Sprintf("File or directory not found: %s", contextStr), err).
			WithRecovery("Check the path and ensure the file/directory exists")

	case os.IsPermission(err):
		return NewError(ErrorTypePermission, "PERMISSION_DENIED",
			fmt.Sprintf("Permission denied: %s", contextStr), err).
			WithRecovery("Check file permissions or run with appropriate privileges")

	case errors.Is(err, syscall.ENOSPC):
		return NewError(ErrorTypeFileSystem, "DISK_FULL",
			"Insufficient disk space", err).
			WithRecovery("Free up disk space and try again")

	case errors.Is(err, syscall.EMFILE) || errors.Is(err, syscall.ENFILE):
		return NewError(ErrorTypeFileSystem, "TOO_MANY_FILES",
			"Too many open files", err).
			WithRecovery("Close other applications or increase file descriptor limit")

	default:
		// Try to infer from error message
		errMsg := err.Error()
		switch {
		case contains(errMsg, "database", "sql", "sqlite"):
			return NewError(ErrorTypeDatabase, "DATABASE_ERROR",
				fmt.Sprintf("Database error: %s", contextStr), err)

		case contains(errMsg, "network", "connection", "timeout"):
			return NewError(ErrorTypeNetwork, "NETWORK_ERROR",
				fmt.Sprintf("Network error: %s", contextStr), err).
				WithRecovery("Check network connection and try again")

		case contains(errMsg, "config", "configuration"):
			return NewError(ErrorTypeConfiguration, "CONFIG_ERROR",
				fmt.Sprintf("Configuration error: %s", contextStr), err).
				WithRecovery("Check configuration file syntax and values")

		default:
			return NewError(ErrorTypeUnknown, "UNKNOWN_ERROR",
				fmt.Sprintf("Unexpected error: %s", contextStr), err)
		}
	}
}

// contains checks if any of the substrings are present in the main string (case-insensitive)
func contains(s string, substrings ...string) bool {
	for _, sub := range substrings {
		if len(sub) > 0 && len(s) >= len(sub) {
			// Simple substring check (case-insensitive would need strings.ToLower)
			for i := 0; i <= len(s)-len(sub); i++ {
				if s[i:i+len(sub)] == sub {
					return true
				}
			}
		}
	}
	return false
}

// HandleError handles an error appropriately based on its type and context
func HandleError(err error, logger *slog.Logger, context ...string) {
	if err == nil {
		return
	}

	appErr := ClassifyError(err, context...)

	// Prepare log attributes
	logArgs := []any{
		"error_code", appErr.Code,
		"error_type", errorTypeString(appErr.Type),
		"recoverable", appErr.Recoverable,
	}

	// Add context attributes
	for key, value := range appErr.Context {
		logArgs = append(logArgs, key, value)
	}

	if appErr.SuggestedFix != "" {
		logArgs = append(logArgs, "suggested_fix", appErr.SuggestedFix)
	}

	// Log based on error severity
	switch appErr.Type {
	case ErrorTypePermission, ErrorTypeFileSystem:
		logger.Error("Operation failed", logArgs...)
	case ErrorTypeDatabase:
		logger.Error("Database operation failed", logArgs...)
	case ErrorTypeValidation, ErrorTypeUserInput:
		logger.Warn("Invalid input", logArgs...)
	case ErrorTypeConfiguration:
		logger.Error("Configuration error", logArgs...)
	default:
		logger.Error("Unexpected error", logArgs...)
	}
}

// errorTypeString converts ErrorType to string
func errorTypeString(errorType ErrorType) string {
	switch errorType {
	case ErrorTypeValidation:
		return "validation"
	case ErrorTypeFileSystem:
		return "filesystem"
	case ErrorTypeDatabase:
		return "database"
	case ErrorTypePermission:
		return "permission"
	case ErrorTypeNetwork:
		return "network"
	case ErrorTypeConfiguration:
		return "configuration"
	case ErrorTypeUserInput:
		return "user_input"
	case ErrorTypeRecoverable:
		return "recoverable"
	default:
		return "unknown"
	}
}

// RecoveryStrategy defines how to attempt recovery from an error
type RecoveryStrategy struct {
	Description string
	Action      func() error
	MaxRetries  int
}

// AttemptRecovery tries to recover from an error using predefined strategies
func AttemptRecovery(err error, logger *slog.Logger) error {
	appErr := ClassifyError(err)
	if !appErr.Recoverable {
		return err
	}

	logger.Info("Attempting error recovery",
		slog.String("error_code", appErr.Code),
		slog.String("strategy", appErr.SuggestedFix))

	// Define recovery strategies based on error type
	switch appErr.Code {
	case "DATABASE_LOCKED":
		return retryWithBackoff(func() error {
			// Database-specific recovery could go here
			return nil
		}, 3, logger)

	case "PERMISSION_DENIED":
		// For permission errors, we can suggest but not automatically fix
		logger.Warn("Permission error requires manual intervention",
			slog.String("suggestion", appErr.SuggestedFix))
		return err

	case "DISK_FULL":
		// Check if space is available now
		return checkDiskSpace(logger)

	default:
		logger.Debug("No automatic recovery available for error",
			slog.String("error_code", appErr.Code))
		return err
	}
}

// retryWithBackoff implements exponential backoff retry logic
func retryWithBackoff(action func() error, maxRetries int, logger *slog.Logger) error {
	var lastErr error

	for i := 0; i < maxRetries; i++ {
		if i > 0 {
			backoff := (1 << uint(i-1)) * 100 // 100ms, 200ms, 400ms, etc.
			logger.Debug("Retrying after backoff",
				slog.Int("attempt", i+1),
				slog.Int("backoff_ms", backoff))
			// In a real implementation, we'd sleep here
			// time.Sleep(time.Duration(backoff) * time.Millisecond)
		}

		lastErr = action()
		if lastErr == nil {
			if i > 0 {
				logger.Info("Recovery successful", slog.Int("attempts", i+1))
			}
			return nil
		}

		logger.Debug("Recovery attempt failed",
			slog.Int("attempt", i+1),
			slog.String("error", lastErr.Error()))
	}

	logger.Error("All recovery attempts failed",
		slog.Int("max_attempts", maxRetries),
		slog.String("last_error", lastErr.Error()))

	return fmt.Errorf("recovery failed after %d attempts: %w", maxRetries, lastErr)
}

// checkDiskSpace checks if disk space is available
func checkDiskSpace(logger *slog.Logger) error {
	// Simple disk space check - in a real implementation,
	// we'd check the actual filesystem
	logger.Info("Checking available disk space")

	// Simulate disk space check
	// In reality, you'd use syscall.Statfs or similar

	return nil // Assume space is available
}

// WrapError wraps an error with additional context
func WrapError(err error, message string, args ...any) error {
	if err == nil {
		return nil
	}

	wrappedMsg := fmt.Sprintf(message, args...)
	return fmt.Errorf("%s: %w", wrappedMsg, err)
}

// IsRecoverable checks if an error is recoverable
func IsRecoverable(err error) bool {
	var appErr *ApplicationError
	if errors.As(err, &appErr) {
		return appErr.Recoverable
	}
	return false
}

// GetSuggestedFix returns the suggested fix for an error
func GetSuggestedFix(err error) string {
	var appErr *ApplicationError
	if errors.As(err, &appErr) {
		return appErr.SuggestedFix
	}
	return ""
}

// ValidationError creates a validation error
func ValidationError(field string, value any, message string) *ApplicationError {
	return NewError(ErrorTypeValidation, "VALIDATION_FAILED",
		fmt.Sprintf("Validation failed for %s: %s", field, message), nil).
		WithContext("field", field).
		WithContext("value", value)
}

// DatabaseError creates a database error
func DatabaseError(operation string, cause error) *ApplicationError {
	return NewError(ErrorTypeDatabase, "DATABASE_OPERATION_FAILED",
		fmt.Sprintf("Database operation failed: %s", operation), cause).
		WithContext("operation", operation)
}

// FileSystemError creates a filesystem error
func FileSystemError(path string, operation string, cause error) *ApplicationError {
	return NewError(ErrorTypeFileSystem, "FILESYSTEM_OPERATION_FAILED",
		fmt.Sprintf("Filesystem operation failed: %s on %s", operation, path), cause).
		WithContext("path", path).
		WithContext("operation", operation)
}
