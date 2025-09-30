package unicode

import (
	"unicode"
	"unicode/utf8"
)

// This file contains Unicode property tables and lookup functions.
// In a full implementation, these tables would be generated from the Unicode
// Character Database. For now, we'll use Go's unicode package as the foundation.

// rangeTable is a compact representation of Unicode character ranges.
type rangeTable struct {
	r16         []unicode.Range16
	r32         []unicode.Range32
	latinOffset int // Optimization for ASCII/Latin1
}

// contains checks if a rune is in the range table.
func (rt *rangeTable) contains(r rune) bool {
	if r <= unicode.MaxLatin1 {
		// Fast path for common ASCII/Latin1 characters
		if rt.latinOffset > 0 && r < rune(rt.latinOffset) {
			// Use bitmap for ASCII range
			return unicode.Is(unicode.Latin, r)
		}
	}

	// Use binary search for larger ranges
	if r <= 0xFFFF {
		return isInRange16(rt.r16, uint16(r))
	}
	return isInRange32(rt.r32, uint32(r))
}

// isInRange16 performs binary search on 16-bit ranges.
func isInRange16(ranges []unicode.Range16, r uint16) bool {
	lo, hi := 0, len(ranges)
	for lo < hi {
		mid := lo + (hi-lo)/2
		rng := ranges[mid]

		if r < rng.Lo {
			hi = mid
		} else if r > rng.Hi {
			lo = mid + 1
		} else {
			// Check stride
			return (r-rng.Lo)%rng.Stride == 0
		}
	}
	return false
}

// isInRange32 performs binary search on 32-bit ranges.
func isInRange32(ranges []unicode.Range32, r uint32) bool {
	lo, hi := 0, len(ranges)
	for lo < hi {
		mid := lo + (hi-lo)/2
		rng := ranges[mid]

		if r < rng.Lo {
			hi = mid
		} else if r > rng.Hi {
			lo = mid + 1
		} else {
			// Check stride
			return (r-rng.Lo)%rng.Stride == 0
		}
	}
	return false
}

// General category tables using Go's unicode package
var (
	// Letter categories
	categoryLu = &rangeTable{r16: unicode.Lu.R16, r32: unicode.Lu.R32}
	categoryLl = &rangeTable{r16: unicode.Ll.R16, r32: unicode.Ll.R32}
	categoryLt = &rangeTable{r16: unicode.Lt.R16, r32: unicode.Lt.R32}
	categoryLm = &rangeTable{r16: unicode.Lm.R16, r32: unicode.Lm.R32}
	categoryLo = &rangeTable{r16: unicode.Lo.R16, r32: unicode.Lo.R32}
	categoryL  = &rangeTable{r16: unicode.L.R16, r32: unicode.L.R32}

	// Mark categories
	categoryMn = &rangeTable{r16: unicode.Mn.R16, r32: unicode.Mn.R32}
	categoryMc = &rangeTable{r16: unicode.Mc.R16, r32: unicode.Mc.R32}
	categoryMe = &rangeTable{r16: unicode.Me.R16, r32: unicode.Me.R32}
	categoryM  = &rangeTable{r16: unicode.M.R16, r32: unicode.M.R32}

	// Number categories
	categoryNd = &rangeTable{r16: unicode.Nd.R16, r32: unicode.Nd.R32}
	categoryNl = &rangeTable{r16: unicode.Nl.R16, r32: unicode.Nl.R32}
	categoryNo = &rangeTable{r16: unicode.No.R16, r32: unicode.No.R32}
	categoryN  = &rangeTable{r16: unicode.N.R16, r32: unicode.N.R32}

	// Punctuation categories
	categoryPc = &rangeTable{r16: unicode.Pc.R16, r32: unicode.Pc.R32}
	categoryPd = &rangeTable{r16: unicode.Pd.R16, r32: unicode.Pd.R32}
	categoryPs = &rangeTable{r16: unicode.Ps.R16, r32: unicode.Ps.R32}
	categoryPe = &rangeTable{r16: unicode.Pe.R16, r32: unicode.Pe.R32}
	categoryPi = &rangeTable{r16: unicode.Pi.R16, r32: unicode.Pi.R32}
	categoryPf = &rangeTable{r16: unicode.Pf.R16, r32: unicode.Pf.R32}
	categoryPo = &rangeTable{r16: unicode.Po.R16, r32: unicode.Po.R32}
	categoryP  = &rangeTable{r16: unicode.P.R16, r32: unicode.P.R32}

	// Symbol categories
	categorySm = &rangeTable{r16: unicode.Sm.R16, r32: unicode.Sm.R32}
	categorySc = &rangeTable{r16: unicode.Sc.R16, r32: unicode.Sc.R32}
	categorySk = &rangeTable{r16: unicode.Sk.R16, r32: unicode.Sk.R32}
	categorySo = &rangeTable{r16: unicode.So.R16, r32: unicode.So.R32}
	categoryS  = &rangeTable{r16: unicode.S.R16, r32: unicode.S.R32}

	// Separator categories
	categoryZs = &rangeTable{r16: unicode.Zs.R16, r32: unicode.Zs.R32}
	categoryZl = &rangeTable{r16: unicode.Zl.R16, r32: unicode.Zl.R32}
	categoryZp = &rangeTable{r16: unicode.Zp.R16, r32: unicode.Zp.R32}
	categoryZ  = &rangeTable{r16: unicode.Z.R16, r32: unicode.Z.R32}

	// Other categories
	categoryCc = &rangeTable{r16: unicode.Cc.R16, r32: unicode.Cc.R32}
	categoryCf = &rangeTable{r16: unicode.Cf.R16, r32: unicode.Cf.R32}
	categoryCo = &rangeTable{r16: unicode.Co.R16, r32: unicode.Co.R32}
	categoryCs = &rangeTable{r16: unicode.Cs.R16, r32: unicode.Cs.R32}
	categoryC  = &rangeTable{r16: unicode.C.R16, r32: unicode.C.R32}
)

