// Package lexer implements a tokenizer for PCRE2 regular expressions.
//
// The lexer converts a pattern string into a sequence of tokens, handling all
// PCRE2 syntax including escape sequences, character classes, quantifiers,
// groups, and special constructs.
package lexer

import "fmt"

// TokenType represents the type of a token.
type TokenType int

// Token types for PCRE2 syntax.
const (
	// Special tokens
	TokenEOF     TokenType = iota // End of pattern
	TokenError                    // Error token
	TokenLiteral                  // Literal character(s)

	// Metacharacters
	TokenDot    // .
	TokenCaret  // ^
	TokenDollar // $
	TokenPipe   // |

	// Character class boundaries
	TokenLBracket // [
	TokenRBracket // ]

	// Group boundaries
	TokenLParen // (
	TokenRParen // )

	// Quantifiers
	TokenStar     // *
	TokenPlus     // +
	TokenQuestion // ?
	TokenLBrace   // {
	TokenRBrace   // }

	// Escape sequences
	TokenEscapeDigit      // \d
	TokenEscapeNonDigit   // \D
	TokenEscapeWord       // \w
	TokenEscapeNonWord    // \W
	TokenEscapeSpace      // \s
	TokenEscapeNonSpace   // \S
	TokenEscapeHSpace     // \h (horizontal whitespace)
	TokenEscapeNonHSpace  // \H
	TokenEscapeVSpace     // \v (vertical whitespace)
	TokenEscapeNonVSpace  // \V
	TokenEscapeNonNewline // \N
	TokenEscapeNewlineSeq // \R (any newline sequence)

	// Anchors
	TokenAnchorStartText    // \A
	TokenAnchorEndText      // \z
	TokenAnchorEndTextOpt   // \Z
	TokenAnchorWordBound    // \b
	TokenAnchorNonWordBound // \B
	TokenAnchorStartMatch   // \G

	// Special group markers
	TokenGroupNonCapture    // (?:
	TokenGroupAtomic        // (?>
	TokenGroupNamedStart    // (?< or (?' or (?P<
	TokenGroupModifier      // (?i, (?m, etc.
	TokenGroupLookahead     // (?=
	TokenGroupNegLookahead  // (?!
	TokenGroupLookbehind    // (?<=
	TokenGroupNegLookbehind // (?<!
	TokenGroupConditional   // (?(
	TokenGroupBranchReset   // (?|
	TokenGroupComment       // (?#

	// Backtracking control verbs
	TokenVerbAccept // (*ACCEPT)
	TokenVerbFail   // (*FAIL) or (*F)
	TokenVerbCommit // (*COMMIT)
	TokenVerbPrune  // (*PRUNE)
	TokenVerbSkip   // (*SKIP) or (*SKIP:NAME)
	TokenVerbThen   // (*THEN) or (*THEN:NAME)
	TokenVerbMark   // (*MARK:NAME)

	// Global modifiers
	TokenGlobalUTF           // (*UTF)
	TokenGlobalUCP           // (*UCP)
	TokenGlobalCRLF          // (*CRLF)
	TokenGlobalCR            // (*CR)
	TokenGlobalLF            // (*LF)
	TokenGlobalANYCRLF       // (*ANYCRLF)
	TokenGlobalANY           // (*ANY)
	TokenGlobalBSRAnyCRLF    // (*BSR_ANYCRLF)
	TokenGlobalBSRUnicode    // (*BSR_UNICODE)
	TokenGlobalNoAutoPossess // (*NO_AUTO_POSSESS)
	TokenGlobalNoStartOpt    // (*NO_START_OPT)

	// Character class special
	TokenCharClassNegate // ^ at start of character class
	TokenCharClassRange  // - in character class
	TokenPOSIXClass      // [:alpha:], [:digit:], etc.
	TokenUnicodeProperty // \p{Lu}, \P{Sc}, etc.

	// Backreferences and subroutines
	TokenBackref      // \1, \g1, \g{1}
	TokenNamedBackref // \k<name>, \k'name', \g{name}, (?P=name)
	TokenSubroutine   // (?1), (?&name), (?P>name)
	TokenRecurse      // (?R)

	// Modifiers
	TokenModifierOn  // i, m, s, x, xx, J, U
	TokenModifierOff // -i, -m, etc.

	// Quantifier modifiers
	TokenLazy       // ? after quantifier
	TokenPossessive // + after quantifier

	// Special separators
	TokenColon     // : in groups
	TokenComma     // , in quantifiers
	TokenDash      // - in ranges
	TokenGT        // > in named groups
	TokenEqualSign // = in assertions
	TokenExclaim   // ! in assertions
)

