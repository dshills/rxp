package dfa

import (
	"github.com/dshills/rxp/internal/bytecode"
)

// EpsilonClosure computes the epsilon closure of a set of NFA states.
//
// The epsilon closure is the set of all NFA states reachable from the
// initial set without consuming any input. This includes:
//   - The initial states themselves
//   - States reachable via OpJump
//   - States reachable via OpSplit
//   - States reachable through capture markers (OpSaveStart, OpSaveEnd)
//   - States reachable through lookahead assertions
//
// This is a fundamental operation in DFA construction: each DFA state
// represents the epsilon closure of a set of NFA positions.
func EpsilonClosure(initial map[int]struct{}, prog *bytecode.Program) map[int]struct{} {
	closure := make(map[int]struct{})
	stack := make([]int, 0, len(initial))

	// Initialize stack with initial states
	for pos := range initial {
		stack = append(stack, pos)
	}

	// Process stack until empty
	for len(stack) > 0 {
		// Pop from stack
		pos := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		// Skip if already in closure
		if _, exists := closure[pos]; exists {
			continue
		}

		// Check bounds
		if pos < 0 || pos >= len(prog.Instructions) {
			continue
		}

		// Add to closure
		closure[pos] = struct{}{}

		inst := prog.Instructions[pos]

		// Add epsilon transitions
		switch inst.Op {
		case bytecode.OpJump:
			// Unconditional jump is an epsilon transition
			if len(inst.Args) > 0 {
				target := pos + int(inst.Args[0])
				if target >= 0 && target < len(prog.Instructions) {
					stack = append(stack, target)
				}
			}

		case bytecode.OpSplit:
			// Split creates two epsilon transitions
			if len(inst.Args) >= 2 {
				target1 := pos + int(inst.Args[0])
				target2 := pos + int(inst.Args[1])
				if target1 >= 0 && target1 < len(prog.Instructions) {
					stack = append(stack, target1)
				}
				if target2 >= 0 && target2 < len(prog.Instructions) {
					stack = append(stack, target2)
				}
			}

		case bytecode.OpSaveStart, bytecode.OpSaveEnd:
			// Capture markers don't consume input
			next := pos + 1
			if next < len(prog.Instructions) {
				stack = append(stack, next)
			}

		case bytecode.OpLookahead, bytecode.OpNegativeLookahead:
			// Lookahead assertions are epsilon transitions
			// Note: Proper lookahead handling requires evaluating the assertion
			// For now, we just continue past it
			if len(inst.Args) > 0 {
				// Skip to after the assertion
				target := pos + int(inst.Args[0]) + 1
				if target < len(prog.Instructions) {
					stack = append(stack, target)
				}
			}

		case bytecode.OpAssertEnd:
			// End of assertion, continue
			next := pos + 1
			if next < len(prog.Instructions) {
				stack = append(stack, next)
			}

		case bytecode.OpSetOptions:
			// Option changes don't consume input
			next := pos + 1
			if next < len(prog.Instructions) {
				stack = append(stack, next)
			}

		case bytecode.OpRestoreOptions:
			// Restore options, continue
			next := pos + 1
			if next < len(prog.Instructions) {
				stack = append(stack, next)
			}

		case bytecode.OpRepeatEnd:
			// End of repeat, continue
			next := pos + 1
			if next < len(prog.Instructions) {
				stack = append(stack, next)
			}

		case bytecode.OpAtomicEnd, bytecode.OpPossessiveEnd:
			// End of atomic/possessive, continue
			next := pos + 1
			if next < len(prog.Instructions) {
				stack = append(stack, next)
			}

		case bytecode.OpNop:
			// No-op, continue
			next := pos + 1
			if next < len(prog.Instructions) {
				stack = append(stack, next)
			}
		}
	}

	return closure
}

// ComputeTransition computes the set of NFA states reachable from the
// current states by consuming the given character.
//
// This is the core DFA state transition computation:
//  1. For each NFA state in the current set
//  2. If it can match the character, add the next instruction position
//  3. Compute the epsilon closure of all reached positions
//
// Returns the new set of NFA states after consuming the character.
func ComputeTransition(currentStates map[int]struct{}, ch rune, prog *bytecode.Program) map[int]struct{} {
	// Collect all instruction positions reachable by consuming ch
	nextPositions := make(map[int]struct{})

	for pos := range currentStates {
		if pos < 0 || pos >= len(prog.Instructions) {
			continue
		}

		inst := prog.Instructions[pos]

		if matchesCharacter(inst, ch, prog) {
			// Character matched, move to next instruction
			next := pos + 1
			if next < len(prog.Instructions) {
				nextPositions[next] = struct{}{}
			}
		}
	}

	// Compute epsilon closure of reached positions
	return EpsilonClosure(nextPositions, prog)
}

