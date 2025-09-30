// Package parser defines the interface for parsing PCRE2 patterns into ASTs.
//
// The parser is responsible for converting a pattern string into an Abstract
// Syntax Tree (AST) that can be compiled into bytecode. It handles all PCRE2
// syntax including character classes, quantifiers, groups, assertions, and
// special constructs.
package parser

import (
	"github.com/dshills/rxp/internal/ast"
)

// Parser is the interface for parsing PCRE2 regular expression patterns.
//
// Implementations must support all PCRE2 syntax and produce valid ASTs.
type Parser interface {
	// Parse parses a pattern string into an AST.
	//
	// Returns the root expression node of the AST, or an error if the pattern
	// is invalid. The error should be a *CompileError with detailed position
	// information.
	Parse(pattern string, options Options) (ast.Expr, error)

	// ParseBytes parses a pattern from a byte slice.
	//
	// This is useful when the pattern is already in memory as bytes.
	ParseBytes(pattern []byte, options Options) (ast.Expr, error)
}

// Options contains parser configuration options.
//
// These options affect how the pattern is parsed and correspond to
// compile-time options and inline modifiers.
type Options struct {
	// CaseInsensitive enables case-insensitive parsing.
	CaseInsensitive bool

	// Multiline enables multiline mode.
	Multiline bool

	// DotAll enables DOTALL mode.
	DotAll bool

	// Extended enables extended mode (ignore whitespace).
	Extended bool

	// ExtraExtended enables extra extended mode.
	ExtraExtended bool

	// Unicode enables Unicode mode.
	Unicode bool

	// UTF enables UTF-8 validation.
	UTF bool

	// Ungreedy swaps default quantifier behavior.
	Ungreedy bool

	// DupNames allows duplicate named groups.
	DupNames bool

	// NoAutoCapture disables automatic capture for parentheses.
	NoAutoCapture bool
}

// GroupTracker tracks capture group numbering during parsing.
//
// As the parser encounters groups, it assigns numbers and tracks names.
// This is needed because group numbering in PCRE2 can be complex (especially
// with branch reset groups).
type GroupTracker interface {
	// NextGroupNumber returns the next available group number.
	NextGroupNumber() int

	// RegisterGroup registers a capture group and returns its number.
	RegisterGroup() int

	// RegisterNamedGroup registers a named capture group.
	//
	// Returns an error if the name is already used and DupNames is not enabled.
	RegisterNamedGroup(name string) (int, error)

	// GetGroupNumber returns the group number for a name, or -1 if not found.
	GetGroupNumber(name string) int

	// GroupCount returns the total number of groups (including group 0).
	GroupCount() int

	// NamedGroups returns a map of all named groups.
	NamedGroups() map[string]int

	// PushBranchReset begins a branch reset group.
	//
	// In branch reset groups, each alternative shares the same group numbers.
	PushBranchReset()

	// PopBranchReset ends a branch reset group.
	PopBranchReset()

	// ResetAlternative resets group numbering for the next alternative in a
	// branch reset group.
	ResetAlternative()
}

// ParseError represents an error that occurred during parsing.
//
// This is an internal representation that will be converted to a public
// CompileError by the public API.
type ParseError struct {
	// Pattern is the pattern being parsed.
	Pattern string

	// Offset is the byte offset where the error occurred.
	Offset int

	// Message describes what went wrong.
	Message string

	// Cause is the underlying error, if any.
	Cause error
}

// Error returns a formatted error message.
func (e *ParseError) Error() string {
	if e.Cause != nil {
		return e.Message + ": " + e.Cause.Error()
	}
	return e.Message
}

// Unwrap returns the underlying cause.
func (e *ParseError) Unwrap() error {
	return e.Cause
}

// Context provides context information during parsing.
//
// This includes the pattern being parsed, current position, and options.
type Context struct {
	// Pattern is the full pattern string.
	Pattern string

	// Position is the current byte offset in the pattern.
	Position int

	// Options contains the current parsing options.
	Options Options

	// GroupTracker tracks capture group numbering.
	GroupTracker GroupTracker
}

// Advance advances the position by n bytes.
func (c *Context) Advance(n int) {
	c.Position += n
}

// Remaining returns the number of bytes remaining in the pattern.
func (c *Context) Remaining() int {
	return len(c.Pattern) - c.Position
}

// AtEnd returns true if the parser is at the end of the pattern.
func (c *Context) AtEnd() bool {
	return c.Position >= len(c.Pattern)
}

// Peek returns the byte at the current position without advancing.
//
// Returns 0 if at the end of the pattern.
func (c *Context) Peek() byte {
	if c.AtEnd() {
		return 0
	}
	return c.Pattern[c.Position]
}

// Next returns the byte at the current position and advances.
//
// Returns 0 if at the end of the pattern.
func (c *Context) Next() byte {
	if c.AtEnd() {
		return 0
	}
	b := c.Pattern[c.Position]
	c.Position++
	return b
}

// Expect checks if the next byte matches the expected value.
//
// Returns an error if it doesn't match or if at the end of pattern.
func (c *Context) Expect(expected byte) error {
	if c.AtEnd() {
		return &ParseError{
			Pattern: c.Pattern,
			Offset:  c.Position,
			Message: "unexpected end of pattern",
		}
	}
	if c.Peek() != expected {
		return &ParseError{
			Pattern: c.Pattern,
			Offset:  c.Position,
			Message: "unexpected character",
		}
	}
	c.Position++
	return nil
}

// SubPattern returns the substring from start to the current position.
func (c *Context) SubPattern(start int) string {
	if start < 0 {
		start = 0
	}
	if start > len(c.Pattern) {
		start = len(c.Pattern)
	}
	end := c.Position
	if end > len(c.Pattern) {
		end = len(c.Pattern)
	}
	return c.Pattern[start:end]
}
