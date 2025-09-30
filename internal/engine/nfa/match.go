package nfa

import (
	"unicode/utf8"

	"github.com/dshills/rxp/internal/bytecode"
	"github.com/dshills/rxp/internal/engine"
	"github.com/dshills/rxp/internal/unicode"
)

// Character matching helpers for the NFA engine.

// MatchChar matches a single character at the given position.
//
// Returns true and the new position if matched, false and the old position if not.
func MatchChar(input engine.Input, pos int, ch rune, caseInsensitive bool) (bool, int) {
	if pos >= input.Len() {
		return false, pos
	}

	// Decode rune from input
	r, size := utf8.DecodeRuneInString(input.String()[pos:])
	if r == utf8.RuneError && size == 1 {
		// Invalid UTF-8
		return false, pos
	}

	// Match with or without case sensitivity
	if caseInsensitive {
		cf := unicode.GetDefaultCaseFolding()
		if cf.CaselessMatch(r, ch) {
			return true, pos + size
		}
	} else if r == ch {
		return true, pos + size
	}

	return false, pos
}

// MatchClass matches a character class at the given position.
func MatchClass(input engine.Input, pos int, class *bytecode.CharClass, caseInsensitive bool) (bool, int) {
	if pos >= input.Len() {
		return false, pos
	}

	// Decode rune from input
	r, size := utf8.DecodeRuneInString(input.String()[pos:])
	if r == utf8.RuneError && size == 1 {
		// Invalid UTF-8
		return false, pos
	}

	// Check if rune matches the class
	matched := matchesClass(r, class, caseInsensitive)

	// Apply negation
	if class.Negated {
		matched = !matched
	}

	if matched {
		return true, pos + size
	}

	return false, pos
}

// matchesClass checks if a rune matches a character class (without negation).
func matchesClass(r rune, class *bytecode.CharClass, caseInsensitive bool) bool {
	// Check ranges
	for _, rng := range class.Ranges {
		if caseInsensitive {
			// Check if rune or any case variant is in range
			cf := unicode.GetDefaultCaseFolding()
			if rng.Contains(r) || rng.Contains(cf.ToLower(r)) || rng.Contains(cf.ToUpper(r)) {
				return true
			}
		} else if rng.Contains(r) {
			return true
		}
	}

	// Check Unicode properties (simplified - full implementation in Phase 4)
	for _, prop := range class.Unicode {
		if matchesUnicodeProperty(r, prop) {
			return true
		}
	}

	// Check POSIX classes
	for _, posix := range class.POSIX {
		if matchesPOSIXClass(r, posix) {
			return true
		}
	}

	return false
}

// matchesUnicodeProperty checks if a rune has a Unicode property.
func matchesUnicodeProperty(r rune, prop bytecode.UnicodeProperty) bool {
	// Simplified implementation - full Unicode property matching in Phase 4
	// For now, handle basic cases
	matched := false

	switch prop.Name {
	case "L": // Letter
		matched = isLetter(r)
	case "Lu": // Uppercase letter
		matched = isUppercase(r)
	case "Ll": // Lowercase letter
		matched = isLowercase(r)
	case "N": // Number
		matched = isNumber(r)
	case "Nd": // Decimal number
		matched = isDecimalDigit(r)
	case "Z": // Separator
		matched = isSeparator(r)
	case "Zs": // Space separator
		matched = isSpaceSeparator(r)
	default:
		// Unknown property - return false for now
		matched = false
	}

	if prop.Negated {
		matched = !matched
	}

	return matched
}

// matchesPOSIXClass checks if a rune matches a POSIX class.
func matchesPOSIXClass(r rune, posix bytecode.POSIXClass) bool {
	matched := false

	switch posix.Name {
	case "alnum":
		matched = isAlphanumeric(r)
	case "alpha":
		matched = isAlphabetic(r)
	case "ascii":
		matched = r <= 0x7F
	case "blank":
		matched = r == ' ' || r == '\t'
	case "cntrl":
		matched = isControl(r)
	case "digit":
		matched = isDecimalDigit(r)
	case "graph":
		matched = isGraphical(r)
	case "lower":
		matched = isLowercase(r)
	case "print":
		matched = isPrintable(r)
	case "punct":
		matched = isPunctuation(r)
	case "space":
		matched = isWhitespace(r)
	case "upper":
		matched = isUppercase(r)
	case "word":
		matched = isWordChar(r)
	case "xdigit":
		matched = isHexDigit(r)
	}

	if posix.Negated {
		matched = !matched
	}

	return matched
}

