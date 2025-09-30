package lexer

import (
	"fmt"
	"strings"
)

// Lexer tokenizes a PCRE2 regular expression pattern.
type Lexer struct {
	input  string // The pattern string
	pos    int    // Current position in input
	line   int    // Current line number (1-based)
	column int    // Current column number (1-based)

	// Mode flags
	extended bool // Extended mode (ignore whitespace, allow comments)

	// Position tracking
	lineStart int // Position of the start of the current line

	// Lookahead
	peeked    *Token // Peeked token
	hasPeeked bool   // Whether we have a peeked token
}

// New creates a new lexer for the given pattern.
func New(input string) *Lexer {
	return &Lexer{
		input:  input,
		pos:    0,
		line:   1,
		column: 1,
	}
}

// SetExtended enables or disables extended mode.
// In extended mode, whitespace is ignored and # starts comments.
func (l *Lexer) SetExtended(extended bool) {
	l.extended = extended
}

// Next returns the next token from the input.
// Returns TokenEOF when the end of input is reached.
func (l *Lexer) Next() (Token, error) {
	// Return peeked token if available
	if l.hasPeeked {
		l.hasPeeked = false
		tok := *l.peeked
		return tok, nil
	}

	// Skip whitespace and comments in extended mode
	if l.extended {
		l.skipWhitespaceAndComments()
	}

	// Check for EOF
	if l.pos >= len(l.input) {
		return Token{
			Type:     TokenEOF,
			Position: l.pos,
			Line:     l.line,
			Column:   l.column,
		}, nil
	}

	start := l.pos
	startColumn := l.column
	ch := l.input[l.pos]
	l.pos++
	l.column++

	// Track newlines for position
	if ch == '\n' {
		l.line++
		l.column = 1
		l.lineStart = l.pos
	}

	// Handle different token types
	switch ch {
	case '.':
		return Token{Type: TokenDot, Position: start, Line: l.line, Column: startColumn}, nil
	case '^':
		return Token{Type: TokenCaret, Position: start, Line: l.line, Column: startColumn}, nil
	case '$':
		return Token{Type: TokenDollar, Position: start, Line: l.line, Column: startColumn}, nil
	case '|':
		return Token{Type: TokenPipe, Position: start, Line: l.line, Column: startColumn}, nil
	case '*':
		return Token{Type: TokenStar, Position: start, Line: l.line, Column: startColumn}, nil
	case '+':
		return Token{Type: TokenPlus, Position: start, Line: l.line, Column: startColumn}, nil
	case '?':
		return Token{Type: TokenQuestion, Position: start, Line: l.line, Column: startColumn}, nil
	case '{':
		return Token{Type: TokenLBrace, Position: start, Line: l.line, Column: startColumn}, nil
	case '}':
		return Token{Type: TokenRBrace, Position: start, Line: l.line, Column: startColumn}, nil
	case ')':
		return Token{Type: TokenRParen, Position: start, Line: l.line, Column: startColumn}, nil
	case ':':
		return Token{Type: TokenColon, Position: start, Line: l.line, Column: startColumn}, nil
	case ',':
		return Token{Type: TokenComma, Position: start, Line: l.line, Column: startColumn}, nil
	case '-':
		return Token{Type: TokenDash, Position: start, Line: l.line, Column: startColumn}, nil
	case '>':
		return Token{Type: TokenGT, Position: start, Line: l.line, Column: startColumn}, nil
	case '=':
		return Token{Type: TokenEqualSign, Position: start, Line: l.line, Column: startColumn}, nil
	case '!':
		return Token{Type: TokenExclaim, Position: start, Line: l.line, Column: startColumn}, nil

	case '[':
		return l.scanCharClassStart(start)

	case ']':
		return Token{Type: TokenRBracket, Position: start, Line: l.line, Column: startColumn}, nil

	case '(':
		return l.scanGroupStart(start)

	case '\\':
		return l.scanEscape()

	case '\n':
		// Newline as literal (in case not consumed above)
		return l.makeLiteral(start, string(ch)), nil

	default:
		// Literal character
		return l.makeLiteral(start, string(ch)), nil
	}
}

