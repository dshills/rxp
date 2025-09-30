package unicode

import "unicode/utf8"

// graphemeCluster implements GraphemeCluster interface.
type graphemeCluster struct{}

// NewGraphemeCluster creates a new grapheme cluster implementation.
func NewGraphemeCluster() GraphemeCluster {
	return &graphemeCluster{}
}

// NextBoundary finds the next grapheme cluster boundary after pos.
func (gc *graphemeCluster) NextBoundary(text string, pos int) int {
	if pos >= len(text) {
		return len(text)
	}

	// Decode first rune
	r1, size1 := utf8.DecodeRuneInString(text[pos:])
	if r1 == utf8.RuneError {
		return pos + 1
	}

	pos += size1

	// Check for simple ASCII fast path
	if r1 <= 0x7F {
		return pos
	}

	// Iterate to find the boundary
	for pos < len(text) {
		r2, size2 := utf8.DecodeRuneInString(text[pos:])
		if r2 == utf8.RuneError {
			break
		}

		// Check if there's a break between r1 and r2
		if gc.isBreakBetween(r1, r2) {
			break
		}

		pos += size2
		r1 = r2
	}

	return pos
}

// PrevBoundary finds the previous grapheme cluster boundary before pos.
func (gc *graphemeCluster) PrevBoundary(text string, pos int) int {
	if pos <= 0 {
		return 0
	}

	// Decode last rune
	r, size := utf8.DecodeLastRuneInString(text[:pos])
	if r == utf8.RuneError {
		return pos - 1
	}

	newPos := pos - size

	// Check for simple ASCII fast path
	if r <= 0x7F {
		return newPos
	}

	// Iterate backwards to find the boundary
	for newPos > 0 {
		prevR, prevSize := utf8.DecodeLastRuneInString(text[:newPos])
		if prevR == utf8.RuneError {
			break
		}

		// Check if there's a break between prevR and r
		if gc.isBreakBetween(prevR, r) {
			break
		}

		newPos -= prevSize
		r = prevR
	}

	return newPos
}

// IsBoundary returns true if there is a grapheme boundary at pos.
func (gc *graphemeCluster) IsBoundary(text string, pos int) bool {
	if pos <= 0 || pos >= len(text) {
		return true
	}

	// Get rune before and after pos
	r1, _ := utf8.DecodeLastRuneInString(text[:pos])
	r2, _ := utf8.DecodeRuneInString(text[pos:])

	if r1 == utf8.RuneError || r2 == utf8.RuneError {
		return true
	}

	return gc.isBreakBetween(r1, r2)
}

// isBreakBetween determines if there's a grapheme boundary between two runes.
// This is a simplified implementation of Unicode TR29 grapheme cluster boundaries.
func (gc *graphemeCluster) isBreakBetween(r1, r2 rune) bool {
	// GB1: Break at start of text
	// GB2: Break at end of text
	// (handled by boundary checks)

	// GB3: Don't break CR x LF
	if r1 == '\r' && r2 == '\n' {
		return false
	}

	// GB4: Break after controls
	if isControl(r1) || r1 == '\r' || r1 == '\n' {
		return true
	}

	// GB5: Break before controls
	if isControl(r2) || r2 == '\r' || r2 == '\n' {
		return true
	}

	// GB6: Don't break Hangul syllable sequences
	if isHangulL(r1) && (isHangulL(r2) || isHangulV(r2) || isHangulLV(r2) || isHangulLVT(r2)) {
		return false
	}

	// GB7: Don't break Hangul syllable sequences
	if (isHangulLV(r1) || isHangulV(r1)) && (isHangulV(r2) || isHangulT(r2)) {
		return false
	}

	// GB8: Don't break Hangul syllable sequences
	if (isHangulLVT(r1) || isHangulT(r1)) && isHangulT(r2) {
		return false
	}

	// GB9: Don't break before extending or ZWJ
	if isExtend(r2) || isZWJ(r2) {
		return false
	}

	// GB9a: Don't break before SpacingMark
	if isSpacingMark(r2) {
		return false
	}

	// GB9b: Don't break after Prepend
	if isPrepend(r1) {
		return false
	}

	// GB11: Don't break within emoji modifier sequences
	if isEmojiBase(r1) && isEmojiModifier(r2) {
		return false
	}

	// GB12: Don't break within emoji flag sequences
	if isRegionalIndicator(r1) && isRegionalIndicator(r2) {
		// Need to count consecutive RI characters
		// For simplicity, we don't break between RI pairs
		return false
	}

	// GB999: Otherwise break
	return true
}

