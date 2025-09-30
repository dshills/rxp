package dfa

import (
	"fmt"

	"github.com/dshills/rxp/internal/bytecode"
)

// DFABuilder constructs a DFA from bytecode.
//
// The builder implements the subset construction algorithm, which converts
// an NFA (represented by our bytecode) into a DFA by creating states that
// represent sets of NFA positions.
type DFABuilder struct {
	program *bytecode.Program
	states  *DFAStateSet

	// workQueue contains states whose transitions haven't been computed yet
	workQueue []*DFAState

	// characterSet is the set of all characters that appear in the program
	// We use this to know which transitions to compute
	characterSet map[rune]struct{}

	// processed tracks which states have had their transitions computed
	processed map[StateID]bool
}

// NewDFABuilder creates a new DFA builder for the given program.
func NewDFABuilder(prog *bytecode.Program) *DFABuilder {
	return &DFABuilder{
		program:      prog,
		states:       NewDFAStateSet(),
		workQueue:    make([]*DFAState, 0),
		characterSet: make(map[rune]struct{}),
		processed:    make(map[StateID]bool),
	}
}

// Build constructs the DFA.
//
// Returns the constructed DFA, or an error if the program is not
// DFA-compatible or if the state explosion is too large.
func (b *DFABuilder) Build() (*DFA, error) {
	// Check if the program is DFA-compatible
	if !IsDFACompatible(b.program) {
		return nil, fmt.Errorf("program is not DFA-compatible: %s",
			GetCompatibilityIssue(b.program))
	}

	// Estimate state count to prevent excessive memory usage
	estimatedStates := EstimateDFAStateCount(b.program)
	if estimatedStates > MaxReasonableDFAStates {
		return nil, fmt.Errorf("estimated DFA state count (%d) exceeds limit (%d)",
			estimatedStates, MaxReasonableDFAStates)
	}

	// Extract all characters that appear in the program
	b.extractCharacterSet()

	// Create initial state from epsilon closure of position 0
	initialNFAStates := make(map[int]struct{})
	initialNFAStates[0] = struct{}{}
	initialClosure := EpsilonClosure(initialNFAStates, b.program)

	startState := b.states.Add(initialClosure)
	b.markAcceptStates(startState)
	b.workQueue = append(b.workQueue, startState)

	// Process work queue: compute transitions for each state
	for len(b.workQueue) > 0 {
		// Check if we're exceeding state limits
		if b.states.Count() > MaxReasonableDFAStates {
			return nil, fmt.Errorf("DFA state count exceeded limit during construction: %d",
				b.states.Count())
		}

		// Pop state from queue
		state := b.workQueue[0]
		b.workQueue = b.workQueue[1:]

		// Skip if already processed
		if b.processed[state.ID] {
			continue
		}
		b.processed[state.ID] = true

		// Compute transitions for this state
		b.computeTransitions(state)
	}

	// Create DFA from built states
	dfa := &DFA{
		program:    b.program,
		states:     b.states.All(),
		startState: startState.ID,
	}

	return dfa, nil
}

// CanBuildDFA returns true if a DFA can be built for the program.
//
// This checks compatibility and estimates whether the DFA will be
// reasonable in size.
func (b *DFABuilder) CanBuildDFA() bool {
	if !IsDFACompatible(b.program) {
		return false
	}

	estimatedStates := EstimateDFAStateCount(b.program)
	return estimatedStates <= MaxReasonableDFAStates
}

