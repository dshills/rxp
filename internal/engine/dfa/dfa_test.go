package dfa

import (
	"testing"

	"github.com/dshills/rxp/internal/bytecode"
	"github.com/dshills/rxp/internal/engine"
)

// TestDFACompatibility tests the compatibility checking logic.
func TestDFACompatibility(t *testing.T) {
	tests := []struct {
		name       string
		program    *bytecode.Program
		compatible bool
		issue      string
	}{
		{
			name: "simple literal",
			program: &bytecode.Program{
				Instructions: []bytecode.Instruction{
					{Op: bytecode.OpChar, Args: []int32{'a'}},
					{Op: bytecode.OpMatch},
				},
			},
			compatible: true,
			issue:      "",
		},
		{
			name: "backreference",
			program: &bytecode.Program{
				Instructions: []bytecode.Instruction{
					{Op: bytecode.OpSaveStart, Args: []int32{1}},
					{Op: bytecode.OpChar, Args: []int32{'a'}},
					{Op: bytecode.OpSaveEnd, Args: []int32{1}},
					{Op: bytecode.OpBackref, Args: []int32{1}},
					{Op: bytecode.OpMatch},
				},
				GroupCount: 2,
			},
			compatible: false,
			issue:      "pattern contains backreferences",
		},
		{
			name: "recursion",
			program: &bytecode.Program{
				Instructions: []bytecode.Instruction{
					{Op: bytecode.OpChar, Args: []int32{'a'}},
					{Op: bytecode.OpRecurse},
					{Op: bytecode.OpMatch},
				},
			},
			compatible: false,
			issue:      "pattern contains recursion (?R)",
		},
		{
			name: "lookbehind",
			program: &bytecode.Program{
				Instructions: []bytecode.Instruction{
					{Op: bytecode.OpLookbehind, Args: []int32{2, 1}},
					{Op: bytecode.OpChar, Args: []int32{'a'}},
					{Op: bytecode.OpAssertEnd},
					{Op: bytecode.OpChar, Args: []int32{'b'}},
					{Op: bytecode.OpMatch},
				},
			},
			compatible: false,
			issue:      "pattern contains lookbehind assertions",
		},
		{
			name: "character class",
			program: &bytecode.Program{
				Instructions: []bytecode.Instruction{
					{Op: bytecode.OpClass, Args: []int32{0}},
					{Op: bytecode.OpMatch},
				},
				Classes: []bytecode.CharClass{
					{
						Ranges: []bytecode.RuneRange{
							{Start: 'a', End: 'z'},
						},
					},
				},
			},
			compatible: true,
			issue:      "",
		},
		{
			name: "alternation",
			program: &bytecode.Program{
				Instructions: []bytecode.Instruction{
					{Op: bytecode.OpSplit, Args: []int32{1, 3}},
					{Op: bytecode.OpChar, Args: []int32{'a'}},
					{Op: bytecode.OpJump, Args: []int32{2}},
					{Op: bytecode.OpChar, Args: []int32{'b'}},
					{Op: bytecode.OpMatch},
				},
			},
			compatible: true,
			issue:      "",
		},
		{
			name: "backtracking control",
			program: &bytecode.Program{
				Instructions: []bytecode.Instruction{
					{Op: bytecode.OpChar, Args: []int32{'a'}},
					{Op: bytecode.OpCommit},
					{Op: bytecode.OpMatch},
				},
			},
			compatible: false,
			issue:      "pattern contains backtracking control verbs",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			compatible := IsDFACompatible(tt.program)
			if compatible != tt.compatible {
				t.Errorf("IsDFACompatible() = %v, want %v", compatible, tt.compatible)
			}

			issue := GetCompatibilityIssue(tt.program)
			if tt.compatible && issue != "" {
				t.Errorf("GetCompatibilityIssue() = %q, want empty for compatible program", issue)
			}
			if !tt.compatible && issue != tt.issue {
				t.Errorf("GetCompatibilityIssue() = %q, want %q", issue, tt.issue)
			}
		})
	}
}

// TestDFAStateEquality tests state equality checking.
func TestDFAStateEquality(t *testing.T) {
	state1 := NewDFAState(1, map[int]struct{}{0: {}, 1: {}, 2: {}})
	state2 := NewDFAState(2, map[int]struct{}{0: {}, 1: {}, 2: {}})
	state3 := NewDFAState(3, map[int]struct{}{0: {}, 1: {}})

	if !state1.Equals(state2) {
		t.Errorf("state1 should equal state2 (same NFA states)")
	}

	if state1.Equals(state3) {
		t.Errorf("state1 should not equal state3 (different NFA states)")
	}
}

