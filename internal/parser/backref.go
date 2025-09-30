package parser

import (
	"strconv"
	"strings"

	"github.com/dshills/rxp/internal/ast"
	"github.com/dshills/rxp/internal/lexer"
)

// parseBackref parses backreferences to capture groups.
func (p *pcreParser) parseBackref() (ast.Expr, error) {
	pos := p.current.Position

	switch p.current.Type {
	case lexer.TokenBackref:
		// Numeric backreference: \1, \2, \g1, \g{1}
		return p.parseNumericBackref(pos)

	case lexer.TokenNamedBackref:
		// Named backreference: \k<name>, \k'name', \g{name}, (?P=name)
		return p.parseNamedBackref(pos)

	default:
		return nil, p.errorf("expected backreference token, got %s", p.current.Type)
	}
}

// parseNumericBackref parses numeric backreferences.
func (p *pcreParser) parseNumericBackref(pos int) (ast.Expr, error) {
	if err := p.expect(lexer.TokenBackref); err != nil {
		return nil, err
	}

	// Parse the group number from token value
	numStr := p.current.Value

	// Handle \g{1} format
	numStr = strings.TrimPrefix(numStr, "g")
	numStr = strings.TrimPrefix(numStr, "{")
	numStr = strings.TrimSuffix(numStr, "}")

	num, err := strconv.Atoi(numStr)
	if err != nil {
		return nil, p.errorf("invalid backreference number: %s", numStr)
	}

	// Validate that the group exists or is a forward reference
	// In PCRE2, forward references are allowed, so we just record it
	// The compiler will validate later
	if num < 1 {
		return nil, p.error("backreference number must be at least 1")
	}

	return &ast.Backreference{
		BaseNode: ast.BaseNode{Pos: pos},
		Number:   num,
	}, nil
}

// parseNamedBackref parses named backreferences.
func (p *pcreParser) parseNamedBackref(pos int) (ast.Expr, error) {
	if err := p.expect(lexer.TokenNamedBackref); err != nil {
		return nil, err
	}

	// Extract name from token value
	name := p.current.Value

	// Handle different syntaxes: \k<name>, \k'name', \g{name}, (?P=name)
	name = strings.TrimPrefix(name, "k")
	name = strings.TrimPrefix(name, "g")
	name = strings.TrimPrefix(name, "<")
	name = strings.TrimPrefix(name, "'")
	name = strings.TrimPrefix(name, "{")
	name = strings.TrimSuffix(name, ">")
	name = strings.TrimSuffix(name, "'")
	name = strings.TrimSuffix(name, "}")

	if name == "" {
		return nil, p.error("empty backreference name")
	}

	// Check if the named group exists (or will exist - forward refs are allowed)
	groupNum := p.tracker.GetGroupNumber(name)
	// Note: groupNum will be -1 if not found, which we allow for forward references
	// The compiler will validate this later

	return &ast.Backreference{
		BaseNode: ast.BaseNode{Pos: pos},
		Number:   groupNum, // May be -1 for forward reference
		Name:     name,
	}, nil
}

// parseSubroutine parses subroutine calls and recursion.
func (p *pcreParser) parseSubroutine() (ast.Expr, error) {
	pos := p.current.Position

	if p.current.Type == lexer.TokenRecurse {
		// (?R) - recurse entire pattern
		if err := p.advance(); err != nil {
			return nil, err
		}

		return &ast.Subroutine{
			BaseNode: ast.BaseNode{Pos: pos},
			Number:   -1, // -1 indicates recurse entire pattern
		}, nil
	}

	if p.current.Type == lexer.TokenSubroutine {
		value := p.current.Value
		if err := p.advance(); err != nil {
			return nil, err
		}

		// Check if it's a numeric or named subroutine
		// Try to parse as number first
		if num, err := strconv.Atoi(value); err == nil {
			// Numeric subroutine: (?1), (?2)
			if num < 1 {
				return nil, p.error("subroutine number must be at least 1")
			}

			return &ast.Subroutine{
				BaseNode: ast.BaseNode{Pos: pos},
				Number:   num,
			}, nil
		}

		// Named subroutine: (?&name), (?P>name)
		name := value
		// Clean up the name
		name = strings.TrimPrefix(name, "&")
		name = strings.TrimPrefix(name, "P>")

		if name == "" {
			return nil, p.error("empty subroutine name")
		}

		return &ast.Subroutine{
			BaseNode: ast.BaseNode{Pos: pos},
			Number:   0, // 0 indicates named subroutine
			Name:     name,
		}, nil
	}

	return nil, p.errorf("expected subroutine or recursion token, got %s", p.current.Type)
}

// validateBackreference checks if a backreference is valid.
// This is called during parsing for immediate validation, but forward
// references require a second pass.
func (p *pcreParser) validateBackreference(backref *ast.Backreference) error {
	if backref.Number > 0 {
		// Numeric backreference
		if backref.Number >= p.tracker.GroupCount() {
			// This might be a forward reference, which is allowed
			// We'll validate in a second pass
			return nil
		}
	} else if backref.Name != "" {
		// Named backreference
		if p.tracker.GetGroupNumber(backref.Name) < 0 {
			// Group doesn't exist yet - might be forward reference
			return nil
		}
	}

	return nil
}

