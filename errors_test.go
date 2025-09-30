package rxp

import (
	"errors"
	"testing"
)

// TestCompileError tests CompileError creation and methods.
func TestCompileError(t *testing.T) {
	pattern := "test(unclosed"
	err := &CompileError{
		Pattern: pattern,
		Offset:  4,
		Message: "unclosed group",
	}

	errMsg := err.Error()
	if errMsg == "" {
		t.Error("Error() returned empty string")
	}

	// Should contain pattern and message
	if !contains(errMsg, pattern) {
		t.Errorf("Error message should contain pattern: %s", errMsg)
	}
	if !contains(errMsg, "unclosed group") {
		t.Errorf("Error message should contain error description: %s", errMsg)
	}
}

// TestCompileErrorUnwrap tests error unwrapping.
func TestCompileErrorUnwrap(t *testing.T) {
	cause := errors.New("underlying error")
	err := &CompileError{
		Pattern: "test",
		Offset:  0,
		Message: "error",
		Cause:   cause,
	}

	unwrapped := err.Unwrap()
	if unwrapped != cause {
		t.Error("Unwrap() did not return the cause")
	}
}

// TestExecutionError tests ExecutionError creation and methods.
func TestExecutionError(t *testing.T) {
	err := &ExecutionError{
		Type:     ErrTimeout,
		Message:  "operation timed out",
		Position: 42,
	}

	errMsg := err.Error()
	if errMsg == "" {
		t.Error("Error() returned empty string")
	}

	if !err.IsTimeout() {
		t.Error("IsTimeout() should return true for timeout error")
	}
	if err.IsLimit() {
		t.Error("IsLimit() should return false for timeout error")
	}
}

// TestExecutionErrorTypes tests different error types.
func TestExecutionErrorTypes(t *testing.T) {
	tests := []struct {
		errType    ExecutionErrorType
		isTimeout  bool
		isLimit    bool
		wantString string
	}{
		{ErrTimeout, true, false, "match timeout"},
		{ErrBacktrackLimit, false, true, "backtrack limit exceeded"},
		{ErrRecursionLimit, false, true, "recursion limit exceeded"},
		{ErrMemoryLimit, false, true, "memory limit exceeded"},
		{ErrMatchTooLong, false, true, "match too long"},
		{ErrStackOverflow, false, false, "stack overflow"},
		{ErrInvalidUTF8, false, false, "invalid UTF-8"},
	}

	for _, tt := range tests {
		t.Run(tt.errType.String(), func(t *testing.T) {
			err := &ExecutionError{
				Type:    tt.errType,
				Message: "test",
			}

			if err.IsTimeout() != tt.isTimeout {
				t.Errorf("IsTimeout() = %v, want %v", err.IsTimeout(), tt.isTimeout)
			}
			if err.IsLimit() != tt.isLimit {
				t.Errorf("IsLimit() = %v, want %v", err.IsLimit(), tt.isLimit)
			}
			if tt.errType.String() != tt.wantString {
				t.Errorf("String() = %q, want %q", tt.errType.String(), tt.wantString)
			}
		})
	}
}

// TestExecutionErrorUnwrap tests error unwrapping.
func TestExecutionErrorUnwrap(t *testing.T) {
	cause := errors.New("underlying error")
	err := &ExecutionError{
		Type:    ErrInternalError,
		Message: "error",
		Cause:   cause,
	}

	unwrapped := err.Unwrap()
	if unwrapped != cause {
		t.Error("Unwrap() did not return the cause")
	}
}

// Helper function
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && findSubstring(s, substr))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
