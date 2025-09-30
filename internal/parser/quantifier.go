package parser

import (
	"strconv"
	"strings"

	"github.com/dshills/rxp/internal/ast"
	"github.com/dshills/rxp/internal/lexer"
)

// parseQuantifier parses a quantifier and applies it to the given expression.
func (p *pcreParser) parseQuantifier(expr ast.Expr) (ast.Expr, error) {
	pos := p.current.Position
	var min, max int
	var err error

	switch p.current.Type {
	case lexer.TokenStar:
		min, max = 0, -1 // 0 or more (unlimited)
		if err := p.advance(); err != nil {
			return nil, err
		}

	case lexer.TokenPlus:
		min, max = 1, -1 // 1 or more (unlimited)
		if err := p.advance(); err != nil {
			return nil, err
		}

	case lexer.TokenQuestion:
		min, max = 0, 1 // 0 or 1
		if err := p.advance(); err != nil {
			return nil, err
		}

	case lexer.TokenLBrace:
		min, max, err = p.parseRangeQuantifier()
		if err != nil {
			return nil, err
		}

	default:
		return nil, p.errorf("expected quantifier, got %s", p.current.Type)
	}

	// Check for lazy (?) or possessive (+) modifier
	greedy := true
	possessive := false

	if p.current.Type == lexer.TokenQuestion {
		greedy = false
		if err := p.advance(); err != nil {
			return nil, err
		}
	} else if p.current.Type == lexer.TokenPlus {
		possessive = true
		greedy = true
		if err := p.advance(); err != nil {
			return nil, err
		}
	}

	// Apply ungreedy option (swaps default behavior)
	if p.options.Ungreedy && !possessive {
		greedy = !greedy
	}

	return &ast.Quantifier{
		BaseNode:   ast.BaseNode{Pos: pos},
		Expr:       expr,
		Min:        min,
		Max:        max,
		Greedy:     greedy,
		Possessive: possessive,
	}, nil
}

// parseRangeQuantifier parses {n}, {n,}, or {n,m} quantifiers.
func (p *pcreParser) parseRangeQuantifier() (min, max int, err error) {
	// Consume {
	if err := p.expect(lexer.TokenLBrace); err != nil {
		return 0, 0, err
	}

	// Parse min
	if p.current.Type != lexer.TokenLiteral {
		return 0, 0, p.error("expected number in quantifier")
	}

	minStr := p.current.Value
	min, err = strconv.Atoi(minStr)
	if err != nil {
		return 0, 0, p.errorf("invalid number in quantifier: %s", minStr)
	}

	if err := p.advance(); err != nil {
		return 0, 0, err
	}

	// Check for comma (range)
	if p.current.Type == lexer.TokenComma {
		if err := p.advance(); err != nil {
			return 0, 0, err
		}

		// Check for {n,} (unlimited)
		if p.current.Type == lexer.TokenRBrace {
			max = -1
		} else if p.current.Type == lexer.TokenLiteral {
			// Parse max
			maxStr := p.current.Value
			max, err = strconv.Atoi(maxStr)
			if err != nil {
				return 0, 0, p.errorf("invalid number in quantifier: %s", maxStr)
			}

			if err := p.advance(); err != nil {
				return 0, 0, err
			}
		} else {
			return 0, 0, p.error("expected number or } after comma in quantifier")
		}
	} else {
		// {n} - exact count
		max = min
	}

	// Validate range
	if max != -1 && min > max {
		return 0, 0, p.errorf("invalid quantifier range: {%d,%d}", min, max)
	}

	// Consume }
	if err := p.expect(lexer.TokenRBrace); err != nil {
		return 0, 0, err
	}

	return min, max, nil
}

// isValidQuantifierTarget checks if an expression can be quantified.
// Some expressions like anchors cannot be quantified.
func isValidQuantifierTarget(expr ast.Expr) bool {
	switch expr.(type) {
	case *ast.Anchor:
		// Anchors cannot be quantified
		return false
	case *ast.Assertion:
		// Assertions cannot be quantified
		return false
	case *ast.BacktrackControl:
		// Backtrack control verbs cannot be quantified
		return false
	case *ast.Comment:
		// Comments cannot be quantified
		return false
	default:
		return true
	}
}

// optimizeQuantifier performs simple optimizations on quantifiers.
// For example, (a{2}){3} can be optimized to a{6}.
func optimizeQuantifier(q *ast.Quantifier) ast.Expr {
	// Check if the quantified expression is itself a quantifier
	if innerQ, ok := q.Expr.(*ast.Quantifier); ok {
		// Only optimize if both are exact counts
		if q.Min == q.Max && innerQ.Min == innerQ.Max && q.Max != -1 && innerQ.Max != -1 {
			newCount := q.Min * innerQ.Min
			return &ast.Quantifier{
				BaseNode:   q.BaseNode,
				Expr:       innerQ.Expr,
				Min:        newCount,
				Max:        newCount,
				Greedy:     q.Greedy,
				Possessive: q.Possessive,
			}
		}
	}

	// Check for quantifier of empty expression
	if _, ok := q.Expr.(*ast.EmptyExpr); ok {
		return &ast.EmptyExpr{BaseNode: q.BaseNode}
	}

	// Check for quantifier with min and max both 1
	if q.Min == 1 && q.Max == 1 {
		return q.Expr
	}

	// Check for quantifier with min and max both 0
	if q.Min == 0 && q.Max == 0 {
		return &ast.EmptyExpr{BaseNode: q.BaseNode}
	}

	return q
}