// validateSubroutine checks if a subroutine call is valid.
func (p *pcreParser) validateSubroutine(sub *ast.Subroutine) error {
	if sub.Number == -1 {
		// Recursion - always valid
		return nil
	}

	if sub.Number > 0 {
		// Numeric subroutine
		if sub.Number >= p.tracker.GroupCount() {
			return p.errorf("subroutine references non-existent group %d", sub.Number)
		}
	} else if sub.Name != "" {
		// Named subroutine
		if p.tracker.GetGroupNumber(sub.Name) < 0 {
			return p.errorf("subroutine references non-existent group %q", sub.Name)
		}
	}

	return nil
}

// isValidBackrefContext checks if we're in a valid context for a backreference.
// Backreferences are not allowed in some contexts like lookbehind assertions.
func isValidBackrefContext(expr ast.Expr) bool {
	// This would be used during AST traversal to validate context
	// For now, we accept all contexts and let the compiler validate
	return true
}

// resolveBackreferences performs a second pass to resolve forward backreferences.
func resolveBackreferences(expr ast.Expr, tracker GroupTracker) []error {
	errors := []error{}

	// Traverse the AST and check all backreferences
	var visit func(ast.Expr)
	visit = func(e ast.Expr) {
		switch n := e.(type) {
		case *ast.Backreference:
			if n.Name != "" {
				// Named backreference
				num := tracker.GetGroupNumber(n.Name)
				if num < 0 {
					errors = append(errors, &ParseError{
						Offset:  n.Position(),
						Message: "backreference to non-existent group: " + n.Name,
					})
				} else {
					n.Number = num
				}
			} else if n.Number > 0 {
				// Numeric backreference
				if n.Number >= tracker.GroupCount() {
					errors = append(errors, &ParseError{
						Offset:  n.Position(),
						Message: "backreference to non-existent group number",
					})
				}
			}

		case *ast.Subroutine:
			if n.Name != "" {
				// Named subroutine
				num := tracker.GetGroupNumber(n.Name)
				if num < 0 {
					errors = append(errors, &ParseError{
						Offset:  n.Position(),
						Message: "subroutine call to non-existent group: " + n.Name,
					})
				}
			} else if n.Number > 0 {
				if n.Number >= tracker.GroupCount() {
					errors = append(errors, &ParseError{
						Offset:  n.Position(),
						Message: "subroutine call to non-existent group number",
					})
				}
			}

		case *ast.Group:
			visit(n.Expr)

		case *ast.Quantifier:
			visit(n.Expr)

		case *ast.Concat:
			for _, sub := range n.Exprs {
				visit(sub)
			}

		case *ast.Alternation:
			for _, alt := range n.Alternatives {
				visit(alt)
			}

		case *ast.Assertion:
			visit(n.Expr)

		case *ast.Conditional:
			visit(n.TrueExpr)
			if n.FalseExpr != nil {
				visit(n.FalseExpr)
			}

		case *ast.BranchReset:
			visit(n.Expr)

		case *ast.Modifier:
			if n.Expr != nil {
				visit(n.Expr)
			}
		}
	}

	visit(expr)
	return errors
}

// Helper functions for backreference analysis

// countBackrefs counts the number of backreferences in an expression.
func countBackrefs(expr ast.Expr) int {
	count := 0

	var visit func(ast.Expr)
	visit = func(e ast.Expr) {
		switch n := e.(type) {
		case *ast.Backreference:
			count++

		case *ast.Group:
			visit(n.Expr)

		case *ast.Quantifier:
			visit(n.Expr)

		case *ast.Concat:
			for _, sub := range n.Exprs {
				visit(sub)
			}

		case *ast.Alternation:
			for _, alt := range n.Alternatives {
				visit(alt)
			}

		case *ast.Assertion:
			visit(n.Expr)

		case *ast.Conditional:
			visit(n.TrueExpr)
			if n.FalseExpr != nil {
				visit(n.FalseExpr)
			}
		}
	}

	visit(expr)
	return count
}

// hasRecursion checks if an expression contains recursion or subroutine calls.
func hasRecursion(expr ast.Expr) bool {
	found := false

	var visit func(ast.Expr)
	visit = func(e ast.Expr) {
		if found {
			return
		}

		switch n := e.(type) {
		case *ast.Subroutine:
			found = true

		case *ast.Group:
			visit(n.Expr)

		case *ast.Quantifier:
			visit(n.Expr)

		case *ast.Concat:
			for _, sub := range n.Exprs {
				visit(sub)
			}

		case *ast.Alternation:
			for _, alt := range n.Alternatives {
				visit(alt)
			}

		case *ast.Assertion:
			visit(n.Expr)

		case *ast.Conditional:
			visit(n.TrueExpr)
			if n.FalseExpr != nil {
				visit(n.FalseExpr)
			}
		}
	}

	visit(expr)
	return found
}
