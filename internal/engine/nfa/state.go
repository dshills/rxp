package nfa

import "github.com/dshills/rxp/internal/bytecode"

// State represents the execution state at a point in the match.
//
// The state includes the program counter, input position, capture group
// positions, and any option flags that may be modified during execution.
type State struct {
	// PC is the program counter (instruction index).
	PC int

	// Pos is the current position in the input (byte offset).
	Pos int

	// Captures stores capture group positions.
	// Each group uses 2 slots: [start, end].
	// Index 0,1 is group 0 (overall match), 2,3 is group 1, etc.
	// -1 indicates the group did not participate in the match.
	Captures []int

	// Marks stores named marks set by (*MARK:NAME) verbs.
	Marks map[string]int

	// Flags contains current option flags (may be modified by (?i) etc.).
	Flags bytecode.OptionsFlags

	// RepeatCounters tracks iteration counts for quantifiers.
	// Key is the PC of the OpRepeat instruction.
	RepeatCounters map[int]int
}

// NewState creates a new execution state.
func NewState(groupCount int, flags bytecode.OptionsFlags) *State {
	captureSlots := groupCount * 2
	captures := make([]int, captureSlots)
	for i := range captures {
		captures[i] = -1
	}

	return &State{
		PC:             0,
		Pos:            0,
		Captures:       captures,
		Marks:          make(map[string]int),
		Flags:          flags,
		RepeatCounters: make(map[int]int),
	}
}

// Clone creates a deep copy of the state.
//
// This is used when creating choice points for backtracking.
func (s *State) Clone() *State {
	clone := &State{
		PC:             s.PC,
		Pos:            s.Pos,
		Captures:       make([]int, len(s.Captures)),
		Marks:          make(map[string]int, len(s.Marks)),
		Flags:          s.Flags,
		RepeatCounters: make(map[int]int, len(s.RepeatCounters)),
	}

	copy(clone.Captures, s.Captures)

	for k, v := range s.Marks {
		clone.Marks[k] = v
	}

	for k, v := range s.RepeatCounters {
		clone.RepeatCounters[k] = v
	}

	return clone
}

// SaveCapture saves a capture position.
func (s *State) SaveCapture(slot, pos int) {
	if slot >= 0 && slot < len(s.Captures) {
		s.Captures[slot] = pos
	}
}

// GetCapture retrieves a capture position.
func (s *State) GetCapture(slot int) int {
	if slot >= 0 && slot < len(s.Captures) {
		return s.Captures[slot]
	}
	return -1
}

// CaptureStart returns the start position of a group.
func (s *State) CaptureStart(groupNum int) int {
	slot := groupNum * 2
	return s.GetCapture(slot)
}

// CaptureEnd returns the end position of a group.
func (s *State) CaptureEnd(groupNum int) int {
	slot := groupNum*2 + 1
	return s.GetCapture(slot)
}

// IsGroupSet returns true if a capture group has been set.
func (s *State) IsGroupSet(groupNum int) bool {
	start := s.CaptureStart(groupNum)
	end := s.CaptureEnd(groupNum)
	return start >= 0 && end >= 0
}

// SetGroup sets both start and end positions for a group.
func (s *State) SetGroup(groupNum, start, end int) {
	startSlot := groupNum * 2
	endSlot := groupNum*2 + 1
	s.SaveCapture(startSlot, start)
	s.SaveCapture(endSlot, end)
}

// IncrementRepeatCounter increments the counter for a quantifier.
func (s *State) IncrementRepeatCounter(pc int) {
	s.RepeatCounters[pc]++
}

// GetRepeatCounter returns the current count for a quantifier.
func (s *State) GetRepeatCounter(pc int) int {
	return s.RepeatCounters[pc]
}

// ResetRepeatCounter resets the counter for a quantifier.
func (s *State) ResetRepeatCounter(pc int) {
	delete(s.RepeatCounters, pc)
}

// SetMark sets a named mark at the current position.
func (s *State) SetMark(name string) {
	s.Marks[name] = s.Pos
}

// GetMark retrieves the position of a named mark.
func (s *State) GetMark(name string) (int, bool) {
	pos, ok := s.Marks[name]
	return pos, ok
}

// HasFlag checks if a specific flag is set.
func (s *State) HasFlag(flag bytecode.OptionsFlags) bool {
	return s.Flags&flag != 0
}

// SetFlags sets option flags.
func (s *State) SetFlags(flags bytecode.OptionsFlags) {
	s.Flags = flags
}

// AddFlags adds option flags.
func (s *State) AddFlags(flags bytecode.OptionsFlags) {
	s.Flags |= flags
}

// RemoveFlags removes option flags.
func (s *State) RemoveFlags(flags bytecode.OptionsFlags) {
	s.Flags &^= flags
}

// IsCaseInsensitive checks if case-insensitive matching is enabled.
func (s *State) IsCaseInsensitive() bool {
	return s.HasFlag(bytecode.FlagCaseInsensitive)
}

// IsMultiline checks if multiline mode is enabled.
func (s *State) IsMultiline() bool {
	return s.HasFlag(bytecode.FlagMultiline)
}

// IsDotAll checks if DOTALL mode is enabled.
func (s *State) IsDotAll() bool {
	return s.HasFlag(bytecode.FlagDotAll)
}
