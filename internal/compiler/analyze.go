package compiler

import (
	"fmt"

	"github.com/dshills/rxp/internal/ast"
)

// analyzer implements the Analyzer interface.
type analyzer struct{}

// CalculateFixedLength calculates if an expression has fixed length.
//
// Returns the fixed length if the expression always matches the same
// number of characters, or -1 if the length is variable.
func (a *analyzer) CalculateFixedLength(expr ast.Expr) int {
	if expr == nil {
		return 0
	}

	switch e := expr.(type) {
	case *ast.Literal:
		// Literals have fixed length equal to their rune count
		return len(e.Value)

	case *ast.Dot:
		// Dot matches exactly one character
		return 1

	case *ast.CharClass, *ast.ShorthandClass:
		// Character classes match exactly one character
		return 1

	case *ast.Anchor:
		// Anchors match zero characters
		return 0

	case *ast.Quantifier:
		// Only fixed if min == max
		if e.Min != e.Max {
			return -1
		}
		innerLen := a.CalculateFixedLength(e.Expr)
		if innerLen < 0 {
			return -1
		}
		return e.Min * innerLen

	case *ast.Group:
		// Groups have the same length as their content
		return a.CalculateFixedLength(e.Expr)

	case *ast.Concat:
		// Concatenation: sum of all parts
		total := 0
		for _, sub := range e.Exprs {
			subLen := a.CalculateFixedLength(sub)
			if subLen < 0 {
				return -1
			}
			total += subLen
		}
		return total

	case *ast.Alternation:
		// Alternation: all branches must have same fixed length
		if len(e.Alternatives) == 0 {
			return 0
		}
		firstLen := a.CalculateFixedLength(e.Alternatives[0])
		if firstLen < 0 {
			return -1
		}
		for i := 1; i < len(e.Alternatives); i++ {
			altLen := a.CalculateFixedLength(e.Alternatives[i])
			if altLen != firstLen {
				return -1
			}
		}
		return firstLen

	case *ast.Assertion:
		// Assertions match zero characters
		return 0

	case *ast.Backreference:
		// Backreferences have variable length
		return -1

	case *ast.Subroutine:
		// Subroutines have variable length (could be recursive)
		return -1

	case *ast.Conditional:
		// Conditional: both branches must have same fixed length
		trueLen := a.CalculateFixedLength(e.TrueExpr)
		if trueLen < 0 {
			return -1
		}
		if e.FalseExpr == nil {
			// No false branch means it could match zero characters
			if trueLen != 0 {
				return -1
			}
			return 0
		}
		falseLen := a.CalculateFixedLength(e.FalseExpr)
		if falseLen != trueLen {
			return -1
		}
		return trueLen

	case *ast.BacktrackControl:
		// Backtrack control verbs match zero characters
		return 0

	case *ast.NewlineSeq:
		// \R can match 1 or 2 characters (variable)
		return -1

	case *ast.EmptyExpr:
		// Empty expression matches zero characters
		return 0

	case *ast.Modifier:
		// Modifiers have the same length as their content
		return a.CalculateFixedLength(e.Expr)

	case *ast.Comment:
		// Comments match zero characters
		return 0

	default:
		// Unknown node type, assume variable
		return -1
	}
}

// DetectInfiniteLoops checks if the pattern contains infinite loops.
//
// An infinite loop is a construct that can match the empty string repeatedly.
func (a *analyzer) DetectInfiniteLoops(expr ast.Expr) error {
	return a.detectInfiniteLoopsInner(expr, false)
}

