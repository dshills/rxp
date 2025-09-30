package rxp

import "time"

// CompileOptions configures pattern compilation behavior.
//
// Options control how the pattern is interpreted and compiled.
// These options mirror PCRE2 compile-time options and inline modifiers.
type CompileOptions struct {
	// CaseInsensitive enables case-insensitive matching.
	// Corresponds to (?i) modifier.
	CaseInsensitive bool

	// Multiline enables multiline mode where ^ and $ match line boundaries
	// instead of just string boundaries.
	// Corresponds to (?m) modifier.
	Multiline bool

	// DotAll enables DOTALL mode where . matches any character including newline.
	// Corresponds to (?s) modifier.
	DotAll bool

	// Extended enables extended mode where unescaped whitespace and comments
	// are ignored in the pattern.
	// Corresponds to (?x) modifier.
	Extended bool

	// ExtraExtended enables extra extended mode with stricter whitespace handling.
	// Corresponds to (?xx) modifier.
	ExtraExtended bool

	// Unicode enables Unicode mode for \w, \d, \s and case folding.
	// When false, these match only ASCII characters.
	// Corresponds to (*UCP) global modifier.
	Unicode bool

	// UTF enables UTF-8 validation and processing.
	// When true, invalid UTF-8 sequences will cause errors.
	// Corresponds to (*UTF) global modifier.
	UTF bool

	// Ungreedy swaps the default quantifier behavior making them lazy by default.
	// Use + to make them greedy when this is enabled.
	// Corresponds to (?U) modifier.
	Ungreedy bool

	// DupNames allows duplicate named capture groups within the pattern.
	// Corresponds to (?J) modifier.
	DupNames bool

	// Anchored forces the pattern to match only at the start of the subject string.
	Anchored bool

	// DollarEndOnly makes $ match only at the end of the string (not before newline).
	DollarEndOnly bool

	// NoAutoCapture disables automatic capture for unmarked parentheses.
	// Only named groups will capture when this is enabled.
	NoAutoCapture bool

	// NoAutoPossess disables automatic possessification optimization.
	// Corresponds to (*NO_AUTO_POSSESS) global modifier.
	NoAutoPossess bool

	// NoStartOptimize disables start-up optimizations.
	// Corresponds to (*NO_START_OPT) global modifier.
	NoStartOptimize bool

	// NewlineMode specifies which characters are recognized as newlines.
	NewlineMode NewlineMode

	// BSRMode specifies what \R matches (CR, LF, CRLF, or any Unicode newline).
	BSRMode BSRMode
}

// NewlineMode specifies which characters are recognized as newlines.
type NewlineMode int

const (
	// NewlineCR recognizes only CR (\r) as newline.
	// Corresponds to (*CR) global modifier.
	NewlineCR NewlineMode = iota

	// NewlineLF recognizes only LF (\n) as newline (default).
	// Corresponds to (*LF) global modifier.
	NewlineLF

	// NewlineCRLF recognizes only CRLF (\r\n) as newline.
	// Corresponds to (*CRLF) global modifier.
	NewlineCRLF

	// NewlineAnyCRLF recognizes CR, LF, or CRLF as newline.
	// Corresponds to (*ANYCRLF) global modifier.
	NewlineAnyCRLF

	// NewlineAny recognizes any Unicode newline sequence.
	// Corresponds to (*ANY) global modifier.
	NewlineAny

	// NewlineNUL recognizes only NUL (\0) as newline (rare).
	NewlineNUL
)

// String returns a string representation of the NewlineMode.
func (n NewlineMode) String() string {
	switch n {
	case NewlineCR:
		return "CR"
	case NewlineLF:
		return "LF"
	case NewlineCRLF:
		return "CRLF"
	case NewlineAnyCRLF:
		return "AnyCRLF"
	case NewlineAny:
		return "Any"
	case NewlineNUL:
		return "NUL"
	default:
		return "Unknown"
	}
}

// BSRMode specifies what \R matches in patterns.
type BSRMode int

const (
	// BSRAnyCRLF makes \R match only CR, LF, or CRLF.
	// Corresponds to (*BSR_ANYCRLF) global modifier.
	BSRAnyCRLF BSRMode = iota

	// BSRUnicode makes \R match any Unicode newline sequence (default).
	// Corresponds to (*BSR_UNICODE) global modifier.
	BSRUnicode
)

// String returns a string representation of the BSRMode.
func (b BSRMode) String() string {
	switch b {
	case BSRAnyCRLF:
		return "AnyCRLF"
	case BSRUnicode:
		return "Unicode"
	default:
		return "Unknown"
	}
}

// ExecutionLimits configures resource limits during pattern execution.
//
// These limits prevent Regular Expression Denial of Service (ReDoS) attacks
// by constraining the resources that pattern matching can consume.
type ExecutionLimits struct {
	// MaxBacktrackDepth limits the depth of backtracking in the NFA engine.
	// Zero means use the default limit (10000).
	// Set to -1 for no limit (dangerous with untrusted patterns).
	MaxBacktrackDepth int

	// MaxRecursionDepth limits the depth of pattern recursion ((?R), (?1), etc).
	// Zero means use the default limit (100).
	// Set to -1 for no limit (dangerous with untrusted patterns).
	MaxRecursionDepth int

	// MatchTimeout specifies the maximum time allowed for a single match operation.
	// Zero means no timeout.
	// Useful for preventing long-running matches on adversarial input.
	MatchTimeout time.Duration

	// MaxMemoryUsage limits the amount of memory the engine can allocate in bytes.
	// Zero means no limit.
	// Useful for preventing memory exhaustion attacks.
	MaxMemoryUsage int64

	// MaxMatchLength limits the maximum length of a match result.
	// Zero means no limit.
	// Useful for preventing extremely long matches from consuming memory.
	MaxMatchLength int
}

// DefaultLimits returns a set of reasonable default execution limits.
//
// These defaults are suitable for most use cases and provide good protection
// against ReDoS attacks while not being overly restrictive.
func DefaultLimits() ExecutionLimits {
	return ExecutionLimits{
		MaxBacktrackDepth: 10000,
		MaxRecursionDepth: 100,
		MatchTimeout:      time.Second * 5,
		MaxMemoryUsage:    100 * 1024 * 1024, // 100 MB
		MaxMatchLength:    1024 * 1024,       // 1 MB
	}
}

// SafeLimits returns a set of strict execution limits for untrusted patterns.
//
// These limits are much more restrictive and should be used when processing
// patterns from untrusted sources.
func SafeLimits() ExecutionLimits {
	return ExecutionLimits{
		MaxBacktrackDepth: 1000,
		MaxRecursionDepth: 10,
		MatchTimeout:      time.Millisecond * 100,
		MaxMemoryUsage:    10 * 1024 * 1024, // 10 MB
		MaxMatchLength:    64 * 1024,        // 64 KB
	}
}

// UnlimitedLimits returns execution limits with no constraints.
//
// WARNING: This is dangerous with untrusted patterns and should only be used
// when you have full control over both the pattern and input text.
func UnlimitedLimits() ExecutionLimits {
	return ExecutionLimits{
		MaxBacktrackDepth: -1,
		MaxRecursionDepth: -1,
		MatchTimeout:      0,
		MaxMemoryUsage:    0,
		MaxMatchLength:    0,
	}
}
