package bytecode

import (
	"fmt"
	"strings"
)

// Program represents a compiled regular expression as bytecode.
//
// A program consists of a sequence of instructions plus auxiliary data
// (character classes, strings, etc.). Programs are immutable after compilation
// and can be safely shared across goroutines.
type Program struct {
	// Instructions is the main bytecode sequence.
	Instructions []Instruction

	// Strings contains literal strings referenced by OpString instructions.
	Strings []string

	// Classes contains character classes referenced by OpClass instructions.
	Classes []CharClass

	// GroupCount is the total number of capture groups (including group 0).
	GroupCount int

	// NamedGroups maps group names to their indices.
	NamedGroups map[string]int

	// Pattern is the original pattern string (for debugging).
	Pattern string

	// Flags contains the compile-time options.
	Flags OptionsFlags

	// StartAnchored indicates if the pattern must match at the start.
	StartAnchored bool

	// RequiredPrefix is a required literal prefix, if any (for optimization).
	RequiredPrefix string

	// MinMatchLength is the minimum possible match length (for optimization).
	MinMatchLength int

	// MaxMatchLength is the maximum possible match length, or -1 if unbounded.
	MaxMatchLength int
}

// NewProgram creates a new Program with the given instructions.
func NewProgram(instructions []Instruction) *Program {
	return &Program{
		Instructions:   instructions,
		Strings:        make([]string, 0),
		Classes:        make([]CharClass, 0),
		GroupCount:     1, // At minimum, group 0 exists
		NamedGroups:    make(map[string]int),
		MinMatchLength: 0,
		MaxMatchLength: -1,
	}
}

// AddString adds a string to the program and returns its index.
func (p *Program) AddString(s string) int {
	p.Strings = append(p.Strings, s)
	return len(p.Strings) - 1
}

// AddClass adds a character class to the program and returns its index.
func (p *Program) AddClass(class CharClass) int {
	p.Classes = append(p.Classes, class)
	return len(p.Classes) - 1
}

// GetString returns the string at the given index.
//
// Panics if the index is out of range.
func (p *Program) GetString(index int) string {
	return p.Strings[index]
}

// GetClass returns the character class at the given index.
//
// Panics if the index is out of range.
func (p *Program) GetClass(index int) CharClass {
	return p.Classes[index]
}

// InstructionCount returns the number of instructions in the program.
func (p *Program) InstructionCount() int {
	return len(p.Instructions)
}

// Size returns the approximate size of the program in bytes.
func (p *Program) Size() int {
	size := 0

	// Instructions
	for _, inst := range p.Instructions {
		size += inst.Size()
	}

	// Strings
	for _, s := range p.Strings {
		size += len(s)
	}

	// Classes (approximate)
	for _, class := range p.Classes {
		size += len(class.Ranges) * 8 // 2 runes per range
		size += len(class.Unicode) * 32
		size += len(class.POSIX) * 16
	}

	return size
}

// String returns a human-readable representation of the program.
//
// This is useful for debugging and understanding the compiled bytecode.
func (p *Program) String() string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Program: %q\n", p.Pattern))
	sb.WriteString(fmt.Sprintf("Groups: %d\n", p.GroupCount))
	sb.WriteString(fmt.Sprintf("Instructions: %d\n", len(p.Instructions)))
	sb.WriteString(fmt.Sprintf("Size: %d bytes\n", p.Size()))

	if len(p.NamedGroups) > 0 {
		sb.WriteString("Named Groups:\n")
		for name, index := range p.NamedGroups {
			sb.WriteString(fmt.Sprintf("  %s -> %d\n", name, index))
		}
	}

	if p.RequiredPrefix != "" {
		sb.WriteString(fmt.Sprintf("Required Prefix: %q\n", p.RequiredPrefix))
	}

	return sb.String()
}

// Disassemble returns a human-readable disassembly of the program.
//
// This shows each instruction with its offset and arguments, useful for
// debugging the compiler output.
func (p *Program) Disassemble() string {
	var sb strings.Builder
	sb.WriteString(p.String())
	sb.WriteString("\nDisassembly:\n")

	for i, inst := range p.Instructions {
		sb.WriteString(fmt.Sprintf("  %4d: %s\n", i, inst))
	}

	if len(p.Strings) > 0 {
		sb.WriteString("\nStrings:\n")
		for i, s := range p.Strings {
			sb.WriteString(fmt.Sprintf("  %d: %q\n", i, s))
		}
	}

	if len(p.Classes) > 0 {
		sb.WriteString("\nCharacter Classes:\n")
		for i, class := range p.Classes {
			sb.WriteString(fmt.Sprintf("  %d: ", i))
			if class.Negated {
				sb.WriteString("^")
			}
			sb.WriteString(fmt.Sprintf("%d ranges, %d unicode, %d posix\n",
				len(class.Ranges), len(class.Unicode), len(class.POSIX)))
		}
	}

	return sb.String()
}