// TestDFAStateHash tests state hashing for deduplication.
func TestDFAStateHash(t *testing.T) {
	state1 := NewDFAState(1, map[int]struct{}{0: {}, 1: {}, 2: {}})
	state2 := NewDFAState(2, map[int]struct{}{0: {}, 1: {}, 2: {}})
	state3 := NewDFAState(3, map[int]struct{}{0: {}, 1: {}})

	hash1 := state1.Hash()
	hash2 := state2.Hash()
	hash3 := state3.Hash()

	if hash1 != hash2 {
		t.Errorf("state1 and state2 should have same hash (same NFA states)")
	}

	if hash1 == hash3 {
		t.Errorf("state1 and state3 should have different hashes")
	}
}

// TestEpsilonClosure tests epsilon closure computation.
func TestEpsilonClosure(t *testing.T) {
	// Program: a | b
	program := &bytecode.Program{
		Instructions: []bytecode.Instruction{
			{Op: bytecode.OpSplit, Args: []int32{1, 3}}, // 0: split to 1 or 3
			{Op: bytecode.OpChar, Args: []int32{'a'}},   // 1: char 'a'
			{Op: bytecode.OpJump, Args: []int32{2}},     // 2: jump to 4
			{Op: bytecode.OpChar, Args: []int32{'b'}},   // 3: char 'b'
			{Op: bytecode.OpMatch},                      // 4: match
		},
	}

	initial := map[int]struct{}{0: {}}
	closure := EpsilonClosure(initial, program)

	// Closure should include: 0 (initial), 1 (from split), 3 (from split)
	expected := map[int]struct{}{0: {}, 1: {}, 3: {}}

	for pos := range expected {
		if _, ok := closure[pos]; !ok {
			t.Errorf("closure missing expected position %d", pos)
		}
	}

	for pos := range closure {
		if _, ok := expected[pos]; !ok {
			t.Errorf("closure has unexpected position %d", pos)
		}
	}
}

// TestComputeTransition tests transition computation.
func TestComputeTransition(t *testing.T) {
	// Program: abc
	program := &bytecode.Program{
		Instructions: []bytecode.Instruction{
			{Op: bytecode.OpChar, Args: []int32{'a'}}, // 0
			{Op: bytecode.OpChar, Args: []int32{'b'}}, // 1
			{Op: bytecode.OpChar, Args: []int32{'c'}}, // 2
			{Op: bytecode.OpMatch},                    // 3
		},
	}

	// From state {0}, consuming 'a' should reach {1}
	current := map[int]struct{}{0: {}}
	next := ComputeTransition(current, 'a', program)

	if _, ok := next[1]; !ok {
		t.Errorf("transition on 'a' should reach position 1")
	}

	// From state {0}, consuming 'b' should reach nothing
	nextB := ComputeTransition(current, 'b', program)
	if len(nextB) != 0 {
		t.Errorf("transition on 'b' should reach no positions")
	}
}

// TestDFABuild tests DFA construction.
func TestDFABuild(t *testing.T) {
	// Simple program: a
	program := &bytecode.Program{
		Instructions: []bytecode.Instruction{
			{Op: bytecode.OpChar, Args: []int32{'a'}},
			{Op: bytecode.OpMatch},
		},
		GroupCount: 1,
	}

	dfa, err := NewDFA(program)
	if err != nil {
		t.Fatalf("NewDFA() error = %v", err)
	}

	if dfa == nil {
		t.Fatal("NewDFA() returned nil DFA")
	}

	if dfa.StateCount() == 0 {
		t.Error("DFA has no states")
	}

	if dfa.Name() != "DFA" {
		t.Errorf("DFA.Name() = %q, want %q", dfa.Name(), "DFA")
	}
}

