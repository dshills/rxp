package rxp

import (
	"testing"
	"time"
)

// TestCompile tests basic compilation.
func TestCompile(t *testing.T) {
	tests := []struct {
		pattern string
		wantErr bool
	}{
		{"hello", false},
		{"[a-z]+", false},
		{"\\d+", false},
		{"(abc)", false},
	}

	for _, tt := range tests {
		t.Run(tt.pattern, func(t *testing.T) {
			_, err := Compile(tt.pattern)
			if (err != nil) != tt.wantErr {
				t.Errorf("Compile(%q) error = %v, wantErr %v", tt.pattern, err, tt.wantErr)
			}
		})
	}
}

// TestMustCompile tests MustCompile panic behavior.
func TestMustCompile(t *testing.T) {
	// Should not panic with valid pattern
	re := MustCompile("hello")
	if re == nil {
		t.Error("MustCompile returned nil")
	}
	if re.Pattern() != "hello" {
		t.Errorf("Pattern() = %q, want %q", re.Pattern(), "hello")
	}
}

// TestCompileOptions tests compilation with options.
func TestCompileOptions(t *testing.T) {
	opts := CompileOptions{
		CaseInsensitive: true,
		Multiline:       true,
		Unicode:         true,
	}

	re, err := CompileWithOptions("test", opts)
	if err != nil {
		t.Fatalf("CompileWithOptions failed: %v", err)
	}

	gotOpts := re.Options()
	if gotOpts.CaseInsensitive != opts.CaseInsensitive {
		t.Error("CaseInsensitive option not preserved")
	}
	if gotOpts.Multiline != opts.Multiline {
		t.Error("Multiline option not preserved")
	}
}

// TestExecutionLimits tests execution limit configuration.
func TestExecutionLimits(t *testing.T) {
	re := MustCompile("test")

	// Test default limits
	limits := re.Limits()
	if limits.MaxBacktrackDepth <= 0 {
		t.Error("Default MaxBacktrackDepth should be positive")
	}

	// Test custom limits
	customLimits := ExecutionLimits{
		MaxBacktrackDepth: 1000,
		MaxRecursionDepth: 50,
		MatchTimeout:      time.Second,
	}
	re.SetLimits(customLimits)

	gotLimits := re.Limits()
	if gotLimits.MaxBacktrackDepth != customLimits.MaxBacktrackDepth {
		t.Errorf("MaxBacktrackDepth = %d, want %d", gotLimits.MaxBacktrackDepth, customLimits.MaxBacktrackDepth)
	}
}

// TestDefaultLimits tests the default limits factory.
func TestDefaultLimits(t *testing.T) {
	limits := DefaultLimits()
	if limits.MaxBacktrackDepth <= 0 {
		t.Error("Default MaxBacktrackDepth should be positive")
	}
	if limits.MaxRecursionDepth <= 0 {
		t.Error("Default MaxRecursionDepth should be positive")
	}
	if limits.MatchTimeout <= 0 {
		t.Error("Default MatchTimeout should be positive")
	}
}

// TestSafeLimits tests the safe limits factory.
func TestSafeLimits(t *testing.T) {
	limits := SafeLimits()
	defaultLimits := DefaultLimits()

	if limits.MaxBacktrackDepth >= defaultLimits.MaxBacktrackDepth {
		t.Error("Safe limits should be more restrictive than default")
	}
	if limits.MatchTimeout >= defaultLimits.MatchTimeout {
		t.Error("Safe timeout should be shorter than default")
	}
}

// TestNewlineMode tests NewlineMode string conversion.
func TestNewlineMode(t *testing.T) {
	tests := []struct {
		mode NewlineMode
		want string
	}{
		{NewlineCR, "CR"},
		{NewlineLF, "LF"},
		{NewlineCRLF, "CRLF"},
		{NewlineAnyCRLF, "AnyCRLF"},
		{NewlineAny, "Any"},
	}

	for _, tt := range tests {
		if got := tt.mode.String(); got != tt.want {
			t.Errorf("NewlineMode(%d).String() = %q, want %q", tt.mode, got, tt.want)
		}
	}
}

// TestBSRMode tests BSRMode string conversion.
func TestBSRMode(t *testing.T) {
	tests := []struct {
		mode BSRMode
		want string
	}{
		{BSRAnyCRLF, "AnyCRLF"},
		{BSRUnicode, "Unicode"},
	}

	for _, tt := range tests {
		if got := tt.mode.String(); got != tt.want {
			t.Errorf("BSRMode(%d).String() = %q, want %q", tt.mode, got, tt.want)
		}
	}
}

// TestRegexpString tests the String method.
func TestRegexpString(t *testing.T) {
	pattern := "test.*pattern"
	re := MustCompile(pattern)
	if got := re.String(); got != pattern {
		t.Errorf("String() = %q, want %q", got, pattern)
	}
}

// TestGroupCount tests group counting.
func TestGroupCount(t *testing.T) {
	re := MustCompile("test")
	if got := re.GroupCount(); got != 1 {
		t.Errorf("GroupCount() = %d, want 1", got)
	}
}
