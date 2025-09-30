package compiler

import (
	"fmt"

	"github.com/dshills/rxp/internal/ast"
)

// fixedLengthAnalyzer performs detailed fixed-length analysis for lookbehind validation.
type fixedLengthAnalyzer struct{}

// newFixedLengthAnalyzer creates a new fixed-length analyzer.
func newFixedLengthAnalyzer() *fixedLengthAnalyzer {
	return &fixedLengthAnalyzer{}
}

// ValidateLookbehind validates that a lookbehind pattern has fixed length.
//
// Returns the fixed length and nil error if valid, or -1 and an error if invalid.
func (f *fixedLengthAnalyzer) ValidateLookbehind(expr ast.Expr) (int, error) {
	length, err := f.calculateFixedLengthDetailed(expr)
	if err != nil {
		return -1, err
	}
	if length < 0 {
		return -1, fmt.Errorf("lookbehind pattern has variable length")
	}
	return length, nil
}

// calculateFixedLengthDetailed calculates fixed length with detailed error messages.
func (f *fixedLengthAnalyzer) calculateFixedLengthDetailed(expr ast.Expr) (int, error) {
	if expr == nil {
		return 0, nil
	}

	switch e := expr.(type) {
	case *ast.Literal:
		return len(e.Value), nil

	case *ast.Dot:
		return 1, nil

	case *ast.CharClass, *ast.ShorthandClass:
		return 1, nil

	case *ast.Anchor:
		return 0, nil

	case *ast.Quantifier:
		// Only fixed if min == max
		if e.Min != e.Max {
			return -1, fmt.Errorf("quantifier with variable repetition count {%d,%d}", e.Min, e.Max)
		}
		innerLen, err := f.calculateFixedLengthDetailed(e.Expr)
		if err != nil {
			return -1, err
		}
		if innerLen < 0 {
			return -1, fmt.Errorf("quantifier contains variable-length expression")
		}
		return e.Min * innerLen, nil

	case *ast.Group:
		return f.calculateFixedLengthDetailed(e.Expr)

	case *ast.Concat:
		total := 0
		for i, sub := range e.Exprs {
			subLen, err := f.calculateFixedLengthDetailed(sub)
			if err != nil {
				return -1, fmt.Errorf("concatenation element %d: %w", i, err)
			}
			if subLen < 0 {
				return -1, fmt.Errorf("concatenation element %d has variable length", i)
			}
			total += subLen
		}
		return total, nil

	case *ast.Alternation:
		if len(e.Alternatives) == 0 {
			return 0, nil
		}

		// Get first alternative length
		firstLen, err := f.calculateFixedLengthDetailed(e.Alternatives[0])
		if err != nil {
			return -1, fmt.Errorf("alternative 1: %w", err)
		}
		if firstLen < 0 {
			return -1, fmt.Errorf("alternative 1 has variable length")
		}

		// All alternatives must have same length
		for i := 1; i < len(e.Alternatives); i++ {
			altLen, err := f.calculateFixedLengthDetailed(e.Alternatives[i])
			if err != nil {
				return -1, fmt.Errorf("alternative %d: %w", i+1, err)
			}
			if altLen != firstLen {
				return -1, fmt.Errorf("alternative %d has different length (%d) than alternative 1 (%d)", i+1, altLen, firstLen)
			}
		}
		return firstLen, nil

	case *ast.Assertion:
		// Nested assertions match zero characters
		return 0, nil

	case *ast.Backreference:
		return -1, fmt.Errorf("backreference has variable length")

	case *ast.Subroutine:
		return -1, fmt.Errorf("subroutine call has variable length")

	case *ast.Conditional:
		// Both branches must have same fixed length
		trueLen, err := f.calculateFixedLengthDetailed(e.TrueExpr)
		if err != nil {
			return -1, fmt.Errorf("conditional true branch: %w", err)
		}
		if trueLen < 0 {
			return -1, fmt.Errorf("conditional true branch has variable length")
		}

		if e.FalseExpr == nil {
			// No false branch means it could match zero characters
			if trueLen != 0 {
				return -1, fmt.Errorf("conditional with no false branch must match zero characters")
			}
			return 0, nil
		}

		falseLen, err := f.calculateFixedLengthDetailed(e.FalseExpr)
		if err != nil {
			return -1, fmt.Errorf("conditional false branch: %w", err)
		}
		if falseLen != trueLen {
			return -1, fmt.Errorf("conditional branches have different lengths (true: %d, false: %d)", trueLen, falseLen)
		}
		return trueLen, nil

	case *ast.BacktrackControl:
		return 0, nil

	case *ast.NewlineSeq:
		return -1, fmt.Errorf("\\R matches variable-length newline sequences")

	case *ast.EmptyExpr:
		return 0, nil

	case *ast.Modifier:
		return f.calculateFixedLengthDetailed(e.Expr)

	case *ast.Comment:
		return 0, nil

	default:
		return -1, fmt.Errorf("unknown expression type: %T", expr)
	}
}

