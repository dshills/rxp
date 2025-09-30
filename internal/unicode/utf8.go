package unicode

import "unicode/utf8"

// utf8Validator implements UTF8Validator interface.
type utf8Validator struct{}

// NewUTF8Validator creates a new UTF-8 validator.
func NewUTF8Validator() UTF8Validator {
	return &utf8Validator{}
}

// IsValid returns true if the byte sequence is valid UTF-8.
func (v *utf8Validator) IsValid(data []byte) bool {
	return utf8.Valid(data)
}

// ValidateString returns true if the string is valid UTF-8.
func (v *utf8Validator) ValidateString(s string) bool {
	return utf8.ValidString(s)
}

// NextRune decodes the next rune starting at pos.
func (v *utf8Validator) NextRune(text string, pos int) (r rune, size int, valid bool) {
	if pos >= len(text) {
		return 0, 0, false
	}

	r, size = utf8.DecodeRuneInString(text[pos:])
	if r == utf8.RuneError {
		// Check if it's actually a RuneError or invalid UTF-8
		if size == 1 {
			// Invalid UTF-8
			return r, size, false
		}
		// Actual encoded RuneError
		return r, size, true
	}

	return r, size, true
}

// PrevRune decodes the rune before pos.
func (v *utf8Validator) PrevRune(text string, pos int) (r rune, size int, valid bool) {
	if pos <= 0 {
		return 0, 0, false
	}

	r, size = utf8.DecodeLastRuneInString(text[:pos])
	if r == utf8.RuneError {
		// Check if it's actually a RuneError or invalid UTF-8
		if size == 1 {
			// Invalid UTF-8
			return r, size, false
		}
		// Actual encoded RuneError
		return r, size, true
	}

	return r, size, true
}

// defaultUTF8Validator is the singleton instance.
var defaultUTF8Validator = NewUTF8Validator()

// GetDefaultUTF8Validator returns the default UTF-8 validator.
func GetDefaultUTF8Validator() UTF8Validator {
	return defaultUTF8Validator
}

// Helper functions

// RuneCount returns the number of runes in a string.
func RuneCount(s string) int {
	return utf8.RuneCountInString(s)
}

// ValidateAndCount validates UTF-8 and counts runes in one pass.
func ValidateAndCount(s string) (valid bool, count int) {
	count = 0
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 {
			return false, 0
		}
		count++
		i += size
	}
	return true, count
}

// EncodeRune encodes a rune to UTF-8 bytes.
func EncodeRune(r rune) []byte {
	buf := make([]byte, utf8.UTFMax)
	n := utf8.EncodeRune(buf, r)
	return buf[:n]
}

// RuneLen returns the number of bytes needed to encode a rune.
func RuneLen(r rune) int {
	return utf8.RuneLen(r)
}

// IsValidRune checks if a rune is a valid Unicode code point.
func IsValidRune(r rune) bool {
	return r >= 0 && r <= utf8.MaxRune && !IsUTF16Surrogate(r)
}

// IsUTF16Surrogate checks if a rune is a UTF-16 surrogate code point.
func IsUTF16Surrogate(r rune) bool {
	return r >= 0xD800 && r <= 0xDFFF
}

// SanitizeUTF8 replaces invalid UTF-8 sequences with the replacement character.
func SanitizeUTF8(s string) string {
	if utf8.ValidString(s) {
		return s
	}

	result := make([]rune, 0, len(s))
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 {
			// Invalid UTF-8, replace with replacement character
			result = append(result, utf8.RuneError)
			i++
		} else {
			result = append(result, r)
			i += size
		}
	}

	return string(result)
}

// FindInvalidUTF8 finds the position of the first invalid UTF-8 sequence.
func FindInvalidUTF8(s string) int {
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 {
			return i
		}
		i += size
	}
	return -1
}

// TruncateUTF8 truncates a string to at most n bytes, ensuring valid UTF-8.
func TruncateUTF8(s string, n int) string {
	if n >= len(s) {
		return s
	}

	// Back up to find a valid UTF-8 boundary
	for n > 0 && n < len(s) {
		if utf8.RuneStart(s[n]) {
			break
		}
		n--
	}

	return s[:n]
}