// TestDFAExecute tests DFA execution.
func TestDFAExecute(t *testing.T) {
	tests := []struct {
		name    string
		program *bytecode.Program
		input   string
		match   bool
		start   int
		end     int
	}{
		{
			name: "simple literal match",
			program: &bytecode.Program{
				Instructions: []bytecode.Instruction{
					{Op: bytecode.OpChar, Args: []int32{'a'}},
					{Op: bytecode.OpMatch},
				},
				GroupCount: 1,
			},
			input: "a",
			match: true,
			start: 0,
			end:   1,
		},
		{
			name: "simple literal no match",
			program: &bytecode.Program{
				Instructions: []bytecode.Instruction{
					{Op: bytecode.OpChar, Args: []int32{'a'}},
					{Op: bytecode.OpMatch},
				},
				GroupCount: 1,
			},
			input: "b",
			match: false,
		},
		{
			name: "character class match",
			program: &bytecode.Program{
				Instructions: []bytecode.Instruction{
					{Op: bytecode.OpClass, Args: []int32{0}},
					{Op: bytecode.OpMatch},
				},
				Classes: []bytecode.CharClass{
					{
						Ranges: []bytecode.RuneRange{
							{Start: 'a', End: 'z'},
						},
					},
				},
				GroupCount: 1,
			},
			input: "m",
			match: true,
			start: 0,
			end:   1,
		},
		{
			name: "any char match",
			program: &bytecode.Program{
				Instructions: []bytecode.Instruction{
					{Op: bytecode.OpAny},
					{Op: bytecode.OpMatch},
				},
				GroupCount: 1,
			},
			input: "x",
			match: true,
			start: 0,
			end:   1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dfa, err := NewDFA(tt.program)
			if err != nil {
				t.Fatalf("NewDFA() error = %v", err)
			}

			input := engine.NewStringInput(tt.input)
			limits := engine.DefaultLimits()

			result, err := dfa.Execute(tt.program, input, limits)
			if err != nil {
				t.Fatalf("Execute() error = %v", err)
			}

			matched := result != nil
			if matched != tt.match {
				t.Errorf("Execute() matched = %v, want %v", matched, tt.match)
			}

			if matched && tt.match {
				if len(result.Groups) == 0 {
					t.Fatal("result has no groups")
				}

				group := result.Groups[0]
				if group.Start != tt.start {
					t.Errorf("match start = %d, want %d", group.Start, tt.start)
				}
				if group.End != tt.end {
					t.Errorf("match end = %d, want %d", group.End, tt.end)
				}
			}
		})
	}
}

// TestDFAStateSet tests state set operations.
func TestDFAStateSet(t *testing.T) {
	ss := NewDFAStateSet()

	// Add first state
	nfa1 := map[int]struct{}{0: {}, 1: {}}
	state1 := ss.Add(nfa1)

	if state1.ID != StartState {
		t.Errorf("first state ID = %d, want %d", state1.ID, StartState)
	}

	if ss.Count() != 1 {
		t.Errorf("state count = %d, want 1", ss.Count())
	}

	// Add duplicate state (same NFA states)
	nfa2 := map[int]struct{}{0: {}, 1: {}}
	state2 := ss.Add(nfa2)

	if state2.ID != state1.ID {
		t.Errorf("duplicate state should return existing state")
	}

	if ss.Count() != 1 {
		t.Errorf("state count = %d, want 1 after adding duplicate", ss.Count())
	}

	// Add different state
	nfa3 := map[int]struct{}{2: {}, 3: {}}
	state3 := ss.Add(nfa3)

	if state3.ID == state1.ID {
		t.Errorf("different state should get new ID")
	}

	if ss.Count() != 2 {
		t.Errorf("state count = %d, want 2", ss.Count())
	}

	// Test Get
	retrieved := ss.Get(state1.ID)
	if retrieved != state1 {
		t.Errorf("Get() returned wrong state")
	}

	// Test All
	all := ss.All()
	if len(all) != 2 {
		t.Errorf("All() returned %d states, want 2", len(all))
	}
}

// BenchmarkDFASimpleLiteral benchmarks DFA on simple literal pattern.
func BenchmarkDFASimpleLiteral(b *testing.B) {
	program := &bytecode.Program{
		Instructions: []bytecode.Instruction{
			{Op: bytecode.OpChar, Args: []int32{'a'}},
			{Op: bytecode.OpMatch},
		},
		GroupCount: 1,
	}

	dfa, err := NewDFA(program)
	if err != nil {
		b.Fatalf("NewDFA() error = %v", err)
	}

	input := engine.NewStringInput("a")
	limits := engine.DefaultLimits()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = dfa.Execute(program, input, limits)
	}
}

// BenchmarkDFACharacterClass benchmarks DFA on character class pattern.
func BenchmarkDFACharacterClass(b *testing.B) {
	program := &bytecode.Program{
		Instructions: []bytecode.Instruction{
			{Op: bytecode.OpClass, Args: []int32{0}},
			{Op: bytecode.OpMatch},
		},
		Classes: []bytecode.CharClass{
			{
				Ranges: []bytecode.RuneRange{
					{Start: 'a', End: 'z'},
				},
			},
		},
		GroupCount: 1,
	}

	dfa, err := NewDFA(program)
	if err != nil {
		b.Fatalf("NewDFA() error = %v", err)
	}

	input := engine.NewStringInput("m")
	limits := engine.DefaultLimits()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = dfa.Execute(program, input, limits)
	}
}
