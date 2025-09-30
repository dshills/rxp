package parser

import (
	"github.com/dshills/rxp/internal/ast"
	"github.com/dshills/rxp/internal/lexer"
)

// parseBacktrackControl parses backtracking control verbs.
func (p *pcreParser) parseBacktrackControl() (ast.Expr, error) {
	pos := p.current.Position
	var verbType ast.BacktrackType
	name := ""

	switch p.current.Type {
	case lexer.TokenVerbAccept:
		verbType = ast.BacktrackAccept
	case lexer.TokenVerbFail:
		verbType = ast.BacktrackFail
	case lexer.TokenVerbCommit:
		verbType = ast.BacktrackCommit
	case lexer.TokenVerbPrune:
		verbType = ast.BacktrackPrune
	case lexer.TokenVerbSkip:
		verbType = ast.BacktrackSkip
		name = p.current.Value // May have :NAME
	case lexer.TokenVerbThen:
		verbType = ast.BacktrackThen
		name = p.current.Value // May have :NAME
	case lexer.TokenVerbMark:
		verbType = ast.BacktrackMark
		name = p.current.Value // Must have :NAME
		if name == "" {
			return nil, p.error("(*MARK) requires a name")
		}
	default:
		return nil, p.errorf("expected backtracking verb, got %s", p.current.Type)
	}

	if err := p.advance(); err != nil {
		return nil, err
	}

	return &ast.BacktrackControl{
		BaseNode: ast.BaseNode{Pos: pos},
		Type:     verbType,
		Name:     name,
	}, nil
}

// parseGlobalModifiers parses global modifiers like (*UTF), (*UCP), etc.
// These are handled by the lexer and set options globally.
func (p *pcreParser) parseGlobalModifiers() error {
	switch p.current.Type {
	case lexer.TokenGlobalUTF:
		p.options.UTF = true
		p.options.Unicode = true

	case lexer.TokenGlobalUCP:
		p.options.Unicode = true

	case lexer.TokenGlobalCRLF:
		// Set newline mode to CRLF
		// This would be stored in parser options and passed to engine

	case lexer.TokenGlobalCR:
		// Set newline mode to CR

	case lexer.TokenGlobalLF:
		// Set newline mode to LF

	case lexer.TokenGlobalANYCRLF:
		// Set newline mode to recognize CR, LF, or CRLF

	case lexer.TokenGlobalANY:
		// Set newline mode to recognize any Unicode newline

	case lexer.TokenGlobalBSRAnyCRLF:
		// Set \R to match CR, LF, or CRLF

	case lexer.TokenGlobalBSRUnicode:
		// Set \R to match any Unicode newline

	case lexer.TokenGlobalNoAutoPossess:
		// Disable automatic possessification

	case lexer.TokenGlobalNoStartOpt:
		// Disable start-up optimizations

	default:
		return p.errorf("unknown global modifier: %s", p.current.Type)
	}

	return p.advance()
}

// Assertion parsing is in group.go (parseAssertion functions)

// Additional helper functions for advanced features

// detectInfiniteLoop checks for patterns that could cause infinite loops.
func detectInfiniteLoop(expr ast.Expr) bool {
	switch e := expr.(type) {
	case *ast.Quantifier:
		// Check for quantifier of empty expression
		if _, ok := e.Expr.(*ast.EmptyExpr); ok && e.Min == 0 {
			return true
		}

		// Check for optional group containing only optional elements
		if e.Min == 0 {
			if hasOnlyOptionalContent(e.Expr) {
				return true
			}
		}

	case *ast.Group:
		return detectInfiniteLoop(e.Expr)

	case *ast.Concat:
		for _, sub := range e.Exprs {
			if detectInfiniteLoop(sub) {
				return true
			}
		}

	case *ast.Alternation:
		// If all alternatives could match empty, this could loop
		allEmpty := true
		for _, alt := range e.Alternatives {
			if !canMatchEmpty(alt) {
				allEmpty = false
				break
			}
		}
		return allEmpty
	}

	return false
}

// hasOnlyOptionalContent checks if an expression contains only optional elements.
func hasOnlyOptionalContent(expr ast.Expr) bool {
	switch e := expr.(type) {
	case *ast.EmptyExpr:
		return true

	case *ast.Quantifier:
		return e.Min == 0

	case *ast.Group:
		if e.Type == ast.GroupNonCapture || e.Type == ast.GroupCapture {
			return hasOnlyOptionalContent(e.Expr)
		}
		return false

	case *ast.Concat:
		for _, sub := range e.Exprs {
			if !hasOnlyOptionalContent(sub) {
				return false
			}
		}
		return true

	case *ast.Alternation:
		// If any alternative is optional, the whole thing is optional
		for _, alt := range e.Alternatives {
			if hasOnlyOptionalContent(alt) {
				return true
			}
		}
		return false

	default:
		return false
	}
}

// canMatchEmpty checks if an expression can match an empty string.
func canMatchEmpty(expr ast.Expr) bool {
	switch e := expr.(type) {
	case *ast.EmptyExpr:
		return true

	case *ast.Literal:
		return len(e.Value) == 0

	case *ast.Quantifier:
		return e.Min == 0

	case *ast.Group:
		return canMatchEmpty(e.Expr)

	case *ast.Concat:
		for _, sub := range e.Exprs {
			if !canMatchEmpty(sub) {
				return false
			}
		}
		return true

	case *ast.Alternation:
		for _, alt := range e.Alternatives {
			if canMatchEmpty(alt) {
				return true
			}
		}
		return false

	case *ast.Anchor:
		// Anchors match empty string
		return true

	case *ast.Assertion:
		// Assertions match empty string
		return true

	default:
		return false
	}
}

