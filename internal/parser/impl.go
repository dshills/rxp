package parser

import (
	"fmt"

	"github.com/dshills/rxp/internal/ast"
	"github.com/dshills/rxp/internal/lexer"
)

// pcreParser implements the Parser interface using recursive descent parsing.
type pcreParser struct {
	lex     *lexer.Lexer
	current lexer.Token
	tracker GroupTracker
	options Options
	pattern string
}

// New creates a new PCRE2 parser.
func New() Parser {
	return &pcreParser{}
}

// Parse parses a pattern string into an AST.
func (p *pcreParser) Parse(pattern string, options Options) (ast.Expr, error) {
	return p.ParseBytes([]byte(pattern), options)
}

// ParseBytes parses a pattern from a byte slice.
func (p *pcreParser) ParseBytes(pattern []byte, options Options) (ast.Expr, error) {
	p.pattern = string(pattern)
	p.options = options
	p.lex = lexer.New(p.pattern)
	p.lex.SetExtended(options.Extended)
	p.tracker = newGroupTracker(options.DupNames)

	// Get first token
	var err error
	p.current, err = p.lex.Next()
	if err != nil {
		return nil, err
	}

	// Parse the pattern
	expr, err := p.parseAlternation()
	if err != nil {
		return nil, err
	}

	// Ensure we consumed everything
	if p.current.Type != lexer.TokenEOF {
		return nil, p.error("unexpected token at end of pattern")
	}

	return expr, nil
}

// advance moves to the next token.
func (p *pcreParser) advance() error {
	var err error
	p.current, err = p.lex.Next()
	return err
}

// peek looks at the next token without consuming it.
func (p *pcreParser) peek() (lexer.Token, error) {
	return p.lex.Peek()
}

// expect checks that the current token is of the expected type and advances.
func (p *pcreParser) expect(tt lexer.TokenType) error {
	if p.current.Type != tt {
		return p.errorf("expected %s, got %s", tt, p.current.Type)
	}
	return p.advance()
}

// error creates a parse error at the current position.
func (p *pcreParser) error(msg string) error {
	return &ParseError{
		Pattern: p.pattern,
		Offset:  p.current.Position,
		Message: msg,
	}
}

// errorf creates a formatted parse error.
func (p *pcreParser) errorf(format string, args ...interface{}) error {
	return &ParseError{
		Pattern: p.pattern,
		Offset:  p.current.Position,
		Message: fmt.Sprintf(format, args...),
	}
}

// parseAlternation parses alternation (a|b|c).
// This is the lowest precedence operator.
func (p *pcreParser) parseAlternation() (ast.Expr, error) {
	alternatives := []ast.Expr{}
	pos := p.current.Position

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

		// Handle branch reset for ResetAlternative
		if p.tracker != nil {
			// Parser will call ResetAlternative in parseGroup for branch reset
		}

		alt, err := p.parseConcat()
		if err != nil {
			return nil, err
		}
		alternatives = append(alternatives, alt)
	}

	// If only one alternative, return it directly
	if len(alternatives) == 1 {
		return alternatives[0], nil
	}

	return &ast.Alternation{
		BaseNode:     ast.BaseNode{Pos: pos},
		Alternatives: alternatives,
	}, nil
}

// parseConcat parses concatenation of expressions.
func (p *pcreParser) parseConcat() (ast.Expr, error) {
	exprs := []ast.Expr{}
	pos := p.current.Position

	for {
		// Check for end of concatenation
		if p.current.Type == lexer.TokenEOF ||
			p.current.Type == lexer.TokenPipe ||
			p.current.Type == lexer.TokenRParen {
			break
		}

		expr, err := p.parseQuantified()
		if err != nil {
			return nil, err
		}

		if expr != nil {
			exprs = append(exprs, expr)
		}
	}

	// If no expressions, return empty
	if len(exprs) == 0 {
		return &ast.EmptyExpr{BaseNode: ast.BaseNode{Pos: pos}}, nil
	}

	// If only one expression, return it directly
	if len(exprs) == 1 {
		return exprs[0], nil
	}

	return &ast.Concat{
		BaseNode: ast.BaseNode{Pos: pos},
		Exprs:    exprs,
	}, nil
}

// parseQuantified parses an expression with optional quantifier.
func (p *pcreParser) parseQuantified() (ast.Expr, error) {
	// Parse the base expression
	expr, err := p.parseAtom()
	if err != nil {
		return nil, err
	}

	if expr == nil {
		return nil, nil
	}

	// Check for quantifier
	if p.isQuantifier(p.current.Type) {
		return p.parseQuantifier(expr)
	}

	return expr, nil
}

