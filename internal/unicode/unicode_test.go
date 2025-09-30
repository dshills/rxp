package unicode

import (
	"testing"
	"unicode/utf8"
)

func TestPropertyMatcher(t *testing.T) {
	pm := NewPropertyMatcher()

	tests := []struct {
		name     string
		category string
		testChar rune
		expected bool
	}{
		{"Uppercase Lu", "Lu", 'A', true},
		{"Uppercase Lu", "Lu", 'a', false},
		{"Lowercase Ll", "Ll", 'a', true},
		{"Lowercase Ll", "Ll", 'A', false},
		{"Digit Nd", "Nd", '5', true},
		{"Digit Nd", "Nd", 'a', false},
		{"Punctuation P", "P", '.', true},
		{"Punctuation P", "P", 'a', false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			prop := pm.GetCategory(tt.category)
			if prop == nil {
				t.Fatalf("GetCategory(%q) returned nil", tt.category)
			}

			result := prop.Contains(tt.testChar)
			if result != tt.expected {
				t.Errorf("Contains(%q) = %v, expected %v", tt.testChar, result, tt.expected)
			}
		})
	}
}

func TestCaseFolding(t *testing.T) {
	cf := NewCaseFolding()

	tests := []struct {
		name  string
		r1    rune
		r2    rune
		match bool
	}{
		{"ASCII same case", 'a', 'a', true},
		{"ASCII different case", 'a', 'A', true},
		{"ASCII different case", 'A', 'a', true},
		{"ASCII different letters", 'a', 'b', false},
		{"Unicode Greek", 'α', 'Α', true},
		{"Unicode Cyrillic", 'а', 'А', true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := cf.CaselessMatch(tt.r1, tt.r2)
			if result != tt.match {
				t.Errorf("CaselessMatch(%q, %q) = %v, expected %v", tt.r1, tt.r2, result, tt.match)
			}
		})
	}
}

func TestFullFold(t *testing.T) {
	cf := NewCaseFolding()

	tests := []struct {
		name     string
		input    rune
		expected []rune
	}{
		{"ASCII lowercase", 'a', []rune{'a'}},
		{"ASCII uppercase", 'A', []rune{'a'}},
		{"German sharp s", 'ß', []rune{'s', 's'}},
		{"Ligature ff", 'ﬀ', []rune{'f', 'f'}},
		{"Ligature fi", 'ﬁ', []rune{'f', 'i'}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := cf.FullFold(tt.input)
			if len(result) != len(tt.expected) {
				t.Errorf("FullFold(%q) returned %d runes, expected %d", tt.input, len(result), len(tt.expected))
				return
			}

			for i := range result {
				if result[i] != tt.expected[i] {
					t.Errorf("FullFold(%q)[%d] = %q, expected %q", tt.input, i, result[i], tt.expected[i])
				}
			}
		})
	}
}

func TestGraphemeClusters(t *testing.T) {

	tests := []struct {
		name     string
		text     string
		expected int // Number of grapheme clusters
	}{
		{"ASCII", "hello", 5},
		{"Simple emoji", "👋", 1},
		{"Emoji with modifier", "👋🏻", 1}, // Wave + skin tone
		{"Combining marks", "é", 1},      // e + combining acute
		{"CRLF", "a\r\nb", 3},            // a, CRLF, b
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			count := CountGraphemes(tt.text)
			if count != tt.expected {
				t.Errorf("CountGraphemes(%q) = %d, expected %d", tt.text, count, tt.expected)
			}
		})
	}
}

func TestNewlineRecognizer(t *testing.T) {
	tests := []struct {
		name     string
		mode     NewlineMode
		text     string
		expected bool
	}{
		{"LF mode with LF", NewlineLF, "\n", true},
		{"LF mode with CR", NewlineLF, "\r", false},
		{"CR mode with CR", NewlineCR, "\r", true},
		{"CR mode with LF", NewlineCR, "\n", false},
		{"CRLF mode with CRLF", NewlineCRLF, "\r\n", true},
		{"AnyCRLF mode with CR", NewlineAnyCRLF, "\r", true},
		{"AnyCRLF mode with LF", NewlineAnyCRLF, "\n", true},
		{"Any mode with VT", NewlineAny, "\v", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nr := NewNewlineRecognizer(tt.mode)
			result := nr.IsNewline(tt.text, 0)
			if result != tt.expected {
				t.Errorf("IsNewline() = %v, expected %v", result, tt.expected)
			}
		})
	}
}

