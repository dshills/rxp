package lexer

import (
	"testing"
)

func TestLexer_HexEscape(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:  "2-digit hex",
			input: `\x41`,
			want:  "A",
		},
		{
			name:  "2-digit hex lowercase",
			input: `\x61`,
			want:  "a",
		},
		{
			name:  "braced hex",
			input: `\x{41}`,
			want:  "A",
		},
		{
			name:  "multi-digit braced hex",
			input: `\x{1F600}`,
			want:  "😀",
		},
		{
			name:  "null byte",
			input: `\x00`,
			want:  "\x00",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := New(tt.input)
			tok, err := l.Next()

			if (err != nil) != tt.wantErr {
				t.Errorf("error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if err != nil {
				return
			}

			if tok.Type != TokenLiteral {
				t.Errorf("token type = %v, want TokenLiteral", tok.Type)
				return
			}

			if tok.Value != tt.want {
				t.Errorf("value = %q, want %q", tok.Value, tt.want)
			}
		})
	}
}

func TestLexer_UnicodeEscape(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:  "basic unicode",
			input: `\u{41}`,
			want:  "A",
		},
		{
			name:  "emoji",
			input: `\u{1F4A9}`,
			want:  "💩",
		},
		{
			name:  "four digit",
			input: `\u{0041}`,
			want:  "A",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := New(tt.input)
			tok, err := l.Next()

			if (err != nil) != tt.wantErr {
				t.Errorf("error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if err != nil {
				return
			}

			if tok.Type != TokenLiteral {
				t.Errorf("token type = %v, want TokenLiteral", tok.Type)
				return
			}

			if tok.Value != tt.want {
				t.Errorf("value = %q, want %q", tok.Value, tt.want)
			}
		})
	}
}

func TestLexer_OctalEscape(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "single octal digit",
			input: `\0`,
			want:  "\x00",
		},
		{
			name:  "two octal digits",
			input: `\12`,
			want:  "\n", // \012 = 10 decimal = newline
		},
		{
			name:  "three octal digits",
			input: `\101`,
			want:  "A", // \101 = 65 decimal = 'A'
		},
		{
			name:  "max octal",
			input: `\377`,
			want:  string(rune(0xFF)), // rune 255 = 'ÿ' (properly encoded as UTF-8)
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := New(tt.input)
			tok, err := l.Next()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if tok.Type != TokenLiteral {
				t.Errorf("token type = %v, want TokenLiteral", tok.Type)
				return
			}

			if tok.Value != tt.want {
				t.Errorf("value = %q (% x), want %q (% x)", tok.Value, tok.Value, tt.want, tt.want)
			}
		})
	}
}

func TestLexer_ControlEscape(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:  "control-A",
			input: `\cA`,
			want:  "\x01",
		},
		{
			name:  "control-Z",
			input: `\cZ`,
			want:  "\x1a",
		},
		{
			name:  "control-a lowercase",
			input: `\ca`,
			want:  "\x01",
		},
		{
			name:  "control-[",
			input: `\c[`,
			want:  "\x1b", // ESC
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := New(tt.input)
			tok, err := l.Next()

			if (err != nil) != tt.wantErr {
				t.Errorf("error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if err != nil {
				return
			}

			if tok.Type != TokenLiteral {
				t.Errorf("token type = %v, want TokenLiteral", tok.Type)
				return
			}

			if tok.Value != tt.want {
				t.Errorf("value = %q (% x), want %q (% x)", tok.Value, tok.Value, tt.want, tt.want)
			}
		})
	}
}

func TestLexer_SimpleEscapes(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{`\a`, "\a"},
		{`\e`, "\x1b"},
		{`\f`, "\f"},
		{`\n`, "\n"},
		{`\r`, "\r"},
		{`\t`, "\t"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			l := New(tt.input)
			tok, err := l.Next()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if tok.Type != TokenLiteral {
				t.Errorf("token type = %v, want TokenLiteral", tok.Type)
				return
			}

			if tok.Value != tt.want {
				t.Errorf("value = %q, want %q", tok.Value, tt.want)
			}
		})
	}
}