// extractCharacterSet finds all characters that appear in the program.
//
// This is used to determine which character transitions to compute.
// For character classes, we extract representative characters from ranges.
func (b *DFABuilder) extractCharacterSet() {
	for _, inst := range b.program.Instructions {
		switch inst.Op {
		case bytecode.OpChar, bytecode.OpCharIgnoreCase:
			if len(inst.Args) > 0 {
				b.characterSet[rune(inst.Args[0])] = struct{}{}
			}

		case bytecode.OpString, bytecode.OpStringIgnoreCase:
			if len(inst.Args) >= 2 {
				strIdx := int(inst.Args[1])
				if strIdx >= 0 && strIdx < len(b.program.Strings) {
					str := b.program.Strings[strIdx]
					for _, ch := range str {
						b.characterSet[ch] = struct{}{}
					}
				}
			}

		case bytecode.OpClass, bytecode.OpNClass:
			// Extract characters from character class ranges
			if len(inst.Args) > 0 {
				classIdx := int(inst.Args[0])
				if classIdx >= 0 && classIdx < len(b.program.Classes) {
					class := b.program.Classes[classIdx]
					for _, r := range class.Ranges {
						// Add start, end, and some middle characters from each range
						b.characterSet[r.Start] = struct{}{}
						b.characterSet[r.End] = struct{}{}
						if r.End > r.Start+1 {
							mid := (r.Start + r.End) / 2
							b.characterSet[mid] = struct{}{}
						}
					}
				}
			}
		}
	}

	// Always include common ASCII characters for better coverage
	commonChars := []rune{
		'a', 'b', 'm', 'x', 'z', 'A', 'Z', '0', '9', ' ', '\t', '\n', '\r',
		'.', ',', ';', ':', '!', '?', '-', '_',
	}
	for _, ch := range commonChars {
		b.characterSet[ch] = struct{}{}
	}
}

// computeTransitions computes all outgoing transitions for a state.
//
// For each character in the character set, we compute which NFA states
// would be reached by consuming that character, and create or reuse
// the corresponding DFA state.
func (b *DFABuilder) computeTransitions(state *DFAState) {
	// Try each character in the character set
	for ch := range b.characterSet {
		nextNFAStates := ComputeTransition(state.NFAStates, ch, b.program)

		// If no states reachable, no transition
		if len(nextNFAStates) == 0 {
			continue
		}

		// Find or create DFA state for this NFA state set
		nextState := b.states.Add(nextNFAStates)

		// If this is a new state, mark accept status and queue for processing
		if !b.processed[nextState.ID] {
			b.markAcceptStates(nextState)
			b.workQueue = append(b.workQueue, nextState)
		}

		// Add transition
		state.AddTransition(ch, nextState.ID)
	}

	// For character classes and "any" patterns, we need a more sophisticated approach
	// We'll use a default transition for unspecified characters
	b.computeDefaultTransition(state)
}

// computeDefaultTransition computes a default transition for characters
// not explicitly in the transition table.
//
// This is particularly important for character classes and "any" patterns.
func (b *DFABuilder) computeDefaultTransition(state *DFAState) {
	// Check if any NFA state in this DFA state can match arbitrary characters
	hasAnyMatch := false

	for pos := range state.NFAStates {
		if pos < 0 || pos >= len(b.program.Instructions) {
			continue
		}

		inst := b.program.Instructions[pos]
		switch inst.Op {
		case bytecode.OpAny, bytecode.OpAnyNL,
			bytecode.OpClass, bytecode.OpNClass:
			hasAnyMatch = true
			break
		}
	}

	if hasAnyMatch {
		// Compute transition for a representative "other" character
		// Use a character unlikely to be in explicit transitions
		otherChar := rune(0x10000) // High Unicode point

		nextNFAStates := ComputeTransition(state.NFAStates, otherChar, b.program)
		if len(nextNFAStates) > 0 {
			nextState := b.states.Add(nextNFAStates)
			if !b.processed[nextState.ID] {
				b.markAcceptStates(nextState)
				b.workQueue = append(b.workQueue, nextState)
			}
			state.DefaultTransition = nextState.ID
		}
	}
}

// markAcceptStates marks a state as accepting if any of its NFA states
// is an OpMatch instruction.
func (b *DFABuilder) markAcceptStates(state *DFAState) {
	for pos := range state.NFAStates {
		if pos >= 0 && pos < len(b.program.Instructions) {
			inst := b.program.Instructions[pos]
			if inst.Op == bytecode.OpMatch {
				state.IsAccept = true
				state.MatchPriority = pos // Earlier matches have priority
				return
			}
		}
	}
}
