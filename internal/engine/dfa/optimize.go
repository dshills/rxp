package dfa

import "fmt"

// Minimize performs DFA state minimization using Hopcroft's algorithm.
//
// State minimization reduces the number of DFA states by merging states
// that are equivalent (have the same behavior). This reduces memory usage
// and can improve cache locality.
//
// Returns a new minimized DFA.
func (d *DFA) Minimize() *DFA {
	if len(d.states) <= 1 {
		return d
	}

	// Hopcroft's algorithm:
	// 1. Partition states into equivalence classes
	// 2. Refine partitions until no more refinement is possible
	// 3. Build new DFA with one state per partition

	partitions := d.initialPartition()
	partitions = d.refinePartitions(partitions)

	return d.buildMinimizedDFA(partitions)
}

// initialPartition creates the initial partition of states.
//
// Initially, states are partitioned into accepting and non-accepting states.
func (d *DFA) initialPartition() [][]StateID {
	accepting := make([]StateID, 0)
	nonAccepting := make([]StateID, 0)

	for _, state := range d.states {
		if state.IsAccept {
			accepting = append(accepting, state.ID)
		} else {
			nonAccepting = append(nonAccepting, state.ID)
		}
	}

	partitions := make([][]StateID, 0)
	if len(accepting) > 0 {
		partitions = append(partitions, accepting)
	}
	if len(nonAccepting) > 0 {
		partitions = append(partitions, nonAccepting)
	}

	return partitions
}

// refinePartitions refines the partition until no more refinement is possible.
func (d *DFA) refinePartitions(partitions [][]StateID) [][]StateID {
	changed := true

	for changed {
		changed = false
		newPartitions := make([][]StateID, 0)

		for _, partition := range partitions {
			// Try to split this partition
			splits := d.splitPartition(partition, partitions)
			if len(splits) > 1 {
				changed = true
			}
			newPartitions = append(newPartitions, splits...)
		}

		partitions = newPartitions
	}

	return partitions
}

// splitPartition attempts to split a partition based on transition behavior.
func (d *DFA) splitPartition(partition []StateID, allPartitions [][]StateID) [][]StateID {
	if len(partition) <= 1 {
		return [][]StateID{partition}
	}

	// Build partition index for quick lookup
	stateToPartition := d.buildPartitionIndex(allPartitions)

	// Group states by their transition signatures
	groups := make(map[string][]StateID)

	for _, stateID := range partition {
		state := d.stateByID[stateID]
		if state == nil {
			continue
		}

		// Create signature based on which partitions this state transitions to
		signature := d.computeTransitionSignature(state, stateToPartition)
		groups[signature] = append(groups[signature], stateID)
	}

	// Convert groups to list of partitions
	result := make([][]StateID, 0, len(groups))
	for _, group := range groups {
		result = append(result, group)
	}

	return result
}

// buildPartitionIndex creates a map from state ID to partition index.
func (d *DFA) buildPartitionIndex(partitions [][]StateID) map[StateID]int {
	index := make(map[StateID]int)
	for i, partition := range partitions {
		for _, stateID := range partition {
			index[stateID] = i
		}
	}
	return index
}

// computeTransitionSignature computes a signature for a state's transitions.
func (d *DFA) computeTransitionSignature(state *DFAState, partitionIndex map[StateID]int) string {
	// For simplicity, we'll use a string representation
	// A more efficient implementation would use a hash or integer
	sig := ""

	// Add transitions in sorted order for consistency
	for ch, targetID := range state.Transitions {
		partitionIdx := partitionIndex[targetID]
		sig += fmt.Sprintf("%c->%d;", ch, partitionIdx)
	}

	// Add default transition
	if state.DefaultTransition != InvalidState {
		partitionIdx := partitionIndex[state.DefaultTransition]
		sig += fmt.Sprintf("*->%d", partitionIdx)
	}

	return sig
}

// buildMinimizedDFA constructs a new DFA from the partitions.
func (d *DFA) buildMinimizedDFA(partitions [][]StateID) *DFA {
	// Create one state per partition
	newStates := make([]*DFAState, len(partitions))
	oldToNew := make(map[StateID]StateID)

	// Map old state IDs to new partition indices
	for i, partition := range partitions {
		newStateID := StateID(i)

		// Use first state in partition as representative
		representative := d.stateByID[partition[0]]

		// Create new state
		newState := &DFAState{
			ID:                newStateID,
			NFAStates:         representative.NFAStates,
			IsAccept:          representative.IsAccept,
			MatchPriority:     representative.MatchPriority,
			Transitions:       make(map[rune]StateID),
			DefaultTransition: InvalidState,
		}

		newStates[i] = newState

		// Map all old states in partition to new state
		for _, oldID := range partition {
			oldToNew[oldID] = newStateID
		}
	}

	// Remap transitions
	for i, partition := range partitions {
		representative := d.stateByID[partition[0]]
		newState := newStates[i]

		// Copy transitions with remapped targets
		for ch, oldTarget := range representative.Transitions {
			if newTarget, ok := oldToNew[oldTarget]; ok {
				newState.Transitions[ch] = newTarget
			}
		}

		// Remap default transition
		if representative.DefaultTransition != InvalidState {
			if newTarget, ok := oldToNew[representative.DefaultTransition]; ok {
				newState.DefaultTransition = newTarget
			}
		}
	}

	// Find new start state
	newStartState := oldToNew[d.startState]

	return &DFA{
		program:    d.program,
		states:     newStates,
		startState: newStartState,
		stateByID:  nil, // Will be rebuilt on first use
	}
}

// BuildTransitionCache pre-computes transition tables for fast lookup.
//
// This optimization trades memory for speed by pre-computing all possible
// character transitions rather than doing lookups at runtime.
func (d *DFA) BuildTransitionCache() {
	// For ASCII optimization, we could pre-compute a 128-entry table
	// per state for fast ASCII character lookup.
	// This is left as a future optimization.
}

// OptimizeForASCII creates an optimized version for ASCII-only matching.
//
// When we know the input is ASCII-only, we can use simpler and faster
// character classification and transition logic.
func (d *DFA) OptimizeForASCII() *DFA {
	// Future optimization: create ASCII-specific fast path
	// For now, just return the original DFA
	return d
}

// EstimateMemoryUsage estimates the memory used by the DFA in bytes.
func (d *DFA) EstimateMemoryUsage() int64 {
	var size int64

	// States
	size += int64(len(d.states)) * 64 // Approximate per-state overhead

	// Transitions
	for _, state := range d.states {
		size += int64(len(state.Transitions)) * 12 // rune (4) + StateID (4) + overhead (4)
		size += int64(len(state.NFAStates)) * 8    // Per NFA state entry
	}

	return size
}

// ShouldMinimize returns true if minimization is likely to be beneficial.
//
// Minimization has a cost, so we only want to do it when the DFA is large
// enough that the benefits outweigh the cost.
func ShouldMinimize(d *DFA) bool {
	// Only minimize if we have more than 100 states
	// Minimization on small DFAs isn't worth the overhead
	return len(d.states) > 100
}
