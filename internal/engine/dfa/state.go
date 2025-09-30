package dfa

import (
	"fmt"
	"sort"
)

// StateID uniquely identifies a DFA state.
type StateID int32

const (
	// InvalidState represents an invalid or non-existent state.
	InvalidState StateID = -1

	// StartState is the initial state of the DFA.
	StartState StateID = 0
)

// DFAState represents a single state in the DFA.
//
// A DFA state corresponds to a set of NFA positions (instruction offsets)
// that could be active simultaneously. The DFA simulates multiple NFA
// threads in parallel by tracking which instruction positions are reachable.
type DFAState struct {
	// ID uniquely identifies this state.
	ID StateID

	// NFAStates is the set of NFA instruction positions represented by this state.
	// This is the core of the subset construction algorithm: each DFA state
	// corresponds to a set of NFA states.
	NFAStates map[int]struct{}

	// IsAccept is true if this state represents a successful match.
	// This is true if any of the NFA states is an OpMatch instruction.
	IsAccept bool

	// MatchPriority is used when multiple accept states are reachable.
	// Lower values have higher priority (prefer earlier matches).
	MatchPriority int

	// Transitions maps input characters to next states.
	// This is lazily populated as characters are encountered.
	Transitions map[rune]StateID

	// DefaultTransition is used for characters not in Transitions.
	// InvalidState means no transition exists (match fails).
	DefaultTransition StateID
}

// NewDFAState creates a new DFA state representing the given NFA states.
func NewDFAState(id StateID, nfaStates map[int]struct{}) *DFAState {
	return &DFAState{
		ID:                id,
		NFAStates:         nfaStates,
		IsAccept:          false,
		MatchPriority:     0,
		Transitions:       make(map[rune]StateID),
		DefaultTransition: InvalidState,
	}
}

// AddNFAState adds an NFA instruction position to this state.
func (s *DFAState) AddNFAState(pos int) {
	if s.NFAStates == nil {
		s.NFAStates = make(map[int]struct{})
	}
	s.NFAStates[pos] = struct{}{}
}

// ContainsNFAState returns true if this state includes the given NFA position.
func (s *DFAState) ContainsNFAState(pos int) bool {
	_, ok := s.NFAStates[pos]
	return ok
}

// AddTransition adds a transition on the given character to the target state.
func (s *DFAState) AddTransition(ch rune, target StateID) {
	if s.Transitions == nil {
		s.Transitions = make(map[rune]StateID)
	}
	s.Transitions[ch] = target
}

// GetTransition returns the target state for the given character.
// Returns InvalidState if no transition exists.
func (s *DFAState) GetTransition(ch rune) StateID {
	if target, ok := s.Transitions[ch]; ok {
		return target
	}
	return s.DefaultTransition
}

// Equals returns true if this state represents the same set of NFA states.
// This is used for state deduplication during DFA construction.
func (s *DFAState) Equals(other *DFAState) bool {
	if len(s.NFAStates) != len(other.NFAStates) {
		return false
	}
	for pos := range s.NFAStates {
		if !other.ContainsNFAState(pos) {
			return false
		}
	}
	return true
}

// Hash returns a hash of the NFA state set for deduplication.
func (s *DFAState) Hash() uint64 {
	// Sort NFA states for consistent hashing
	positions := make([]int, 0, len(s.NFAStates))
	for pos := range s.NFAStates {
		positions = append(positions, pos)
	}
	sort.Ints(positions)

	// Simple hash: sum of positions with multipliers
	var hash uint64 = 5381
	for _, pos := range positions {
		hash = ((hash << 5) + hash) + uint64(pos)
	}
	return hash
}

// String returns a string representation for debugging.
func (s *DFAState) String() string {
	positions := make([]int, 0, len(s.NFAStates))
	for pos := range s.NFAStates {
		positions = append(positions, pos)
	}
	sort.Ints(positions)

	accept := ""
	if s.IsAccept {
		accept = " [ACCEPT]"
	}

	return fmt.Sprintf("State %d: NFA%v%s", s.ID, positions, accept)
}

// DFAStateSet manages a collection of DFA states with deduplication.
//
// During DFA construction, we need to track which states have been created
// and avoid creating duplicate states that represent the same set of NFA
// positions. This structure provides efficient lookup and deduplication.
type DFAStateSet struct {
	// states maps state IDs to states
	states map[StateID]*DFAState

	// statesByHash maps hash values to states for deduplication
	statesByHash map[uint64][]*DFAState

	// nextID is the next state ID to assign
	nextID StateID
}

// NewDFAStateSet creates a new empty state set.
func NewDFAStateSet() *DFAStateSet {
	return &DFAStateSet{
		states:       make(map[StateID]*DFAState),
		statesByHash: make(map[uint64][]*DFAState),
		nextID:       StartState,
	}
}

// Add adds a state to the set or returns an existing equivalent state.
//
// If a state with the same set of NFA positions already exists, returns
// that state instead of adding a new one. This is the key to keeping the
// DFA size manageable during construction.
func (ss *DFAStateSet) Add(nfaStates map[int]struct{}) *DFAState {
	// Create temporary state for hashing and comparison
	temp := NewDFAState(InvalidState, nfaStates)
	hash := temp.Hash()

	// Check if equivalent state exists
	if candidates, ok := ss.statesByHash[hash]; ok {
		for _, candidate := range candidates {
			if candidate.Equals(temp) {
				return candidate
			}
		}
	}

	// Create new state
	state := NewDFAState(ss.nextID, nfaStates)
	ss.nextID++

	ss.states[state.ID] = state
	ss.statesByHash[hash] = append(ss.statesByHash[hash], state)

	return state
}

// Get returns the state with the given ID, or nil if not found.
func (ss *DFAStateSet) Get(id StateID) *DFAState {
	return ss.states[id]
}

// Count returns the number of states in the set.
func (ss *DFAStateSet) Count() int {
	return len(ss.states)
}

// All returns all states in the set.
func (ss *DFAStateSet) All() []*DFAState {
	states := make([]*DFAState, 0, len(ss.states))
	for _, state := range ss.states {
		states = append(states, state)
	}
	// Sort by ID for consistent ordering
	sort.Slice(states, func(i, j int) bool {
		return states[i].ID < states[j].ID
	})
	return states
}

// Clear removes all states from the set.
func (ss *DFAStateSet) Clear() {
	ss.states = make(map[StateID]*DFAState)
	ss.statesByHash = make(map[uint64][]*DFAState)
	ss.nextID = StartState
}

// CloneNFAStates creates a copy of an NFA state set.
func CloneNFAStates(states map[int]struct{}) map[int]struct{} {
	clone := make(map[int]struct{}, len(states))
	for pos := range states {
		clone[pos] = struct{}{}
	}
	return clone
}

// MergeNFAStates merges multiple NFA state sets into one.
func MergeNFAStates(sets ...map[int]struct{}) map[int]struct{} {
	merged := make(map[int]struct{})
	for _, set := range sets {
		for pos := range set {
			merged[pos] = struct{}{}
		}
	}
	return merged
}