// tokenNames provides human-readable names for token types.
var tokenNames = map[TokenType]string{
	TokenEOF:     "EOF",
	TokenError:   "ERROR",
	TokenLiteral: "LITERAL",

	TokenDot:    "DOT",
	TokenCaret:  "CARET",
	TokenDollar: "DOLLAR",
	TokenPipe:   "PIPE",

	TokenLBracket: "LBRACKET",
	TokenRBracket: "RBRACKET",

	TokenLParen: "LPAREN",
	TokenRParen: "RPAREN",

	TokenStar:     "STAR",
	TokenPlus:     "PLUS",
	TokenQuestion: "QUESTION",
	TokenLBrace:   "LBRACE",
	TokenRBrace:   "RBRACE",

	TokenEscapeDigit:      "ESCAPE_DIGIT",
	TokenEscapeNonDigit:   "ESCAPE_NON_DIGIT",
	TokenEscapeWord:       "ESCAPE_WORD",
	TokenEscapeNonWord:    "ESCAPE_NON_WORD",
	TokenEscapeSpace:      "ESCAPE_SPACE",
	TokenEscapeNonSpace:   "ESCAPE_NON_SPACE",
	TokenEscapeHSpace:     "ESCAPE_HSPACE",
	TokenEscapeNonHSpace:  "ESCAPE_NON_HSPACE",
	TokenEscapeVSpace:     "ESCAPE_VSPACE",
	TokenEscapeNonVSpace:  "ESCAPE_NON_VSPACE",
	TokenEscapeNonNewline: "ESCAPE_NON_NEWLINE",
	TokenEscapeNewlineSeq: "ESCAPE_NEWLINE_SEQ",

	TokenAnchorStartText:    "ANCHOR_START_TEXT",
	TokenAnchorEndText:      "ANCHOR_END_TEXT",
	TokenAnchorEndTextOpt:   "ANCHOR_END_TEXT_OPT",
	TokenAnchorWordBound:    "ANCHOR_WORD_BOUND",
	TokenAnchorNonWordBound: "ANCHOR_NON_WORD_BOUND",
	TokenAnchorStartMatch:   "ANCHOR_START_MATCH",

	TokenGroupNonCapture:    "GROUP_NON_CAPTURE",
	TokenGroupAtomic:        "GROUP_ATOMIC",
	TokenGroupNamedStart:    "GROUP_NAMED_START",
	TokenGroupModifier:      "GROUP_MODIFIER",
	TokenGroupLookahead:     "GROUP_LOOKAHEAD",
	TokenGroupNegLookahead:  "GROUP_NEG_LOOKAHEAD",
	TokenGroupLookbehind:    "GROUP_LOOKBEHIND",
	TokenGroupNegLookbehind: "GROUP_NEG_LOOKBEHIND",
	TokenGroupConditional:   "GROUP_CONDITIONAL",
	TokenGroupBranchReset:   "GROUP_BRANCH_RESET",
	TokenGroupComment:       "GROUP_COMMENT",

	TokenVerbAccept: "VERB_ACCEPT",
	TokenVerbFail:   "VERB_FAIL",
	TokenVerbCommit: "VERB_COMMIT",
	TokenVerbPrune:  "VERB_PRUNE",
	TokenVerbSkip:   "VERB_SKIP",
	TokenVerbThen:   "VERB_THEN",
	TokenVerbMark:   "VERB_MARK",

	TokenGlobalUTF:           "GLOBAL_UTF",
	TokenGlobalUCP:           "GLOBAL_UCP",
	TokenGlobalCRLF:          "GLOBAL_CRLF",
	TokenGlobalCR:            "GLOBAL_CR",
	TokenGlobalLF:            "GLOBAL_LF",
	TokenGlobalANYCRLF:       "GLOBAL_ANYCRLF",
	TokenGlobalANY:           "GLOBAL_ANY",
	TokenGlobalBSRAnyCRLF:    "GLOBAL_BSR_ANYCRLF",
	TokenGlobalBSRUnicode:    "GLOBAL_BSR_UNICODE",
	TokenGlobalNoAutoPossess: "GLOBAL_NO_AUTO_POSSESS",
	TokenGlobalNoStartOpt:    "GLOBAL_NO_START_OPT",

	TokenCharClassNegate: "CHARCLASS_NEGATE",
	TokenCharClassRange:  "CHARCLASS_RANGE",
	TokenPOSIXClass:      "POSIX_CLASS",
	TokenUnicodeProperty: "UNICODE_PROPERTY",

	TokenBackref:      "BACKREF",
	TokenNamedBackref: "NAMED_BACKREF",
	TokenSubroutine:   "SUBROUTINE",
	TokenRecurse:      "RECURSE",

	TokenModifierOn:  "MODIFIER_ON",
	TokenModifierOff: "MODIFIER_OFF",

	TokenLazy:       "LAZY",
	TokenPossessive: "POSSESSIVE",

	TokenColon:     "COLON",
	TokenComma:     "COMMA",
	TokenDash:      "DASH",
	TokenGT:        "GT",
	TokenEqualSign: "EQUAL",
	TokenExclaim:   "EXCLAIM",
}

