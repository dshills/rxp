package lexer

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// scanEscape processes an escape sequence starting after the backslash.
// Returns the decoded value and whether it's a special token type.
func (l *Lexer) scanEscape() (Token, error) {
	start := l.pos - 1 // Position of the backslash

	if l.pos >= len(l.input) {
		return l.makeError(start, "incomplete escape sequence")
	}

	ch := l.input[l.pos]
	l.pos++

	// Single-character escapes
	switch ch {
	case 'a':
		return l.makeLiteral(start, "\a"), nil
	case 'b':
		// \b is word boundary in most contexts, but bell in character classes
		// Parser will handle context-sensitive interpretation
		return Token{Type: TokenAnchorWordBound, Position: start, Line: l.line, Column: l.column}, nil
	case 'e':
		return l.makeLiteral(start, "\x1b"), nil // ESC
	case 'f':
		return l.makeLiteral(start, "\f"), nil
	case 'n':
		return l.makeLiteral(start, "\n"), nil
	case 'r':
		return l.makeLiteral(start, "\r"), nil
	case 't':
		return l.makeLiteral(start, "\t"), nil

	// Shorthand character classes
	case 'd':
		return Token{Type: TokenEscapeDigit, Position: start, Line: l.line, Column: l.column}, nil
	case 'D':
		return Token{Type: TokenEscapeNonDigit, Position: start, Line: l.line, Column: l.column}, nil
	case 'w':
		return Token{Type: TokenEscapeWord, Position: start, Line: l.line, Column: l.column}, nil
	case 'W':
		return Token{Type: TokenEscapeNonWord, Position: start, Line: l.line, Column: l.column}, nil
	case 's':
		return Token{Type: TokenEscapeSpace, Position: start, Line: l.line, Column: l.column}, nil
	case 'S':
		return Token{Type: TokenEscapeNonSpace, Position: start, Line: l.line, Column: l.column}, nil
	case 'h':
		return Token{Type: TokenEscapeHSpace, Position: start, Line: l.line, Column: l.column}, nil
	case 'H':
		return Token{Type: TokenEscapeNonHSpace, Position: start, Line: l.line, Column: l.column}, nil
	case 'v':
		return Token{Type: TokenEscapeVSpace, Position: start, Line: l.line, Column: l.column}, nil
	case 'V':
		return Token{Type: TokenEscapeNonVSpace, Position: start, Line: l.line, Column: l.column}, nil
	case 'R':
		return Token{Type: TokenEscapeNewlineSeq, Position: start, Line: l.line, Column: l.column}, nil

	// Anchors
	case 'A':
		return Token{Type: TokenAnchorStartText, Position: start, Line: l.line, Column: l.column}, nil
	case 'z':
		return Token{Type: TokenAnchorEndText, Position: start, Line: l.line, Column: l.column}, nil
	case 'Z':
		return Token{Type: TokenAnchorEndTextOpt, Position: start, Line: l.line, Column: l.column}, nil
	case 'B':
		return Token{Type: TokenAnchorNonWordBound, Position: start, Line: l.line, Column: l.column}, nil
	case 'G':
		return Token{Type: TokenAnchorStartMatch, Position: start, Line: l.line, Column: l.column}, nil

	// Hex escape: \xHH or \x{HH...}
	case 'x':
		return l.scanHexEscape(start)

	// Unicode escape: \u{HHHH...}
	case 'u':
		return l.scanUnicodeEscape(start)

	// Octal escape or backreference: \nnn
	case '0':
		// \0 is always null byte (special case)
		l.pos-- // Back up to reprocess
		return l.scanOctalOrBackref(start)

	case '1', '2', '3', '4', '5', '6', '7', '8', '9':
		// \1-\9 are always backreferences
		// \10+ could be backreferences or octal
		l.pos-- // Back up to reprocess the digit
		return l.scanBackrefOrOctal(start)

	// Control character: \cX
	case 'c':
		return l.scanControlEscape(start)

	// Named Unicode character: \N{name} or non-newline \N
	case 'N':
		if l.peek() == '{' {
			return l.scanNamedUnicode(start)
		}
		return Token{Type: TokenEscapeNonNewline, Position: start, Line: l.line, Column: l.column}, nil

	// Unicode properties: \p{...} or \P{...}
	case 'p', 'P':
		return l.scanUnicodeProperty(start, ch == 'P')

	// Backreferences: \1, \g1, \g{1}, \g{name}
	case 'g':
		return l.scanBackrefG(start)

	// Named backreferences: \k<name> or \k'name'
	case 'k':
		return l.scanBackrefK(start)

	// Quote sequence: \Q...\E (literal text)
	case 'Q':
		return l.scanQuotedLiteral(start)

	// Literal backslash or escaped metacharacter
	default:
		// Any other character after backslash is treated as literal
		return l.makeLiteral(start, string(ch)), nil
	}
}

