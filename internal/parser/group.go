package parser

import (
	"strings"

	"github.com/dshills/rxp/internal/ast"
	"github.com/dshills/rxp/internal/lexer"
)

// parseGroup parses various group constructs.
func (p *pcreParser) parseGroup() (ast.Expr, error) {
	pos := p.current.Position

	switch p.current.Type {
	case lexer.TokenLParen:
		// Simple capture group (...)
		return p.parseCaptureGroup(pos)

	case lexer.TokenGroupNonCapture:
		// Non-capturing group (?:...)
		return p.parseNonCaptureGroup(pos)

	case lexer.TokenGroupAtomic:
		// Atomic group (?>...)
		return p.parseAtomicGroup(pos)

	case lexer.TokenGroupNamedStart:
		// Named capture group (?<name>...) or (?'name'...)
		return p.parseNamedGroup(pos)

	case lexer.TokenGroupLookahead:
		// Positive lookahead (?=...)
		return p.parseLookahead(pos, false)

	case lexer.TokenGroupNegLookahead:
		// Negative lookahead (?!...)
		return p.parseLookahead(pos, true)

	case lexer.TokenGroupLookbehind:
		// Positive lookbehind (?<=...)
		return p.parseLookbehind(pos, false)

	case lexer.TokenGroupNegLookbehind:
		// Negative lookbehind (?<!...)
		return p.parseLookbehind(pos, true)

	case lexer.TokenGroupConditional:
		// Conditional pattern (?(condition)yes|no)
		return p.parseConditional(pos)

	case lexer.TokenGroupBranchReset:
		// Branch reset (?|...)
		return p.parseBranchReset(pos)

	case lexer.TokenGroupModifier:
		// Modifier group (?i:...) or (?i)
		return p.parseModifier(pos)

	default:
		return nil, p.errorf("unexpected group token: %s", p.current.Type)
	}
}

// parseCaptureGroup parses a capture group (...).
func (p *pcreParser) parseCaptureGroup(pos int) (ast.Expr, error) {
	if err := p.expect(lexer.TokenLParen); err != nil {
		return nil, err
	}

	// Register the group
	groupNum := p.tracker.RegisterGroup()

	// Parse the expression inside the group
	expr, err := p.parseAlternation()
	if err != nil {
		return nil, err
	}

	// Expect closing )
	if err := p.expect(lexer.TokenRParen); err != nil {
		return nil, err
	}

	return &ast.Group{
		BaseNode: ast.BaseNode{Pos: pos},
		Type:     ast.GroupCapture,
		Expr:     expr,
		Number:   groupNum,
	}, nil
}

// parseNonCaptureGroup parses a non-capturing group (?:...).
func (p *pcreParser) parseNonCaptureGroup(pos int) (ast.Expr, error) {
	if err := p.expect(lexer.TokenGroupNonCapture); err != nil {
		return nil, err
	}

	// Parse the expression inside the group
	expr, err := p.parseAlternation()
	if err != nil {
		return nil, err
	}

	// Expect closing )
	if err := p.expect(lexer.TokenRParen); err != nil {
		return nil, err
	}

	return &ast.Group{
		BaseNode: ast.BaseNode{Pos: pos},
		Type:     ast.GroupNonCapture,
		Expr:     expr,
	}, nil
}

// parseAtomicGroup parses an atomic group (?>...).
func (p *pcreParser) parseAtomicGroup(pos int) (ast.Expr, error) {
	if err := p.expect(lexer.TokenGroupAtomic); err != nil {
		return nil, err
	}

	// Parse the expression inside the group
	expr, err := p.parseAlternation()
	if err != nil {
		return nil, err
	}

	// Expect closing )
	if err := p.expect(lexer.TokenRParen); err != nil {
		return nil, err
	}

	return &ast.Group{
		BaseNode: ast.BaseNode{Pos: pos},
		Type:     ast.GroupAtomic,
		Expr:     expr,
	}, nil
}

// parseNamedGroup parses a named capture group (?<name>...) or (?'name'...).
func (p *pcreParser) parseNamedGroup(pos int) (ast.Expr, error) {
	if err := p.expect(lexer.TokenGroupNamedStart); err != nil {
		return nil, err
	}

	// Determine delimiter from token value
	delimiter := p.current.Value
	var closingDelim byte
	if strings.Contains(delimiter, "<") {
		closingDelim = '>'
	} else if strings.Contains(delimiter, "'") {
		closingDelim = '\''
	} else {
		closingDelim = '>'
	}

	// Parse group name
	if p.current.Type != lexer.TokenLiteral {
		return nil, p.error("expected group name")
	}
	name := p.current.Value
	if err := p.advance(); err != nil {
		return nil, err
	}

	// Expect closing delimiter
	if p.current.Type == lexer.TokenGT || p.current.Value == string(closingDelim) {
		if err := p.advance(); err != nil {
			return nil, err
		}
	} else {
		return nil, p.errorf("expected %c to close named group", closingDelim)
	}

	// Register the named group
	groupNum, err := p.tracker.RegisterNamedGroup(name)
	if err != nil {
		return nil, err
	}

	// Parse the expression inside the group
	expr, err := p.parseAlternation()
	if err != nil {
		return nil, err
	}

	// Expect closing )
	if err := p.expect(lexer.TokenRParen); err != nil {
		return nil, err
	}

	return &ast.Group{
		BaseNode: ast.BaseNode{Pos: pos},
		Type:     ast.GroupNamed,
		Expr:     expr,
		Number:   groupNum,
		Name:     name,
	}, nil
}

