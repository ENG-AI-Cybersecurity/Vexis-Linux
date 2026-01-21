package security

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
)

// Validator validates user inputs
type Validator struct{}

// NewValidator creates a new input validator
func NewValidator() *Validator {
	return &Validator{}
}

// ValidateLabName checks if lab name is safe
func (v *Validator) ValidateLabName(name string) error {
	if name == "" {
		return &ValidationError{"lab name cannot be empty"}
	}
	if len(name) > 64 {
		return &ValidationError{"lab name too long (max 64 chars)"}
	}

	// Only allow alphanumeric, dash, underscore
	validName := regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
	if !validName.MatchString(name) {
		return &ValidationError{"lab name contains invalid characters"}
	}

	return nil
}

// ValidatePath checks for path traversal attacks
func (v *Validator) ValidatePath(basePath, userPath string) error {
	// Clean and resolve the path
	absBase, err := filepath.Abs(basePath)
	if err != nil {
		return err
	}

	absUser, err := filepath.Abs(filepath.Join(basePath, userPath))
	if err != nil {
		return err
	}

	// Check if path is within base
	if !strings.HasPrefix(absUser, absBase) {
		return &ValidationError{"path traversal detected"}
	}

	return nil
}

// ValidateCommand checks for shell injection
func (v *Validator) ValidateCommand(cmd string) error {
	// Dangerous patterns
	dangerous := []string{
		";", "&&", "||", "|", "`", "$(", "${",
		">", "<", ">>", "<<",
		"\n", "\r",
	}

	for _, d := range dangerous {
		if strings.Contains(cmd, d) {
			return &ValidationError{fmt.Sprintf("dangerous character in command: %s", d)}
		}
	}

	return nil
}

// ValidateDistroName checks if distro name is safe
func (v *Validator) ValidateDistroName(name string) error {
	if name == "" {
		return &ValidationError{"distro name cannot be empty"}
	}

	// Only allow alphanumeric, dash
	validName := regexp.MustCompile(`^[a-zA-Z0-9-]+$`)
	if !validName.MatchString(name) {
		return &ValidationError{"distro name contains invalid characters"}
	}

	return nil
}

// ValidationError represents a validation failure
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return "validation error: " + e.Message
}