// Peek returns the next token without consuming it.
func (l *Lexer) Peek() (Token, error) {
	if !l.hasPeeked {
		tok, err := l.Next()
		if err != nil {
			return tok, err
		}
		l.peeked = &tok
		l.hasPeeked = true
	}
	return *l.peeked, nil
}

// All returns all tokens from the input.
func (l *Lexer) All() ([]Token, error) {
	var tokens []Token
	for {
		tok, err := l.Next()
		if err != nil {
			return tokens, err
		}
		tokens = append(tokens, tok)
		if tok.Type == TokenEOF {
			break
		}
	}
	return tokens, nil
}

// scanCharClassStart handles the start of a character class [...]
func (l *Lexer) scanCharClassStart(start int) (Token, error) {
	// Check for negation [^...]
	if l.peek() == '^' {
		return Token{Type: TokenLBracket, Position: start, Line: l.line, Column: l.column - 1}, nil
	}

	return Token{Type: TokenLBracket, Position: start, Line: l.line, Column: l.column - 1}, nil
}

// scanGroupStart handles the start of a group (...)
func (l *Lexer) scanGroupStart(start int) (Token, error) {
	nextCh := l.peek()

	// Check for verbs and global modifiers: (*ACCEPT), (*UTF), etc.
	if nextCh == '*' {
		l.pos++ // consume '*'
		l.column++
		return l.scanVerb(start)
	}

	// Check for special group syntax with ?
	if nextCh != '?' {
		// Simple capture group
		return Token{Type: TokenLParen, Position: start, Line: l.line, Column: l.column - 1}, nil
	}

	l.pos++ // consume '?'
	l.column++

	if l.pos >= len(l.input) {
		return l.makeError(start, "incomplete group syntax")
	}

	ch := l.input[l.pos]

	switch ch {
	case ':':
		l.pos++
		l.column++
		return Token{Type: TokenGroupNonCapture, Position: start, Line: l.line, Column: l.column - 2}, nil

	case '>':
		l.pos++
		l.column++
		return Token{Type: TokenGroupAtomic, Position: start, Line: l.line, Column: l.column - 2}, nil

	case '=':
		l.pos++
		l.column++
		return Token{Type: TokenGroupLookahead, Position: start, Line: l.line, Column: l.column - 2}, nil

	case '!':
		l.pos++
		l.column++
		return Token{Type: TokenGroupNegLookahead, Position: start, Line: l.line, Column: l.column - 2}, nil

	case '<':
		l.pos++
		l.column++
		// Check for lookbehind or named group
		if l.pos < len(l.input) {
			if l.input[l.pos] == '=' {
				l.pos++
				l.column++
				return Token{Type: TokenGroupLookbehind, Position: start, Line: l.line, Column: l.column - 3}, nil
			}
			if l.input[l.pos] == '!' {
				l.pos++
				l.column++
				return Token{Type: TokenGroupNegLookbehind, Position: start, Line: l.line, Column: l.column - 3}, nil
			}
			// Named group (?<name>...)
			return Token{Type: TokenGroupNamedStart, Value: "<", Position: start, Line: l.line, Column: l.column - 2}, nil
		}
		return l.makeError(start, "incomplete group syntax")

	case '\'':
		// Named group (?'name'...)
		l.pos++
		l.column++
		return Token{Type: TokenGroupNamedStart, Value: "'", Position: start, Line: l.line, Column: l.column - 2}, nil

	case 'P':
		// Python-style named group (?P<name>...) or (?P>name) or (?P=name)
		l.pos++
		l.column++
		if l.pos < len(l.input) {
			switch l.input[l.pos] {
			case '<':
				l.pos++
				l.column++
				return Token{Type: TokenGroupNamedStart, Value: "P<", Position: start, Line: l.line, Column: l.column - 3}, nil
			case '>':
				l.pos++
				l.column++
				// Subroutine call
				name, err := l.scanUntil(')')
				if err != nil {
					return l.makeError(start, "incomplete subroutine call: "+err.Error())
				}
				return Token{Type: TokenSubroutine, Value: name, Position: start, Line: l.line, Column: l.column}, nil
			case '=':
				l.pos++
				l.column++
				// Named backreference
				name, err := l.scanUntil(')')
				if err != nil {
					return l.makeError(start, "incomplete named backreference: "+err.Error())
				}
				return Token{Type: TokenNamedBackref, Value: name, Position: start, Line: l.line, Column: l.column}, nil
			}
		}
		return l.makeError(start, "invalid (?P syntax")

	case '(':
		// Conditional (?(...))
		l.pos++
		l.column++
		return Token{Type: TokenGroupConditional, Position: start, Line: l.line, Column: l.column - 2}, nil

	case '|':
		// Branch reset (?|...)
		l.pos++
		l.column++
		return Token{Type: TokenGroupBranchReset, Position: start, Line: l.line, Column: l.column - 2}, nil

	case '#':
		// Comment (?#...)
		l.pos++
		l.column++
		comment, err := l.scanUntil(')')
		if err != nil {
			return l.makeError(start, "incomplete comment: "+err.Error())
		}
		l.pos++ // consume ')'
		return Token{Type: TokenGroupComment, Value: comment, Position: start, Line: l.line, Column: l.column}, nil

	case 'i', 'm', 's', 'x', 'J', 'U':
		// Inline modifiers (?i), (?m), etc.
		return l.scanModifiers(start)

	case '-':
		// Negative modifiers (?-i), etc.
		return l.scanModifiers(start)

	case 'R':
		// Recursion (?R)
		l.pos++
		l.column++
		if l.pos < len(l.input) && l.input[l.pos] == ')' {
			return Token{Type: TokenRecurse, Position: start, Line: l.line, Column: l.column - 2}, nil
		}
		return l.makeError(start, "expected ) after (?R")

	case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
		// Subroutine call (?1), (?2), etc.
		return l.scanSubroutine(start)

	case '&':
		// Named subroutine (?&name)
		l.pos++
		l.column++
		name, err := l.scanUntil(')')
		if err != nil {
			return l.makeError(start, "incomplete subroutine call: "+err.Error())
		}
		return Token{Type: TokenSubroutine, Value: name, Position: start, Line: l.line, Column: l.column}, nil

	default:
		return l.makeError(start, fmt.Sprintf("unknown group syntax: (?%c", ch))
	}
}

