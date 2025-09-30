// Package unicode provides Unicode character property support for PCRE2 patterns.
//
// This package handles Unicode property matching (\p{...}), case folding,
// grapheme clusters, and other Unicode-aware operations. The property data
// is generated from the Unicode Character Database.
package unicode

// Property is the interface for Unicode property matchers.
//
// Implementations test whether a rune has a specific Unicode property.
type Property interface {
	// Contains returns true if the rune has this property.
	Contains(r rune) bool

	// Name returns the property name for debugging.
	Name() string
}

// PropertyMatcher creates property matchers from property names and values.
type PropertyMatcher interface {
	// GetProperty returns a property matcher for the given name and value.
	//
	// For general categories, name is "gc" or the category abbreviation
	// (e.g., "Lu", "Ll"). For scripts, name is "Script" and value is the
	// script name (e.g., "Greek", "Cyrillic"). For blocks, name is "Block"
	// or "In" and value is the block name.
	//
	// Returns nil if the property is not recognized.
	GetProperty(name, value string) Property

	// GetCategory returns a property matcher for a general category.
	//
	// Categories include: L, Lu, Ll, Lt, Lm, Lo, M, Mn, Mc, Me, N, Nd, Nl,
	// No, P, Pc, Pd, Ps, Pe, Pi, Pf, Po, S, Sm, Sc, Sk, So, Z, Zs, Zl, Zp,
	// C, Cc, Cf, Cs, Co, Cn.
	GetCategory(category string) Property

	// GetScript returns a property matcher for a Unicode script.
	//
	// Scripts include: Latin, Greek, Cyrillic, Arabic, Hebrew, etc.
	GetScript(script string) Property

	// GetBlock returns a property matcher for a Unicode block.
	//
	// Blocks include: BasicLatin, Latin-1Supplement, GreekandCoptic, etc.
	GetBlock(block string) Property

	// GetBinaryProperty returns a matcher for a binary property.
	//
	// Binary properties include: Alphabetic, Lowercase, Uppercase, White_Space,
	// Hex_Digit, ASCII_Hex_Digit, etc.
	GetBinaryProperty(property string) Property
}

// CaseFolding provides Unicode case folding operations.
//
// Case folding is used for case-insensitive matching and is more complex
// than simple toLower/toUpper operations for Unicode.
type CaseFolding interface {
	// SimpleFold returns the simple case fold of a rune.
	//
	// Simple folding maps a single rune to a single rune.
	SimpleFold(r rune) rune

	// FullFold returns the full case fold of a rune.
	//
	// Full folding may produce multiple runes (e.g., ß -> ss).
	FullFold(r rune) []rune

	// CaselessMatch returns true if two runes match case-insensitively.
	CaselessMatch(r1, r2 rune) bool

	// ToLower returns the lowercase form of a rune.
	ToLower(r rune) rune

	// ToUpper returns the uppercase form of a rune.
	ToUpper(r rune) rune

	// ToTitle returns the titlecase form of a rune.
	ToTitle(r rune) rune
}

// GraphemeCluster provides support for Unicode grapheme clusters.
//
// A grapheme cluster is a user-perceived character that may consist of
// multiple codepoints (e.g., a base character plus combining marks).
type GraphemeCluster interface {
	// NextBoundary finds the next grapheme cluster boundary after pos.
	//
	// Returns the position of the boundary, or len(text) if at the end.
	NextBoundary(text string, pos int) int

	// PrevBoundary finds the previous grapheme cluster boundary before pos.
	//
	// Returns the position of the boundary, or 0 if at the start.
	PrevBoundary(text string, pos int) int

	// IsBoundary returns true if there is a grapheme boundary at pos.
	IsBoundary(text string, pos int) bool
}

// NewlineRecognizer identifies different types of newline sequences.
//
// PCRE2 supports multiple newline conventions (CR, LF, CRLF, and various
// Unicode newline characters).
type NewlineRecognizer interface {
	// IsNewline returns true if the byte at pos starts a newline sequence.
	//
	// For CRLF mode, this checks for CR, LF, or CRLF.
	// For Unicode mode, this checks for CR, LF, VT, FF, NEL, LS, PS, and CRLF.
	IsNewline(text string, pos int) bool

	// NewlineLength returns the length of the newline sequence starting at pos.
	//
	// Returns 0 if pos is not at a newline.
	NewlineLength(text string, pos int) int

	// NextNewline finds the next newline in the text starting from pos.
	//
	// Returns the position of the newline, or -1 if not found.
	NextNewline(text string, pos int) int

	// PrevNewline finds the previous newline before pos.
	//
	// Returns the position of the newline, or -1 if not found.
	PrevNewline(text string, pos int) int
}

