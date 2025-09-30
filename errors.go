package rxp

import (
	"fmt"
)

// CompileError represents an error that occurred during pattern compilation.
//
// It provides detailed information about what went wrong and where in the
// pattern the error occurred.
type CompileError struct {
	// Pattern is the regular expression pattern that failed to compile.
	Pattern string

	// Offset is the character offset in the pattern where the error occurred.
	// This is a byte offset, not a rune offset.
	Offset int

	// Message is a human-readable description of the error.
	Message string

	// Cause is the underlying error, if any.
	Cause error
}

// Error returns a formatted error message.
//
// The format includes the pattern, the position where the error occurred,
// and a descriptive message.
func (e *CompileError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("rxp: compilation error at position %d in pattern %q: %s: %v",
			e.Offset, e.Pattern, e.Message, e.Cause)
	}
	return fmt.Sprintf("rxp: compilation error at position %d in pattern %q: %s",
		e.Offset, e.Pattern, e.Message)
}

// Unwrap returns the underlying cause of the error, if any.
//
// This allows CompileError to work with errors.Is and errors.As.
func (e *CompileError) Unwrap() error {
	return e.Cause
}

// ExecutionError represents an error that occurred during pattern execution.
//
// These errors typically occur when execution limits are exceeded or when
// invalid input is encountered.
type ExecutionError struct {
	// Type categorizes the kind of execution error.
	Type ExecutionErrorType

	// Message is a human-readable description of the error.
	Message string

	// Position is the position in the subject string where the error occurred.
	// This may be -1 if the position is not applicable.
	Position int

	// Cause is the underlying error, if any.
	Cause error
}

// ExecutionErrorType categorizes different kinds of execution errors.
type ExecutionErrorType int

const (
	// ErrStackOverflow indicates the backtracking stack exceeded its limit.
	ErrStackOverflow ExecutionErrorType = iota

	// ErrBacktrackLimit indicates the backtracking depth limit was exceeded.
	ErrBacktrackLimit

	// ErrRecursionLimit indicates the recursion depth limit was exceeded.
	ErrRecursionLimit

	// ErrTimeout indicates the match operation timed out.
	ErrTimeout

	// ErrMemoryLimit indicates the memory usage limit was exceeded.
	ErrMemoryLimit

	// ErrInvalidUTF8 indicates invalid UTF-8 was encountered in UTF mode.
	ErrInvalidUTF8

	// ErrMatchTooLong indicates the match result exceeded the length limit.
	ErrMatchTooLong

	// ErrInvalidBackreference indicates a backreference to a non-existent or
	// unset capture group.
	ErrInvalidBackreference

	// ErrInternalError indicates an internal engine error (should not happen).
	ErrInternalError
)

// String returns a string representation of the ExecutionErrorType.
func (t ExecutionErrorType) String() string {
	switch t {
	case ErrStackOverflow:
		return "stack overflow"
	case ErrBacktrackLimit:
		return "backtrack limit exceeded"
	case ErrRecursionLimit:
		return "recursion limit exceeded"
	case ErrTimeout:
		return "match timeout"
	case ErrMemoryLimit:
		return "memory limit exceeded"
	case ErrInvalidUTF8:
		return "invalid UTF-8"
	case ErrMatchTooLong:
		return "match too long"
	case ErrInvalidBackreference:
		return "invalid backreference"
	case ErrInternalError:
		return "internal error"
	default:
		return "unknown error"
	}
}

// Error returns a formatted error message.
func (e *ExecutionError) Error() string {
	if e.Position >= 0 {
		if e.Cause != nil {
			return fmt.Sprintf("rxp: execution error (%s) at position %d: %s: %v",
				e.Type, e.Position, e.Message, e.Cause)
		}
		return fmt.Sprintf("rxp: execution error (%s) at position %d: %s",
			e.Type, e.Position, e.Message)
	}
	if e.Cause != nil {
		return fmt.Sprintf("rxp: execution error (%s): %s: %v",
			e.Type, e.Message, e.Cause)
	}
	return fmt.Sprintf("rxp: execution error (%s): %s",
		e.Type, e.Message)
}

// Unwrap returns the underlying cause of the error, if any.
//
// This allows ExecutionError to work with errors.Is and errors.As.
func (e *ExecutionError) Unwrap() error {
	return e.Cause
}

// IsTimeout returns true if the error is a timeout error.
func (e *ExecutionError) IsTimeout() bool {
	return e.Type == ErrTimeout
}

// IsLimit returns true if the error is a resource limit error.
func (e *ExecutionError) IsLimit() bool {
	return e.Type == ErrBacktrackLimit ||
		e.Type == ErrRecursionLimit ||
		e.Type == ErrMemoryLimit ||
		e.Type == ErrMatchTooLong
}