// scanModifiers scans inline modifiers like (?i) or (?-i) or (?i:...)
func (l *Lexer) scanModifiers(start int) (Token, error) {
	l.pos-- // Back up to re-read the modifier character
	modStr := ""

	for l.pos < len(l.input) {
		ch := l.input[l.pos]
		if ch == ')' || ch == ':' {
			break
		}
		modStr += string(ch)
		l.pos++
		l.column++
	}

	return Token{
		Type:     TokenGroupModifier,
		Value:    modStr,
		Position: start,
		Line:     l.line,
		Column:   l.column - len(modStr),
	}, nil
}

// scanSubroutine scans subroutine calls like (?1)
func (l *Lexer) scanSubroutine(start int) (Token, error) {
	l.pos-- // Back up to re-read the digit
	numStr := ""

	for l.pos < len(l.input) && isDigit(l.input[l.pos]) {
		numStr += string(l.input[l.pos])
		l.pos++
		l.column++
	}

	if l.pos < len(l.input) && l.input[l.pos] == ')' {
		return Token{
			Type:     TokenSubroutine,
			Value:    numStr,
			Position: start,
			Line:     l.line,
			Column:   l.column - len(numStr),
		}, nil
	}

	return l.makeError(start, "expected ) after subroutine number")
}

// scanVerb scans backtracking control verbs or global modifiers
func (l *Lexer) scanVerb(start int) (Token, error) {
	verb, err := l.scanUntil(')')
	if err != nil {
		return l.makeError(start, "incomplete verb or modifier: "+err.Error())
	}

	// Check for name in SKIP:NAME, THEN:NAME, MARK:NAME
	verbName := ""
	colonIdx := strings.IndexByte(verb, ':')
	if colonIdx >= 0 {
		verbName = verb[colonIdx+1:]
		verb = verb[:colonIdx]
	}

	// Determine verb type
	verbUpper := strings.ToUpper(verb)
	var tokType TokenType

	switch verbUpper {
	case "ACCEPT":
		tokType = TokenVerbAccept
	case "FAIL", "F":
		tokType = TokenVerbFail
	case "COMMIT":
		tokType = TokenVerbCommit
	case "PRUNE":
		tokType = TokenVerbPrune
	case "SKIP":
		tokType = TokenVerbSkip
	case "THEN":
		tokType = TokenVerbThen
	case "MARK":
		tokType = TokenVerbMark

	// Global modifiers
	case "UTF", "UTF8", "UTF16", "UTF32":
		tokType = TokenGlobalUTF
	case "UCP":
		tokType = TokenGlobalUCP
	case "CRLF":
		tokType = TokenGlobalCRLF
	case "CR":
		tokType = TokenGlobalCR
	case "LF":
		tokType = TokenGlobalLF
	case "ANYCRLF":
		tokType = TokenGlobalANYCRLF
	case "ANY":
		tokType = TokenGlobalANY
	case "BSR_ANYCRLF":
		tokType = TokenGlobalBSRAnyCRLF
	case "BSR_UNICODE":
		tokType = TokenGlobalBSRUnicode
	case "NO_AUTO_POSSESS":
		tokType = TokenGlobalNoAutoPossess
	case "NO_START_OPT":
		tokType = TokenGlobalNoStartOpt

	default:
		return l.makeError(start, fmt.Sprintf("unknown verb or modifier: (*%s)", verb))
	}

	return Token{
		Type:     tokType,
		Value:    verbName,
		Position: start,
		Line:     l.line,
		Column:   l.column,
	}, nil
}

