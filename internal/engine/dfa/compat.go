package dfa

import (
	"github.com/dshills/rxp/internal/bytecode"
)

// IsDFACompatible determines if a program can be executed by the DFA engine.
//
// The DFA engine provides linear-time matching (O(n) for input length n)
// but cannot handle features that require backtracking or memory of previous
// captured text. This function analyzes the bytecode to detect such features.
//
// DFA-compatible features:
//   - Literals and character classes
//   - Quantifiers (*, +, ?, {n,m})
//   - Alternation (|)
//   - Anchors (^, $, \A, \z, \b, \B)
//   - Non-capturing groups
//   - Lookahead assertions (can be incorporated into DFA)
//
// DFA-incompatible features:
//   - Backreferences (need to remember captured text)
//   - Recursion/subroutines
//   - Lookbehind assertions (need to look backwards)
//   - Backtracking control verbs (*COMMIT, *PRUNE, etc.)
//   - Conditionals based on captures
//   - Capture groups (match position only, not extraction)
func IsDFACompatible(prog *bytecode.Program) bool {
	if prog == nil {
		return false
	}

	for _, inst := range prog.Instructions {
		switch inst.Op {
		// Backreferences require remembering captured text
		case bytecode.OpBackref, bytecode.OpBackrefIgnoreCase:
			return false

		// Recursion and subroutines require stack-based execution
		case bytecode.OpRecurse, bytecode.OpCall, bytecode.OpReturn:
			return false

		// Lookbehind requires backward scanning
		case bytecode.OpLookbehind, bytecode.OpNegativeLookbehind:
			return false

		// Conditionals based on captures need backtracking
		case bytecode.OpCondition:
			return false

		// Backtracking control verbs require NFA execution model
		case bytecode.OpAccept, bytecode.OpCommit, bytecode.OpPrune,
			bytecode.OpSkip, bytecode.OpThen, bytecode.OpMark:
			return false

			// All other instructions are DFA-compatible:
			// - Character matching (OpChar, OpClass, OpAny, etc.)
			// - Control flow (OpJump, OpSplit, OpMatch)
			// - Anchors (OpStartLine, OpWordBoundary, etc.)
			// - Lookahead (can be incorporated into DFA states)
			// - Quantifiers (OpRepeat - handled via epsilon closure)
			// - Capture markers (OpSaveStart/End - ignored for match detection)
		}
	}

	return true
}

// SupportsCaptures returns true if the DFA can extract capture groups.
//
// Currently, the DFA only supports finding match positions, not extracting
// individual capture groups. For patterns with captures, a hybrid approach
// is recommended: use DFA for initial match detection, then NFA for extraction.
func SupportsCaptures(prog *bytecode.Program) bool {
	// DFA can find match position (group 0) but not sub-captures
	return prog.GroupCount <= 1
}

// GetCompatibilityIssue returns a human-readable description of why
// a program is not DFA-compatible, or empty string if it is compatible.
func GetCompatibilityIssue(prog *bytecode.Program) string {
	if prog == nil {
		return "program is nil"
	}

	for _, inst := range prog.Instructions {
		switch inst.Op {
		case bytecode.OpBackref, bytecode.OpBackrefIgnoreCase:
			return "pattern contains backreferences"

		case bytecode.OpRecurse:
			return "pattern contains recursion (?R)"

		case bytecode.OpCall, bytecode.OpReturn:
			return "pattern contains subroutine calls"

		case bytecode.OpLookbehind, bytecode.OpNegativeLookbehind:
			return "pattern contains lookbehind assertions"

		case bytecode.OpCondition:
			return "pattern contains conditional expressions"

		case bytecode.OpAccept, bytecode.OpCommit, bytecode.OpPrune,
			bytecode.OpSkip, bytecode.OpThen, bytecode.OpMark:
			return "pattern contains backtracking control verbs"
		}
	}

	return ""
}

// EstimateDFAStateCount estimates the number of DFA states that will be
// generated for a program. This is used to decide whether DFA construction
// is worthwhile or if the state explosion will be too costly.
//
// Returns an estimate of state count, or -1 if estimation is not possible.
func EstimateDFAStateCount(prog *bytecode.Program) int {
	if !IsDFACompatible(prog) {
		return -1
	}

	// Rough heuristic: count instruction types that generate states
	states := 1 // Start state

	for _, inst := range prog.Instructions {
		switch inst.Op {
		// Each character match generates potential states
		case bytecode.OpChar, bytecode.OpCharIgnoreCase,
			bytecode.OpAny, bytecode.OpAnyNL,
			bytecode.OpClass, bytecode.OpNClass,
			bytecode.OpDigit, bytecode.OpNonDigit,
			bytecode.OpWord, bytecode.OpNonWord,
			bytecode.OpSpace, bytecode.OpNonSpace:
			states++

		// Split (alternation) can multiply states
		case bytecode.OpSplit:
			states *= 2

		// Repeat can create multiple states
		case bytecode.OpRepeat:
			if len(inst.Args) >= 2 {
				min := inst.Args[0]
				max := inst.Args[1]
				if max > 0 && max < 10 {
					states += int(max - min + 1)
				} else {
					states += 5 // Estimate for unbounded
				}
			}
		}
	}

	return states
}

// MaxReasonableDFAStates is the threshold for DFA state count.
// If the estimated state count exceeds this, DFA construction may be
// too expensive and NFA should be used instead.
const MaxReasonableDFAStates = 10000