// Validate performs basic validation on the program structure.
//
// Returns an error if the program is malformed.
func (p *Program) Validate() error {
	// Check that instruction references are valid
	for i, inst := range p.Instructions {
		switch inst.Op {
		case OpString, OpStringIgnoreCase:
			if len(inst.Args) < 2 {
				return fmt.Errorf("instruction %d: %s requires 2 args", i, inst.Op)
			}
			strIdx := inst.Args[1]
			if strIdx < 0 || int(strIdx) >= len(p.Strings) {
				return fmt.Errorf("instruction %d: invalid string index %d", i, strIdx)
			}

		case OpClass, OpNClass:
			if len(inst.Args) < 1 {
				return fmt.Errorf("instruction %d: %s requires 1 arg", i, inst.Op)
			}
			classIdx := inst.Args[0]
			if classIdx < 0 || int(classIdx) >= len(p.Classes) {
				return fmt.Errorf("instruction %d: invalid class index %d", i, classIdx)
			}

		case OpSaveStart, OpSaveEnd:
			if len(inst.Args) < 1 {
				return fmt.Errorf("instruction %d: %s requires 1 arg", i, inst.Op)
			}
			groupNum := inst.Args[0]
			// Group 0 is always valid (whole match), other groups must be <= GroupCount
			if groupNum < 0 || (groupNum > 0 && int(groupNum) > p.GroupCount) {
				return fmt.Errorf("instruction %d: invalid group number %d (have %d groups)", i, groupNum, p.GroupCount)
			}

		case OpBackref, OpBackrefIgnoreCase, OpCall:
			if len(inst.Args) < 1 {
				return fmt.Errorf("instruction %d: %s requires 1 arg", i, inst.Op)
			}
			groupNum := inst.Args[0]
			// Group 0 is always valid (whole match), other groups must be <= GroupCount
			if groupNum < 0 || (groupNum > 0 && int(groupNum) > p.GroupCount) {
				return fmt.Errorf("instruction %d: invalid group number %d (have %d groups)", i, groupNum, p.GroupCount)
			}

		case OpJump:
			if len(inst.Args) < 1 {
				return fmt.Errorf("instruction %d: %s requires 1 arg", i, inst.Op)
			}
			target := i + int(inst.Args[0])
			if target < 0 || target >= len(p.Instructions) {
				return fmt.Errorf("instruction %d: jump target %d out of range", i, target)
			}

		case OpSplit:
			if len(inst.Args) < 2 {
				return fmt.Errorf("instruction %d: %s requires 2 args", i, inst.Op)
			}
			target1 := i + int(inst.Args[0])
			target2 := i + int(inst.Args[1])
			if target1 < 0 || target1 >= len(p.Instructions) {
				return fmt.Errorf("instruction %d: split target1 %d out of range", i, target1)
			}
			if target2 < 0 || target2 >= len(p.Instructions) {
				return fmt.Errorf("instruction %d: split target2 %d out of range", i, target2)
			}
		}
	}

	// Check that there is at least one OpMatch instruction
	hasMatch := false
	for _, inst := range p.Instructions {
		if inst.Op == OpMatch {
			hasMatch = true
			break
		}
	}
	if !hasMatch {
		return fmt.Errorf("program has no OpMatch instruction")
	}

	return nil
}

// Clone creates a deep copy of the program.
//
// This is rarely needed since programs are immutable, but can be useful
// for testing or creating modified versions.
func (p *Program) Clone() *Program {
	clone := &Program{
		Instructions:   make([]Instruction, len(p.Instructions)),
		Strings:        make([]string, len(p.Strings)),
		Classes:        make([]CharClass, len(p.Classes)),
		GroupCount:     p.GroupCount,
		NamedGroups:    make(map[string]int, len(p.NamedGroups)),
		Pattern:        p.Pattern,
		Flags:          p.Flags,
		StartAnchored:  p.StartAnchored,
		RequiredPrefix: p.RequiredPrefix,
		MinMatchLength: p.MinMatchLength,
		MaxMatchLength: p.MaxMatchLength,
	}

	copy(clone.Instructions, p.Instructions)
	copy(clone.Strings, p.Strings)
	copy(clone.Classes, p.Classes)

	for name, index := range p.NamedGroups {
		clone.NamedGroups[name] = index
	}

	return clone
}