// parseAtom parses an atomic expression (literal, group, class, etc.).
func (p *pcreParser) parseAtom() (ast.Expr, error) {
	pos := p.current.Position

	switch p.current.Type {
	case lexer.TokenLiteral:
		return p.parseLiteral()

	case lexer.TokenDot:
		if err := p.advance(); err != nil {
			return nil, err
		}
		return &ast.Dot{BaseNode: ast.BaseNode{Pos: pos}}, nil

	case lexer.TokenLBracket:
		return p.parseCharClass()

	case lexer.TokenLParen, lexer.TokenGroupNonCapture, lexer.TokenGroupAtomic,
		lexer.TokenGroupNamedStart, lexer.TokenGroupLookahead, lexer.TokenGroupNegLookahead,
		lexer.TokenGroupLookbehind, lexer.TokenGroupNegLookbehind, lexer.TokenGroupConditional,
		lexer.TokenGroupBranchReset, lexer.TokenGroupModifier:
		return p.parseGroup()

	case lexer.TokenCaret:
		if err := p.advance(); err != nil {
			return nil, err
		}
		return &ast.Anchor{
			BaseNode: ast.BaseNode{Pos: pos},
			Type:     ast.AnchorStartLine,
		}, nil

	case lexer.TokenDollar:
		if err := p.advance(); err != nil {
			return nil, err
		}
		return &ast.Anchor{
			BaseNode: ast.BaseNode{Pos: pos},
			Type:     ast.AnchorEndLine,
		}, nil

	case lexer.TokenAnchorStartText:
		if err := p.advance(); err != nil {
			return nil, err
		}
		return &ast.Anchor{
			BaseNode: ast.BaseNode{Pos: pos},
			Type:     ast.AnchorStartText,
		}, nil

	case lexer.TokenAnchorEndText:
		if err := p.advance(); err != nil {
			return nil, err
		}
		return &ast.Anchor{
			BaseNode: ast.BaseNode{Pos: pos},
			Type:     ast.AnchorEndText,
		}, nil

	case lexer.TokenAnchorEndTextOpt:
		if err := p.advance(); err != nil {
			return nil, err
		}
		return &ast.Anchor{
			BaseNode: ast.BaseNode{Pos: pos},
			Type:     ast.AnchorEndTextOpt,
		}, nil

	case lexer.TokenAnchorWordBound:
		if err := p.advance(); err != nil {
			return nil, err
		}
		return &ast.Anchor{
			BaseNode: ast.BaseNode{Pos: pos},
			Type:     ast.AnchorWordBound,
		}, nil

	case lexer.TokenAnchorNonWordBound:
		if err := p.advance(); err != nil {
			return nil, err
		}
		return &ast.Anchor{
			BaseNode: ast.BaseNode{Pos: pos},
			Type:     ast.AnchorNonWordBound,
		}, nil

	case lexer.TokenAnchorStartMatch:
		if err := p.advance(); err != nil {
			return nil, err
		}
		return &ast.Anchor{
			BaseNode: ast.BaseNode{Pos: pos},
			Type:     ast.AnchorStartMatch,
		}, nil

	case lexer.TokenEscapeDigit, lexer.TokenEscapeNonDigit, lexer.TokenEscapeWord,
		lexer.TokenEscapeNonWord, lexer.TokenEscapeSpace, lexer.TokenEscapeNonSpace,
		lexer.TokenEscapeHSpace, lexer.TokenEscapeNonHSpace, lexer.TokenEscapeVSpace,
		lexer.TokenEscapeNonVSpace, lexer.TokenEscapeNonNewline:
		return p.parseShorthand()

	case lexer.TokenEscapeNewlineSeq:
		if err := p.advance(); err != nil {
			return nil, err
		}
		return &ast.NewlineSeq{BaseNode: ast.BaseNode{Pos: pos}}, nil

	case lexer.TokenBackref, lexer.TokenNamedBackref:
		return p.parseBackref()

	case lexer.TokenSubroutine, lexer.TokenRecurse:
		return p.parseSubroutine()

	case lexer.TokenVerbAccept, lexer.TokenVerbFail, lexer.TokenVerbCommit,
		lexer.TokenVerbPrune, lexer.TokenVerbSkip, lexer.TokenVerbThen, lexer.TokenVerbMark:
		return p.parseBacktrackControl()

	case lexer.TokenGroupComment:
		// Comments are skipped
		if err := p.advance(); err != nil {
			return nil, err
		}
		return nil, nil

	default:
		// Not an atom, return nil to indicate no match
		return nil, nil
	}
}

// isQuantifier checks if a token type is a quantifier.
func (p *pcreParser) isQuantifier(tt lexer.TokenType) bool {
	return tt == lexer.TokenStar || tt == lexer.TokenPlus ||
		tt == lexer.TokenQuestion || tt == lexer.TokenLBrace
}

// parseLiteral parses a literal character.
func (p *pcreParser) parseLiteral() (ast.Expr, error) {
	pos := p.current.Position
	value := []rune(p.current.Value)

	if err := p.advance(); err != nil {
		return nil, err
	}

	return &ast.Literal{
		BaseNode: ast.BaseNode{Pos: pos},
		Value:    value,
	}, nil
}
