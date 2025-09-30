package unicode

import (
	"strings"
	"unicode"
)

// propertyMatcher implements PropertyMatcher interface.
type propertyMatcher struct{}

// NewPropertyMatcher creates a new property matcher.
func NewPropertyMatcher() PropertyMatcher {
	return &propertyMatcher{}
}

// GetProperty returns a property matcher for the given name and value.
func (pm *propertyMatcher) GetProperty(name, value string) Property {
	name = strings.ToLower(name)
	value = strings.ToLower(value)

	// Handle general category
	if name == "gc" || name == "general_category" {
		return pm.GetCategory(value)
	}

	// Handle script
	if name == "sc" || name == "script" {
		return pm.GetScript(value)
	}

	// Handle block
	if name == "block" || name == "in" || name == "blk" {
		return pm.GetBlock(value)
	}

	// Try as binary property
	return pm.GetBinaryProperty(name)
}

// GetCategory returns a property matcher for a general category.
func (pm *propertyMatcher) GetCategory(category string) Property {
	category = strings.ToUpper(category)

	if table, ok := categoryMap[category]; ok {
		return &categoryProperty{
			name:  category,
			table: table,
		}
	}

	return nil
}

// GetScript returns a property matcher for a Unicode script.
func (pm *propertyMatcher) GetScript(script string) Property {
	// Normalize script name
	script = normalizeName(script)

	if table, ok := scriptMap[script]; ok {
		return &scriptProperty{
			name:  script,
			table: table,
		}
	}

	return nil
}

// GetBlock returns a property matcher for a Unicode block.
func (pm *propertyMatcher) GetBlock(block string) Property {
	// Normalize block name
	block = normalizeName(block)

	// Blocks would need their own tables
	// For now, return nil - full implementation would have block tables
	return nil
}

// GetBinaryProperty returns a matcher for a binary property.
func (pm *propertyMatcher) GetBinaryProperty(property string) Property {
	property = strings.ToLower(property)

	switch property {
	case "alphabetic", "alpha":
		return &binaryProperty{name: "Alphabetic", test: isAlphabetic}
	case "lowercase", "lower":
		return &binaryProperty{name: "Lowercase", test: unicode.IsLower}
	case "uppercase", "upper":
		return &binaryProperty{name: "Uppercase", test: unicode.IsUpper}
	case "white_space", "whitespace", "space":
		return &binaryProperty{name: "White_Space", test: unicode.IsSpace}
	case "hex_digit", "hexdigit":
		return &binaryProperty{name: "Hex_Digit", test: isHexDigit}
	case "ascii_hex_digit":
		return &binaryProperty{name: "ASCII_Hex_Digit", test: isASCIIHexDigit}
	default:
		return nil
	}
}

// categoryProperty represents a general category property.
type categoryProperty struct {
	name  string
	table *rangeTable
}

// Contains returns true if the rune has this property.
func (cp *categoryProperty) Contains(r rune) bool {
	return cp.table.contains(r)
}

// Name returns the property name.
func (cp *categoryProperty) Name() string {
	return cp.name
}

// scriptProperty represents a script property.
type scriptProperty struct {
	name  string
	table *unicode.RangeTable
}

// Contains returns true if the rune has this property.
func (sp *scriptProperty) Contains(r rune) bool {
	return unicode.Is(sp.table, r)
}

// Name returns the property name.
func (sp *scriptProperty) Name() string {
	return sp.name
}

// binaryProperty represents a binary property.
type binaryProperty struct {
	name string
	test func(rune) bool
}

// Contains returns true if the rune has this property.
func (bp *binaryProperty) Contains(r rune) bool {
	return bp.test(r)
}

// Name returns the property name.
func (bp *binaryProperty) Name() string {
	return bp.name
}

// Helper functions for binary properties

func isHexDigit(r rune) bool {
	return (r >= '0' && r <= '9') ||
		(r >= 'a' && r <= 'f') ||
		(r >= 'A' && r <= 'F')
}

func isASCIIHexDigit(r rune) bool {
	return r <= 0x7F && isHexDigit(r)
}

// normalizeName normalizes Unicode property/script/block names.
// Removes spaces, underscores, and converts to title case.
func normalizeName(name string) string {
	// Remove spaces and underscores
	name = strings.ReplaceAll(name, " ", "")
	name = strings.ReplaceAll(name, "_", "")
	name = strings.ReplaceAll(name, "-", "")

	// Convert to title case (first letter uppercase, rest lowercase)
	if len(name) == 0 {
		return name
	}

	// Simple title case
	runes := []rune(name)
	if len(runes) > 0 {
		runes[0] = unicode.ToUpper(runes[0])
		for i := 1; i < len(runes); i++ {
			runes[i] = unicode.ToLower(runes[i])
		}
	}

	return string(runes)
}

// defaultPropertyMatcher is the singleton instance.
var defaultPropertyMatcher = NewPropertyMatcher()

// GetDefaultPropertyMatcher returns the default property matcher.
func GetDefaultPropertyMatcher() PropertyMatcher {
	return defaultPropertyMatcher
}

// Fast property checkers for common cases

// IsLetter checks if a rune is a letter (any Unicode letter category).
func IsLetter(r rune) bool {
	return categoryL.contains(r)
}

// IsUppercase checks if a rune is uppercase.
func IsUppercase(r rune) bool {
	return categoryLu.contains(r)
}

// IsLowercase checks if a rune is lowercase.
func IsLowercase(r rune) bool {
	return categoryLl.contains(r)
}

// IsNumber checks if a rune is a number.
func IsNumber(r rune) bool {
	return categoryN.contains(r)
}

// IsDecimalDigit checks if a rune is a decimal digit.
func IsDecimalDigit(r rune) bool {
	return categoryNd.contains(r)
}

// IsPunctuation checks if a rune is punctuation.
func IsPunctuation(r rune) bool {
	return categoryP.contains(r)
}

// IsSymbol checks if a rune is a symbol.
func IsSymbol(r rune) bool {
	return categoryS.contains(r)
}

// IsSeparator checks if a rune is a separator.
func IsSeparator(r rune) bool {
	return categoryZ.contains(r)
}

// IsMark checks if a rune is a mark.
func IsMark(r rune) bool {
	return categoryM.contains(r)
}

// IsControl checks if a rune is a control character.
func IsControl(r rune) bool {
	return categoryCc.contains(r)
}

// IsFormat checks if a rune is a format character.
func IsFormat(r rune) bool {
	return categoryCf.contains(r)
}

// Helper to check multiple categories efficiently
func isInCategories(r rune, categories ...string) bool {
	for _, cat := range categories {
		if table, ok := categoryMap[cat]; ok {
			if table.contains(r) {
				return true
			}
		}
	}
	return false
}

// Property shortcuts for PCRE2 compatibility

// PCREDigit matches \d (decimal digits in Unicode mode, [0-9] in ASCII mode).
func PCREDigit(r rune, unicode bool) bool {
	if unicode {
		return IsDecimalDigit(r)
	}
	return r >= '0' && r <= '9'
}

// PCREWord matches \w (letters, digits, underscore in Unicode mode).
func PCREWord(r rune, unicode bool) bool {
	if unicode {
		return IsLetter(r) || IsDecimalDigit(r) || r == '_'
	}
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
		(r >= '0' && r <= '9') || r == '_'
}

// PCRESpace matches \s (whitespace).
func PCRESpace(r rune, unicode bool) bool {
	if unicode {
		return categoryZ.contains(r) || r == '\t' || r == '\n' || r == '\f' || r == '\r' || r == '\v'
	}
	return r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '\f' || r == '\v'
}
