package unicode

import "unicode"

// caseFolding implements CaseFolding interface.
type caseFolding struct{}

// NewCaseFolding creates a new case folding implementation.
func NewCaseFolding() CaseFolding {
	return &caseFolding{}
}

// SimpleFold returns the simple case fold of a rune.
func (cf *caseFolding) SimpleFold(r rune) rune {
	// Use Go's SimpleFold which implements Unicode case folding
	return unicode.SimpleFold(r)
}

// FullFold returns the full case fold of a rune.
func (cf *caseFolding) FullFold(r rune) []rune {
	// Most runes fold to themselves or a single rune
	// Special cases like ß -> ss need explicit handling
	switch r {
	case 'ß': // German sharp s
		return []rune{'s', 's'}
	case 'İ': // Turkish capital I with dot
		return []rune{'i', '\u0307'} // i + combining dot
	case 'ǰ': // Latin small j with caron
		return []rune{'j', '\u030C'}
	case 'ẖ': // Latin small h with line below
		return []rune{'h', '\u0331'}
	case 'ẗ': // Latin small t with diaeresis
		return []rune{'t', '\u0308'}
	case 'ẘ': // Latin small w with ring above
		return []rune{'w', '\u030A'}
	case 'ẙ': // Latin small y with ring above
		return []rune{'y', '\u030A'}
	case 'ẚ': // Latin small a with right half ring
		return []rune{'a', '\u02BE'}
	case 'ﬀ': // Latin small ligature ff
		return []rune{'f', 'f'}
	case 'ﬁ': // Latin small ligature fi
		return []rune{'f', 'i'}
	case 'ﬂ': // Latin small ligature fl
		return []rune{'f', 'l'}
	case 'ﬃ': // Latin small ligature ffi
		return []rune{'f', 'f', 'i'}
	case 'ﬄ': // Latin small ligature ffl
		return []rune{'f', 'f', 'l'}
	case 'ﬅ': // Latin small ligature long s t
		return []rune{'s', 't'}
	case 'ﬆ': // Latin small ligature st
		return []rune{'s', 't'}
	default:
		// For most runes, simple fold is sufficient
		folded := unicode.SimpleFold(r)
		if folded != r {
			return []rune{folded}
		}
		return []rune{r}
	}
}

// CaselessMatch returns true if two runes match case-insensitively.
func (cf *caseFolding) CaselessMatch(r1, r2 rune) bool {
	// Fast path: exact match
	if r1 == r2 {
		return true
	}

	// Fast path for ASCII
	if r1 <= 0x7F && r2 <= 0x7F {
		return unicode.ToLower(r1) == unicode.ToLower(r2)
	}

	// Use case folding for Unicode
	// Two runes match if they fold to the same value
	f1 := unicode.ToLower(r1)
	f2 := unicode.ToLower(r2)

	if f1 == f2 {
		return true
	}

	// Check if they're in the same fold group
	// Use SimpleFold to iterate through fold equivalents
	for r := unicode.SimpleFold(r1); r != r1; r = unicode.SimpleFold(r) {
		if r == r2 {
			return true
		}
	}

	return false
}

// ToLower returns the lowercase form of a rune.
func (cf *caseFolding) ToLower(r rune) rune {
	return unicode.ToLower(r)
}

// ToUpper returns the uppercase form of a rune.
func (cf *caseFolding) ToUpper(r rune) rune {
	return unicode.ToUpper(r)
}

// ToTitle returns the titlecase form of a rune.
func (cf *caseFolding) ToTitle(r rune) rune {
	return unicode.ToTitle(r)
}

// defaultCaseFolding is the singleton instance.
var defaultCaseFolding = NewCaseFolding()

// GetDefaultCaseFolding returns the default case folding implementation.
func GetDefaultCaseFolding() CaseFolding {
	return defaultCaseFolding
}

// Fast case conversion helpers

// ToLowerASCII converts an ASCII character to lowercase.
func ToLowerASCII(r rune) rune {
	if r >= 'A' && r <= 'Z' {
		return r + ('a' - 'A')
	}
	return r
}

// ToUpperASCII converts an ASCII character to uppercase.
func ToUpperASCII(r rune) rune {
	if r >= 'a' && r <= 'z' {
		return r - ('a' - 'A')
	}
	return r
}

// EqualsIgnoreCaseASCII compares two ASCII runes case-insensitively.
func EqualsIgnoreCaseASCII(r1, r2 rune) bool {
	return ToLowerASCII(r1) == ToLowerASCII(r2)
}

// CaseFoldString performs case folding on a string.
func CaseFoldString(s string) string {
	cf := GetDefaultCaseFolding()
	runes := []rune(s)
	result := make([]rune, 0, len(runes))

	for _, r := range runes {
		folded := cf.FullFold(r)
		result = append(result, folded...)
	}

	return string(result)
}

// CaselessCompare compares two strings case-insensitively.
func CaselessCompare(s1, s2 string) bool {
	r1 := []rune(s1)
	r2 := []rune(s2)

	if len(r1) != len(r2) {
		return false
	}

	cf := GetDefaultCaseFolding()
	for i := range r1 {
		if !cf.CaselessMatch(r1[i], r2[i]) {
			return false
		}
	}

	return true
}

// Case mapping tables for special cases
var (
	// titleCaseExceptions maps lowercase to titlecase where different from uppercase
	titleCaseExceptions = map[rune]rune{
		'ǉ': 'ǈ', // Latin small letter lj -> Latin capital letter lj
		'ǌ': 'ǋ', // Latin small letter nj -> Latin capital letter nj
		'ǳ': 'ǲ', // Latin small letter dz -> Latin capital letter dz
	}
)

// IsCaseFoldEquivalent checks if two runes are case-fold equivalent.
func IsCaseFoldEquivalent(r1, r2 rune) bool {
	return defaultCaseFolding.CaselessMatch(r1, r2)
}

// GetCaseFoldClass returns all runes in the same case-fold equivalence class.
func GetCaseFoldClass(r rune) []rune {
	runes := []rune{r}
	seen := make(map[rune]bool)
	seen[r] = true

	current := r
	for {
		next := unicode.SimpleFold(current)
		if next == r {
			// Completed the cycle
			break
		}
		if !seen[next] {
			runes = append(runes, next)
			seen[next] = true
		}
		current = next
	}

	return runes
}

// MatchAnyCase checks if a target rune matches any case variant of the pattern rune.
func MatchAnyCase(pattern, target rune) bool {
	if pattern == target {
		return true
	}

	// Check all case variants of pattern
	current := pattern
	for {
		next := unicode.SimpleFold(current)
		if next == pattern {
			break
		}
		if next == target {
			return true
		}
		current = next
	}

	return false
}