func TestLexer_EscapedMetacharacters(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{`\.`, "."},
		{`\*`, "*"},
		{`\+`, "+"},
		{`\?`, "?"},
		{`\[`, "["},
		{`\]`, "]"},
		{`\(`, "("},
		{`\)`, ")"},
		{`\{`, "{"},
		{`\}`, "}"},
		{`\|`, "|"},
		{`\\`, "\\"},
		{`\^`, "^"},
		{`\$`, "$"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			l := New(tt.input)
			tok, err := l.Next()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if tok.Type != TokenLiteral {
				t.Errorf("token type = %v, want TokenLiteral", tok.Type)
				return
			}

			if tok.Value != tt.want {
				t.Errorf("value = %q, want %q", tok.Value, tt.want)
			}
		})
	}
}

func TestLexer_UnicodeProperty(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "general category",
			input: `\p{Lu}`,
			want:  "Lu",
		},
		{
			name:  "negated category",
			input: `\P{Lu}`,
			want:  "^Lu",
		},
		{
			name:  "script",
			input: `\p{Script=Greek}`,
			want:  "Script=Greek",
		},
		{
			name:  "block",
			input: `\p{InBasicLatin}`,
			want:  "InBasicLatin",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := New(tt.input)
			tok, err := l.Next()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if tok.Type != TokenUnicodeProperty {
				t.Errorf("token type = %v, want TokenUnicodeProperty", tok.Type)
				return
			}

			if tok.Value != tt.want {
				t.Errorf("value = %q, want %q", tok.Value, tt.want)
			}
		})
	}
}

func TestLexer_QuotedLiteral(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "basic quoted",
			input: `\Qabc\E`,
			want:  "abc",
		},
		{
			name:  "quoted with metacharacters",
			input: `\Q.*+?\E`,
			want:  ".*+?",
		},
		{
			name:  "quoted without end",
			input: `\Qabc`,
			want:  "abc",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := New(tt.input)
			tok, err := l.Next()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if tok.Type != TokenLiteral {
				t.Errorf("token type = %v, want TokenLiteral", tok.Type)
				return
			}

			if tok.Value != tt.want {
				t.Errorf("value = %q, want %q", tok.Value, tt.want)
			}
		})
	}
}

func TestParseHexEscape(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    rune
		wantErr bool
	}{
		{
			name:  "single digit",
			input: "A",
			want:  10,
		},
		{
			name:  "two digits",
			input: "41",
			want:  'A',
		},
		{
			name:  "four digits",
			input: "0041",
			want:  'A',
		},
		{
			name:  "emoji",
			input: "1F600",
			want:  '😀',
		},
		{
			name:    "invalid hex",
			input:   "ZZ",
			wantErr: true,
		},
		{
			name:    "out of range",
			input:   "110000",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseHexEscape(tt.input)

			if (err != nil) != tt.wantErr {
				t.Errorf("parseHexEscape() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && got != tt.want {
				t.Errorf("parseHexEscape() = %U, want %U", got, tt.want)
			}
		})
	}
}

func TestIsDigit(t *testing.T) {
	tests := []struct {
		ch   byte
		want bool
	}{
		{'0', true},
		{'5', true},
		{'9', true},
		{'a', false},
		{'A', false},
		{' ', false},
	}

	for _, tt := range tests {
		got := isDigit(tt.ch)
		if got != tt.want {
			t.Errorf("isDigit(%c) = %v, want %v", tt.ch, got, tt.want)
		}
	}
}

func TestIsOctalDigit(t *testing.T) {
	tests := []struct {
		ch   byte
		want bool
	}{
		{'0', true},
		{'7', true},
		{'8', false},
		{'9', false},
		{'a', false},
	}

	for _, tt := range tests {
		got := isOctalDigit(tt.ch)
		if got != tt.want {
			t.Errorf("isOctalDigit(%c) = %v, want %v", tt.ch, got, tt.want)
		}
	}
}

func TestIsHexDigit(t *testing.T) {
	tests := []struct {
		ch   byte
		want bool
	}{
		{'0', true},
		{'9', true},
		{'a', true},
		{'f', true},
		{'A', true},
		{'F', true},
		{'g', false},
		{'G', false},
		{' ', false},
	}

	for _, tt := range tests {
		got := isHexDigit(tt.ch)
		if got != tt.want {
			t.Errorf("isHexDigit(%c) = %v, want %v", tt.ch, got, tt.want)
		}
	}
}
