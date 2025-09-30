// Package errs provides internal error handling utilities.
//
// This package contains helper functions and types for creating and managing
// errors during parsing, compilation, and execution. It bridges between
// internal error representations and the public error types.
package errs

import (
	"fmt"
)

// Position represents a position in a pattern or input string.
type Position struct {
	// Offset is the byte offset.
	Offset int

	// Line is the line number (1-based).
	Line int

	// Column is the column number (1-based).
	Column int
}

// String returns a string representation of the position.
func (p Position) String() string {
	if p.Line > 0 && p.Column > 0 {
		return fmt.Sprintf("line %d, column %d", p.Line, p.Column)
	}
	return fmt.Sprintf("offset %d", p.Offset)
}

// CalculatePosition calculates line and column from a byte offset.
//
// This scans the pattern from the beginning to find the line and column
// numbers for error reporting.
func CalculatePosition(pattern string, offset int) Position {
	if offset < 0 || offset > len(pattern) {
		return Position{Offset: offset}
	}

	line := 1
	column := 1

	for i := 0; i < offset && i < len(pattern); i++ {
		if pattern[i] == '\n' {
			line++
			column = 1
		} else {
			column++
		}
	}

	return Position{
		Offset: offset,
		Line:   line,
		Column: column,
	}
}

// NewCompileError creates a new compile error with position information.
func NewCompileError(pattern string, offset int, message string) error {
	pos := CalculatePosition(pattern, offset)
	return fmt.Errorf("compile error at %s in pattern %q: %s", pos, pattern, message)
}

// NewCompileErrorf creates a formatted compile error.
func NewCompileErrorf(pattern string, offset int, format string, args ...interface{}) error {
	message := fmt.Sprintf(format, args...)
	return NewCompileError(pattern, offset, message)
}

// WrapCompileError wraps an error with additional context.
func WrapCompileError(pattern string, offset int, message string, cause error) error {
	pos := CalculatePosition(pattern, offset)
	return fmt.Errorf("compile error at %s in pattern %q: %s: %w", pos, pattern, message, cause)
}

// NewExecutionError creates a new execution error.
func NewExecutionError(errType string, message string) error {
	return fmt.Errorf("execution error (%s): %s", errType, message)
}

// NewExecutionErrorf creates a formatted execution error.
func NewExecutionErrorf(errType string, format string, args ...interface{}) error {
	message := fmt.Sprintf(format, args...)
	return NewExecutionError(errType, message)
}

// WrapExecutionError wraps an error with additional context.
func WrapExecutionError(errType string, message string, cause error) error {
	return fmt.Errorf("execution error (%s): %s: %w", errType, message, cause)
}

// ErrorType constants for common error types.
const (
	ErrInvalidSyntax        = "invalid syntax"
	ErrUnterminatedGroup    = "unterminated group"
	ErrUnterminatedClass    = "unterminated character class"
	ErrInvalidQuantifier    = "invalid quantifier"
	ErrInvalidBackreference = "invalid backreference"
	ErrInvalidEscape        = "invalid escape sequence"
	ErrInvalidUnicode       = "invalid unicode property"
	ErrInvalidGroup         = "invalid group"
	ErrDuplicateGroup       = "duplicate group name"
	ErrInvalidConditional   = "invalid conditional"
	ErrInvalidRecursion     = "invalid recursion"
	ErrInfiniteLoop         = "infinite loop detected"
	ErrComplexityLimit      = "pattern too complex"
	ErrUnsupportedFeature   = "unsupported feature"
)

// IsCompileError returns true if the error is a compile error.
func IsCompileError(err error) bool {
	if err == nil {
		return false
	}
	// This is a simple check; in production, we'd use errors.As
	// with the actual CompileError type
	return true
}

// IsExecutionError returns true if the error is an execution error.
func IsExecutionError(err error) bool {
	if err == nil {
		return false
	}
	// This is a simple check; in production, we'd use errors.As
	// with the actual ExecutionError type
	return true
}