// MatchBackref matches a backreference to a captured group.
func MatchBackref(input engine.Input, pos int, captures []int, groupNum int, caseInsensitive bool) (bool, int) {
	// Get the captured text
	startSlot := groupNum * 2
	endSlot := groupNum*2 + 1

	if startSlot >= len(captures) || endSlot >= len(captures) {
		return false, pos
	}

	captureStart := captures[startSlot]
	captureEnd := captures[endSlot]

	// If group didn't participate, backreference matches empty string
	if captureStart < 0 || captureEnd < 0 {
		return true, pos
	}

	// Extract captured text
	capturedText := input.Substring(captureStart, captureEnd)
	if len(capturedText) == 0 {
		return true, pos
	}

	// Check if there's enough input left
	if pos+len(capturedText) > input.Len() {
		return false, pos
	}

	// Compare with input
	inputText := input.Substring(pos, pos+len(capturedText))

	if caseInsensitive {
		// Case-insensitive comparison
		if unicode.CaselessCompare(capturedText, inputText) {
			return true, pos + len(capturedText)
		}
	} else if capturedText == inputText {
		// Exact comparison
		return true, pos + len(capturedText)
	}

	return false, pos
}

// Helper functions for character classification (simplified versions)

func isLetter(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r > 0x7F && isUnicodeLetter(r))
}

func isUppercase(r rune) bool {
	return (r >= 'A' && r <= 'Z') || (r > 0x7F && isUnicodeUppercase(r))
}

func isLowercase(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r > 0x7F && isUnicodeLowercase(r))
}

func isNumber(r rune) bool {
	return (r >= '0' && r <= '9') || (r > 0x7F && isUnicodeNumber(r))
}

func isDecimalDigit(r rune) bool {
	return r >= '0' && r <= '9'
}

func isSeparator(r rune) bool {
	return r == ' ' || r == '\t' || r == '\n' || r == '\r' || (r > 0x7F && isUnicodeSeparator(r))
}

func isSpaceSeparator(r rune) bool {
	return r == ' ' || r == '\t' || (r > 0x7F && isUnicodeSpaceSeparator(r))
}

func isAlphanumeric(r rune) bool {
	return isLetter(r) || isDecimalDigit(r)
}

func isAlphabetic(r rune) bool {
	return isLetter(r)
}

func isControl(r rune) bool {
	return (r >= 0 && r <= 0x1F) || r == 0x7F
}

func isGraphical(r rune) bool {
	return r > ' ' && r != 0x7F
}

func isPrintable(r rune) bool {
	return r >= ' ' && r != 0x7F
}

func isPunctuation(r rune) bool {
	return (r >= '!' && r <= '/') || (r >= ':' && r <= '@') ||
		(r >= '[' && r <= '`') || (r >= '{' && r <= '~')
}

func isWhitespace(r rune) bool {
	return r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '\f' || r == '\v'
}

func isWordChar(r rune) bool {
	return isAlphanumeric(r) || r == '_'
}

func isHexDigit(r rune) bool {
	return (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')
}

// Unicode character classification stubs (to be fully implemented in Phase 4)

func isUnicodeLetter(r rune) bool {
	// Simplified - will use Unicode tables in Phase 4
	return r >= 0x00AA && r <= 0x10FFFF
}

func isUnicodeUppercase(r rune) bool {
	return false // Stub
}

func isUnicodeLowercase(r rune) bool {
	return false // Stub
}

func isUnicodeNumber(r rune) bool {
	return false // Stub
}

func isUnicodeSeparator(r rune) bool {
	return r == 0xA0 || r == 0x1680 || (r >= 0x2000 && r <= 0x200A) ||
		r == 0x202F || r == 0x205F || r == 0x3000
}

func isUnicodeSpaceSeparator(r rune) bool {
	return isUnicodeSeparator(r)
}