// matchesCharacter returns true if the instruction at the current position
// matches the given character.
func matchesCharacter(inst bytecode.Instruction, ch rune, prog *bytecode.Program) bool {
	switch inst.Op {
	case bytecode.OpChar:
		if len(inst.Args) > 0 {
			return rune(inst.Args[0]) == ch
		}

	case bytecode.OpCharIgnoreCase:
		if len(inst.Args) > 0 {
			target := rune(inst.Args[0])
			return caseInsensitiveMatch(ch, target)
		}

	case bytecode.OpAny:
		// Match any character except newline
		return ch != '\n' && ch != '\r'

	case bytecode.OpAnyNL:
		// Match any character including newline
		return true

	case bytecode.OpClass:
		if len(inst.Args) > 0 {
			classIdx := int(inst.Args[0])
			if classIdx >= 0 && classIdx < len(prog.Classes) {
				return matchesClass(ch, prog.Classes[classIdx], false)
			}
		}

	case bytecode.OpNClass:
		if len(inst.Args) > 0 {
			classIdx := int(inst.Args[0])
			if classIdx >= 0 && classIdx < len(prog.Classes) {
				return !matchesClass(ch, prog.Classes[classIdx], false)
			}
		}

	case bytecode.OpDigit:
		return ch >= '0' && ch <= '9'

	case bytecode.OpNonDigit:
		return !(ch >= '0' && ch <= '9')

	case bytecode.OpWord:
		return isWordChar(ch)

	case bytecode.OpNonWord:
		return !isWordChar(ch)

	case bytecode.OpSpace:
		return isSpace(ch)

	case bytecode.OpNonSpace:
		return !isSpace(ch)

	case bytecode.OpHSpace:
		return isHorizontalSpace(ch)

	case bytecode.OpNonHSpace:
		return !isHorizontalSpace(ch)

	case bytecode.OpVSpace:
		return isVerticalSpace(ch)

	case bytecode.OpNonVSpace:
		return !isVerticalSpace(ch)

	case bytecode.OpNonNewline:
		return ch != '\n' && ch != '\r'
	}

	return false
}

// matchesClass returns true if the character matches the character class.
func matchesClass(ch rune, class bytecode.CharClass, negated bool) bool {
	matched := false

	// Check ranges
	for _, r := range class.Ranges {
		if r.Contains(ch) {
			matched = true
			break
		}
	}

	// Check Unicode properties (simplified - would need full implementation)
	if !matched && len(class.Unicode) > 0 {
		// TODO: Implement Unicode property matching
		// For now, assume no match
	}

	// Check POSIX classes
	if !matched && len(class.POSIX) > 0 {
		for _, pc := range class.POSIX {
			if matchesPOSIXClass(ch, pc.Name, pc.Negated) {
				matched = true
				break
			}
		}
	}

	// Apply class negation
	if class.Negated {
		matched = !matched
	}

	// Apply local negation (from POSIX class)
	if negated {
		matched = !matched
	}

	return matched
}

// matchesPOSIXClass checks if a character matches a POSIX class.
func matchesPOSIXClass(ch rune, name string, negated bool) bool {
	matched := false

	switch name {
	case "alnum":
		matched = isAlnum(ch)
	case "alpha":
		matched = isAlpha(ch)
	case "ascii":
		matched = ch <= 127
	case "blank":
		matched = ch == ' ' || ch == '\t'
	case "cntrl":
		matched = ch < 32 || ch == 127
	case "digit":
		matched = ch >= '0' && ch <= '9'
	case "graph":
		matched = ch > 32 && ch != 127
	case "lower":
		matched = ch >= 'a' && ch <= 'z'
	case "print":
		matched = ch >= 32 && ch != 127
	case "punct":
		matched = isPunct(ch)
	case "space":
		matched = isSpace(ch)
	case "upper":
		matched = ch >= 'A' && ch <= 'Z'
	case "word":
		matched = isWordChar(ch)
	case "xdigit":
		matched = isHexDigit(ch)
	}

	if negated {
		matched = !matched
	}

	return matched
}

// Character class helpers

func isWordChar(ch rune) bool {
	return (ch >= 'a' && ch <= 'z') ||
		(ch >= 'A' && ch <= 'Z') ||
		(ch >= '0' && ch <= '9') ||
		ch == '_'
}

func isSpace(ch rune) bool {
	return ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r' ||
		ch == '\f' || ch == '\v'
}

func isHorizontalSpace(ch rune) bool {
	return ch == ' ' || ch == '\t'
}

func isVerticalSpace(ch rune) bool {
	return ch == '\n' || ch == '\r' || ch == '\f' || ch == '\v'
}

func isAlnum(ch rune) bool {
	return (ch >= 'a' && ch <= 'z') ||
		(ch >= 'A' && ch <= 'Z') ||
		(ch >= '0' && ch <= '9')
}

func isAlpha(ch rune) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z')
}

func isPunct(ch rune) bool {
	return (ch >= '!' && ch <= '/') ||
		(ch >= ':' && ch <= '@') ||
		(ch >= '[' && ch <= '`') ||
		(ch >= '{' && ch <= '~')
}

func isHexDigit(ch rune) bool {
	return (ch >= '0' && ch <= '9') ||
		(ch >= 'a' && ch <= 'f') ||
		(ch >= 'A' && ch <= 'F')
}

func caseInsensitiveMatch(a, b rune) bool {
	if a == b {
		return true
	}
	// Simple ASCII case folding
	if a >= 'A' && a <= 'Z' {
		a += ('a' - 'A')
	}
	if b >= 'A' && b <= 'Z' {
		b += ('a' - 'A')
	}
	return a == b
}