// scanHexEscape processes \xHH or \x{HH...}
func (l *Lexer) scanHexEscape(start int) (Token, error) {
	if l.peek() == '{' {
		l.pos++ // consume '{'
		hexStr, err := l.scanUntil('}')
		if err != nil {
			return l.makeError(start, "incomplete hex escape: "+err.Error())
		}
		l.pos++ // consume '}'

		r, err := parseHexEscape(hexStr)
		if err != nil {
			return l.makeError(start, "invalid hex escape: "+err.Error())
		}
		return l.makeLiteral(start, string(r)), nil
	}

	// Fixed 2-digit hex
	if l.pos+1 >= len(l.input) {
		return l.makeError(start, "incomplete hex escape")
	}
	hexStr := l.input[l.pos : l.pos+2]
	l.pos += 2

	r, err := parseHexEscape(hexStr)
	if err != nil {
		return l.makeError(start, "invalid hex escape: "+err.Error())
	}
	return l.makeLiteral(start, string(r)), nil
}

// scanUnicodeEscape processes \u{HHHH...}
func (l *Lexer) scanUnicodeEscape(start int) (Token, error) {
	if l.peek() != '{' {
		return l.makeError(start, "\\u must be followed by {")
	}
	l.pos++ // consume '{'

	hexStr, err := l.scanUntil('}')
	if err != nil {
		return l.makeError(start, "incomplete unicode escape: "+err.Error())
	}
	l.pos++ // consume '}'

	r, err := parseHexEscape(hexStr)
	if err != nil {
		return l.makeError(start, "invalid unicode escape: "+err.Error())
	}
	return l.makeLiteral(start, string(r)), nil
}

// scanBackrefOrOctal processes \1-\9 as backreferences, \10+ as either backref or octal.
// In PCRE2:
// - \1 through \9 are ALWAYS backreferences
// - \10 and higher can be octal if the value is <= 255 and uses only octal digits
func (l *Lexer) scanBackrefOrOctal(start int) (Token, error) {
	startPos := l.pos
	numStr := ""

	// Read first digit
	firstDigit := l.input[l.pos]
	numStr += string(firstDigit)
	l.pos++

	// If it's \1-\9 followed by non-digit, it's a backreference
	if l.pos >= len(l.input) || !isDigit(l.input[l.pos]) {
		return Token{
			Type:     TokenBackref,
			Value:    numStr,
			Position: start,
			Line:     l.line,
			Column:   l.column,
		}, nil
	}

	// Read more digits (up to 2 more for octal, or unlimited for backreference)
	maxOctalDigits := 2
	for i := 0; i < maxOctalDigits && l.pos < len(l.input) && isDigit(l.input[l.pos]); i++ {
		numStr += string(l.input[l.pos])
		l.pos++
	}

	// Try to parse as octal (all digits must be octal digits)
	allOctal := true
	for _, ch := range numStr {
		if ch < '0' || ch > '7' {
			allOctal = false
			break
		}
	}

	if allOctal {
		num, err := strconv.ParseInt(numStr, 8, 32)
		if err == nil && num <= 255 {
			// Valid octal escape
			return l.makeLiteral(start, string(rune(num))), nil
		}
	}

	// Not valid octal, treat as backreference
	// Reset and read all digits as decimal
	l.pos = startPos
	numStr = ""
	for l.pos < len(l.input) && isDigit(l.input[l.pos]) {
		numStr += string(l.input[l.pos])
		l.pos++
	}

	return Token{
		Type:     TokenBackref,
		Value:    numStr,
		Position: start,
		Line:     l.line,
		Column:   l.column,
	}, nil
}

// scanOctalOrBackref processes \0nnn (octal starting with 0)
func (l *Lexer) scanOctalOrBackref(start int) (Token, error) {
	numStr := ""

	// Read up to 3 octal digits
	for i := 0; i < 3 && l.pos < len(l.input) && isOctalDigit(l.input[l.pos]); i++ {
		numStr += string(l.input[l.pos])
		l.pos++
	}

	if numStr == "" {
		return l.makeError(start, "expected digit after backslash")
	}

	// Parse as octal
	num, err := strconv.ParseInt(numStr, 8, 32)
	if err != nil || num > 255 {
		return l.makeError(start, fmt.Sprintf("invalid octal escape: %s", numStr))
	}

	// Valid octal escape
	return l.makeLiteral(start, string(rune(num))), nil
}

// scanControlEscape processes \cX (control character)
func (l *Lexer) scanControlEscape(start int) (Token, error) {
	if l.pos >= len(l.input) {
		return l.makeError(start, "incomplete control escape")
	}

	ch := l.input[l.pos]
	l.pos++

	// Control characters are formed by taking the character and XORing with 0x40
	// For example, \cA = 0x01 (Ctrl-A)
	if ch >= '@' && ch <= '_' {
		controlChar := ch ^ 0x40
		return l.makeLiteral(start, string(controlChar)), nil
	}
	if ch >= 'a' && ch <= 'z' {
		controlChar := (ch - 'a' + 'A') ^ 0x40
		return l.makeLiteral(start, string(controlChar)), nil
	}

	return l.makeError(start, fmt.Sprintf("invalid control character: %c", ch))
}

