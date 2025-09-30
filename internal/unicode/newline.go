package unicode

import "unicode/utf8"

// newlineRecognizer implements NewlineRecognizer interface.
type newlineRecognizer struct {
	mode NewlineMode
}

// NewNewlineRecognizer creates a new newline recognizer with the given mode.
func NewNewlineRecognizer(mode NewlineMode) NewlineRecognizer {
	return &newlineRecognizer{mode: mode}
}

// IsNewline returns true if the byte at pos starts a newline sequence.
func (nr *newlineRecognizer) IsNewline(text string, pos int) bool {
	if pos >= len(text) {
		return false
	}

	ch := text[pos]

	switch nr.mode {
	case NewlineCR:
		return ch == '\r'

	case NewlineLF:
		return ch == '\n'

	case NewlineCRLF:
		if ch == '\r' {
			// Check for CRLF sequence
			if pos+1 < len(text) && text[pos+1] == '\n' {
				return true
			}
			// Just CR is not a newline in CRLF mode
			return false
		}
		return ch == '\n'

	case NewlineAnyCRLF:
		return ch == '\r' || ch == '\n'

	case NewlineAny:
		// Recognize any Unicode newline
		switch ch {
		case '\n', '\r', '\v', '\f':
			return true
		case 0x85: // NEL (Next Line)
			return true
		}

		// Check for multi-byte Unicode newlines
		if pos+2 < len(text) {
			r, _ := utf8.DecodeRuneInString(text[pos:])
			switch r {
			case 0x2028: // Line Separator
				return true
			case 0x2029: // Paragraph Separator
				return true
			}
		}

		return false

	case NewlineNUL:
		return ch == 0

	default:
		return ch == '\n'
	}
}

// NewlineLength returns the length of the newline sequence starting at pos.
func (nr *newlineRecognizer) NewlineLength(text string, pos int) int {
	if pos >= len(text) {
		return 0
	}

	ch := text[pos]

	switch nr.mode {
	case NewlineCR:
		if ch == '\r' {
			return 1
		}
		return 0

	case NewlineLF:
		if ch == '\n' {
			return 1
		}
		return 0

	case NewlineCRLF:
		if ch == '\r' && pos+1 < len(text) && text[pos+1] == '\n' {
			return 2
		}
		if ch == '\n' {
			return 1
		}
		return 0

	case NewlineAnyCRLF:
		if ch == '\r' {
			// Check for CRLF
			if pos+1 < len(text) && text[pos+1] == '\n' {
				return 2
			}
			return 1
		}
		if ch == '\n' {
			return 1
		}
		return 0

	case NewlineAny:
		switch ch {
		case '\n', '\v', '\f':
			return 1
		case '\r':
			// Check for CRLF
			if pos+1 < len(text) && text[pos+1] == '\n' {
				return 2
			}
			return 1
		case 0x85: // NEL
			return 1
		}

		// Check for multi-byte Unicode newlines
		r, size := utf8.DecodeRuneInString(text[pos:])
		switch r {
		case 0x2028, 0x2029: // Line/Paragraph Separator
			return size
		}

		return 0

	case NewlineNUL:
		if ch == 0 {
			return 1
		}
		return 0

	default:
		if ch == '\n' {
			return 1
		}
		return 0
	}
}

// NextNewline finds the next newline in the text starting from pos.
func (nr *newlineRecognizer) NextNewline(text string, pos int) int {
	for i := pos; i < len(text); i++ {
		if nr.IsNewline(text, i) {
			return i
		}
	}
	return -1
}

// PrevNewline finds the previous newline before pos.
func (nr *newlineRecognizer) PrevNewline(text string, pos int) int {
	for i := pos - 1; i >= 0; i-- {
		if nr.IsNewline(text, i) {
			return i
		}
	}
	return -1
}

// Helper functions

// IsUniversalNewline checks if a rune is any kind of newline character.
func IsUniversalNewline(r rune) bool {
	switch r {
	case '\n', '\r', '\v', '\f', 0x85, 0x2028, 0x2029:
		return true
	default:
		return false
	}
}

// IsLineTerminator checks if a rune is a line terminator.
func IsLineTerminator(r rune) bool {
	return r == '\n' || r == '\r' || r == 0x2028 || r == 0x2029
}

// IsParagraphSeparator checks if a rune is a paragraph separator.
func IsParagraphSeparator(r rune) bool {
	return r == 0x2029
}

// SkipNewline advances pos past a newline sequence.
func SkipNewline(text string, pos int, mode NewlineMode) int {
	nr := NewNewlineRecognizer(mode)
	length := nr.NewlineLength(text, pos)
	if length > 0 {
		return pos + length
	}
	return pos
}

// CountLines counts the number of lines in text.
func CountLines(text string, mode NewlineMode) int {
	nr := NewNewlineRecognizer(mode)
	lines := 1
	pos := 0

	for pos < len(text) {
		if nr.IsNewline(text, pos) {
			lines++
			pos += nr.NewlineLength(text, pos)
		} else {
			pos++
		}
	}

	return lines
}

// SplitLines splits text into lines according to the newline mode.
func SplitLines(text string, mode NewlineMode) []string {
	nr := NewNewlineRecognizer(mode)
	lines := []string{}
	start := 0

	for pos := 0; pos < len(text); {
		if nr.IsNewline(text, pos) {
			// Add line (excluding newline)
			lines = append(lines, text[start:pos])
			// Skip newline sequence
			pos += nr.NewlineLength(text, pos)
			start = pos
		} else {
			pos++
		}
	}

	// Add final line if any
	if start < len(text) {
		lines = append(lines, text[start:])
	}

	return lines
}

// Default newline recognizer (LF mode)
var defaultNewlineRecognizer = NewNewlineRecognizer(NewlineLF)

// GetDefaultNewlineRecognizer returns the default newline recognizer.
func GetDefaultNewlineRecognizer() NewlineRecognizer {
	return defaultNewlineRecognizer
}

// Newline constants for convenience
const (
	CR  = '\r'
	LF  = '\n'
	VT  = '\v'
	FF  = '\f'
	NEL = 0x85
	LS  = 0x2028 // Line Separator
	PS  = 0x2029 // Paragraph Separator
)

// IsNewlineRune checks if a rune is a newline character in any mode.
func IsNewlineRune(r rune) bool {
	return r == CR || r == LF || r == VT || r == FF ||
		r == NEL || r == LS || r == PS
}

// NormalizeNewlines converts all newline types to LF.
func NormalizeNewlines(text string) string {
	result := make([]byte, 0, len(text))
	i := 0

	for i < len(text) {
		ch := text[i]

		// Handle CR and CRLF
		if ch == CR {
			if i+1 < len(text) && text[i+1] == LF {
				// CRLF -> LF
				result = append(result, LF)
				i += 2
				continue
			}
			// CR -> LF
			result = append(result, LF)
			i++
			continue
		}

		// Handle other newline types
		r, size := utf8.DecodeRuneInString(text[i:])
		switch r {
		case VT, FF, NEL, LS, PS:
			result = append(result, LF)
			i += size
		default:
			result = append(result, text[i:i+size]...)
			i += size
		}
	}

	return string(result)
}
