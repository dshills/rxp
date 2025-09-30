// Package engine defines the interface for executing compiled bytecode programs.
//
// The engine is responsible for matching patterns against input text. There are
// two main execution strategies: DFA (deterministic finite automaton) for simple
// patterns, and NFA (non-deterministic finite automaton with backtracking) for
// complex patterns requiring full PCRE2 features.
package engine

import (
	"time"

	"github.com/dshills/rxp/internal/bytecode"
)

// Engine is the interface for executing bytecode programs.
//
// Implementations must correctly execute all PCRE2 features and respect
// execution limits to prevent resource exhaustion.
type Engine interface {
	// Execute executes the program against the input text.
	//
	// Returns a MatchResult containing all captured groups if successful,
	// or nil if no match is found. May return an error if execution limits
	// are exceeded or other runtime errors occur.
	Execute(program *bytecode.Program, input Input, limits Limits) (*MatchResult, error)

	// ExecuteAt executes the program starting at a specific position in the input.
	//
	// This is used for finding multiple matches or continuing after a previous match.
	ExecuteAt(program *bytecode.Program, input Input, startPos int, limits Limits) (*MatchResult, error)

	// CanExecute returns true if this engine can execute the given program.
	//
	// Some engines (like DFA) cannot execute programs using certain features
	// like backreferences or recursion.
	CanExecute(program *bytecode.Program) bool

	// Name returns the name of this engine for debugging and logging.
	Name() string
}

// Input represents the input text to match against.
//
// This abstraction allows matching against both strings and byte slices
// without copying.
type Input interface {
	// At returns the rune at the given position.
	//
	// Returns 0 if the position is out of range.
	At(pos int) rune

	// Len returns the length of the input in bytes.
	Len() int

	// Substring returns a substring from start to end (exclusive).
	//
	// The positions are byte offsets, not rune offsets.
	Substring(start, end int) string

	// Bytes returns the input as a byte slice.
	//
	// This may return the underlying data directly if available, or
	// create a copy.
	Bytes() []byte

	// String returns the input as a string.
	String() string
}

// StringInput wraps a string as an Input.
type StringInput struct {
	data string
}

// NewStringInput creates an Input from a string.
func NewStringInput(s string) Input {
	return &StringInput{data: s}
}

func (s *StringInput) At(pos int) rune {
	if pos < 0 || pos >= len(s.data) {
		return 0
	}
	// Simple byte-at-a-time access; full UTF-8 decoding done by engine
	return rune(s.data[pos])
}

func (s *StringInput) Len() int {
	return len(s.data)
}

func (s *StringInput) Substring(start, end int) string {
	if start < 0 {
		start = 0
	}
	if end > len(s.data) {
		end = len(s.data)
	}
	if start > end {
		return ""
	}
	return s.data[start:end]
}

func (s *StringInput) Bytes() []byte {
	return []byte(s.data)
}

func (s *StringInput) String() string {
	return s.data
}

// BytesInput wraps a byte slice as an Input.
type BytesInput struct {
	data []byte
}

// NewBytesInput creates an Input from a byte slice.
func NewBytesInput(b []byte) Input {
	return &BytesInput{data: b}
}

func (b *BytesInput) At(pos int) rune {
	if pos < 0 || pos >= len(b.data) {
		return 0
	}
	return rune(b.data[pos])
}

func (b *BytesInput) Len() int {
	return len(b.data)
}

func (b *BytesInput) Substring(start, end int) string {
	if start < 0 {
		start = 0
	}
	if end > len(b.data) {
		end = len(b.data)
	}
	if start > end {
		return ""
	}
	return string(b.data[start:end])
}

func (b *BytesInput) Bytes() []byte {
	return b.data
}

func (b *BytesInput) String() string {
	return string(b.data)
}

// Limits specifies execution limits to prevent resource exhaustion.
type Limits struct {
	// MaxBacktrackDepth limits the depth of backtracking.
	// 0 means use default (10000), -1 means unlimited.
	MaxBacktrackDepth int

	// MaxRecursionDepth limits the depth of recursion.
	// 0 means use default (100), -1 means unlimited.
	MaxRecursionDepth int

	// MatchTimeout specifies the maximum time for a match operation.
	// 0 means no timeout.
	MatchTimeout time.Duration

	// MaxMemoryUsage limits memory allocation in bytes.
	// 0 means no limit.
	MaxMemoryUsage int64

	// MaxMatchLength limits the length of a match result.
	// 0 means no limit.
	MaxMatchLength int
}

// DefaultLimits returns default execution limits.
func DefaultLimits() Limits {
	return Limits{
		MaxBacktrackDepth: 10000,
		MaxRecursionDepth: 100,
		MatchTimeout:      5 * time.Second,
		MaxMemoryUsage:    100 * 1024 * 1024,
		MaxMatchLength:    1024 * 1024,
	}
}

// MatchResult represents the result of a successful match.
type MatchResult struct {
	// Groups contains the positions of all capture groups.
	// Index 0 is the overall match, indices 1+ are capturing groups.
	Groups []GroupCapture

	// Input is the input text that was matched.
	Input Input
}

// GroupCapture represents a captured group's position.
type GroupCapture struct {
	// Start is the byte offset of the start of the capture.
	// -1 indicates the group did not participate in the match.
	Start int

	// End is the byte offset of the end of the capture.
	// -1 indicates the group did not participate in the match.
	End int
}

// IsSet returns true if the group participated in the match.
func (g GroupCapture) IsSet() bool {
	return g.Start >= 0 && g.End >= 0
}

// Text returns the text of the capture.
//
// Requires the Input to extract the substring.
func (g GroupCapture) Text(input Input) string {
	if !g.IsSet() {
		return ""
	}
	return input.Substring(g.Start, g.End)
}

// ExecutionError represents an error during pattern execution.
type ExecutionError struct {
	// Type categorizes the error.
	Type ErrorType

	// Message describes the error.
	Message string

	// Position is the position in the input where the error occurred.
	// -1 if not applicable.
	Position int

	// Cause is the underlying error, if any.
	Cause error
}

// ErrorType categorizes execution errors.
type ErrorType int

const (
	ErrorStackOverflow ErrorType = iota
	ErrorBacktrackLimit
	ErrorRecursionLimit
	ErrorTimeout
	ErrorMemoryLimit
	ErrorInvalidUTF8
	ErrorMatchTooLong
	ErrorInvalidBackreference
	ErrorInternal
)

func (e *ExecutionError) Error() string {
	if e.Position >= 0 {
		if e.Cause != nil {
			return e.Message + " at position " + string(rune(e.Position)) + ": " + e.Cause.Error()
		}
		return e.Message + " at position " + string(rune(e.Position))
	}
	if e.Cause != nil {
		return e.Message + ": " + e.Cause.Error()
	}
	return e.Message
}

func (e *ExecutionError) Unwrap() error {
	return e.Cause
}

// Selector chooses the appropriate engine for a program.
type Selector interface {
	// SelectEngine chooses the best engine for the given program.
	//
	// Returns a DFA engine for simple patterns, and an NFA engine for
	// complex patterns requiring backtracking.
	SelectEngine(program *bytecode.Program) Engine
}