// calculateComplexity estimates the complexity of a pattern for ReDoS detection.
func calculateComplexity(expr ast.Expr) int {
	switch e := expr.(type) {
	case *ast.Literal:
		return 1

	case *ast.Dot:
		return 1

	case *ast.CharClass:
		return 2

	case *ast.ShorthandClass:
		return 2

	case *ast.Quantifier:
		complexity := calculateComplexity(e.Expr)

		// Nested quantifiers multiply complexity
		if _, ok := e.Expr.(*ast.Quantifier); ok {
			complexity *= 100 // High penalty for nested quantifiers
		}

		// Lazy quantifiers are more complex
		if !e.Greedy {
			complexity *= 2
		}

		// Unbounded quantifiers increase complexity
		if e.Max == -1 {
			complexity *= 3
		}

		return complexity

	case *ast.Group:
		complexity := calculateComplexity(e.Expr)

		// Backreferences increase complexity significantly
		if countBackrefs(e.Expr) > 0 {
			complexity *= 10
		}

		return complexity

	case *ast.Concat:
		total := 0
		for _, sub := range e.Exprs {
			total += calculateComplexity(sub)
		}
		return total

	case *ast.Alternation:
		total := 0
		for _, alt := range e.Alternatives {
			total += calculateComplexity(alt)
		}
		// Alternations multiply complexity
		return total * len(e.Alternatives)

	case *ast.Assertion:
		return calculateComplexity(e.Expr) * 2

	case *ast.Backreference:
		return 20 // Backreferences are expensive

	case *ast.Subroutine:
		return 50 // Recursion is very expensive

	case *ast.Conditional:
		complexity := calculateComplexity(e.TrueExpr)
		if e.FalseExpr != nil {
			complexity += calculateComplexity(e.FalseExpr)
		}
		return complexity * 2

	default:
		return 1
	}
}

// validateAssertionFixedLength validates that lookbehind assertions have fixed length.
// This is a simplified check - the compiler will do more thorough validation.
func validateAssertionFixedLength(expr ast.Expr) (int, bool) {
	switch e := expr.(type) {
	case *ast.Literal:
		return len(e.Value), true

	case *ast.Dot:
		return 1, true

	case *ast.CharClass, *ast.ShorthandClass:
		return 1, true

	case *ast.Quantifier:
		// Only fixed counts are allowed
		if e.Min != e.Max {
			return 0, false
		}
		len, ok := validateAssertionFixedLength(e.Expr)
		if !ok {
			return 0, false
		}
		return len * e.Min, true

	case *ast.Group:
		return validateAssertionFixedLength(e.Expr)

	case *ast.Concat:
		total := 0
		for _, sub := range e.Exprs {
			len, ok := validateAssertionFixedLength(sub)
			if !ok {
				return 0, false
			}
			total += len
		}
		return total, true

	case *ast.Alternation:
		// All alternatives must have the same length
		if len(e.Alternatives) == 0 {
			return 0, true
		}

		firstLen, ok := validateAssertionFixedLength(e.Alternatives[0])
		if !ok {
			return 0, false
		}

		for i := 1; i < len(e.Alternatives); i++ {
			altLen, ok := validateAssertionFixedLength(e.Alternatives[i])
			if !ok || altLen != firstLen {
				return 0, false
			}
		}

		return firstLen, true

	case *ast.Anchor:
		return 0, true

	case *ast.Assertion:
		// Nested assertions are allowed but don't consume characters
		return 0, true

	default:
		// Backreferences, recursion, etc. are not allowed in lookbehind
		return 0, false
	}
}

// optimizeAST performs simple AST optimizations.
func optimizeAST(expr ast.Expr) ast.Expr {
	switch e := expr.(type) {
	case *ast.Quantifier:
		// Optimize nested quantifiers
		e.Expr = optimizeAST(e.Expr)
		return optimizeQuantifier(e)

	case *ast.Group:
		e.Expr = optimizeAST(e.Expr)
		return e

	case *ast.Concat:
		// Flatten nested concatenations
		newExprs := []ast.Expr{}
		for _, sub := range e.Exprs {
			optimized := optimizeAST(sub)
			if concat, ok := optimized.(*ast.Concat); ok {
				// Flatten
				newExprs = append(newExprs, concat.Exprs...)
			} else {
				newExprs = append(newExprs, optimized)
			}
		}
		e.Exprs = newExprs

		// Remove empty expressions
		filtered := []ast.Expr{}
		for _, sub := range e.Exprs {
			if _, ok := sub.(*ast.EmptyExpr); !ok {
				filtered = append(filtered, sub)
			}
		}
		e.Exprs = filtered

		if len(e.Exprs) == 0 {
			return &ast.EmptyExpr{BaseNode: e.BaseNode}
		}
		if len(e.Exprs) == 1 {
			return e.Exprs[0]
		}

		return e

	case *ast.Alternation:
		// Optimize alternatives
		for i := range e.Alternatives {
			e.Alternatives[i] = optimizeAST(e.Alternatives[i])
		}

		// Remove duplicate alternatives
		// (This is a simple version - full implementation would be more sophisticated)

		return e

	default:
		return expr
	}
}