// parseLookahead parses lookahead assertions (?=...) or (?!...).
func (p *pcreParser) parseLookahead(pos int, negative bool) (ast.Expr, error) {
	if negative {
		if err := p.expect(lexer.TokenGroupNegLookahead); err != nil {
			return nil, err
		}
	} else {
		if err := p.expect(lexer.TokenGroupLookahead); err != nil {
			return nil, err
		}
	}

	// Parse the expression inside the assertion
	expr, err := p.parseAlternation()
	if err != nil {
		return nil, err
	}

	// Expect closing )
	if err := p.expect(lexer.TokenRParen); err != nil {
		return nil, err
	}

	assertType := ast.AssertLookahead
	if negative {
		assertType = ast.AssertNegativeLookahead
	}

	return &ast.Assertion{
		BaseNode: ast.BaseNode{Pos: pos},
		Type:     assertType,
		Expr:     expr,
	}, nil
}

// parseLookbehind parses lookbehind assertions (?<=...) or (?<!...).
func (p *pcreParser) parseLookbehind(pos int, negative bool) (ast.Expr, error) {
	if negative {
		if err := p.expect(lexer.TokenGroupNegLookbehind); err != nil {
			return nil, err
		}
	} else {
		if err := p.expect(lexer.TokenGroupLookbehind); err != nil {
			return nil, err
		}
	}

	// Parse the expression inside the assertion
	expr, err := p.parseAlternation()
	if err != nil {
		return nil, err
	}

	// Expect closing )
	if err := p.expect(lexer.TokenRParen); err != nil {
		return nil, err
	}

	// Note: Fixed-length validation will be done in the compiler phase
	assertType := ast.AssertLookbehind
	if negative {
		assertType = ast.AssertNegativeLookbehind
	}

	return &ast.Assertion{
		BaseNode: ast.BaseNode{Pos: pos},
		Type:     assertType,
		Expr:     expr,
	}, nil
}

// parseConditional parses conditional patterns (?(condition)yes|no).
func (p *pcreParser) parseConditional(pos int) (ast.Expr, error) {
	if err := p.expect(lexer.TokenGroupConditional); err != nil {
		return nil, err
	}

	// Parse condition
	condition, err := p.parseCondition()
	if err != nil {
		return nil, err
	}

	// Expect )
	if err := p.expect(lexer.TokenRParen); err != nil {
		return nil, err
	}

	// Parse true branch
	trueExpr, err := p.parseConcat()
	if err != nil {
		return nil, err
	}

	// Check for false branch (|)
	var falseExpr ast.Expr
	if p.current.Type == lexer.TokenPipe {
		if err := p.advance(); err != nil {
			return nil, err
		}

		falseExpr, err = p.parseConcat()
		if err != nil {
			return nil, err
		}
	}

	// Expect closing )
	if err := p.expect(lexer.TokenRParen); err != nil {
		return nil, err
	}

	return &ast.Conditional{
		BaseNode:  ast.BaseNode{Pos: pos},
		Condition: condition,
		TrueExpr:  trueExpr,
		FalseExpr: falseExpr,
	}, nil
}

// parseCondition parses the condition in a conditional pattern.
func (p *pcreParser) parseCondition() (ast.Condition, error) {
	// Check for DEFINE
	if p.current.Type == lexer.TokenLiteral && strings.ToUpper(p.current.Value) == "DEFINE" {
		if err := p.advance(); err != nil {
			return nil, err
		}
		return &ast.DefineCondition{}, nil
	}

	// Check for group reference by number or name
	if p.current.Type == lexer.TokenLiteral {
		// Try to parse as number
		name := p.current.Value
		if err := p.advance(); err != nil {
			return nil, err
		}

		// Check if it's a number or a name
		// Simple heuristic: if it starts with digit, it's a number
		if len(name) > 0 && name[0] >= '0' && name[0] <= '9' {
			// Parse as group number
			num := 0
			for _, ch := range name {
				if ch < '0' || ch > '9' {
					return nil, p.error("invalid group number in condition")
				}
				num = num*10 + int(ch-'0')
			}
			return &ast.GroupCondition{Number: num}, nil
		}

		// Parse as group name
		return &ast.GroupCondition{Name: name}, nil
	}

	// Check for assertion condition
	if p.current.Type == lexer.TokenGroupLookahead || p.current.Type == lexer.TokenGroupNegLookahead ||
		p.current.Type == lexer.TokenGroupLookbehind || p.current.Type == lexer.TokenGroupNegLookbehind {
		assertion, err := p.parseGroup()
		if err != nil {
			return nil, err
		}

		if assert, ok := assertion.(*ast.Assertion); ok {
			return &ast.AssertionCondition{Assertion: assert}, nil
		}

		return nil, p.error("invalid assertion in condition")
	}

	return nil, p.error("invalid condition syntax")
}