// ReverseUTF8 reverses a UTF-8 string by runes (not bytes).
func ReverseUTF8(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// SafeSubstring extracts a substring ensuring UTF-8 boundaries.
func SafeSubstring(s string, start, end int) string {
	if start < 0 {
		start = 0
	}
	if end > len(s) {
		end = len(s)
	}
	if start >= end {
		return ""
	}

	// Adjust start to valid UTF-8 boundary
	for start > 0 && !utf8.RuneStart(s[start]) {
		start--
	}

	// Adjust end to valid UTF-8 boundary
	for end > start && end < len(s) && !utf8.RuneStart(s[end]) {
		end--
	}

	return s[start:end]
}

// UTF-8 byte classification

// IsUTF8Start checks if a byte is a UTF-8 start byte.
func IsUTF8Start(b byte) bool {
	return utf8.RuneStart(b)
}

// IsUTF8Continuation checks if a byte is a UTF-8 continuation byte.
func IsUTF8Continuation(b byte) bool {
	return b&0xC0 == 0x80
}

// CountUTF8Bytes returns the number of bytes in a UTF-8 sequence based on the first byte.
func CountUTF8Bytes(b byte) int {
	if b < 0x80 {
		return 1
	}
	if b < 0xC0 {
		return 0 // Continuation byte
	}
	if b < 0xE0 {
		return 2
	}
	if b < 0xF0 {
		return 3
	}
	if b < 0xF8 {
		return 4
	}
	return 0 // Invalid
}

// DecodeUTF8Sequence decodes a UTF-8 sequence starting at pos, with detailed error info.
func DecodeUTF8Sequence(data []byte, pos int) (r rune, size int, err error) {
	if pos >= len(data) {
		return 0, 0, &UTF8Error{Position: pos, Message: "position out of range"}
	}

	r, size = utf8.DecodeRune(data[pos:])
	if r == utf8.RuneError {
		if size == 1 {
			return r, size, &UTF8Error{
				Position: pos,
				Message:  "invalid UTF-8 sequence",
				Byte:     data[pos],
			}
		}
	}

	return r, size, nil
}

// UTF8Error represents a UTF-8 validation error.
type UTF8Error struct {
	Position int
	Message  string
	Byte     byte
}

func (e *UTF8Error) Error() string {
	return e.Message
}

// AnalyzeUTF8 provides detailed analysis of a UTF-8 string.
type UTF8Analysis struct {
	Valid        bool
	RuneCount    int
	ByteCount    int
	InvalidCount int
	FirstInvalid int
	ASCIIOnly    bool
	MaxRuneSize  int
}

// AnalyzeUTF8String performs detailed UTF-8 analysis.
func AnalyzeUTF8String(s string) UTF8Analysis {
	analysis := UTF8Analysis{
		Valid:        true,
		ByteCount:    len(s),
		FirstInvalid: -1,
		ASCIIOnly:    true,
		MaxRuneSize:  1,
	}

	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])

		if r == utf8.RuneError && size == 1 {
			analysis.Valid = false
			analysis.InvalidCount++
			if analysis.FirstInvalid < 0 {
				analysis.FirstInvalid = i
			}
		}

		if r > 0x7F {
			analysis.ASCIIOnly = false
		}

		if size > analysis.MaxRuneSize {
			analysis.MaxRuneSize = size
		}

		analysis.RuneCount++
		i += size
	}

	return analysis
}

// BenchmarkUTF8Performance provides performance metrics for UTF-8 operations.
func BenchmarkUTF8Performance(s string) map[string]int64 {
	// This would contain actual benchmarking code
	// For now, return placeholder
	return map[string]int64{
		"runeCount":   int64(utf8.RuneCountInString(s)),
		"byteCount":   int64(len(s)),
		"avgRuneSize": int64(len(s)) / int64(utf8.RuneCountInString(s)),
	}
}
