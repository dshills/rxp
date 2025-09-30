package lexer

import (
	"testing"
)

func TestTokenType_String(t *testing.T) {
	tests := []struct {
		typ  TokenType
		want string
	}{
		{TokenEOF, "EOF"},
		{TokenLiteral, "LITERAL"},
		{TokenDot, "DOT"},
		{TokenCaret, "CARET"},
		{TokenDollar, "DOLLAR"},
		{TokenStar, "STAR"},
		{TokenPlus, "PLUS"},
		{TokenQuestion, "QUESTION"},
		{TokenEscapeDigit, "ESCAPE_DIGIT"},
		{TokenAnchorWordBound, "ANCHOR_WORD_BOUND"},
		{TokenGroupNonCapture, "GROUP_NON_CAPTURE"},
		{TokenVerbAccept, "VERB_ACCEPT"},
		{TokenGlobalUTF, "GLOBAL_UTF"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			got := tt.typ.String()
			if got != tt.want {
				t.Errorf("TokenType.String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestToken_String(t *testing.T) {
	tests := []struct {
		name string
		tok  Token
		want string
	}{
		{
			name: "literal with value",
			tok:  Token{Type: TokenLiteral, Value: "abc", Line: 1, Column: 5},
			want: "LITERAL(\"abc\") at 1:5",
		},
		{
			name: "token without value",
			tok:  Token{Type: TokenDot, Line: 2, Column: 10},
			want: "DOT at 2:10",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.tok.String()
			if got != tt.want {
				t.Errorf("Token.String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestToken_IsLiteral(t *testing.T) {
	tests := []struct {
		tok  Token
		want bool
	}{
		{Token{Type: TokenLiteral}, true},
		{Token{Type: TokenDot}, false},
		{Token{Type: TokenEscapeDigit}, false},
	}

	for _, tt := range tests {
		got := tt.tok.IsLiteral()
		if got != tt.want {
			t.Errorf("Token{%v}.IsLiteral() = %v, want %v", tt.tok.Type, got, tt.want)
		}
	}
}

func TestToken_IsEscape(t *testing.T) {
	tests := []struct {
		tok  Token
		want bool
	}{
		{Token{Type: TokenEscapeDigit}, true},
		{Token{Type: TokenEscapeWord}, true},
		{Token{Type: TokenEscapeNewlineSeq}, true},
		{Token{Type: TokenLiteral}, false},
		{Token{Type: TokenAnchorWordBound}, false},
	}

	for _, tt := range tests {
		got := tt.tok.IsEscape()
		if got != tt.want {
			t.Errorf("Token{%v}.IsEscape() = %v, want %v", tt.tok.Type, got, tt.want)
		}
	}
}

func TestToken_IsAnchor(t *testing.T) {
	tests := []struct {
		tok  Token
		want bool
	}{
		{Token{Type: TokenAnchorStartText}, true},
		{Token{Type: TokenAnchorWordBound}, true},
		{Token{Type: TokenAnchorStartMatch}, true},
		{Token{Type: TokenEscapeDigit}, false},
		{Token{Type: TokenDot}, false},
	}

	for _, tt := range tests {
		got := tt.tok.IsAnchor()
		if got != tt.want {
			t.Errorf("Token{%v}.IsAnchor() = %v, want %v", tt.tok.Type, got, tt.want)
		}
	}
}

func TestToken_IsQuantifier(t *testing.T) {
	tests := []struct {
		tok  Token
		want bool
	}{
		{Token{Type: TokenStar}, true},
		{Token{Type: TokenPlus}, true},
		{Token{Type: TokenQuestion}, true},
		{Token{Type: TokenLBrace}, true},
		{Token{Type: TokenDot}, false},
		{Token{Type: TokenLiteral}, false},
	}

	for _, tt := range tests {
		got := tt.tok.IsQuantifier()
		if got != tt.want {
			t.Errorf("Token{%v}.IsQuantifier() = %v, want %v", tt.tok.Type, got, tt.want)
		}
	}
}

func TestToken_IsGroupStart(t *testing.T) {
	tests := []struct {
		tok  Token
		want bool
	}{
		{Token{Type: TokenLParen}, true},
		{Token{Type: TokenGroupNonCapture}, true},
		{Token{Type: TokenGroupAtomic}, true},
		{Token{Type: TokenGroupComment}, true},
		{Token{Type: TokenRParen}, false},
		{Token{Type: TokenDot}, false},
	}

	for _, tt := range tests {
		got := tt.tok.IsGroupStart()
		if got != tt.want {
			t.Errorf("Token{%v}.IsGroupStart() = %v, want %v", tt.tok.Type, got, tt.want)
		}
	}
}
