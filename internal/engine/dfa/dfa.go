// Package dfa implements a deterministic finite automaton (DFA) execution
// engine for simple regular expressions.
//
// The DFA engine provides linear-time matching O(n) for input length n,
// making it significantly faster than backtracking NFA for patterns that
// don't require advanced features like backreferences or recursion.
//
// The DFA engine is suitable for patterns containing:
//   - Literals and character classes
//   - Quantifiers (*, +, ?, {n,m})
//   - Alternation (|)
//   - Anchors (^, $, \b, etc.)
//   - Non-capturing groups
//   - Lookahead assertions
//
// The DFA engine cannot handle:
//   - Backreferences
//   - Recursion/subroutines
//   - Lookbehind assertions
//   - Backtracking control verbs
//   - Conditionals
package dfa

import (
	"fmt"
	"unicode/utf8"

	"github.com/dshills/rxp/internal/bytecode"
	"github.com/dshills/rxp/internal/engine"
)

// DFA represents a compiled DFA for pattern matching.
//
// The DFA is constructed from bytecode using the subset construction
// algorithm. Each DFA state represents a set of NFA (bytecode) positions
// that could be active simultaneously.
type DFA struct {
	// program is the original bytecode program
	program *bytecode.Program

	// states contains all DFA states
	states []*DFAState

	// startState is the initial state ID
	startState StateID

	// stateByID provides fast lookup of states by ID
	stateByID map[StateID]*DFAState
}

// Ensure DFA implements the Engine interface
var _ engine.Engine = (*DFA)(nil)

// NewDFA creates a new DFA for the given program.
//
// Returns an error if the program is not DFA-compatible or if DFA
// construction fails.
func NewDFA(prog *bytecode.Program) (*DFA, error) {
	builder := NewDFABuilder(prog)
	return builder.Build()
}

// Execute implements the Engine interface.
//
// Executes the DFA against the input starting at position 0.
func (d *DFA) Execute(program *bytecode.Program, input engine.Input, limits engine.Limits) (*engine.MatchResult, error) {
	return d.ExecuteAt(program, input, 0, limits)
}

// ExecuteAt implements the Engine interface.
//
// Executes the DFA against the input starting at the specified position.
// This allows finding multiple matches or continuing after a previous match.
func (d *DFA) ExecuteAt(program *bytecode.Program, input engine.Input, startPos int, limits engine.Limits) (*engine.MatchResult, error) {
	// Note: We don't check if d.program == program because the DFA was built
	// from the program structure, not from the pointer itself. The bytecode
	// structure is immutable once compiled.

	// Initialize state lookup if not already done
	if d.stateByID == nil {
		d.stateByID = make(map[StateID]*DFAState, len(d.states))
		for _, state := range d.states {
			d.stateByID[state.ID] = state
		}
	}

	// Find match starting from startPos
	return d.findMatch(input, startPos, limits)
}

// CanExecute implements the Engine interface.
//
// Returns true only if the program is DFA-compatible.
func (d *DFA) CanExecute(program *bytecode.Program) bool {
	return IsDFACompatible(program)
}

// Name implements the Engine interface.
func (d *DFA) Name() string {
	return "DFA"
}

// findMatch performs DFA matching starting from the given position.
//
// The algorithm:
//  1. Start in the initial DFA state
//  2. For each input character:
//     a. Look up the transition for that character
//     b. Move to the next state
//     c. If the state is accepting, record the match position
//  3. Return the longest match found
func (d *DFA) findMatch(input engine.Input, startPos int, limits engine.Limits) (*engine.MatchResult, error) {
	inputLen := input.Len()

	// Try matching at each position starting from startPos
	for matchStart := startPos; matchStart < inputLen; matchStart++ {
		result := d.tryMatchAt(input, matchStart, limits)
		if result != nil {
			return result, nil
		}

		// If pattern is anchored at start, only try position 0
		if d.program.StartAnchored && matchStart == 0 {
			break
		}
	}

	// No match found
	return nil, nil
}

// tryMatchAt attempts to match starting at a specific position.
func (d *DFA) tryMatchAt(input engine.Input, startPos int, limits engine.Limits) *engine.MatchResult {
	currentState := d.stateByID[d.startState]
	if currentState == nil {
		return nil
	}

	pos := startPos
	lastAcceptPos := -1

	// Track if we've seen any accept state
	if currentState.IsAccept {
		lastAcceptPos = pos
	}

	inputLen := input.Len()

	// Process input character by character
	for pos < inputLen {
		// Decode next rune
		ch, width := d.decodeRune(input, pos)
		if ch == utf8.RuneError && width == 1 {
			// Invalid UTF-8, skip byte
			pos++
			continue
		}

		// Look up transition
		nextStateID := currentState.GetTransition(ch)
		if nextStateID == InvalidState {
			// No transition, matching stops here
			break
		}

		// Move to next state
		nextState := d.stateByID[nextStateID]
		if nextState == nil {
			break
		}

		currentState = nextState
		pos += width

		// Check if this is an accepting state
		if currentState.IsAccept {
			lastAcceptPos = pos
		}
	}

	// If we found an accepting state, return the match
	if lastAcceptPos >= 0 {
		groups := []engine.GroupCapture{
			{
				Start: startPos,
				End:   lastAcceptPos,
			},
		}

		// Add empty captures for other groups
		for i := 1; i < d.program.GroupCount; i++ {
			groups = append(groups, engine.GroupCapture{Start: -1, End: -1})
		}

		return &engine.MatchResult{
			Groups: groups,
			Input:  input,
		}
	}

	return nil
}

// decodeRune decodes a rune from the input at the given position.
func (d *DFA) decodeRune(input engine.Input, pos int) (rune, int) {
	// Get bytes starting at pos
	inputLen := input.Len()
	if pos >= inputLen {
		return 0, 0
	}

	// Fast path for ASCII
	b := input.At(pos)
	if b < utf8.RuneSelf {
		return b, 1
	}

	// Decode UTF-8
	remaining := inputLen - pos
	if remaining > 4 {
		remaining = 4 // Max UTF-8 sequence length
	}

	bytes := make([]byte, remaining)
	for i := 0; i < remaining; i++ {
		bytes[i] = byte(input.At(pos + i))
	}

	ch, width := utf8.DecodeRune(bytes)
	return ch, width
}

// StateCount returns the number of states in the DFA.
func (d *DFA) StateCount() int {
	return len(d.states)
}

// String returns a string representation of the DFA for debugging.
func (d *DFA) String() string {
	return fmt.Sprintf("DFA{states=%d, start=%d}", len(d.states), d.startState)
}

// TryBuild attempts to build a DFA for the given program.
//
// Returns the DFA if successful, or nil if the program is not DFA-compatible
// or if DFA construction is not practical (too many states).
//
// This is a convenience function for engine selection logic.
func TryBuild(prog *bytecode.Program) *DFA {
	if !IsDFACompatible(prog) {
		return nil
	}

	builder := NewDFABuilder(prog)
	if !builder.CanBuildDFA() {
		return nil
	}

	dfa, err := builder.Build()
	if err != nil {
		return nil
	}

	return dfa
}
