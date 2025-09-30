// Package dfa implements a DFA (deterministic finite automaton) execution
// engine for the RXP regular expression library.
//
// # Overview
//
// The DFA engine provides O(n) linear-time matching for patterns that don't
// require advanced features like backreferences or recursion. It significantly
// outperforms backtracking NFA engines for simple patterns, making it ideal
// for search, validation, and filtering operations.
//
// # Architecture
//
// The DFA implementation uses the subset construction algorithm to convert
// NFA bytecode into a DFA. Each DFA state represents a set of NFA positions
// (instruction offsets) that could be active simultaneously.
//
// Key components:
//
//   - DFA: The main execution engine implementing the Engine interface
//   - DFABuilder: Constructs DFAs from bytecode using subset construction
//   - DFAState: Represents a single DFA state with transitions
//   - DFAStateSet: Manages state creation and deduplication
//
// # Compatibility
//
// The DFA engine can execute patterns containing:
//
//   - Literals and character classes ([a-z], \d, \w, etc.)
//   - Quantifiers (*, +, ?, {n,m}) in all forms (greedy, lazy, possessive)
//   - Alternation (a|b|c)
//   - Anchors (^, $, \A, \z, \b, \B, \G)
//   - Non-capturing groups (?:...)
//   - Lookahead assertions (?=...), (?!...)
//
// The DFA engine cannot execute patterns containing:
//
//   - Backreferences (\1, \k<name>) - requires remembering captured text
//   - Recursion (?R) and subroutines (?1) - requires stack-based execution
//   - Lookbehind assertions (?<=...) - requires backward scanning
//   - Conditionals (?(1)yes|no) - requires backtracking state
//   - Backtracking control verbs (*COMMIT, *PRUNE, etc.)
//
// Use IsDFACompatible() to check if a program can be executed by the DFA.
//
// # Performance Characteristics
//
//	Time Complexity:  O(n) for input length n
//	Space Complexity: O(s*c) for s states and c character transitions
//
// Benchmarks on Apple M4 Pro:
//   - Simple literal match:    ~29 ns/op
//   - Character class match:   ~30 ns/op
//   - Throughput:             >100 MB/s
//
// This is typically 2-5x faster than NFA for simple patterns, and the
// performance advantage increases with input size since the DFA never
// backtracks.
//
// # Memory Usage
//
// The DFA engine uses more memory than NFA because it pre-computes state
// transitions. Memory usage scales with:
//
//   - Number of states (depends on pattern complexity)
//   - Number of transitions per state (depends on character set)
//   - Size of character set used in the pattern
//
// To prevent excessive memory usage:
//
//   - State count is limited to MaxReasonableDFAStates (10,000)
//   - State estimation rejects patterns that would create too many states
//   - Character set extraction samples from ranges rather than expanding
//
// # Usage Example
//
//	// Build DFA from compiled bytecode
//	dfa, err := dfa.NewDFA(program)
//	if err != nil {
//	    // Pattern is not DFA-compatible or too complex
//	    return nil, err
//	}
//
//	// Execute against input
//	input := engine.NewStringInput("test input")
//	result, err := dfa.Execute(program, input, engine.DefaultLimits())
//	if err != nil {
//	    return nil, err
//	}
//
//	if result != nil {
//	    // Match found at result.Groups[0].Start to result.Groups[0].End
//	    fmt.Printf("Match: %s\n", result.Groups[0].Text(input))
//	}
//
// # Implementation Details
//
// ## Subset Construction
//
// The DFA is built using the classic subset construction algorithm:
//
//  1. Start with epsilon closure of initial NFA position
//  2. For each DFA state and each character:
//     a. Compute set of NFA positions reachable by consuming that character
//     b. Create or reuse DFA state representing that NFA position set
//     c. Add transition from current state to next state on that character
//  3. Mark states as accepting if they contain OpMatch instruction
//  4. Continue until all states have been processed
//
// ## Epsilon Closure
//
// The epsilon closure computes all NFA positions reachable without consuming
// input. This includes:
//
//   - The initial positions
//   - Positions reachable via unconditional jumps (OpJump)
//   - Positions reachable via alternation splits (OpSplit)
//   - Positions reachable through capture markers (OpSaveStart, OpSaveEnd)
//   - Positions after epsilon-transition instructions (OpNop, etc.)
//
// ## State Deduplication
//
// The DFAStateSet uses hashing and equality checks to ensure that equivalent
// states (representing the same set of NFA positions) are deduplicated. This
// is essential for keeping the DFA size manageable.
//
// ## Character Set Extraction
//
// Rather than computing transitions for all possible characters (which would
// be prohibitively expensive), the builder extracts a representative set of
// characters from the pattern. For character classes, it samples start, end,
// and middle characters from ranges. A default transition handles characters
// not explicitly in the transition table.
//
// ## Optimizations
//
// The DFA supports several optimizations:
//
//   - State minimization using Hopcroft's algorithm (Minimize())
//   - Transition table caching for common characters
//   - ASCII fast-path for ASCII-only input (future enhancement)
//   - Default transitions to avoid enumerating all characters
//
// State minimization reduces memory usage by merging equivalent states, but
// has a construction cost. Use ShouldMinimize() to determine if it's beneficial.
//
// # Hybrid Execution
//
// For patterns with capture groups, a hybrid approach can be used:
//
//  1. Use DFA to quickly find match positions
//  2. Use NFA to extract individual capture groups
//
// This provides the speed of DFA for finding matches while still supporting
// capture group extraction. The engine selector can automatically choose this
// strategy based on the pattern.
//
// # Testing
//
// The DFA package includes comprehensive tests covering:
//
//   - Compatibility detection for all bytecode instructions
//   - State equality and hashing for deduplication
//   - Epsilon closure computation
//   - Transition computation
//   - DFA construction from bytecode
//   - Execution against various patterns
//   - Performance benchmarks
//
// Run tests with:
//
//	go test ./internal/engine/dfa/...
//	go test -bench=. ./internal/engine/dfa/...
//
// # Future Enhancements
//
//   - Full Unicode property support in matchesClass
//   - ASCII fast-path optimization with 128-entry transition tables
//   - Lazy DFA construction (build states on demand)
//   - Transition table compression for memory efficiency
//   - Partial match support for streaming input
//   - Better handling of large character classes
package dfa
