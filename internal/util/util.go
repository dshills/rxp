// Package util provides utility functions used throughout the rxp package.
//
// This includes UTF-8 handling, escape sequence processing, and other
// common operations.
package util

import (
	"unicode/utf8"
)

// DecodeRune decodes a UTF-8 rune starting at position pos in the string.
//
// Returns the rune, the number of bytes consumed, and whether the decoding
// was successful. If the encoding is invalid, returns utf8.RuneError.
func DecodeRune(s string, pos int) (r rune, size int, valid bool) {
	if pos < 0 || pos >= len(s) {
		return 0, 0, false
	}

	r, size = utf8.DecodeRuneInString(s[pos:])
	if r == utf8.RuneError && size == 1 {
		return r, size, false
	}
	return r, size, true
}

// DecodeLastRune decodes the last UTF-8 rune before position pos.
//
// Returns the rune, the number of bytes it occupied, and whether the
// decoding was successful.
func DecodeLastRune(s string, pos int) (r rune, size int, valid bool) {
	if pos <= 0 || pos > len(s) {
		return 0, 0, false
	}

	r, size = utf8.DecodeLastRuneInString(s[:pos])
	if r == utf8.RuneError && size == 1 {
		return r, size, false
	}
	return r, size, true
}

// IsValidUTF8 returns true if the string is valid UTF-8.
func IsValidUTF8(s string) bool {
	return utf8.ValidString(s)
}

// IsValidUTF8Bytes returns true if the byte slice is valid UTF-8.
func IsValidUTF8Bytes(b []byte) bool {
	return utf8.Valid(b)
}

// RuneCount returns the number of runes in the string.
func RuneCount(s string) int {
	return utf8.RuneCountInString(s)
}

// ParseHexEscape parses a hexadecimal escape sequence.
//
// Supports \xHH, \x{HHHH}, and \uHHHH formats.
// Returns the rune value, the number of bytes consumed, and whether parsing succeeded.
func ParseHexEscape(s string, pos int, maxDigits int) (r rune, size int, ok bool) {
	if pos >= len(s) {
		return 0, 0, false
	}

	// Handle \x{...} format
	if s[pos] == '{' {
		pos++
		start := pos
		for pos < len(s) && s[pos] != '}' {
			if !isHexDigit(s[pos]) {
				return 0, 0, false
			}
			pos++
		}
		if pos >= len(s) {
			return 0, 0, false
		}
		hexStr := s[start:pos]
		if len(hexStr) == 0 || len(hexStr) > 8 {
			return 0, 0, false
		}
		val := int32(0)
		for i := 0; i < len(hexStr); i++ {
			val = val*16 + hexValue(hexStr[i])
		}
		return rune(val), pos - start + 2, true // +2 for { and }
	}

	// Handle fixed-length hex escape
	if pos+maxDigits > len(s) {
		return 0, 0, false
	}
	val := int32(0)
	for i := 0; i < maxDigits; i++ {
		if !isHexDigit(s[pos+i]) {
			return 0, 0, false
		}
		val = val*16 + hexValue(s[pos+i])
	}
	return rune(val), maxDigits, true
}

// ParseOctalEscape parses an octal escape sequence \NNN.
//
// Returns the rune value, the number of bytes consumed, and whether parsing succeeded.
func ParseOctalEscape(s string, pos int, maxDigits int) (r rune, size int, ok bool) {
	if pos >= len(s) {
		return 0, 0, false
	}

	val := int32(0)
	count := 0
	for count < maxDigits && pos+count < len(s) {
		ch := s[pos+count]
		if ch < '0' || ch > '7' {
			break
		}
		val = val*8 + int32(ch-'0')
		count++
	}

	if count == 0 {
		return 0, 0, false
	}
	if val > 0x10FFFF {
		return 0, 0, false
	}
	return rune(val), count, true
}

// ParseEscape parses a backslash escape sequence.
//
// Returns the rune value, the number of bytes consumed (including the backslash),
// and whether parsing succeeded.
func ParseEscape(s string, pos int) (r rune, size int, ok bool) {
	if pos >= len(s) || s[pos] != '\\' {
		return 0, 0, false
	}
	pos++
	if pos >= len(s) {
		return 0, 0, false
	}

	ch := s[pos]
	switch ch {
	case 'a':
		return '\a', 2, true
	case 'b':
		return '\b', 2, true
	case 'f':
		return '\f', 2, true
	case 'n':
		return '\n', 2, true
	case 'r':
		return '\r', 2, true
	case 't':
		return '\t', 2, true
	case 'v':
		return '\v', 2, true
	case '\\':
		return '\\', 2, true
	case 'x':
		if r, size, ok := ParseHexEscape(s, pos+1, 2); ok {
			return r, size + 2, true
		}
		return 0, 0, false
	case 'u':
		if r, size, ok := ParseHexEscape(s, pos+1, 4); ok {
			return r, size + 2, true
		}
		return 0, 0, false
	case '0', '1', '2', '3', '4', '5', '6', '7':
		if r, size, ok := ParseOctalEscape(s, pos, 3); ok {
			return r, size + 1, true
		}
		return 0, 0, false
	default:
		// For other characters, the escape is the character itself
		return rune(ch), 2, true
	}
}

// isHexDigit returns true if the byte is a hexadecimal digit.
func isHexDigit(b byte) bool {
	return (b >= '0' && b <= '9') || (b >= 'a' && b <= 'f') || (b >= 'A' && b <= 'F')
}

// hexValue returns the numeric value of a hex digit.
func hexValue(b byte) int32 {
	if b >= '0' && b <= '9' {
		return int32(b - '0')
	}
	if b >= 'a' && b <= 'f' {
		return int32(b - 'a' + 10)
	}
	if b >= 'A' && b <= 'F' {
		return int32(b - 'A' + 10)
	}
	return 0
}

// IsWordChar returns true if the byte is a word character in ASCII mode.
func IsWordChar(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '_'
}

// IsDigit returns true if the byte is a decimal digit.
func IsDigit(b byte) bool {
	return b >= '0' && b <= '9'
}

// IsSpace returns true if the byte is ASCII whitespace.
func IsSpace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r' || b == '\f' || b == '\v'
}

// IsLetter returns true if the byte is an ASCII letter.
func IsLetter(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

// ToLower converts an ASCII letter to lowercase.
func ToLower(b byte) byte {
	if b >= 'A' && b <= 'Z' {
		return b + ('a' - 'A')
	}
	return b
}

// ToUpper converts an ASCII letter to uppercase.
func ToUpper(b byte) byte {
	if b >= 'a' && b <= 'z' {
		return b - ('a' - 'A')
	}
	return b
}

// Min returns the minimum of two integers.
func Min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// Max returns the maximum of two integers.
func Max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// Clamp clamps a value between min and max.
func Clamp(val, min, max int) int {
	if val < min {
		return min
	}
	if val > max {
		return max
	}
	return val
}
