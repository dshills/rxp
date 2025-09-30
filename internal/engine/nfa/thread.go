package nfa

import "sync"

// Thread represents an execution context.
//
// In the NFA engine, a thread tracks one possible execution path through
// the program. Threads are created at choice points and may be pooled
// for efficiency.
type Thread struct {
	State    *State
	Priority int
}

// NewThread creates a new thread with the given state.
func NewThread(state *State, priority int) *Thread {
	return &Thread{
		State:    state,
		Priority: priority,
	}
}

// Clone creates a copy of the thread with a cloned state.
func (t *Thread) Clone() *Thread {
	return &Thread{
		State:    t.State.Clone(),
		Priority: t.Priority,
	}
}

// ThreadPool manages a pool of Thread objects to reduce allocations.
//
// Threads are frequently created and discarded during execution, so
// pooling them can significantly improve performance.
type ThreadPool struct {
	pool sync.Pool
}

// NewThreadPool creates a new thread pool.
func NewThreadPool() *ThreadPool {
	return &ThreadPool{
		pool: sync.Pool{
			New: func() interface{} {
				return &Thread{}
			},
		},
	}
}

// Get retrieves a thread from the pool or creates a new one.
func (tp *ThreadPool) Get() *Thread {
	return tp.pool.Get().(*Thread)
}

// Put returns a thread to the pool for reuse.
func (tp *ThreadPool) Put(t *Thread) {
	// Clear the thread before returning to pool
	if t.State != nil {
		// Reset state to avoid retaining memory
		t.State.PC = 0
		t.State.Pos = 0
		t.State.Marks = nil
		t.State.RepeatCounters = nil
	}
	t.Priority = 0
	tp.pool.Put(t)
}

// StatePool manages a pool of State objects.
//
// Since states are cloned frequently during backtracking, pooling them
// can reduce allocation pressure.
type StatePool struct {
	pool sync.Pool
}

// NewStatePool creates a new state pool.
func NewStatePool() *StatePool {
	return &StatePool{
		pool: sync.Pool{
			New: func() interface{} {
				return &State{}
			},
		},
	}
}

// Get retrieves a state from the pool.
func (sp *StatePool) Get(groupCount int) *State {
	s := sp.pool.Get().(*State)

	// Initialize or resize captures slice
	captureSlots := groupCount * 2
	if cap(s.Captures) < captureSlots {
		s.Captures = make([]int, captureSlots)
	} else {
		s.Captures = s.Captures[:captureSlots]
	}

	// Initialize captures to -1
	for i := range s.Captures {
		s.Captures[i] = -1
	}

	// Initialize or clear maps
	if s.Marks == nil {
		s.Marks = make(map[string]int)
	} else {
		for k := range s.Marks {
			delete(s.Marks, k)
		}
	}

	if s.RepeatCounters == nil {
		s.RepeatCounters = make(map[int]int)
	} else {
		for k := range s.RepeatCounters {
			delete(s.RepeatCounters, k)
		}
	}

	s.PC = 0
	s.Pos = 0
	s.Flags = 0

	return s
}

// Put returns a state to the pool for reuse.
func (sp *StatePool) Put(s *State) {
	// Don't keep large slices in the pool
	if cap(s.Captures) > 1024 {
		s.Captures = nil
	}
	// Clear maps but keep them allocated if small
	if len(s.Marks) > 32 {
		s.Marks = nil
	}
	if len(s.RepeatCounters) > 32 {
		s.RepeatCounters = nil
	}
	sp.pool.Put(s)
}

// CallStack manages subroutine calls (for recursion and subroutines).
//
// When a pattern calls a subroutine or recurses, we need to track the
// return address.
type CallStack struct {
	frames   []CallFrame
	depth    int
	maxDepth int
}

// CallFrame represents a subroutine call frame.
type CallFrame struct {
	// ReturnPC is the program counter to return to.
	ReturnPC int

	// GroupNum is the group number being called (for subroutines).
	GroupNum int

	// SavedCaptures preserves capture state across recursive calls.
	SavedCaptures []int
}

// NewCallStack creates a new call stack.
func NewCallStack(maxDepth int) *CallStack {
	return &CallStack{
		frames:   make([]CallFrame, 0, 16),
		depth:    0,
		maxDepth: maxDepth,
	}
}

// Push adds a call frame to the stack.
//
// Returns false if the recursion depth limit is exceeded.
func (cs *CallStack) Push(frame CallFrame) bool {
	if cs.maxDepth > 0 && cs.depth >= cs.maxDepth {
		return false
	}

	cs.frames = append(cs.frames, frame)
	cs.depth++
	return true
}

// Pop removes and returns the top call frame.
//
// Returns nil if the stack is empty.
func (cs *CallStack) Pop() *CallFrame {
	if cs.depth == 0 {
		return nil
	}

	cs.depth--
	frame := cs.frames[cs.depth]
	cs.frames = cs.frames[:cs.depth]
	return &frame
}

// Peek returns the top call frame without removing it.
func (cs *CallStack) Peek() *CallFrame {
	if cs.depth == 0 {
		return nil
	}
	return &cs.frames[cs.depth-1]
}

// IsEmpty returns true if the stack is empty.
func (cs *CallStack) IsEmpty() bool {
	return cs.depth == 0
}

// Depth returns the current call depth.
func (cs *CallStack) Depth() int {
	return cs.depth
}

// Clear removes all frames from the stack.
func (cs *CallStack) Clear() {
	cs.frames = cs.frames[:0]
	cs.depth = 0
}
