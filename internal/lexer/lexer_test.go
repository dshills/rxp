package lexer

import (
	"testing"
)

func TestLexer_BasicTokens(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    []TokenType
		wantErr bool
	}{
		{
			name:  "simple literal",
			input: "abc",
			want:  []TokenType{TokenLiteral, TokenLiteral, TokenLiteral, TokenEOF},
		},
		{
			name:  "metacharacters",
			input: ".*+?",
			want:  []TokenType{TokenDot, TokenStar, TokenPlus, TokenQuestion, TokenEOF},
		},
		{
			name:  "anchors",
			input: "^abc$",
			want:  []TokenType{TokenCaret, TokenLiteral, TokenLiteral, TokenLiteral, TokenDollar, TokenEOF},
		},
		{
			name:  "alternation",
			input: "a|b|c",
			want:  []TokenType{TokenLiteral, TokenPipe, TokenLiteral, TokenPipe, TokenLiteral, TokenEOF},
		},
		{
			name:  "groups",
			input: "(abc)",
			want:  []TokenType{TokenLParen, TokenLiteral, TokenLiteral, TokenLiteral, TokenRParen, TokenEOF},
		},
		{
			name:  "character class",
			input: "[abc]",
			want:  []TokenType{TokenLBracket, TokenLiteral, TokenLiteral, TokenLiteral, TokenRBracket, TokenEOF},
		},
		{
			name:  "quantifiers",
			input: "a{2,5}",
			want:  []TokenType{TokenLiteral, TokenLBrace, TokenLiteral, TokenComma, TokenLiteral, TokenRBrace, TokenEOF},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := New(tt.input)
			got := []TokenType{}

			for {
				tok, err := l.Next()
				if err != nil && !tt.wantErr {
					t.Fatalf("unexpected error: %v", err)
				}
				got = append(got, tok.Type)
				if tok.Type == TokenEOF {
					break
				}
			}

			if len(got) != len(tt.want) {
				t.Errorf("token count = %d, want %d", len(got), len(tt.want))
				t.Errorf("got tokens: %v", got)
				t.Errorf("want tokens: %v", tt.want)
				return
			}

			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("token[%d] = %v, want %v", i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestLexer_EscapeSequences(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []TokenType
	}{
		{
			name:  "shorthand classes",
			input: `\d\w\s`,
			want:  []TokenType{TokenEscapeDigit, TokenEscapeWord, TokenEscapeSpace, TokenEOF},
		},
		{
			name:  "negated shorthand classes",
			input: `\D\W\S`,
			want:  []TokenType{TokenEscapeNonDigit, TokenEscapeNonWord, TokenEscapeNonSpace, TokenEOF},
		},
		{
			name:  "horizontal and vertical space",
			input: `\h\H\v\V`,
			want:  []TokenType{TokenEscapeHSpace, TokenEscapeNonHSpace, TokenEscapeVSpace, TokenEscapeNonVSpace, TokenEOF},
		},
		{
			name:  "anchors",
			input: `\A\z\Z\b\B\G`,
			want:  []TokenType{TokenAnchorStartText, TokenAnchorEndText, TokenAnchorEndTextOpt, TokenAnchorWordBound, TokenAnchorNonWordBound, TokenAnchorStartMatch, TokenEOF},
		},
		{
			name:  "special escapes",
			input: `\N\R`,
			want:  []TokenType{TokenEscapeNonNewline, TokenEscapeNewlineSeq, TokenEOF},
		},
		{
			name:  "literal escapes",
			input: `\n\t\r`,
			want:  []TokenType{TokenLiteral, TokenLiteral, TokenLiteral, TokenEOF},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := New(tt.input)
			got := []TokenType{}

			for {
				tok, err := l.Next()
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				got = append(got, tok.Type)
				if tok.Type == TokenEOF {
					break
				}
			}

			if len(got) != len(tt.want) {
				t.Errorf("token count = %d, want %d", len(got), len(tt.want))
				return
			}

			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("token[%d] = %v, want %v", i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestLexer_Groups(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []TokenType
	}{
		{
			name:  "non-capturing group",
			input: "(?:abc)",
			want:  []TokenType{TokenGroupNonCapture, TokenLiteral, TokenLiteral, TokenLiteral, TokenRParen, TokenEOF},
		},
		{
			name:  "atomic group",
			input: "(?>abc)",
			want:  []TokenType{TokenGroupAtomic, TokenLiteral, TokenLiteral, TokenLiteral, TokenRParen, TokenEOF},
		},
		{
			name:  "positive lookahead",
			input: "(?=abc)",
			want:  []TokenType{TokenGroupLookahead, TokenLiteral, TokenLiteral, TokenLiteral, TokenRParen, TokenEOF},
		},
		{
			name:  "negative lookahead",
			input: "(?!abc)",
			want:  []TokenType{TokenGroupNegLookahead, TokenLiteral, TokenLiteral, TokenLiteral, TokenRParen, TokenEOF},
		},
		{
			name:  "positive lookbehind",
			input: "(?<=abc)",
			want:  []TokenType{TokenGroupLookbehind, TokenLiteral, TokenLiteral, TokenLiteral, TokenRParen, TokenEOF},
		},
		{
			name:  "negative lookbehind",
			input: "(?<!abc)",
			want:  []TokenType{TokenGroupNegLookbehind, TokenLiteral, TokenLiteral, TokenLiteral, TokenRParen, TokenEOF},
		},
		{
			name:  "named group angle brackets",
			input: "(?<name>abc)",
			want:  []TokenType{TokenGroupNamedStart, TokenLiteral, TokenLiteral, TokenLiteral, TokenLiteral, TokenGT, TokenLiteral, TokenLiteral, TokenLiteral, TokenRParen, TokenEOF},
		},
		{
			name:  "branch reset",
			input: "(?|a|b)",
			want:  []TokenType{TokenGroupBranchReset, TokenLiteral, TokenPipe, TokenLiteral, TokenRParen, TokenEOF},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := New(tt.input)
			got := []TokenType{}

			for {
				tok, err := l.Next()
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				got = append(got, tok.Type)
				if tok.Type == TokenEOF {
					break
				}
			}

			if len(got) != len(tt.want) {
				t.Errorf("token count = %d, want %d", len(got), len(tt.want))
				t.Errorf("got: %v", got)
				t.Errorf("want: %v", tt.want)
				return
			}

			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("token[%d] = %v, want %v", i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestLexer_Backreferences(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []struct {
			typ   TokenType
			value string
		}
	}{
		{
			name:  "numeric backreference",
			input: `\1`,
			want: []struct {
				typ   TokenType
				value string
			}{
				{TokenBackref, "1"},
				{TokenEOF, ""},
			},
		},
		{
			name:  "g backreference",
			input: `\g1`,
			want: []struct {
				typ   TokenType
				value string
			}{
				{TokenBackref, "1"},
				{TokenEOF, ""},
			},
		},
		{
			name:  "g brace backreference",
			input: `\g{10}`,
			want: []struct {
				typ   TokenType
				value string
			}{
				{TokenBackref, "10"},
				{TokenEOF, ""},
			},
		},
		{
			name:  "named backreference k",
			input: `\k<name>`,
			want: []struct {
				typ   TokenType
				value string
			}{
				{TokenNamedBackref, "name"},
				{TokenEOF, ""},
			},
		},
		{
			name:  "named backreference quote",
			input: `\k'name'`,
			want: []struct {
				typ   TokenType
				value string
			}{
				{TokenNamedBackref, "name"},
				{TokenEOF, ""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := New(tt.input)

			for i, want := range tt.want {
				tok, err := l.Next()
				if err != nil {
					t.Fatalf("unexpected error at token %d: %v", i, err)
				}

				if tok.Type != want.typ {
					t.Errorf("token[%d].Type = %v, want %v", i, tok.Type, want.typ)
				}
				if tok.Value != want.value {
					t.Errorf("token[%d].Value = %q, want %q", i, tok.Value, want.value)
				}
			}
		})
	}
}

func TestLexer_Verbs(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  TokenType
	}{
		{"accept", "(*ACCEPT)", TokenVerbAccept},
		{"fail", "(*FAIL)", TokenVerbFail},
		{"fail short", "(*F)", TokenVerbFail},
		{"commit", "(*COMMIT)", TokenVerbCommit},
		{"prune", "(*PRUNE)", TokenVerbPrune},
		{"skip", "(*SKIP)", TokenVerbSkip},
		{"then", "(*THEN)", TokenVerbThen},
		{"mark", "(*MARK:NAME)", TokenVerbMark},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := New(tt.input)
			tok, err := l.Next()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if tok.Type != tt.want {
				t.Errorf("token type = %v, want %v", tok.Type, tt.want)
			}
		})
	}
}

func TestLexer_GlobalModifiers(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  TokenType
	}{
		{"UTF", "(*UTF)", TokenGlobalUTF},
		{"UCP", "(*UCP)", TokenGlobalUCP},
		{"CRLF", "(*CRLF)", TokenGlobalCRLF},
		{"CR", "(*CR)", TokenGlobalCR},
		{"LF", "(*LF)", TokenGlobalLF},
		{"ANYCRLF", "(*ANYCRLF)", TokenGlobalANYCRLF},
		{"ANY", "(*ANY)", TokenGlobalANY},
		{"BSR_ANYCRLF", "(*BSR_ANYCRLF)", TokenGlobalBSRAnyCRLF},
		{"BSR_UNICODE", "(*BSR_UNICODE)", TokenGlobalBSRUnicode},
		{"NO_AUTO_POSSESS", "(*NO_AUTO_POSSESS)", TokenGlobalNoAutoPossess},
		{"NO_START_OPT", "(*NO_START_OPT)", TokenGlobalNoStartOpt},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := New(tt.input)
			tok, err := l.Next()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if tok.Type != tt.want {
				t.Errorf("token type = %v, want %v", tok.Type, tt.want)
			}
		})
	}
}

func TestLexer_ExtendedMode(t *testing.T) {
	input := `a b c  # comment
d e f`

	// Without extended mode
	t.Run("normal mode", func(t *testing.T) {
		l := New(input)
		tokens := []TokenType{}
		for {
			tok, err := l.Next()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			tokens = append(tokens, tok.Type)
			if tok.Type == TokenEOF {
				break
			}
		}

		// Should have all characters including spaces and #
		if len(tokens) < 10 {
			t.Errorf("expected many tokens, got %d", len(tokens))
		}
	})

	// With extended mode
	t.Run("extended mode", func(t *testing.T) {
		l := New(input)
		l.SetExtended(true)

		tokens := []TokenType{}
		for {
			tok, err := l.Next()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			tokens = append(tokens, tok.Type)
			if tok.Type == TokenEOF {
				break
			}
		}

		// Should only have a, b, c, d, e, f, EOF = 7 tokens
		want := []TokenType{
			TokenLiteral, TokenLiteral, TokenLiteral,
			TokenLiteral, TokenLiteral, TokenLiteral,
			TokenEOF,
		}

		if len(tokens) != len(want) {
			t.Errorf("token count = %d, want %d", len(tokens), len(want))
			t.Errorf("got: %v", tokens)
			return
		}

		for i := range tokens {
			if tokens[i] != want[i] {
				t.Errorf("token[%d] = %v, want %v", i, tokens[i], want[i])
			}
		}
	})
}

func TestLexer_Peek(t *testing.T) {
	l := New("abc")

	// Peek should return the same token multiple times
	tok1, err := l.Peek()
	if err != nil {
		t.Fatalf("first peek failed: %v", err)
	}

	tok2, err := l.Peek()
	if err != nil {
		t.Fatalf("second peek failed: %v", err)
	}

	if tok1.Type != tok2.Type || tok1.Value != tok2.Value {
		t.Errorf("peek returned different tokens: %v vs %v", tok1, tok2)
	}

	// Next should return the peeked token
	tok3, err := l.Next()
	if err != nil {
		t.Fatalf("next failed: %v", err)
	}

	if tok3.Type != tok1.Type || tok3.Value != tok1.Value {
		t.Errorf("next returned different token than peek: %v vs %v", tok3, tok1)
	}
}

func TestLexer_All(t *testing.T) {
	l := New("a.b+")
	tokens, err := l.All()
	if err != nil {
		t.Fatalf("All() failed: %v", err)
	}

	want := []TokenType{TokenLiteral, TokenDot, TokenLiteral, TokenPlus, TokenEOF}
	got := make([]TokenType, len(tokens))
	for i, tok := range tokens {
		got[i] = tok.Type
	}

	if len(got) != len(want) {
		t.Errorf("token count = %d, want %d", len(got), len(want))
		return
	}

	for i := range got {
		if got[i] != want[i] {
			t.Errorf("token[%d] = %v, want %v", i, got[i], want[i])
		}
	}
}

func TestLexer_PositionTracking(t *testing.T) {
	input := "abc\ndef"
	l := New(input)

	// First token should be at line 1, column 1
	tok1, err := l.Next()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tok1.Line != 1 {
		t.Errorf("first token line = %d, want 1", tok1.Line)
	}

	// Consume all tokens to move to next line
	for i := 0; i < 3; i++ {
		_, _ = l.Next()
	}

	// Token after newline should be at line 2
	tok2, err := l.Next()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tok2.Line != 2 {
		t.Errorf("token after newline line = %d, want 2", tok2.Line)
	}
}