// skipWhitespaceAndComments skips whitespace and # comments in extended mode.
func (l *Lexer) skipWhitespaceAndComments() {
	for l.pos < len(l.input) {
		ch := l.input[l.pos]

		// Skip whitespace
		if ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r' || ch == '\f' {
			if ch == '\n' {
				l.line++
				l.column = 1
				l.lineStart = l.pos + 1
			} else {
				l.column++
			}
			l.pos++
			continue
		}

		// Skip # comments
		if ch == '#' {
			l.pos++
			l.column++
			// Skip until end of line
			for l.pos < len(l.input) && l.input[l.pos] != '\n' {
				l.pos++
				l.column++
			}
			if l.pos < len(l.input) && l.input[l.pos] == '\n' {
				l.line++
				l.column = 1
				l.lineStart = l.pos + 1
				l.pos++
			}
			continue
		}

		break
	}
}

// scanUntil scans until the given delimiter, returning the content.
func (l *Lexer) scanUntil(delim byte) (string, error) {
	start := l.pos
	depth := 0

	for l.pos < len(l.input) {
		ch := l.input[l.pos]

		if ch == delim && depth == 0 {
			result := l.input[start:l.pos]
			return result, nil
		}

		// Track nesting for braces
		if delim == '}' && ch == '{' {
			depth++
		} else if delim == '}' && ch == '}' {
			if depth > 0 {
				depth--
			} else {
				result := l.input[start:l.pos]
				return result, nil
			}
		}

		l.pos++
		l.column++

		if ch == '\n' {
			l.line++
			l.column = 1
			l.lineStart = l.pos
		}
	}

	return "", fmt.Errorf("expected %c", delim)
}

// peek returns the next byte without consuming it.
func (l *Lexer) peek() byte {
	if l.pos >= len(l.input) {
		return 0
	}
	return l.input[l.pos]
}

// makeLiteral creates a literal token.
func (l *Lexer) makeLiteral(pos int, value string) Token {
	return Token{
		Type:     TokenLiteral,
		Value:    value,
		Position: pos,
		Line:     l.line,
		Column:   l.column,
	}
}

// makeError creates an error token.
func (l *Lexer) makeError(pos int, message string) (Token, error) {
	return Token{
		Type:     TokenError,
		Value:    message,
		Position: pos,
		Line:     l.line,
		Column:   l.column,
	}, fmt.Errorf("lexer error at %d:%d: %s", l.line, l.column, message)
}