func TestUTF8Validator(t *testing.T) {
	v := NewUTF8Validator()

	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{"Valid ASCII", "hello", true},
		{"Valid UTF-8", "Hello, 世界", true},
		{"Valid emoji", "👋🌍", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := v.ValidateString(tt.input)
			if result != tt.expected {
				t.Errorf("ValidateString(%q) = %v, expected %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestNextRune(t *testing.T) {
	v := NewUTF8Validator()

	text := "Hello, 世界!"
	pos := 0

	// Decode "H"
	r, size, valid := v.NextRune(text, pos)
	if !valid || r != 'H' || size != 1 {
		t.Errorf("NextRune at %d: got (%q, %d, %v), expected ('H', 1, true)", pos, r, size, valid)
	}

	// Skip to Chinese character
	pos = 7 // Position of 世

	r, size, valid = v.NextRune(text, pos)
	if !valid || r != '世' || size != 3 {
		t.Errorf("NextRune at %d: got (%q, %d, %v), expected ('世', 3, true)", pos, r, size, valid)
	}
}

func TestPCRECharacterClasses(t *testing.T) {
	tests := []struct {
		name    string
		char    rune
		unicode bool
		isDigit bool
		isWord  bool
		isSpace bool
	}{
		{"ASCII digit", '5', false, true, true, false},
		{"ASCII letter", 'a', false, false, true, false},
		{"ASCII space", ' ', false, false, false, true},
		{"Unicode digit", '５', true, true, true, false}, // Full-width 5
		{"Unicode letter", 'α', true, false, true, false},
		{"Underscore", '_', false, false, true, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			digit := PCREDigit(tt.char, tt.unicode)
			if digit != tt.isDigit {
				t.Errorf("PCREDigit(%q, %v) = %v, expected %v", tt.char, tt.unicode, digit, tt.isDigit)
			}

			word := PCREWord(tt.char, tt.unicode)
			if word != tt.isWord {
				t.Errorf("PCREWord(%q, %v) = %v, expected %v", tt.char, tt.unicode, word, tt.isWord)
			}

			space := PCRESpace(tt.char, tt.unicode)
			if space != tt.isSpace {
				t.Errorf("PCRESpace(%q, %v) = %v, expected %v", tt.char, tt.unicode, space, tt.isSpace)
			}
		})
	}
}

func TestASCIIOptimizations(t *testing.T) {
	tests := []struct {
		name    string
		char    rune
		isDigit bool
		isAlpha bool
		isAlnum bool
		isWord  bool
	}{
		{"Digit 5", '5', true, false, true, true},
		{"Lower a", 'a', false, true, true, true},
		{"Upper A", 'A', false, true, true, true},
		{"Underscore", '_', false, false, false, true},
		{"Space", ' ', false, false, false, false},
		{"Non-ASCII", 'α', false, false, false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if result := isASCIIDigit(tt.char); result != tt.isDigit {
				t.Errorf("isASCIIDigit(%q) = %v, expected %v", tt.char, result, tt.isDigit)
			}

			if result := isASCIIAlpha(tt.char); result != tt.isAlpha {
				t.Errorf("isASCIIAlpha(%q) = %v, expected %v", tt.char, result, tt.isAlpha)
			}

			if result := isASCIIAlnum(tt.char); result != tt.isAlnum {
				t.Errorf("isASCIIAlnum(%q) = %v, expected %v", tt.char, result, tt.isAlnum)
			}

			if result := isASCIIWord(tt.char); result != tt.isWord {
				t.Errorf("isASCIIWord(%q) = %v, expected %v", tt.char, result, tt.isWord)
			}
		})
	}
}

func TestCaseFoldString(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"Hello", "hello"},
		{"WORLD", "world"},
		{"ß", "ss"},
		{"Straße", "strasse"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := CaseFoldString(tt.input)
			if result != tt.expected {
				t.Errorf("CaseFoldString(%q) = %q, expected %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestNormalizeNewlines(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"CRLF to LF", "a\r\nb", "a\nb"},
		{"CR to LF", "a\rb", "a\nb"},
		{"Mixed", "a\r\nb\rc\n", "a\nb\nc\n"},
		{"Already LF", "a\nb\nc", "a\nb\nc"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := NormalizeNewlines(tt.input)
			if result != tt.expected {
				t.Errorf("NormalizeNewlines(%q) = %q, expected %q", tt.input, result, tt.expected)
			}
		})
	}
}

func BenchmarkPropertyLookup(b *testing.B) {
	pm := NewPropertyMatcher()
	prop := pm.GetCategory("Lu")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		prop.Contains('A')
	}
}

func BenchmarkCaseFolding(b *testing.B) {
	cf := NewCaseFolding()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cf.CaselessMatch('a', 'A')
	}
}

func BenchmarkASCIIOptimized(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		isASCIIAlpha('a')
	}
}

func BenchmarkUTF8Decode(b *testing.B) {
	text := "Hello, 世界! こんにちは"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for pos := 0; pos < len(text); {
			_, size := utf8.DecodeRuneInString(text[pos:])
			pos += size
		}
	}
}

func BenchmarkGraphemeClusters(b *testing.B) {
	gc := NewGraphemeCluster()
	text := "Hello, 世界! 👋🏻"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		pos := 0
		for pos < len(text) {
			pos = gc.NextBoundary(text, pos)
		}
	}
}
