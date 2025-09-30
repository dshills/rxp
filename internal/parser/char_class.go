package parser

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/dshills/rxp/internal/ast"
	"github.com/dshills/rxp/internal/lexer"
)

// parseCharClass parses a character class [...].
func (p *pcreParser) parseCharClass() (ast.Expr, error) {
	pos := p.current.Position

	if err := p.expect(lexer.TokenLBracket); err != nil {
		return nil, err
	}

	// Check for negation
	negated := false
	if p.current.Type == lexer.TokenCaret {
		negated = true
		if err := p.advance(); err != nil {
			return nil, err
		}
	}

	ranges := []ast.CharRange{}
	classes := []ast.CharClassItem{}

	// Parse character class contents
	for p.current.Type != lexer.TokenRBracket {
		if p.current.Type == lexer.TokenEOF {
			return nil, p.error("unclosed character class")
		}

		// Check for POSIX class [:alpha:]
		if p.current.Type == lexer.TokenLBracket {
			next, err := p.peek()
			if err != nil {
				return nil, err
			}
			if next.Type == lexer.TokenColon {
				posixClass, err := p.parsePOSIXClass()
				if err != nil {
					return nil, err
				}
				classes = append(classes, posixClass)
				continue
			}
		}

		// Check for Unicode property \p{...}
		if p.current.Value != "" && strings.HasPrefix(p.current.Value, "\\p") {
			unicodeProp, err := p.parseUnicodeProperty()
			if err != nil {
				return nil, err
			}
			classes = append(classes, unicodeProp)
			continue
		}

		// Check for shorthand classes \d, \w, \s, etc.
		if p.isShorthandEscape(p.current.Type) {
			shorthand, err := p.parseShorthand()
			if err != nil {
				return nil, err
			}
			// Convert shorthand to character class item
			if sc, ok := shorthand.(*ast.ShorthandClass); ok {
				// Add shorthand as a pseudo-range (compiler will expand)
				// For now, we'll treat it as a special marker
				// The compiler will expand these properly
				classes = append(classes, &ast.UnicodeProperty{
					Name:    shorthandToPropertyName(sc.Type),
					Negated: false,
				})
			}
			continue
		}

		// Parse character or range
		charRange, err := p.parseCharOrRange()
		if err != nil {
			return nil, err
		}
		ranges = append(ranges, charRange)
	}

	// Consume closing ]
	if err := p.expect(lexer.TokenRBracket); err != nil {
		return nil, err
	}

	return &ast.CharClass{
		BaseNode: ast.BaseNode{Pos: pos},
		Negated:  negated,
		Ranges:   ranges,
		Classes:  classes,
	}, nil
}

// parseCharOrRange parses a single character or a range a-z.
func (p *pcreParser) parseCharOrRange() (ast.CharRange, error) {
	startChar, err := p.parseClassChar()
	if err != nil {
		return ast.CharRange{}, err
	}

	// Check for range operator -
	if p.current.Type == lexer.TokenDash {
		// Peek ahead to see if this is actually a range
		next, err := p.peek()
		if err != nil {
			return ast.CharRange{}, err
		}

		// If next is ], then - is a literal dash
		if next.Type == lexer.TokenRBracket {
			return ast.CharRange{Start: startChar, End: startChar}, nil
		}

		// Consume the dash
		if err := p.advance(); err != nil {
			return ast.CharRange{}, err
		}

		// Parse end character
		endChar, err := p.parseClassChar()
		if err != nil {
			return ast.CharRange{}, err
		}

		// Validate range
		if startChar > endChar {
			return ast.CharRange{}, p.errorf("invalid range: %q-%q", startChar, endChar)
		}

		return ast.CharRange{Start: startChar, End: endChar}, nil
	}

	// Single character
	return ast.CharRange{Start: startChar, End: startChar}, nil
}

// parseClassChar parses a single character in a character class.
func (p *pcreParser) parseClassChar() (rune, error) {
	if p.current.Type == lexer.TokenLiteral {
		value := p.current.Value
		if len(value) == 0 {
			return 0, p.error("empty literal")
		}

		r, _ := utf8.DecodeRuneInString(value)
		if err := p.advance(); err != nil {
			return 0, err
		}
		return r, nil
	}

	// Handle escape sequences
	if p.current.Type == lexer.TokenLiteral && strings.HasPrefix(p.current.Value, "\\") {
		// Parse escape sequence
		value := p.current.Value
		if len(value) < 2 {
			return 0, p.error("incomplete escape sequence")
		}

		ch := value[1]
		if err := p.advance(); err != nil {
			return 0, err
		}

		// Simple escapes
		switch ch {
		case 'n':
			return '\n', nil
		case 'r':
			return '\r', nil
		case 't':
			return '\t', nil
		case 'f':
			return '\f', nil
		case 'a':
			return '\a', nil
		case 'e':
			return '\x1b', nil
		default:
			return rune(ch), nil
		}
	}

	// If it's a literal, just use the first rune
	if p.current.Type == lexer.TokenLiteral {
		r, _ := utf8.DecodeRuneInString(p.current.Value)
		if err := p.advance(); err != nil {
			return 0, err
		}
		return r, nil
	}

	return 0, p.errorf("expected character, got %s", p.current.Type)
}