// scanNamedUnicode processes \N{name}
func (l *Lexer) scanNamedUnicode(start int) (Token, error) {
	l.pos++ // consume '{'

	name, err := l.scanUntil('}')
	if err != nil {
		return l.makeError(start, "incomplete named unicode: "+err.Error())
	}
	l.pos++ // consume '}'

	// For now, we'll return the name as the value and let the parser handle it
	// Full Unicode name lookup would require the unicode database
	return Token{
		Type:     TokenLiteral,
		Value:    name,
		Position: start,
		Line:     l.line,
		Column:   l.column,
	}, nil
}

// scanUnicodeProperty processes \p{...} or \P{...}
func (l *Lexer) scanUnicodeProperty(start int, negated bool) (Token, error) {
	if l.peek() != '{' {
		return l.makeError(start, "\\p or \\P must be followed by {")
	}
	l.pos++ // consume '{'

	prop, err := l.scanUntil('}')
	if err != nil {
		return l.makeError(start, "incomplete unicode property: "+err.Error())
	}
	l.pos++ // consume '}'

	value := prop
	if negated {
		value = "^" + value
	}

	return Token{
		Type:     TokenUnicodeProperty,
		Value:    value,
		Position: start,
		Line:     l.line,
		Column:   l.column,
	}, nil
}

// scanBackrefG processes \g1, \g{1}, \g{name}, \g{-1}
func (l *Lexer) scanBackrefG(start int) (Token, error) {
	if l.peek() == '{' {
		l.pos++ // consume '{'
		content, err := l.scanUntil('}')
		if err != nil {
			return l.makeError(start, "incomplete \\g reference: "+err.Error())
		}
		l.pos++ // consume '}'

		// Check if it's a number or name
		if len(content) > 0 && (isDigit(content[0]) || content[0] == '-') {
			return Token{
				Type:     TokenBackref,
				Value:    content,
				Position: start,
				Line:     l.line,
				Column:   l.column,
			}, nil
		}
		return Token{
			Type:     TokenNamedBackref,
			Value:    content,
			Position: start,
			Line:     l.line,
			Column:   l.column,
		}, nil
	}

	// \g followed by digits
	if l.pos < len(l.input) && isDigit(l.input[l.pos]) {
		numStr := ""
		for l.pos < len(l.input) && isDigit(l.input[l.pos]) {
			numStr += string(l.input[l.pos])
			l.pos++
		}
		return Token{
			Type:     TokenBackref,
			Value:    numStr,
			Position: start,
			Line:     l.line,
			Column:   l.column,
		}, nil
	}

	return l.makeError(start, "invalid \\g reference")
}

// scanBackrefK processes \k<name> or \k'name'
func (l *Lexer) scanBackrefK(start int) (Token, error) {
	if l.pos >= len(l.input) {
		return l.makeError(start, "incomplete \\k reference")
	}

	delim := l.input[l.pos]
	if delim != '<' && delim != '\'' {
		return l.makeError(start, "\\k must be followed by < or '")
	}
	l.pos++ // consume delimiter

	endDelim := '>'
	if delim == '\'' {
		endDelim = '\''
	}

	name, err := l.scanUntil(byte(endDelim))
	if err != nil {
		return l.makeError(start, "incomplete \\k reference: "+err.Error())
	}
	l.pos++ // consume end delimiter

	return Token{
		Type:     TokenNamedBackref,
		Value:    name,
		Position: start,
		Line:     l.line,
		Column:   l.column,
	}, nil
}

// scanQuotedLiteral processes \Q...\E (literal text)
func (l *Lexer) scanQuotedLiteral(start int) (Token, error) {
	literal := ""

	for l.pos < len(l.input) {
		if l.input[l.pos] == '\\' && l.pos+1 < len(l.input) && l.input[l.pos+1] == 'E' {
			l.pos += 2 // consume \E
			break
		}
		literal += string(l.input[l.pos])
		l.pos++
	}

	return l.makeLiteral(start, literal), nil
}

// parseHexEscape converts a hex string to a rune.
func parseHexEscape(hexStr string) (rune, error) {
	hexStr = strings.TrimSpace(hexStr)
	if hexStr == "" {
		return 0, fmt.Errorf("empty hex string")
	}

	val, err := strconv.ParseInt(hexStr, 16, 32)
	if err != nil {
		return 0, err
	}

	if val > unicode.MaxRune {
		return 0, fmt.Errorf("hex value %x out of range", val)
	}

	r := rune(val)
	if !utf8.ValidRune(r) {
		return 0, fmt.Errorf("invalid unicode code point: %x", val)
	}

	return r, nil
}

// Helper functions

func isOctalDigit(ch byte) bool {
	return ch >= '0' && ch <= '7'
}

func isDigit(ch byte) bool {
	return ch >= '0' && ch <= '9'
}

func isHexDigit(ch byte) bool {
	return (ch >= '0' && ch <= '9') ||
		(ch >= 'a' && ch <= 'f') ||
		(ch >= 'A' && ch <= 'F')
}
