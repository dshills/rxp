// Package bytecode defines the instruction set and program representation
// for compiled regular expressions.
//
// The bytecode is the target format for the compiler and the input format
// for the execution engines. It is designed to be compact, efficient to
// execute, and to support all PCRE2 features.
package bytecode

import "fmt"

// Opcode represents a bytecode instruction operation.
type Opcode byte

const (
	// Character matching instructions

	// OpChar matches a single specific character.
	// Args: rune (4 bytes)
	OpChar Opcode = iota

	// OpCharIgnoreCase matches a character case-insensitively.
	// Args: rune (4 bytes)
	OpCharIgnoreCase

	// OpString matches a literal string.
	// Args: length (2 bytes), string offset (4 bytes)
	OpString

	// OpStringIgnoreCase matches a string case-insensitively.
	// Args: length (2 bytes), string offset (4 bytes)
	OpStringIgnoreCase

	// OpAny matches any character.
	OpAny

	// OpAnyNL matches any character including newline (DOTALL mode).
	OpAnyNL

	// OpClass matches a character class.
	// Args: class offset (4 bytes)
	OpClass

	// OpNClass matches a negated character class.
	// Args: class offset (4 bytes)
	OpNClass

	// OpDigit matches \d (digit).
	OpDigit

	// OpNonDigit matches \D (non-digit).
	OpNonDigit

	// OpWord matches \w (word character).
	OpWord

	// OpNonWord matches \W (non-word character).
	OpNonWord

	// OpSpace matches \s (whitespace).
	OpSpace

	// OpNonSpace matches \S (non-whitespace).
	OpNonSpace

	// OpHSpace matches \h (horizontal whitespace).
	OpHSpace

	// OpNonHSpace matches \H (non-horizontal whitespace).
	OpNonHSpace

	// OpVSpace matches \v (vertical whitespace).
	OpVSpace

	// OpNonVSpace matches \V (non-vertical whitespace).
	OpNonVSpace

	// OpNonNewline matches \N (any character except newline).
	OpNonNewline

	// OpNewlineSeq matches \R (any Unicode newline sequence).
	OpNewlineSeq

	// Control flow instructions

	// OpJump unconditionally jumps to an offset.
	// Args: offset (4 bytes, signed)
	OpJump

	// OpSplit splits execution into two threads (for alternation).
	// Args: offset1 (4 bytes), offset2 (4 bytes)
	OpSplit

	// OpMatch indicates successful match completion.
	OpMatch

	// OpFail forces immediate failure (backtrack).
	OpFail

	// Capture group instructions

	// OpSaveStart saves the start position of a capture group.
	// Args: group number (2 bytes)
	OpSaveStart

	// OpSaveEnd saves the end position of a capture group.
	// Args: group number (2 bytes)
	OpSaveEnd

	// Anchor instructions

	// OpStartLine matches ^ (start of line).
	OpStartLine

	// OpEndLine matches $ (end of line).
	OpEndLine

	// OpStartText matches \A (start of text).
	OpStartText

	// OpEndText matches \z (end of text).
	OpEndText

	// OpEndTextOpt matches \Z (end of text or before final newline).
	OpEndTextOpt

	// OpWordBoundary matches \b (word boundary).
	OpWordBoundary

	// OpNonWordBoundary matches \B (non-word boundary).
	OpNonWordBoundary

	// OpStartMatch matches \G (start of current match).
	OpStartMatch

	// Assertion instructions

	// OpLookahead begins a positive lookahead assertion.
	// Args: length (4 bytes, instruction count)
	OpLookahead

	// OpNegativeLookahead begins a negative lookahead assertion.
	// Args: length (4 bytes)
	OpNegativeLookahead

	// OpLookbehind begins a positive lookbehind assertion.
	// Args: length (4 bytes), fixed-width (4 bytes)
	OpLookbehind

	// OpNegativeLookbehind begins a negative lookbehind assertion.
	// Args: length (4 bytes), fixed-width (4 bytes)
	OpNegativeLookbehind

	// OpAssertEnd marks the end of an assertion.
	OpAssertEnd

	// Backreference instructions

	// OpBackref matches a backreference to a numbered group.
	// Args: group number (2 bytes)
	OpBackref

	// OpBackrefIgnoreCase matches a backreference case-insensitively.
	// Args: group number (2 bytes)
	OpBackrefIgnoreCase

	// Quantifier instructions

	// OpRepeat begins a repeated section.
	// Args: min (4 bytes), max (4 bytes), greedy flag (1 byte), offset to end (4 bytes)
	OpRepeat

	// OpRepeatEnd marks the end of a repeated section.
	OpRepeatEnd

	// OpPossessive begins a possessive quantifier (no backtracking).
	// Args: offset to end (4 bytes)
	OpPossessive

	// OpPossessiveEnd marks the end of a possessive section.
	OpPossessiveEnd

	// Atomic group instructions

	// OpAtomic begins an atomic group (no backtracking within).
	// Args: offset to end (4 bytes)
	OpAtomic

	// OpAtomicEnd marks the end of an atomic group.
	OpAtomicEnd

	// Recursion instructions

	// OpRecurse recursively calls the entire pattern.
	OpRecurse

	// OpCall calls a subroutine (group) by number.
	// Args: group number (2 bytes)
	OpCall

	// OpReturn returns from a subroutine call.
	OpReturn

	// Conditional instructions

	// OpCondition tests a condition and jumps.
	// Args: condition type (1 byte), group number (2 bytes), jump offset (4 bytes)
	OpCondition

	// Backtracking control instructions

	// OpAccept accepts the match immediately ((*ACCEPT)).
	OpAccept

	// OpCommit prevents backtracking past this point ((*COMMIT)).
	OpCommit

	// OpPrune prunes backtrack points ((*PRUNE)).
	OpPrune

	// OpSkip skips to next start position ((*SKIP)).
	OpSkip

	// OpThen moves to next alternative on failure ((*THEN)).
	OpThen

	// OpMark sets a named mark.
	// Args: mark name offset (4 bytes)
	OpMark

	// Modifier instructions

	// OpSetOptions sets pattern matching options for a region.
	// Args: options flags (4 bytes), offset to end (4 bytes)
	OpSetOptions

	// OpRestoreOptions restores previous options.
	OpRestoreOptions

	// Debug/utility instructions

	// OpNop is a no-op instruction (used for alignment or placeholders).
	OpNop
)