// NewlineMode specifies which characters are recognized as newlines.
type NewlineMode int

const (
	NewlineCR NewlineMode = iota
	NewlineLF
	NewlineCRLF
	NewlineAnyCRLF
	NewlineAny
	NewlineNUL
)

// UTF8Validator validates UTF-8 encoding.
//
// In UTF mode, the engine must validate that input is valid UTF-8 and
// handle encoding errors appropriately.
type UTF8Validator interface {
	// IsValid returns true if the byte sequence is valid UTF-8.
	IsValid(data []byte) bool

	// ValidateString returns true if the string is valid UTF-8.
	ValidateString(s string) bool

	// NextRune decodes the next rune starting at pos.
	//
	// Returns the rune, its size in bytes, and true if valid.
	// Returns 0, 0, false if invalid UTF-8.
	NextRune(text string, pos int) (r rune, size int, valid bool)

	// PrevRune decodes the rune before pos.
	//
	// Returns the rune, its size in bytes, and true if valid.
	PrevRune(text string, pos int) (r rune, size int, valid bool)
}

// GeneralCategory represents a Unicode general category.
type GeneralCategory int

const (
	// Letter categories
	CategoryLu GeneralCategory = iota // Uppercase letter
	CategoryLl                        // Lowercase letter
	CategoryLt                        // Titlecase letter
	CategoryLm                        // Modifier letter
	CategoryLo                        // Other letter

	// Mark categories
	CategoryMn // Nonspacing mark
	CategoryMc // Spacing mark
	CategoryMe // Enclosing mark

	// Number categories
	CategoryNd // Decimal number
	CategoryNl // Letter number
	CategoryNo // Other number

	// Punctuation categories
	CategoryPc // Connector punctuation
	CategoryPd // Dash punctuation
	CategoryPs // Open punctuation
	CategoryPe // Close punctuation
	CategoryPi // Initial punctuation
	CategoryPf // Final punctuation
	CategoryPo // Other punctuation

	// Symbol categories
	CategorySm // Math symbol
	CategorySc // Currency symbol
	CategorySk // Modifier symbol
	CategorySo // Other symbol

	// Separator categories
	CategoryZs // Space separator
	CategoryZl // Line separator
	CategoryZp // Paragraph separator

	// Other categories
	CategoryCc // Control
	CategoryCf // Format
	CategoryCs // Surrogate
	CategoryCo // Private use
	CategoryCn // Unassigned
)

// POSIXClass represents a POSIX character class.
type POSIXClass int

const (
	POSIXAlnum POSIXClass = iota
	POSIXAlpha
	POSIXASCII
	POSIXBlank
	POSIXCntrl
	POSIXDigit
	POSIXGraph
	POSIXLower
	POSIXPrint
	POSIXPunct
	POSIXSpace
	POSIXUpper
	POSIXWord
	POSIXXDigit
)

// POSIXClassMatcher returns a property matcher for a POSIX class.
func POSIXClassMatcher(class POSIXClass) Property {
	// This will be implemented with generated tables in Phase 4
	return nil
}

// IsWordChar returns true if the rune is a word character.
//
// In Unicode mode, this includes all letters, decimal numbers, and underscore.
// In ASCII mode, this is [a-zA-Z0-9_].
func IsWordChar(r rune, unicode bool) bool {
	if unicode {
		// Will use Unicode property tables
		return false
	}
	return (r >= 'a' && r <= 'z') ||
		(r >= 'A' && r <= 'Z') ||
		(r >= '0' && r <= '9') ||
		r == '_'
}

// IsDigit returns true if the rune is a decimal digit.
//
// In Unicode mode, this includes all Unicode decimal numbers.
// In ASCII mode, this is [0-9].
func IsDigit(r rune, unicode bool) bool {
	if unicode {
		// Will use Unicode property tables
		return false
	}
	return r >= '0' && r <= '9'
}

// IsSpace returns true if the rune is whitespace.
//
// In Unicode mode, this includes all Unicode space characters.
// In ASCII mode, this is [ \t\n\r\f\v].
func IsSpace(r rune, unicode bool) bool {
	if unicode {
		// Will use Unicode property tables
		return false
	}
	return r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '\f' || r == '\v'
}

// IsHSpace returns true if the rune is horizontal whitespace.
func IsHSpace(r rune) bool {
	return r == ' ' || r == '\t' || r == 0xA0 || r == 0x1680 ||
		(r >= 0x2000 && r <= 0x200A) || r == 0x202F || r == 0x205F || r == 0x3000
}

// IsVSpace returns true if the rune is vertical whitespace.
func IsVSpace(r rune) bool {
	return r == '\n' || r == '\v' || r == '\f' || r == '\r' ||
		r == 0x85 || r == 0x2028 || r == 0x2029
}
