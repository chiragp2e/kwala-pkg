package errs

import (
	"errors"
	"fmt"
	"strings"
)

// Error represents a typed error with code, message, cause, and structured fields.
type Error struct {
	// Code is a machine-readable error code (e.g., "DATABASE_ERROR", "VALIDATION_FAILED").
	Code string
	// Message is a human-readable error message.
	Message string
	// Cause is the underlying error that caused this error, if any.
	Cause error
	// Fields contains structured context about the error.
	Fields map[string]any
}

// New creates a new Error with the given code and message.
func New(code, message string) *Error {
	return &Error{
		Code:    code,
		Message: message,
		Fields:  make(map[string]any),
	}
}

// Wrap creates a new Error that wraps the given cause.
func Wrap(cause error, code, message string) *Error {
	return &Error{
		Code:    code,
		Message: message,
		Cause:   cause,
		Fields:  make(map[string]any),
	}
}

// WithField adds a structured field to the error and returns the error.
func (e *Error) WithField(key string, value any) *Error {
	if e.Fields == nil {
		e.Fields = make(map[string]any)
	}
	e.Fields[key] = value
	return e
}

// WithFields adds multiple structured fields to the error and returns the error.
func (e *Error) WithFields(fields map[string]any) *Error {
	if e.Fields == nil {
		e.Fields = make(map[string]any)
	}
	for k, v := range fields {
		e.Fields[k] = v
	}
	return e
}

// Error implements the error interface.
func (e *Error) Error() string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("[%s] %s", e.Code, e.Message))

	if len(e.Fields) > 0 {
		sb.WriteString(" {")
		first := true
		for k, v := range e.Fields {
			if !first {
				sb.WriteString(", ")
			}
			sb.WriteString(fmt.Sprintf("%s=%v", k, v))
			first = false
		}
		sb.WriteString("}")
	}

	if e.Cause != nil {
		sb.WriteString(fmt.Sprintf(": %v", e.Cause))
	}

	return sb.String()
}

// Unwrap returns the underlying cause error, implementing errors.Unwrap.
func (e *Error) Unwrap() error {
	return e.Cause
}

// Is checks if the target error matches this error's code, implementing errors.Is.
func (e *Error) Is(target error) bool {
	t, ok := target.(*Error)
	if !ok {
		return false
	}
	return e.Code == t.Code
}

// HasCode checks if the given error or any error in its chain has the specified code.
func HasCode(err error, code string) bool {
	if err == nil {
		return false
	}

	var e *Error
	if errors.As(err, &e) {
		if e.Code == code {
			return true
		}
	}

	// Check wrapped errors
	if unwrapped := errors.Unwrap(err); unwrapped != nil {
		return HasCode(unwrapped, code)
	}

	return false
}

// GetCode extracts the error code from the given error, or returns empty string if not a typed error.
func GetCode(err error) string {
	if err == nil {
		return ""
	}

	var e *Error
	if errors.As(err, &e) {
		return e.Code
	}

	return ""
}

// GetFields extracts all fields from the error chain, merging them (later errors override earlier ones).
func GetFields(err error) map[string]any {
	fields := make(map[string]any)
	
	var current error = err
	for current != nil {
		var e *Error
		if errors.As(current, &e) {
			// Merge fields (fields from outer errors take precedence)
			for k, v := range e.Fields {
				if _, exists := fields[k]; !exists {
					fields[k] = v
				}
			}
			current = e.Cause
		} else {
			current = errors.Unwrap(current)
		}
	}

	return fields
}

// Common error codes
const (
	// CodeInternal represents an internal error.
	CodeInternal = "INTERNAL_ERROR"
	// CodeInvalidInput represents invalid input.
	CodeInvalidInput = "INVALID_INPUT"
	// CodeNotFound represents a resource not found.
	CodeNotFound = "NOT_FOUND"
	// CodeTimeout represents a timeout.
	CodeTimeout = "TIMEOUT"
	// CodeUnavailable represents a service unavailable error.
	CodeUnavailable = "UNAVAILABLE"
)

