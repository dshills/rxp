// Package compiler defines the interface for compiling ASTs into bytecode.
//
// The compiler transforms the Abstract Syntax Tree produced by the parser into
// efficient bytecode that can be executed by the NFA or DFA engines. It also
// performs optimizations to improve runtime performance.
package compiler

import (
	"github.com/dshills/rxp/internal/ast"
	"github.com/dshills/rxp/internal/bytecode"
)

// Compiler is the interface for compiling AST expressions into bytecode.
//
// Implementations must generate correct bytecode for all PCRE2 features
// and apply optimizations where appropriate.
type Compiler interface {
	// Compile compiles an AST expression into a bytecode program.
	//
	// Returns a complete Program ready for execution, or an error if the
	// pattern cannot be compiled (e.g., due to invalid recursion or
	// unsupported features).
	Compile(expr ast.Expr, options Options) (*bytecode.Program, error)

	// Optimize applies optimization passes to the program.
	//
	// This may modify the program in-place or return a new optimized program.
	// Optimizations include:
	//   - Constant folding
	//   - Dead code elimination
	//   - Automatic possessification
	//   - Common substring elimination
	Optimize(program *bytecode.Program) (*bytecode.Program, error)
}

// Options contains compiler configuration options.
type Options struct {
	// GroupCount is the total number of capture groups.
	GroupCount int

	// NamedGroups maps group names to their indices.
	NamedGroups map[string]int

	// Pattern is the original pattern string (for debugging).
	Pattern string

	// EnableOptimizations controls whether optimizations are applied.
	EnableOptimizations bool

	// AutoPossessify enables automatic possessification of quantifiers.
	AutoPossessify bool

	// DisableStartOptimize disables start-up optimizations.
	DisableStartOptimize bool

	// Pattern matching options
	CaseInsensitive bool
	Multiline       bool
	DotAll          bool
	Extended        bool
	Unicode         bool
	Ungreedy        bool
}

// Optimizer is the interface for optimization passes.
//
// Optimizers transform bytecode programs to improve performance while
// preserving semantics.
type Optimizer interface {
	// Optimize applies an optimization pass to the program.
	//
	// Returns the optimized program (which may be the same program modified
	// in-place) or an error if the optimization fails.
	Optimize(program *bytecode.Program) (*bytecode.Program, error)

	// Name returns the name of this optimizer for debugging.
	Name() string
}

// Analyzer analyzes AST properties needed for compilation and optimization.
type Analyzer interface {
	// CalculateFixedLength calculates if an expression has fixed length.
	//
	// This is required for validating lookbehind assertions, which must
	// have fixed length in PCRE2.
	//
	// Returns the fixed length if the expression always matches the same
	// number of characters, or -1 if the length is variable.
	CalculateFixedLength(expr ast.Expr) int

	// DetectInfiniteLoops checks if the pattern contains infinite loops.
	//
	// An infinite loop is a construct like (a*)* that can match the empty
	// string repeatedly. Returns an error describing the infinite loop.
	DetectInfiniteLoops(expr ast.Expr) error

	// EstimateComplexity estimates the computational complexity of matching.
	//
	// Returns a complexity score that can be used to warn about potentially
	// slow patterns (ReDoS risk). Higher scores indicate higher complexity.
	EstimateComplexity(expr ast.Expr) int

	// FindRequiredPrefix finds a required literal prefix in the pattern.
	//
	// If the pattern starts with literal characters (possibly after anchors
	// or modifiers), returns that prefix. This can be used to optimize
	// searching by first finding candidate positions.
	FindRequiredPrefix(expr ast.Expr) string

	// CanUseDFA determines if the pattern can be executed with a DFA.
	//
	// Patterns using backreferences, recursion, or conditional expressions
	// require NFA execution. Simple patterns can use the faster DFA.
	CanUseDFA(expr ast.Expr) bool
}

// CodeGenerator generates bytecode instructions from AST nodes.
//
// This is the core of the compiler, transforming each AST node type into
// the appropriate sequence of bytecode instructions.
type CodeGenerator interface {
	// EmitChar emits instructions to match a character.
	EmitChar(ch rune, ignoreCase bool)

	// EmitString emits instructions to match a literal string.
	EmitString(s string, ignoreCase bool)

	// EmitClass emits instructions to match a character class.
	EmitClass(class *ast.CharClass)

	// EmitAnchor emits instructions for an anchor.
	EmitAnchor(anchor ast.AnchorType)

	// EmitJump emits an unconditional jump instruction.
	//
	// Returns the offset of the jump instruction for later patching.
	EmitJump() int

	// EmitSplit emits a split instruction for alternation.
	//
	// Returns the offset of the split instruction for later patching.
	EmitSplit() int

	// PatchJump patches a jump instruction at the given offset to jump to
	// the current position.
	PatchJump(offset int)

	// PatchSplit patches a split instruction at the given offset with the
	// two target offsets.
	PatchSplit(offset, target1, target2 int)

	// EmitMatch emits a match instruction to indicate successful completion.
	EmitMatch()

	// EmitSaveStart emits an instruction to save the start of a capture group.
	EmitSaveStart(groupNum int)

	// EmitSaveEnd emits an instruction to save the end of a capture group.
	EmitSaveEnd(groupNum int)

	// CurrentOffset returns the current bytecode offset.
	CurrentOffset() int

	// Program returns the generated bytecode program.
	Program() *bytecode.Program
}

// CompileError represents an error during compilation.
type CompileError struct {
	// Pattern is the pattern being compiled.
	Pattern string

	// Message describes what went wrong.
	Message string

	// Node is the AST node where the error occurred, if applicable.
	Node ast.Node

	// Cause is the underlying error, if any.
	Cause error
}

// Error returns a formatted error message.
func (e *CompileError) Error() string {
	if e.Node != nil {
		if e.Cause != nil {
			return e.Message + " at position " + string(rune(e.Node.Position())) + ": " + e.Cause.Error()
		}
		return e.Message + " at position " + string(rune(e.Node.Position()))
	}
	if e.Cause != nil {
		return e.Message + ": " + e.Cause.Error()
	}
	return e.Message
}

// Unwrap returns the underlying cause.
func (e *CompileError) Unwrap() error {
	return e.Cause
}