// Grapheme cluster property checkers (simplified)

func isHangulL(r rune) bool {
	return r >= 0x1100 && r <= 0x115F
}

func isHangulV(r rune) bool {
	return r >= 0x1160 && r <= 0x11A7
}

func isHangulT(r rune) bool {
	return r >= 0x11A8 && r <= 0x11FF
}

func isHangulLV(r rune) bool {
	// Hangul syllables that are LV (no trailing consonant)
	return r >= 0xAC00 && r <= 0xD7A3 && ((r-0xAC00)%28) == 0
}

func isHangulLVT(r rune) bool {
	// Hangul syllables that are LVT (with trailing consonant)
	return r >= 0xAC00 && r <= 0xD7A3 && ((r-0xAC00)%28) != 0
}

func isExtend(r rune) bool {
	// Combining marks and other extending characters
	return categoryMn.contains(r) || categoryMc.contains(r) || categoryMe.contains(r) ||
		r == 0x200C || r == 0x200D // ZWNJ, ZWJ
}

func isZWJ(r rune) bool {
	return r == 0x200D // Zero Width Joiner
}

func isSpacingMark(r rune) bool {
	// Spacing combining marks
	return categoryMc.contains(r)
}

func isPrepend(r rune) bool {
	// Prepended concatenation marks
	return r >= 0x0600 && r <= 0x0605 // Arabic
}

func isEmojiBase(r rune) bool {
	// Simplified: common emoji ranges
	return (r >= 0x1F600 && r <= 0x1F64F) || // Emoticons
		(r >= 0x1F300 && r <= 0x1F5FF) || // Misc Symbols and Pictographs
		(r >= 0x1F680 && r <= 0x1F6FF) || // Transport and Map
		(r >= 0x1F900 && r <= 0x1F9FF) || // Supplemental Symbols
		(r >= 0x2600 && r <= 0x26FF) // Misc symbols
}

func isEmojiModifier(r rune) bool {
	// Emoji skin tone modifiers
	return r >= 0x1F3FB && r <= 0x1F3FF
}

func isRegionalIndicator(r rune) bool {
	// Regional indicator symbols for flags
	return r >= 0x1F1E6 && r <= 0x1F1FF
}

// defaultGraphemeCluster is the singleton instance.
var defaultGraphemeCluster = NewGraphemeCluster()

// GetDefaultGraphemeCluster returns the default grapheme cluster implementation.
func GetDefaultGraphemeCluster() GraphemeCluster {
	return defaultGraphemeCluster
}

// Helper functions

// CountGraphemes counts the number of grapheme clusters in a string.
func CountGraphemes(text string) int {
	gc := GetDefaultGraphemeCluster()
	count := 0
	pos := 0

	for pos < len(text) {
		pos = gc.NextBoundary(text, pos)
		count++
	}

	return count
}

// GetGraphemeAt returns the grapheme cluster at the given index.
func GetGraphemeAt(text string, index int) string {
	gc := GetDefaultGraphemeCluster()
	pos := 0
	currentIndex := 0

	for pos < len(text) {
		nextPos := gc.NextBoundary(text, pos)
		if currentIndex == index {
			return text[pos:nextPos]
		}
		pos = nextPos
		currentIndex++
	}

	return ""
}

// SplitGraphemes splits a string into grapheme clusters.
func SplitGraphemes(text string) []string {
	gc := GetDefaultGraphemeCluster()
	result := []string{}
	pos := 0

	for pos < len(text) {
		nextPos := gc.NextBoundary(text, pos)
		result = append(result, text[pos:nextPos])
		pos = nextPos
	}

	return result
}