// String returns the name of the opcode for debugging.
func (op Opcode) String() string {
	names := []string{
		"OpChar", "OpCharIgnoreCase", "OpString", "OpStringIgnoreCase",
		"OpAny", "OpAnyNL", "OpClass", "OpNClass",
		"OpDigit", "OpNonDigit", "OpWord", "OpNonWord",
		"OpSpace", "OpNonSpace", "OpHSpace", "OpNonHSpace",
		"OpVSpace", "OpNonVSpace", "OpNonNewline", "OpNewlineSeq",
		"OpJump", "OpSplit", "OpMatch", "OpFail",
		"OpSaveStart", "OpSaveEnd",
		"OpStartLine", "OpEndLine", "OpStartText", "OpEndText", "OpEndTextOpt",
		"OpWordBoundary", "OpNonWordBoundary", "OpStartMatch",
		"OpLookahead", "OpNegativeLookahead", "OpLookbehind", "OpNegativeLookbehind", "OpAssertEnd",
		"OpBackref", "OpBackrefIgnoreCase",
		"OpRepeat", "OpRepeatEnd", "OpPossessive", "OpPossessiveEnd",
		"OpAtomic", "OpAtomicEnd",
		"OpRecurse", "OpCall", "OpReturn",
		"OpCondition",
		"OpAccept", "OpCommit", "OpPrune", "OpSkip", "OpThen", "OpMark",
		"OpSetOptions", "OpRestoreOptions",
		"OpNop",
	}
	if int(op) < len(names) {
		return names[op]
	}
	return fmt.Sprintf("Opcode(%d)", op)
}

// Instruction represents a single bytecode instruction.
//
// Instructions have a variable number of arguments depending on the opcode.
type Instruction struct {
	// Op is the instruction opcode.
	Op Opcode

	// Args contains the instruction arguments.
	// The interpretation of args depends on the opcode.
	Args []int32
}

// NewInstruction creates a new instruction with the given opcode and arguments.
func NewInstruction(op Opcode, args ...int32) Instruction {
	return Instruction{
		Op:   op,
		Args: args,
	}
}

// String returns a human-readable representation of the instruction.
func (i Instruction) String() string {
	if len(i.Args) == 0 {
		return i.Op.String()
	}
	return fmt.Sprintf("%s %v", i.Op, i.Args)
}

// Size returns the size of the instruction in bytes.
func (i Instruction) Size() int {
	return 1 + len(i.Args)*4 // 1 byte for opcode, 4 bytes per arg
}

// CharClass represents a compiled character class.
//
// Character classes are stored separately from instructions for efficiency.
type CharClass struct {
	// Ranges contains character ranges that match this class.
	Ranges []RuneRange

	// Unicode contains Unicode property matchers.
	Unicode []UnicodeProperty

	// POSIX contains POSIX class matchers.
	POSIX []POSIXClass

	// Negated indicates if this is a negated class.
	Negated bool
}

// RuneRange represents a range of runes [Start, End].
type RuneRange struct {
	Start rune
	End   rune
}

// Contains returns true if the rune is in this range.
func (r RuneRange) Contains(ch rune) bool {
	return ch >= r.Start && ch <= r.End
}

// UnicodeProperty represents a Unicode property matcher.
type UnicodeProperty struct {
	// Name is the property name (L, Lu, Script, etc.).
	Name string

	// Value is the property value (for properties like Script=Greek).
	Value string

	// Negated indicates if this is \P{...}.
	Negated bool
}

// POSIXClass represents a POSIX character class.
type POSIXClass struct {
	// Name is the class name (alpha, digit, etc.).
	Name string

	// Negated indicates if this is [:^...].
	Negated bool
}

// ConditionType specifies the type of conditional test.
type ConditionType byte

const (
	// ConditionGroup tests if a capture group is set.
	ConditionGroup ConditionType = iota

	// ConditionDefine defines subroutines (never matches).
	ConditionDefine

	// ConditionAssertion uses an assertion as the condition.
	ConditionAssertion
)

// String returns the name of the condition type.
func (c ConditionType) String() string {
	switch c {
	case ConditionGroup:
		return "Group"
	case ConditionDefine:
		return "Define"
	case ConditionAssertion:
		return "Assertion"
	default:
		return fmt.Sprintf("ConditionType(%d)", c)
	}
}

// OptionsFlags represents pattern matching options.
type OptionsFlags uint32

const (
	// FlagCaseInsensitive enables case-insensitive matching.
	FlagCaseInsensitive OptionsFlags = 1 << iota

	// FlagMultiline enables multiline mode.
	FlagMultiline

	// FlagDotAll enables DOTALL mode.
	FlagDotAll

	// FlagExtended enables extended mode.
	FlagExtended

	// FlagUngreedy swaps greedy/lazy quantifier behavior.
	FlagUngreedy
)