// detectInfiniteLoopsInner is the recursive implementation.
// inLoop tracks if we're inside a quantifier.
func (a *analyzer) detectInfiniteLoopsInner(expr ast.Expr, inLoop bool) error {
	if expr == nil {
		return nil
	}

	switch e := expr.(type) {
	case *ast.Quantifier:
		// Check if this quantifier can match empty string
		if e.Min == 0 || a.canMatchEmpty(e.Expr) {
			// If we're already in a loop, this is a nested empty-matching quantifier
			if inLoop {
				return fmt.Errorf("infinite loop detected: nested quantifiers that can match empty string")
			}
			// Recurse with inLoop=true
			return a.detectInfiniteLoopsInner(e.Expr, true)
		}
		// Not empty-matching, recurse normally
		return a.detectInfiniteLoopsInner(e.Expr, false)

	case *ast.Group:
		return a.detectInfiniteLoopsInner(e.Expr, inLoop)

	case *ast.Concat:
		for _, sub := range e.Exprs {
			if err := a.detectInfiniteLoopsInner(sub, inLoop); err != nil {
				return err
			}
		}
		return nil

	case *ast.Alternation:
		for _, alt := range e.Alternatives {
			if err := a.detectInfiniteLoopsInner(alt, inLoop); err != nil {
				return err
			}
		}
		return nil

	case *ast.Assertion:
		return a.detectInfiniteLoopsInner(e.Expr, inLoop)

	case *ast.Conditional:
		if err := a.detectInfiniteLoopsInner(e.TrueExpr, inLoop); err != nil {
			return err
		}
		if e.FalseExpr != nil {
			return a.detectInfiniteLoopsInner(e.FalseExpr, inLoop)
		}
		return nil

	case *ast.Modifier:
		return a.detectInfiniteLoopsInner(e.Expr, inLoop)

	default:
		// Other nodes are fine
		return nil
	}
}

// canMatchEmpty returns true if the expression can match zero characters.
func (a *analyzer) canMatchEmpty(expr ast.Expr) bool {
	if expr == nil {
		return true
	}

	switch e := expr.(type) {
	case *ast.Literal:
		return len(e.Value) == 0

	case *ast.Dot, *ast.CharClass, *ast.ShorthandClass:
		return false

	case *ast.Anchor, *ast.Assertion, *ast.BacktrackControl:
		return true

	case *ast.Quantifier:
		return e.Min == 0 || a.canMatchEmpty(e.Expr)

	case *ast.Group:
		return a.canMatchEmpty(e.Expr)

	case *ast.Concat:
		// All parts must be empty-matching
		for _, sub := range e.Exprs {
			if !a.canMatchEmpty(sub) {
				return false
			}
		}
		return true

	case *ast.Alternation:
		// At least one alternative must be empty-matching
		for _, alt := range e.Alternatives {
			if a.canMatchEmpty(alt) {
				return true
			}
		}
		return false

	case *ast.Backreference:
		// Backreference can match empty if the group matched empty
		return true

	case *ast.Conditional:
		// Can match empty if either branch can
		return a.canMatchEmpty(e.TrueExpr) || (e.FalseExpr != nil && a.canMatchEmpty(e.FalseExpr))

	case *ast.EmptyExpr, *ast.Comment:
		return true

	case *ast.Modifier:
		return a.canMatchEmpty(e.Expr)

	default:
		// Unknown, assume it can't match empty
		return false
	}
}