// Helper to check if quantifier is simple (for DFA eligibility)
func isSimpleQuantifier(q *ast.Quantifier) bool {
	// Greedy quantifiers without nested groups or backreferences are simple
	if !q.Greedy && !q.Possessive {
		return false
	}

	// Check if the expression is simple
	return isSimpleExpr(q.Expr)
}

// isSimpleExpr checks if an expression is simple enough for DFA matching.
func isSimpleExpr(expr ast.Expr) bool {
	switch e := expr.(type) {
	case *ast.Literal, *ast.Dot, *ast.CharClass, *ast.ShorthandClass:
		return true
	case *ast.Anchor:
		return true
	case *ast.Concat:
		for _, sub := range e.Exprs {
			if !isSimpleExpr(sub) {
				return false
			}
		}
		return true
	case *ast.Alternation:
		for _, alt := range e.Alternatives {
			if !isSimpleExpr(alt) {
				return false
			}
		}
		return true
	case *ast.Quantifier:
		return isSimpleQuantifier(e)
	default:
		// Groups, backreferences, assertions, etc. are not simple
		return false
	}
}

// parseQuantifierLimits parses quantifier with validation for reasonable limits.
const maxQuantifierValue = 65535

func validateQuantifierValue(val int) error {
	if val < 0 {
		return &ParseError{Message: "quantifier value cannot be negative"}
	}
	if val > maxQuantifierValue {
		return &ParseError{Message: "quantifier value too large (max 65535)"}
	}
	return nil
}

// Helper to create common quantifier shortcuts
func makeZeroOrMore(expr ast.Expr, pos int) *ast.Quantifier {
	return &ast.Quantifier{
		BaseNode: ast.BaseNode{Pos: pos},
		Expr:     expr,
		Min:      0,
		Max:      -1,
		Greedy:   true,
	}
}

func makeOneOrMore(expr ast.Expr, pos int) *ast.Quantifier {
	return &ast.Quantifier{
		BaseNode: ast.BaseNode{Pos: pos},
		Expr:     expr,
		Min:      1,
		Max:      -1,
		Greedy:   true,
	}
}

func makeOptional(expr ast.Expr, pos int) *ast.Quantifier {
	return &ast.Quantifier{
		BaseNode: ast.BaseNode{Pos: pos},
		Expr:     expr,
		Min:      0,
		Max:      1,
		Greedy:   true,
	}
}

// detectNestedQuantifiers checks for problematic nested quantifiers that could cause ReDoS.
func detectNestedQuantifiers(expr ast.Expr, depth int) []string {
	warnings := []string{}

	if depth > 3 {
		warnings = append(warnings, "deeply nested quantifiers detected (potential ReDoS)")
	}

	switch e := expr.(type) {
	case *ast.Quantifier:
		// Check if quantifying another quantifier
		if _, ok := e.Expr.(*ast.Quantifier); ok {
			warnings = append(warnings, "nested quantifiers detected (e.g., (a+)+)")
		}
		// Recurse
		warnings = append(warnings, detectNestedQuantifiers(e.Expr, depth+1)...)

	case *ast.Group:
		warnings = append(warnings, detectNestedQuantifiers(e.Expr, depth)...)

	case *ast.Concat:
		for _, sub := range e.Exprs {
			warnings = append(warnings, detectNestedQuantifiers(sub, depth)...)
		}

	case *ast.Alternation:
		for _, alt := range e.Alternatives {
			warnings = append(warnings, detectNestedQuantifiers(alt, depth)...)
		}
	}

	return warnings
}

// Helper to format quantifier as string for debugging
func formatQuantifier(q *ast.Quantifier) string {
	var sb strings.Builder

	// Format the range
	if q.Max == -1 {
		if q.Min == 0 {
			sb.WriteString("*")
		} else if q.Min == 1 {
			sb.WriteString("+")
		} else {
			sb.WriteString("{")
			sb.WriteString(strconv.Itoa(q.Min))
			sb.WriteString(",}")
		}
	} else if q.Min == q.Max {
		if q.Max == 1 {
			// No quantifier needed for {1}
			return ""
		}
		sb.WriteString("{")
		sb.WriteString(strconv.Itoa(q.Min))
		sb.WriteString("}")
	} else if q.Min == 0 && q.Max == 1 {
		sb.WriteString("?")
	} else {
		sb.WriteString("{")
		sb.WriteString(strconv.Itoa(q.Min))
		sb.WriteString(",")
		sb.WriteString(strconv.Itoa(q.Max))
		sb.WriteString("}")
	}

	// Add modifier
	if q.Possessive {
		sb.WriteString("+")
	} else if !q.Greedy {
		sb.WriteString("?")
	}

	return sb.String()
}
