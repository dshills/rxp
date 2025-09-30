package nfa

// BacktrackStack manages backtracking choice points.
//
// When execution reaches a choice point (e.g., alternation or quantifiers),
// we save the current state and continue with one branch. If that branch
// fails, we pop the stack and try the alternative.
type BacktrackStack struct {
	entries  []BacktrackEntry
	depth    int
	maxDepth int
}

// BacktrackEntry represents a saved choice point.
type BacktrackEntry struct {
	// State is the saved execution state.
	State *State

	// PC is the alternative program counter to try.
	PC int

	// Type categorizes this backtrack point for pruning.
	Type BacktrackType

	// Priority affects backtracking order (higher = try first).
	Priority int
}

// BacktrackType categorizes backtrack points.
type BacktrackType int

const (
	// BacktrackChoice is a normal choice point (alternation).
	BacktrackChoice BacktrackType = iota

	// BacktrackQuantifier is from a quantifier.
	BacktrackQuantifier

	// BacktrackAtomic is within an atomic group (should be discarded on exit).
	BacktrackAtomic

	// BacktrackAssertion is within an assertion (lookahead/lookbehind).
	BacktrackAssertion
)

// NewBacktrackStack creates a new backtracking stack.
func NewBacktrackStack(maxDepth int) *BacktrackStack {
	return &BacktrackStack{
		entries:  make([]BacktrackEntry, 0, 64), // Pre-allocate some space
		depth:    0,
		maxDepth: maxDepth,
	}
}

// Push adds a choice point to the stack.
//
// Returns false if the stack depth limit is exceeded.
func (bs *BacktrackStack) Push(entry BacktrackEntry) bool {
	if bs.maxDepth > 0 && bs.depth >= bs.maxDepth {
		return false
	}

	bs.entries = append(bs.entries, entry)
	bs.depth++
	return true
}

// Pop removes and returns the top choice point.
//
// Returns nil if the stack is empty.
func (bs *BacktrackStack) Pop() *BacktrackEntry {
	if bs.depth == 0 {
		return nil
	}

	bs.depth--
	entry := bs.entries[bs.depth]
	bs.entries = bs.entries[:bs.depth]
	return &entry
}

// Peek returns the top choice point without removing it.
func (bs *BacktrackStack) Peek() *BacktrackEntry {
	if bs.depth == 0 {
		return nil
	}
	return &bs.entries[bs.depth-1]
}

// IsEmpty returns true if the stack is empty.
func (bs *BacktrackStack) IsEmpty() bool {
	return bs.depth == 0
}

// Depth returns the current stack depth.
func (bs *BacktrackStack) Depth() int {
	return bs.depth
}

// Clear removes all entries from the stack.
func (bs *BacktrackStack) Clear() {
	bs.entries = bs.entries[:0]
	bs.depth = 0
}

// PruneTo removes all backtrack points above a certain position.
//
// This is used for (*PRUNE) which discards backtrack points to a position.
func (bs *BacktrackStack) PruneTo(pos int) {
	newDepth := 0
	for i := 0; i < bs.depth; i++ {
		if bs.entries[i].State.Pos < pos {
			bs.entries[newDepth] = bs.entries[i]
			newDepth++
		}
	}
	bs.entries = bs.entries[:newDepth]
	bs.depth = newDepth
}

// PruneType removes all backtrack points of a specific type.
//
// This is used when exiting atomic groups to discard internal choice points.
func (bs *BacktrackStack) PruneType(typ BacktrackType) {
	newDepth := 0
	for i := 0; i < bs.depth; i++ {
		if bs.entries[i].Type != typ {
			bs.entries[newDepth] = bs.entries[i]
			newDepth++
		}
	}
	bs.entries = bs.entries[:newDepth]
	bs.depth = newDepth
}

// PruneAbove removes all backtrack points above a certain depth.
//
// This is used to restore the stack to a previous state.
func (bs *BacktrackStack) PruneAbove(targetDepth int) {
	if targetDepth < bs.depth {
		bs.entries = bs.entries[:targetDepth]
		bs.depth = targetDepth
	}
}

// SaveDepth returns the current depth for later restoration.
func (bs *BacktrackStack) SaveDepth() int {
	return bs.depth
}

// RestoreDepth restores the stack to a saved depth.
func (bs *BacktrackStack) RestoreDepth(savedDepth int) {
	bs.PruneAbove(savedDepth)
}

// GetAll returns all backtrack entries (for debugging).
func (bs *BacktrackStack) GetAll() []BacktrackEntry {
	result := make([]BacktrackEntry, bs.depth)
	copy(result, bs.entries[:bs.depth])
	return result
}

// Reset clears the stack and resets statistics.
func (bs *BacktrackStack) Reset() {
	bs.Clear()
}