// parseBranchReset parses a branch reset group (?|...).
func (p *pcreParser) parseBranchReset(pos int) (ast.Expr, error) {
	if err := p.expect(lexer.TokenGroupBranchReset); err != nil {
		return nil, err
	}

	// Push branch reset context
	p.tracker.PushBranchReset()
	defer p.tracker.PopBranchReset()

	// Parse alternation with branch reset semantics
	alternatives := []ast.Expr{}

	// Parse first alternative
	alt, err := p.parseConcat()
	if err != nil {
		return nil, err
	}
	alternatives = append(alternatives, alt)

	// Parse additional alternatives
	for p.current.Type == lexer.TokenPipe {
		if err := p.advance(); err != nil {
			return nil, err
		}

		// Reset group numbering for this alternative
		p.tracker.ResetAlternative()

		alt, err := p.parseConcat()
		if err != nil {
			return nil, err
		}
		alternatives = append(alternatives, alt)
	}

	// Expect closing )
	if err := p.expect(lexer.TokenRParen); err != nil {
		return nil, err
	}

	// Create alternation inside branch reset
	var expr ast.Expr
	if len(alternatives) == 1 {
		expr = alternatives[0]
	} else {
		expr = &ast.Alternation{
			BaseNode:     ast.BaseNode{Pos: pos},
			Alternatives: alternatives,
		}
	}

	return &ast.BranchReset{
		BaseNode: ast.BaseNode{Pos: pos},
		Expr:     expr,
	}, nil
}

// parseModifier parses modifier groups (?i:...) or (?i).
func (p *pcreParser) parseModifier(pos int) (ast.Expr, error) {
	if err := p.expect(lexer.TokenGroupModifier); err != nil {
		return nil, err
	}

	modStr := p.current.Value

	// Parse modifier flags
	add, remove := parseModifierFlags(modStr)

	// Check if this is a scoped modifier (?i:...) or global (?i)
	if p.current.Type == lexer.TokenColon {
		// Scoped modifier
		if err := p.advance(); err != nil {
			return nil, err
		}

		// Apply modifiers temporarily
		oldOpts := p.options
		applyModifiers(&p.options, add, remove)

		// Parse expression with new modifiers
		expr, err := p.parseAlternation()
		if err != nil {
			return nil, err
		}

		// Restore original options
		p.options = oldOpts

		// Expect closing )
		if err := p.expect(lexer.TokenRParen); err != nil {
			return nil, err
		}

		return &ast.Modifier{
			BaseNode: ast.BaseNode{Pos: pos},
			Add:      add,
			Remove:   remove,
			Expr:     expr,
		}, nil
	}

	// Global modifier - applies to rest of pattern
	applyModifiers(&p.options, add, remove)

	// Expect closing ) immediately
	if err := p.expect(lexer.TokenRParen); err != nil {
		return nil, err
	}

	return &ast.Modifier{
		BaseNode: ast.BaseNode{Pos: pos},
		Add:      add,
		Remove:   remove,
		Expr:     nil, // nil means global
	}, nil
}

// parseModifierFlags parses modifier string like "i-m" into add and remove flags.
func parseModifierFlags(modStr string) (add, remove ast.ModifierFlags) {
	removing := false

	for _, ch := range modStr {
		if ch == '-' {
			removing = true
			continue
		}

		flags := &add
		if removing {
			flags = &remove
		}

		switch ch {
		case 'i':
			flags.CaseInsensitive = true
		case 'm':
			flags.Multiline = true
		case 's':
			flags.DotAll = true
		case 'x':
			flags.Extended = true
		case 'J':
			flags.DupNames = true
		case 'U':
			flags.Ungreedy = true
		}
	}

	return add, remove
}

// applyModifiers applies modifier flags to options.
func applyModifiers(opts *Options, add, remove ast.ModifierFlags) {
	if add.CaseInsensitive {
		opts.CaseInsensitive = true
	}
	if remove.CaseInsensitive {
		opts.CaseInsensitive = false
	}

	if add.Multiline {
		opts.Multiline = true
	}
	if remove.Multiline {
		opts.Multiline = false
	}

	if add.DotAll {
		opts.DotAll = true
	}
	if remove.DotAll {
		opts.DotAll = false
	}

	if add.Extended {
		opts.Extended = true
	}
	if remove.Extended {
		opts.Extended = false
	}

	if add.DupNames {
		opts.DupNames = true
	}
	if remove.DupNames {
		opts.DupNames = false
	}

	if add.Ungreedy {
		opts.Ungreedy = true
	}
	if remove.Ungreedy {
		opts.Ungreedy = false
	}
}
