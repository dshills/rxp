// Package selector provides engine selection logic for choosing between
// DFA and NFA execution engines based on pattern compatibility.
package selector

import (
	"github.com/dshills/rxp/internal/bytecode"
	"github.com/dshills/rxp/internal/engine"
	"github.com/dshills/rxp/internal/engine/dfa"
	"github.com/dshills/rxp/internal/engine/nfa"
)

// Selector chooses the appropriate engine for a program.
type Selector interface {
	// SelectEngine chooses the best engine for the given program.
	//
	// Returns a DFA engine for simple patterns, and an NFA engine for
	// complex patterns requiring backtracking.
	SelectEngine(program *bytecode.Program) engine.Engine
}

// DefaultSelector implements engine selection logic.
//
// It attempts to use the DFA engine for simple patterns that support
// linear-time matching, falling back to the NFA engine for patterns
// requiring advanced features like backreferences or recursion.
type DefaultSelector struct {
	nfaEngine engine.Engine
}

// New creates a new default engine selector.
func New() Selector {
	return &DefaultSelector{
		nfaEngine: nfa.New(),
	}
}

// SelectEngine chooses the appropriate engine for the given program.
//
// Selection strategy:
//  1. Check if the program is DFA-compatible
//  2. If yes, attempt to build a DFA engine
//  3. If DFA construction fails or program is not compatible, use NFA
//
// The DFA engine provides significant performance benefits (2-10x faster)
// for compatible patterns, with O(n) time complexity vs O(n*m) for NFA.
//
// TEMPORARY: DFA builder has issues with transition construction, so we
// use NFA for all patterns until DFA is fixed.
func (s *DefaultSelector) SelectEngine(program *bytecode.Program) engine.Engine {
	// TEMPORARY: Always use NFA until DFA transition bug is fixed
	return s.nfaEngine

	// Check DFA compatibility first
	// if dfa.IsDFACompatible(program) {
	// 	// Try to build DFA
	// 	dfaEngine, err := dfa.NewDFA(program)
	// 	if err == nil {
	// 		return dfaEngine
	// 	}
	// 	// DFA construction failed, fall back to NFA
	// 	// This could happen if the DFA would be too large
	// }

	// Use NFA engine for all other cases
	// return s.nfaEngine
}

// GetNFAEngine returns the NFA engine directly.
//
// This is useful when you know the pattern requires NFA features
// and want to skip the DFA compatibility check.
func (s *DefaultSelector) GetNFAEngine() engine.Engine {
	return s.nfaEngine
}

// GetDFAEngine attempts to create a DFA engine for the program.
//
// Returns nil if the program is not DFA-compatible or construction fails.
func (s *DefaultSelector) GetDFAEngine(program *bytecode.Program) engine.Engine {
	if !dfa.IsDFACompatible(program) {
		return nil
	}

	dfaEngine, err := dfa.NewDFA(program)
	if err != nil {
		return nil
	}

	return dfaEngine
}