// parsePOSIXClass parses a POSIX character class [:alpha:].
func (p *pcreParser) parsePOSIXClass() (*ast.POSIXClass, error) {
	// Consume [
	if err := p.expect(lexer.TokenLBracket); err != nil {
		return nil, err
	}

	// Consume :
	if err := p.expect(lexer.TokenColon); err != nil {
		return nil, err
	}

	// Check for negation
	negated := false
	if p.current.Type == lexer.TokenCaret {
		negated = true
		if err := p.advance(); err != nil {
			return nil, err
		}
	}

	// Parse class name
	if p.current.Type != lexer.TokenLiteral {
		return nil, p.error("expected POSIX class name")
	}
	name := p.current.Value
	if err := p.advance(); err != nil {
		return nil, err
	}

	// Consume :
	if err := p.expect(lexer.TokenColon); err != nil {
		return nil, err
	}

	// Consume ]
	if err := p.expect(lexer.TokenRBracket); err != nil {
		return nil, err
	}

	// Validate POSIX class name
	validClasses := map[string]bool{
		"alnum": true, "alpha": true, "ascii": true, "blank": true,
		"cntrl": true, "digit": true, "graph": true, "lower": true,
		"print": true, "punct": true, "space": true, "upper": true,
		"word": true, "xdigit": true,
	}

	if !validClasses[name] {
		return nil, p.errorf("unknown POSIX class: %q", name)
	}

	return &ast.POSIXClass{
		Name:    name,
		Negated: negated,
	}, nil
}

// parseUnicodeProperty parses a Unicode property \p{Lu} or \P{Script=Greek}.
func (p *pcreParser) parseUnicodeProperty() (*ast.UnicodeProperty, error) {
	// This is simplified - in real implementation, the lexer would handle this
	value := p.current.Value
	if err := p.advance(); err != nil {
		return nil, err
	}

	// Parse property name and value
	negated := strings.HasPrefix(value, "\\P")
	value = strings.TrimPrefix(value, "\\p{")
	value = strings.TrimPrefix(value, "\\P{")
	value = strings.TrimSuffix(value, "}")

	// Check for property=value syntax
	parts := strings.SplitN(value, "=", 2)
	if len(parts) == 2 {
		return &ast.UnicodeProperty{
			Name:    parts[0],
			Value:   parts[1],
			Negated: negated,
		}, nil
	}

	return &ast.UnicodeProperty{
		Name:    value,
		Negated: negated,
	}, nil
}

// isShorthandEscape checks if a token is a shorthand escape.
func (p *pcreParser) isShorthandEscape(tt lexer.TokenType) bool {
	return tt == lexer.TokenEscapeDigit || tt == lexer.TokenEscapeNonDigit ||
		tt == lexer.TokenEscapeWord || tt == lexer.TokenEscapeNonWord ||
		tt == lexer.TokenEscapeSpace || tt == lexer.TokenEscapeNonSpace ||
		tt == lexer.TokenEscapeHSpace || tt == lexer.TokenEscapeNonHSpace ||
		tt == lexer.TokenEscapeVSpace || tt == lexer.TokenEscapeNonVSpace ||
		tt == lexer.TokenEscapeNonNewline
}

// parseShorthand parses shorthand character classes.
func (p *pcreParser) parseShorthand() (ast.Expr, error) {
	pos := p.current.Position
	var shorthandType ast.ShorthandType

	switch p.current.Type {
	case lexer.TokenEscapeDigit:
		shorthandType = ast.ShorthandDigit
	case lexer.TokenEscapeNonDigit:
		shorthandType = ast.ShorthandNonDigit
	case lexer.TokenEscapeWord:
		shorthandType = ast.ShorthandWord
	case lexer.TokenEscapeNonWord:
		shorthandType = ast.ShorthandNonWord
	case lexer.TokenEscapeSpace:
		shorthandType = ast.ShorthandSpace
	case lexer.TokenEscapeNonSpace:
		shorthandType = ast.ShorthandNonSpace
	case lexer.TokenEscapeHSpace:
		shorthandType = ast.ShorthandHSpace
	case lexer.TokenEscapeNonHSpace:
		shorthandType = ast.ShorthandNonHSpace
	case lexer.TokenEscapeVSpace:
		shorthandType = ast.ShorthandVSpace
	case lexer.TokenEscapeNonVSpace:
		shorthandType = ast.ShorthandNonVSpace
	case lexer.TokenEscapeNonNewline:
		shorthandType = ast.ShorthandNonNewline
	default:
		return nil, p.errorf("expected shorthand escape, got %s", p.current.Type)
	}

	if err := p.advance(); err != nil {
		return nil, err
	}

	return &ast.ShorthandClass{
		BaseNode: ast.BaseNode{Pos: pos},
		Type:     shorthandType,
	}, nil
}

// shorthandToPropertyName converts shorthand type to a property name for use in character classes.
func shorthandToPropertyName(st ast.ShorthandType) string {
	switch st {
	case ast.ShorthandDigit:
		return "Digit"
	case ast.ShorthandNonDigit:
		return "NonDigit"
	case ast.ShorthandWord:
		return "Word"
	case ast.ShorthandNonWord:
		return "NonWord"
	case ast.ShorthandSpace:
		return "Space"
	case ast.ShorthandNonSpace:
		return "NonSpace"
	case ast.ShorthandHSpace:
		return "HSpace"
	case ast.ShorthandNonHSpace:
		return "NonHSpace"
	case ast.ShorthandVSpace:
		return "VSpace"
	case ast.ShorthandNonVSpace:
		return "NonVSpace"
	case ast.ShorthandNonNewline:
		return "NonNewline"
	default:
		return "Unknown"
	}
}

// Helper function to parse hex digits
func parseHexDigits(s string, n int) (rune, error) {
	if len(s) < n {
		return 0, fmt.Errorf("incomplete hex escape")
	}
	val, err := strconv.ParseInt(s[:n], 16, 32)
	if err != nil {
		return 0, fmt.Errorf("invalid hex escape: %v", err)
	}
	return rune(val), nil
}