// categoryMap maps category names to tables
var categoryMap = map[string]*rangeTable{
	"Lu": categoryLu, "Ll": categoryLl, "Lt": categoryLt, "Lm": categoryLm, "Lo": categoryLo, "L": categoryL,
	"Mn": categoryMn, "Mc": categoryMc, "Me": categoryMe, "M": categoryM,
	"Nd": categoryNd, "Nl": categoryNl, "No": categoryNo, "N": categoryN,
	"Pc": categoryPc, "Pd": categoryPd, "Ps": categoryPs, "Pe": categoryPe,
	"Pi": categoryPi, "Pf": categoryPf, "Po": categoryPo, "P": categoryP,
	"Sm": categorySm, "Sc": categorySc, "Sk": categorySk, "So": categorySo, "S": categoryS,
	"Zs": categoryZs, "Zl": categoryZl, "Zp": categoryZp, "Z": categoryZ,
	"Cc": categoryCc, "Cf": categoryCf, "Co": categoryCo, "Cs": categoryCs, "C": categoryC,
}

// Script tables using Go's unicode package
var scriptMap = map[string]*unicode.RangeTable{
	"Arabic":     unicode.Arabic,
	"Armenian":   unicode.Armenian,
	"Bengali":    unicode.Bengali,
	"Cyrillic":   unicode.Cyrillic,
	"Devanagari": unicode.Devanagari,
	"Georgian":   unicode.Georgian,
	"Greek":      unicode.Greek,
	"Gujarati":   unicode.Gujarati,
	"Gurmukhi":   unicode.Gurmukhi,
	"Han":        unicode.Han,
	"Hangul":     unicode.Hangul,
	"Hebrew":     unicode.Hebrew,
	"Hiragana":   unicode.Hiragana,
	"Kannada":    unicode.Kannada,
	"Katakana":   unicode.Katakana,
	"Latin":      unicode.Latin,
	"Malayalam":  unicode.Malayalam,
	"Oriya":      unicode.Oriya,
	"Tamil":      unicode.Tamil,
	"Telugu":     unicode.Telugu,
	"Thai":       unicode.Thai,
}

// Helper functions for common character classes

// isASCII checks if a rune is ASCII (0-127).
func isASCII(r rune) bool {
	return r <= 0x7F
}

// isLatin1 checks if a rune is in the Latin-1 supplement (0-255).
func isLatin1(r rune) bool {
	return r <= 0xFF
}