// EstimateComplexity estimates the computational complexity of matching.
//
// Returns a complexity score that can be used to warn about potentially
// slow patterns (ReDoS risk). Higher scores indicate higher complexity.
func (a *analyzer) EstimateComplexity(expr ast.Expr) int {
	if expr == nil {
		return 0
	}

	switch e := expr.(type) {
	case *ast.Literal:
		// Literals are O(n)
		return len(e.Value)

	case *ast.Dot, *ast.CharClass, *ast.ShorthandClass, *ast.Anchor:
		// Simple operations are O(1)
		return 1

	case *ast.Quantifier:
		innerComplexity := a.EstimateComplexity(e.Expr)
		if e.Max < 0 {
			// Unbounded quantifier: higher risk
			if a.canMatchEmpty(e.Expr) {
				// Empty-matching unbounded quantifier: very high risk
				return innerComplexity * 1000
			}
			return innerComplexity * 10
		}
		// Bounded quantifier
		maxReps := e.Max
		if maxReps > 100 {
			maxReps = 100 // Cap for calculation
		}
		return innerComplexity * maxReps

	case *ast.Group:
		// Groups add slight overhead
		return a.EstimateComplexity(e.Expr) + 1

	case *ast.Concat:
		// Concatenation: sum of all parts
		total := 0
		for _, sub := range e.Exprs {
			total += a.EstimateComplexity(sub)
		}
		return total

	case *ast.Alternation:
		// Alternation: sum of all alternatives (worst case tries all)
		total := 0
		for _, alt := range e.Alternatives {
			total += a.EstimateComplexity(alt)
		}
		return total * 2 // Backtracking overhead

	case *ast.Assertion:
		// Lookahead/lookbehind: higher complexity
		return a.EstimateComplexity(e.Expr) * 5

	case *ast.Backreference:
		// Backreferences are expensive
		return 50

	case *ast.Subroutine:
		// Recursion is very expensive
		return 100

	case *ast.Conditional:
		trueComplexity := a.EstimateComplexity(e.TrueExpr)
		falseComplexity := 0
		if e.FalseExpr != nil {
			falseComplexity = a.EstimateComplexity(e.FalseExpr)
		}
		return trueComplexity + falseComplexity + 10

	case *ast.Modifier:
		return a.EstimateComplexity(e.Expr)

	default:
		return 1
	}
}

// FindRequiredPrefix finds a required literal prefix in the pattern.
//
// If the pattern starts with literal characters (possibly after anchors
// or modifiers), returns that prefix. This can be used to optimize
// searching by first finding candidate positions.
func (a *analyzer) FindRequiredPrefix(expr ast.Expr) string {
	if expr == nil {
		return ""
	}

	switch e := expr.(type) {
	case *ast.Literal:
		// Found a literal prefix
		return string(e.Value)

	case *ast.Concat:
		// Check first element
		if len(e.Exprs) > 0 {
			return a.FindRequiredPrefix(e.Exprs[0])
		}
		return ""

	case *ast.Group:
		// Look inside group
		return a.FindRequiredPrefix(e.Expr)

	case *ast.Anchor:
		// Anchors don't contribute to prefix, but don't prevent it
		return ""

	case *ast.Modifier:
		// Look inside modifier
		return a.FindRequiredPrefix(e.Expr)

	case *ast.Comment:
		// Skip comments
		return ""

	default:
		// Any other construct means no guaranteed prefix
		return ""
	}
}

// CanUseDFA determines if the pattern can be executed with a DFA.
//
// Patterns using backreferences, recursion, or conditional expressions
// require NFA execution. Simple patterns can use the faster DFA.
func (a *analyzer) CanUseDFA(expr ast.Expr) bool {
	if expr == nil {
		return true
	}

	switch e := expr.(type) {
	case *ast.Backreference:
		// Backreferences require NFA
		return false

	case *ast.Subroutine:
		// Recursion requires NFA
		return false

	case *ast.Conditional:
		// Conditionals require NFA
		return false

	case *ast.Assertion:
		// Assertions require NFA
		return false

	case *ast.Group:
		// Check inside group
		return a.CanUseDFA(e.Expr)

	case *ast.Quantifier:
		// Possessive quantifiers require NFA features
		if e.Possessive {
			return false
		}
		return a.CanUseDFA(e.Expr)

	case *ast.Concat:
		// Check all parts
		for _, sub := range e.Exprs {
			if !a.CanUseDFA(sub) {
				return false
			}
		}
		return true

	case *ast.Alternation:
		// Check all alternatives
		for _, alt := range e.Alternatives {
			if !a.CanUseDFA(alt) {
				return false
			}
		}
		return true

	case *ast.Modifier:
		return a.CanUseDFA(e.Expr)

	case *ast.BacktrackControl:
		// Backtrack control requires NFA
		return false

	default:
		// Other nodes are DFA-compatible
		return true
	}
}