// CalculateMinLength calculates the minimum possible match length.
func (f *fixedLengthAnalyzer) CalculateMinLength(expr ast.Expr) int {
	if expr == nil {
		return 0
	}

	switch e := expr.(type) {
	case *ast.Literal:
		return len(e.Value)

	case *ast.Dot, *ast.CharClass, *ast.ShorthandClass:
		return 1

	case *ast.Anchor, *ast.Assertion, *ast.BacktrackControl:
		return 0

	case *ast.Quantifier:
		innerMin := f.CalculateMinLength(e.Expr)
		return e.Min * innerMin

	case *ast.Group:
		return f.CalculateMinLength(e.Expr)

	case *ast.Concat:
		total := 0
		for _, sub := range e.Exprs {
			total += f.CalculateMinLength(sub)
		}
		return total

	case *ast.Alternation:
		// Minimum is the smallest alternative
		if len(e.Alternatives) == 0 {
			return 0
		}
		min := f.CalculateMinLength(e.Alternatives[0])
		for i := 1; i < len(e.Alternatives); i++ {
			altMin := f.CalculateMinLength(e.Alternatives[i])
			if altMin < min {
				min = altMin
			}
		}
		return min

	case *ast.Backreference:
		// Backreferences can match zero characters if the group matched zero
		return 0

	case *ast.Conditional:
		// Minimum is the smaller of the two branches
		trueMin := f.CalculateMinLength(e.TrueExpr)
		if e.FalseExpr == nil {
			return 0 // Could take false branch and match nothing
		}
		falseMin := f.CalculateMinLength(e.FalseExpr)
		if falseMin < trueMin {
			return falseMin
		}
		return trueMin

	case *ast.NewlineSeq:
		return 1 // \R matches at least one character

	case *ast.EmptyExpr, *ast.Comment:
		return 0

	case *ast.Modifier:
		return f.CalculateMinLength(e.Expr)

	default:
		return 0
	}
}

// CalculateMaxLength calculates the maximum possible match length.
// Returns -1 if unbounded.
func (f *fixedLengthAnalyzer) CalculateMaxLength(expr ast.Expr) int {
	if expr == nil {
		return 0
	}

	switch e := expr.(type) {
	case *ast.Literal:
		return len(e.Value)

	case *ast.Dot, *ast.CharClass, *ast.ShorthandClass:
		return 1

	case *ast.Anchor, *ast.Assertion, *ast.BacktrackControl:
		return 0

	case *ast.Quantifier:
		if e.Max < 0 {
			// Unbounded
			return -1
		}
		innerMax := f.CalculateMaxLength(e.Expr)
		if innerMax < 0 {
			// Inner expression is unbounded
			return -1
		}
		return e.Max * innerMax

	case *ast.Group:
		return f.CalculateMaxLength(e.Expr)

	case *ast.Concat:
		total := 0
		for _, sub := range e.Exprs {
			subMax := f.CalculateMaxLength(sub)
			if subMax < 0 {
				// Unbounded element
				return -1
			}
			total += subMax
		}
		return total

	case *ast.Alternation:
		// Maximum is the largest alternative
		if len(e.Alternatives) == 0 {
			return 0
		}
		max := f.CalculateMaxLength(e.Alternatives[0])
		for i := 1; i < len(e.Alternatives); i++ {
			altMax := f.CalculateMaxLength(e.Alternatives[i])
			if altMax < 0 {
				// Unbounded alternative
				return -1
			}
			if altMax > max {
				max = altMax
			}
		}
		return max

	case *ast.Backreference:
		// Backreferences are unbounded (the group could have matched anything)
		return -1

	case *ast.Subroutine:
		// Subroutines are unbounded (recursion)
		return -1

	case *ast.Conditional:
		// Maximum is the larger of the two branches
		trueMax := f.CalculateMaxLength(e.TrueExpr)
		if trueMax < 0 {
			return -1
		}
		if e.FalseExpr == nil {
			return trueMax
		}
		falseMax := f.CalculateMaxLength(e.FalseExpr)
		if falseMax < 0 {
			return -1
		}
		if falseMax > trueMax {
			return falseMax
		}
		return trueMax

	case *ast.NewlineSeq:
		return 2 // \R matches at most 2 characters (CRLF)

	case *ast.EmptyExpr, *ast.Comment:
		return 0

	case *ast.Modifier:
		return f.CalculateMaxLength(e.Expr)

	default:
		return -1
	}
}