// isAlphabetic checks if a rune is alphabetic.
func isAlphabetic(r rune) bool {
	return unicode.IsLetter(r)
}

// isNumeric checks if a rune is numeric.
func isNumeric(r rune) bool {
	return unicode.IsNumber(r)
}

// isAlphanumeric checks if a rune is alphanumeric.
func isAlphanumeric(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsNumber(r)
}

// isPrintable checks if a rune is printable.
func isPrintable(r rune) bool {
	return unicode.IsPrint(r)
}

// isControl checks if a rune is a control character.
func isControl(r rune) bool {
	return unicode.IsControl(r)
}

// isGraphic checks if a rune is a graphic character.
func isGraphic(r rune) bool {
	return unicode.IsGraphic(r)
}

// isPunctuation checks if a rune is punctuation.
func isPunctuation(r rune) bool {
	return unicode.IsPunct(r)
}

// isSymbol checks if a rune is a symbol.
func isSymbol(r rune) bool {
	return unicode.IsSymbol(r)
}

// Optimized ASCII bitmap for fast ASCII character class checks
type asciiBitmap [2]uint64 // 128 bits for ASCII range

// setASCII sets a bit in the ASCII bitmap.
func (b *asciiBitmap) set(ch byte) {
	if ch < 64 {
		b[0] |= 1 << ch
	} else if ch < 128 {
		b[1] |= 1 << (ch - 64)
	}
}

// hasASCII checks if a bit is set in the ASCII bitmap.
func (b *asciiBitmap) has(ch byte) bool {
	if ch < 64 {
		return (b[0] & (1 << ch)) != 0
	} else if ch < 128 {
		return (b[1] & (1 << (ch - 64))) != 0
	}
	return false
}

// Pre-built ASCII bitmaps for common classes
var (
	asciiDigits asciiBitmap
	asciiAlpha  asciiBitmap
	asciiAlnum  asciiBitmap
	asciiSpace  asciiBitmap
	asciiWord   asciiBitmap
)

func init() {
	// Initialize digit bitmap
	for ch := byte('0'); ch <= '9'; ch++ {
		asciiDigits.set(ch)
	}

	// Initialize alpha bitmap
	for ch := byte('a'); ch <= 'z'; ch++ {
		asciiAlpha.set(ch)
	}
	for ch := byte('A'); ch <= 'Z'; ch++ {
		asciiAlpha.set(ch)
	}

	// Initialize alnum bitmap
	for ch := byte('0'); ch <= '9'; ch++ {
		asciiAlnum.set(ch)
	}
	for ch := byte('a'); ch <= 'z'; ch++ {
		asciiAlnum.set(ch)
	}
	for ch := byte('A'); ch <= 'Z'; ch++ {
		asciiAlnum.set(ch)
	}

	// Initialize space bitmap
	asciiSpace.set(' ')
	asciiSpace.set('\t')
	asciiSpace.set('\n')
	asciiSpace.set('\r')
	asciiSpace.set('\f')
	asciiSpace.set('\v')

	// Initialize word bitmap (alphanumeric + underscore)
	asciiWord = asciiAlnum
	asciiWord.set('_')
}

// Fast character class checks for ASCII
func isASCIIDigit(r rune) bool {
	return r < 128 && asciiDigits.has(byte(r))
}

func isASCIIAlpha(r rune) bool {
	return r < 128 && asciiAlpha.has(byte(r))
}

func isASCIIAlnum(r rune) bool {
	return r < 128 && asciiAlnum.has(byte(r))
}

func isASCIISpace(r rune) bool {
	return r < 128 && asciiSpace.has(byte(r))
}

func isASCIIWord(r rune) bool {
	return r < 128 && asciiWord.has(byte(r))
}

// Safe UTF-8 decoding helpers
func decodeRune(s string, pos int) (r rune, size int) {
	if pos >= len(s) {
		return utf8.RuneError, 0
	}
	return utf8.DecodeRuneInString(s[pos:])
}

func decodeLastRune(s string, pos int) (r rune, size int) {
	if pos <= 0 {
		return utf8.RuneError, 0
	}
	return utf8.DecodeLastRuneInString(s[:pos])
}