// String returns a human-readable representation of the token type.
func (t TokenType) String() string {
	if name, ok := tokenNames[t]; ok {
		return name
	}
	return fmt.Sprintf("TokenType(%d)", t)
}

// Token represents a single token in the pattern.
type Token struct {
	// Type is the token type.
	Type TokenType

	// Value is the token's value (for literals, names, numbers, etc.).
	Value string

	// Position is the byte offset in the original pattern.
	Position int

	// Line is the line number (1-based).
	Line int

	// Column is the column number (1-based).
	Column int
}

// String returns a human-readable representation of the token.
func (t Token) String() string {
	if t.Value != "" {
		return fmt.Sprintf("%s(%q) at %d:%d", t.Type, t.Value, t.Line, t.Column)
	}
	return fmt.Sprintf("%s at %d:%d", t.Type, t.Line, t.Column)
}

// IsLiteral returns true if the token represents a literal character.
func (t Token) IsLiteral() bool {
	return t.Type == TokenLiteral
}

// IsEscape returns true if the token is an escape sequence.
func (t Token) IsEscape() bool {
	return t.Type >= TokenEscapeDigit && t.Type <= TokenEscapeNewlineSeq
}

// IsAnchor returns true if the token is an anchor.
func (t Token) IsAnchor() bool {
	return t.Type >= TokenAnchorStartText && t.Type <= TokenAnchorStartMatch
}

// IsQuantifier returns true if the token is a quantifier.
func (t Token) IsQuantifier() bool {
	return t.Type == TokenStar || t.Type == TokenPlus ||
		t.Type == TokenQuestion || t.Type == TokenLBrace
}

// IsGroupStart returns true if the token starts a group.
func (t Token) IsGroupStart() bool {
	return t.Type == TokenLParen ||
		(t.Type >= TokenGroupNonCapture && t.Type <= TokenGroupComment)
}
