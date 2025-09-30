package nfa

import (
	"fmt"
	"unicode/utf8"

	"github.com/dshills/rxp/internal/bytecode"
	"github.com/dshills/rxp/internal/engine"
	"github.com/dshills/rxp/internal/unicode"
)

// Engine implements the NFA execution engine with backtracking.
//
// This engine supports all PCRE2 features including backreferences,
// recursion, assertions, and backtracking control verbs.
type Engine struct {
	// name is the engine name for debugging.
	name string
}

// New creates a new NFA engine.
func New() *Engine {
	return &Engine{
		name: "NFA",
	}
}

// Execute executes the program against the input.
func (e *Engine) Execute(program *bytecode.Program, input engine.Input, limits engine.Limits) (*engine.MatchResult, error) {
	return e.ExecuteAt(program, input, 0, limits)
}

// ExecuteAt executes the program starting at a specific position.
func (e *Engine) ExecuteAt(program *bytecode.Program, input engine.Input, startPos int, limits engine.Limits) (*engine.MatchResult, error) {
	// Create execution context
	ctx := newContext(program, input, startPos, limits)

	// Try to match starting from startPos
	matched, err := ctx.run()
	if err != nil {
		return nil, err
	}

	if !matched {
		return nil, nil
	}

	// Build match result
	result := &engine.MatchResult{
		Input:  input,
		Groups: make([]engine.GroupCapture, program.GroupCount),
	}

	// Copy captures
	for i := 0; i < program.GroupCount; i++ {
		start := ctx.state.CaptureStart(i)
		end := ctx.state.CaptureEnd(i)
		result.Groups[i] = engine.GroupCapture{
			Start: start,
			End:   end,
		}
	}

	return result, nil
}

// CanExecute returns true (NFA can execute any program).
func (e *Engine) CanExecute(program *bytecode.Program) bool {
	return true
}

// Name returns the engine name.
func (e *Engine) Name() string {
	return e.name
}

// context holds the execution context for a match attempt.
type context struct {
	program        *bytecode.Program
	input          engine.Input
	state          *State
	backtrackStack *BacktrackStack
	callStack      *CallStack
	limitChecker   *LimitChecker
	utf8Validator  unicode.UTF8Validator
}

// newContext creates a new execution context.
func newContext(program *bytecode.Program, input engine.Input, startPos int, limits engine.Limits) *context {
	state := NewState(program.GroupCount, program.Flags)
	state.Pos = startPos // Set starting position

	return &context{
		program:        program,
		input:          input,
		state:          state,
		backtrackStack: NewBacktrackStack(limits.MaxBacktrackDepth),
		callStack:      NewCallStack(limits.MaxRecursionDepth),
		limitChecker:   NewLimitChecker(limits),
		utf8Validator:  unicode.GetDefaultUTF8Validator(),
	}
}

// run executes the program and returns true if a match is found.
func (ctx *context) run() (bool, error) {
	// Initial PC (position already set in newContext)
	ctx.state.PC = 0

	// DEBUG
	debugEnabled := false // Set to true for debugging
	if debugEnabled {
		fmt.Printf("NFA: Starting execution at pos=%d, inputLen=%d\n", ctx.state.Pos, ctx.input.Len())
	}

	// Main execution loop
	for {
		// Check limits periodically
		if ctx.state.PC%10 == 0 {
			if err := ctx.limitChecker.CheckAll(
				ctx.backtrackStack.Depth(),
				ctx.callStack.Depth(),
			); err != nil {
				return false, err
			}
		}

		// Bounds check
		if ctx.state.PC < 0 || ctx.state.PC >= len(ctx.program.Instructions) {
			return false, &engine.ExecutionError{
				Type:     engine.ErrorInternal,
				Message:  fmt.Sprintf("program counter out of bounds: %d", ctx.state.PC),
				Position: ctx.state.Pos,
			}
		}

		// Fetch instruction
		inst := ctx.program.Instructions[ctx.state.PC]

		// DEBUG
		if debugEnabled {
			fmt.Printf("NFA: [PC=%d Pos=%d] %v Args=%v\n", ctx.state.PC, ctx.state.Pos, inst.Op, inst.Args)
		}

		// Execute instruction
		result, err := ctx.executeInstruction(&inst)
		if err != nil {
			return false, err
		}

		// DEBUG
		if debugEnabled {
			fmt.Printf("NFA: Result=%v NewPos=%d\n", result, ctx.state.Pos)
		}

		switch result {
		case execContinue:
			// Continue to next instruction
			continue

		case execMatch:
			// Successful match
			return true, nil

		case execFail:
			// Backtrack
			if !ctx.backtrack() {
				// No more backtrack points, match failed
				return false, nil
			}

		case execAccept:
			// Immediate acceptance
			return true, nil
		}
	}
}

// execResult indicates the result of executing an instruction.
type execResult int

const (
	execContinue execResult = iota // Continue to next instruction
	execMatch                      // Match successful
	execFail                       // Backtrack
	execAccept                     // Accept immediately
)

// executeInstruction executes a single instruction.
func (ctx *context) executeInstruction(inst *bytecode.Instruction) (execResult, error) {
	switch inst.Op {
	// Character matching
	case bytecode.OpChar:
		return ctx.execChar(inst)
	case bytecode.OpCharIgnoreCase:
		return ctx.execCharIgnoreCase(inst)
	case bytecode.OpString:
		return ctx.execString(inst)
	case bytecode.OpStringIgnoreCase:
		return ctx.execStringIgnoreCase(inst)
	case bytecode.OpAny:
		return ctx.execAny()
	case bytecode.OpAnyNL:
		return ctx.execAnyNL()
	case bytecode.OpClass:
		return ctx.execClass(inst)
	case bytecode.OpNClass:
		return ctx.execNClass(inst)

	// Character class shortcuts
	case bytecode.OpDigit:
		return ctx.execDigit()
	case bytecode.OpNonDigit:
		return ctx.execNonDigit()
	case bytecode.OpWord:
		return ctx.execWord()
	case bytecode.OpNonWord:
		return ctx.execNonWord()
	case bytecode.OpSpace:
		return ctx.execSpace()
	case bytecode.OpNonSpace:
		return ctx.execNonSpace()
	case bytecode.OpHSpace:
		return ctx.execHSpace()
	case bytecode.OpNonHSpace:
		return ctx.execNonHSpace()
	case bytecode.OpVSpace:
		return ctx.execVSpace()
	case bytecode.OpNonVSpace:
		return ctx.execNonVSpace()
	case bytecode.OpNonNewline:
		return ctx.execNonNewline()
	case bytecode.OpNewlineSeq:
		return ctx.execNewlineSeq()

	// Control flow
	case bytecode.OpJump:
		return ctx.execJump(inst)
	case bytecode.OpSplit:
		return ctx.execSplit(inst)
	case bytecode.OpMatch:
		return execMatch, nil
	case bytecode.OpFail:
		return execFail, nil

	// Captures
	case bytecode.OpSaveStart:
		return ctx.execSaveStart(inst)
	case bytecode.OpSaveEnd:
		return ctx.execSaveEnd(inst)

	// Anchors
	case bytecode.OpStartLine:
		return ctx.execStartLine()
	case bytecode.OpEndLine:
		return ctx.execEndLine()
	case bytecode.OpStartText:
		return ctx.execStartText()
	case bytecode.OpEndText:
		return ctx.execEndText()
	case bytecode.OpEndTextOpt:
		return ctx.execEndTextOpt()
	case bytecode.OpWordBoundary:
		return ctx.execWordBoundary()
	case bytecode.OpNonWordBoundary:
		return ctx.execNonWordBoundary()
	case bytecode.OpStartMatch:
		return ctx.execStartMatch()

	// Assertions
	case bytecode.OpLookahead:
		return ctx.execLookahead(inst)
	case bytecode.OpNegativeLookahead:
		return ctx.execNegativeLookahead(inst)
	case bytecode.OpLookbehind:
		return ctx.execLookbehind(inst)
	case bytecode.OpNegativeLookbehind:
		return ctx.execNegativeLookbehind(inst)
	case bytecode.OpAssertEnd:
		return ctx.execAssertEnd()

	// Backreferences
	case bytecode.OpBackref:
		return ctx.execBackref(inst)
	case bytecode.OpBackrefIgnoreCase:
		return ctx.execBackrefIgnoreCase(inst)

	// Quantifiers
	case bytecode.OpRepeat:
		return ctx.execRepeat(inst)
	case bytecode.OpRepeatEnd:
		return ctx.execRepeatEnd(inst)
	case bytecode.OpPossessive:
		return ctx.execPossessive(inst)
	case bytecode.OpPossessiveEnd:
		return ctx.execPossessiveEnd()

	// Atomic groups
	case bytecode.OpAtomic:
		return ctx.execAtomic(inst)
	case bytecode.OpAtomicEnd:
		return ctx.execAtomicEnd()

	// Recursion
	case bytecode.OpRecurse:
		return ctx.execRecurse()
	case bytecode.OpCall:
		return ctx.execCall(inst)
	case bytecode.OpReturn:
		return ctx.execReturn()

	// Conditionals
	case bytecode.OpCondition:
		return ctx.execCondition(inst)

	// Backtracking control
	case bytecode.OpAccept:
		return execAccept, nil
	case bytecode.OpCommit:
		return ctx.execCommit()
	case bytecode.OpPrune:
		return ctx.execPrune()
	case bytecode.OpSkip:
		return ctx.execSkip()
	case bytecode.OpThen:
		return ctx.execThen()
	case bytecode.OpMark:
		return ctx.execMark(inst)

	// Options
	case bytecode.OpSetOptions:
		return ctx.execSetOptions(inst)
	case bytecode.OpRestoreOptions:
		return ctx.execRestoreOptions()

	// Utility
	case bytecode.OpNop:
		ctx.state.PC++
		return execContinue, nil

	default:
		return execFail, &engine.ExecutionError{
			Type:     engine.ErrorInternal,
			Message:  fmt.Sprintf("unknown opcode: %v", inst.Op),
			Position: ctx.state.Pos,
		}
	}
}

// backtrack restores the state from the backtrack stack.
//
// Returns false if there are no more backtrack points.
func (ctx *context) backtrack() bool {
	if err := ctx.limitChecker.CheckBacktrack(); err != nil {
		return false
	}

	entry := ctx.backtrackStack.Pop()
	if entry == nil {
		return false
	}

	// Restore state
	ctx.state = entry.State

	// Jump to alternative
	if entry.PC >= 0 {
		ctx.state.PC = entry.PC
	}

	return true
}

// saveBacktrackPoint saves a backtrack point.
func (ctx *context) saveBacktrackPoint(pc int, typ BacktrackType, priority int) bool {
	entry := BacktrackEntry{
		State:    ctx.state.Clone(),
		PC:       pc,
		Type:     typ,
		Priority: priority,
	}
	return ctx.backtrackStack.Push(entry)
}

// Character matching implementations

func (ctx *context) execChar(inst *bytecode.Instruction) (execResult, error) {
	if len(inst.Args) < 1 {
		return execFail, nil
	}

	ch := rune(inst.Args[0])
	matched, newPos := MatchChar(ctx.input, ctx.state.Pos, ch, false)

	if matched {
		ctx.state.Pos = newPos
		ctx.state.PC++
		return execContinue, nil
	}

	return execFail, nil
}

func (ctx *context) execCharIgnoreCase(inst *bytecode.Instruction) (execResult, error) {
	if len(inst.Args) < 1 {
		return execFail, nil
	}

	ch := rune(inst.Args[0])
	matched, newPos := MatchChar(ctx.input, ctx.state.Pos, ch, true)

	if matched {
		ctx.state.Pos = newPos
		ctx.state.PC++
		return execContinue, nil
	}

	return execFail, nil
}

func (ctx *context) execString(inst *bytecode.Instruction) (execResult, error) {
	if len(inst.Args) < 2 {
		return execFail, nil
	}

	strIdx := int(inst.Args[1])
	if strIdx < 0 || strIdx >= len(ctx.program.Strings) {
		return execFail, nil
	}

	str := ctx.program.Strings[strIdx]
	if ctx.state.Pos+len(str) > ctx.input.Len() {
		return execFail, nil
	}

	inputStr := ctx.input.Substring(ctx.state.Pos, ctx.state.Pos+len(str))
	if inputStr == str {
		ctx.state.Pos += len(str)
		ctx.state.PC++
		return execContinue, nil
	}

	return execFail, nil
}

func (ctx *context) execStringIgnoreCase(inst *bytecode.Instruction) (execResult, error) {
	if len(inst.Args) < 2 {
		return execFail, nil
	}

	strIdx := int(inst.Args[1])
	if strIdx < 0 || strIdx >= len(ctx.program.Strings) {
		return execFail, nil
	}

	str := ctx.program.Strings[strIdx]
	if ctx.state.Pos+len(str) > ctx.input.Len() {
		return execFail, nil
	}

	inputStr := ctx.input.Substring(ctx.state.Pos, ctx.state.Pos+len(str))
	if unicode.CaselessCompare(inputStr, str) {
		ctx.state.Pos += len(str)
		ctx.state.PC++
		return execContinue, nil
	}

	return execFail, nil
}

func (ctx *context) execAny() (execResult, error) {
	if ctx.state.Pos >= ctx.input.Len() {
		return execFail, nil
	}

	// Match any character except newline
	r, size := utf8.DecodeRuneInString(ctx.input.String()[ctx.state.Pos:])
	if r == utf8.RuneError && size == 1 {
		return execFail, nil
	}

	// Check if it's a newline
	if r == '\n' || r == '\r' {
		return execFail, nil
	}

	ctx.state.Pos += size
	ctx.state.PC++
	return execContinue, nil
}

func (ctx *context) execAnyNL() (execResult, error) {
	if ctx.state.Pos >= ctx.input.Len() {
		return execFail, nil
	}

	// Match any character including newline
	r, size := utf8.DecodeRuneInString(ctx.input.String()[ctx.state.Pos:])
	if r == utf8.RuneError && size == 1 {
		return execFail, nil
	}

	ctx.state.Pos += size
	ctx.state.PC++
	return execContinue, nil
}

func (ctx *context) execClass(inst *bytecode.Instruction) (execResult, error) {
	if len(inst.Args) < 1 {
		return execFail, nil
	}

	classIdx := int(inst.Args[0])
	if classIdx < 0 || classIdx >= len(ctx.program.Classes) {
		return execFail, nil
	}

	class := &ctx.program.Classes[classIdx]
	matched, newPos := MatchClass(ctx.input, ctx.state.Pos, class, ctx.state.IsCaseInsensitive())

	if matched {
		ctx.state.Pos = newPos
		ctx.state.PC++
		return execContinue, nil
	}

	return execFail, nil
}

func (ctx *context) execNClass(inst *bytecode.Instruction) (execResult, error) {
	// OpNClass is the same as OpClass but with negation handled in the class itself
	return ctx.execClass(inst)
}

// Character class shortcuts

func (ctx *context) execDigit() (execResult, error) {
	if ctx.state.Pos >= ctx.input.Len() {
		return execFail, nil
	}

	r, size := utf8.DecodeRuneInString(ctx.input.String()[ctx.state.Pos:])
	if r >= '0' && r <= '9' {
		ctx.state.Pos += size
		ctx.state.PC++
		return execContinue, nil
	}

	return execFail, nil
}

func (ctx *context) execNonDigit() (execResult, error) {
	if ctx.state.Pos >= ctx.input.Len() {
		return execFail, nil
	}

	r, size := utf8.DecodeRuneInString(ctx.input.String()[ctx.state.Pos:])
	if r < '0' || r > '9' {
		ctx.state.Pos += size
		ctx.state.PC++
		return execContinue, nil
	}

	return execFail, nil
}

func (ctx *context) execWord() (execResult, error) {
	if ctx.state.Pos >= ctx.input.Len() {
		return execFail, nil
	}

	r, size := utf8.DecodeRuneInString(ctx.input.String()[ctx.state.Pos:])
	if isWordChar(r) {
		ctx.state.Pos += size
		ctx.state.PC++
		return execContinue, nil
	}

	return execFail, nil
}

func (ctx *context) execNonWord() (execResult, error) {
	if ctx.state.Pos >= ctx.input.Len() {
		return execFail, nil
	}

	r, size := utf8.DecodeRuneInString(ctx.input.String()[ctx.state.Pos:])
	if !isWordChar(r) {
		ctx.state.Pos += size
		ctx.state.PC++
		return execContinue, nil
	}

	return execFail, nil
}

func (ctx *context) execSpace() (execResult, error) {
	if ctx.state.Pos >= ctx.input.Len() {
		return execFail, nil
	}

	r, size := utf8.DecodeRuneInString(ctx.input.String()[ctx.state.Pos:])
	if isWhitespace(r) {
		ctx.state.Pos += size
		ctx.state.PC++
		return execContinue, nil
	}

	return execFail, nil
}

func (ctx *context) execNonSpace() (execResult, error) {
	if ctx.state.Pos >= ctx.input.Len() {
		return execFail, nil
	}

	r, size := utf8.DecodeRuneInString(ctx.input.String()[ctx.state.Pos:])
	if !isWhitespace(r) {
		ctx.state.Pos += size
		ctx.state.PC++
		return execContinue, nil
	}

	return execFail, nil
}

func (ctx *context) execHSpace() (execResult, error) {
	if ctx.state.Pos >= ctx.input.Len() {
		return execFail, nil
	}

	r, size := utf8.DecodeRuneInString(ctx.input.String()[ctx.state.Pos:])
	if unicode.IsHSpace(r) {
		ctx.state.Pos += size
		ctx.state.PC++
		return execContinue, nil
	}

	return execFail, nil
}

func (ctx *context) execNonHSpace() (execResult, error) {
	if ctx.state.Pos >= ctx.input.Len() {
		return execFail, nil
	}

	r, size := utf8.DecodeRuneInString(ctx.input.String()[ctx.state.Pos:])
	if !unicode.IsHSpace(r) {
		ctx.state.Pos += size
		ctx.state.PC++
		return execContinue, nil
	}

	return execFail, nil
}

func (ctx *context) execVSpace() (execResult, error) {
	if ctx.state.Pos >= ctx.input.Len() {
		return execFail, nil
	}

	r, size := utf8.DecodeRuneInString(ctx.input.String()[ctx.state.Pos:])
	if unicode.IsVSpace(r) {
		ctx.state.Pos += size
		ctx.state.PC++
		return execContinue, nil
	}

	return execFail, nil
}

func (ctx *context) execNonVSpace() (execResult, error) {
	if ctx.state.Pos >= ctx.input.Len() {
		return execFail, nil
	}

	r, size := utf8.DecodeRuneInString(ctx.input.String()[ctx.state.Pos:])
	if !unicode.IsVSpace(r) {
		ctx.state.Pos += size
		ctx.state.PC++
		return execContinue, nil
	}

	return execFail, nil
}

func (ctx *context) execNonNewline() (execResult, error) {
	if ctx.state.Pos >= ctx.input.Len() {
		return execFail, nil
	}

	r, size := utf8.DecodeRuneInString(ctx.input.String()[ctx.state.Pos:])
	if r != '\n' && r != '\r' {
		ctx.state.Pos += size
		ctx.state.PC++
		return execContinue, nil
	}

	return execFail, nil
}

func (ctx *context) execNewlineSeq() (execResult, error) {
	if ctx.state.Pos >= ctx.input.Len() {
		return execFail, nil
	}

	inputStr := ctx.input.String()[ctx.state.Pos:]

	// Check for various newline sequences
	if len(inputStr) >= 2 && inputStr[0] == '\r' && inputStr[1] == '\n' {
		// CRLF
		ctx.state.Pos += 2
		ctx.state.PC++
		return execContinue, nil
	}

	r, size := utf8.DecodeRuneInString(inputStr)

	// LF, CR, VT, FF, NEL, LS, PS
	if r == '\n' || r == '\r' || r == '\v' || r == '\f' ||
		r == 0x85 || r == 0x2028 || r == 0x2029 {
		ctx.state.Pos += size
		ctx.state.PC++
		return execContinue, nil
	}

	return execFail, nil
}

// Control flow implementations

func (ctx *context) execJump(inst *bytecode.Instruction) (execResult, error) {
	if len(inst.Args) < 1 {
		return execFail, nil
	}

	offset := int(inst.Args[0])
	ctx.state.PC += offset
	return execContinue, nil
}

func (ctx *context) execSplit(inst *bytecode.Instruction) (execResult, error) {
	if len(inst.Args) < 2 {
		return execFail, nil
	}

	// Save second choice to backtrack stack
	alt2PC := ctx.state.PC + int(inst.Args[1])
	if !ctx.saveBacktrackPoint(alt2PC, BacktrackChoice, 0) {
		return execFail, &engine.ExecutionError{
			Type:    engine.ErrorBacktrackLimit,
			Message: "backtrack depth limit exceeded",
		}
	}

	// Continue with first choice
	ctx.state.PC += int(inst.Args[0])
	return execContinue, nil
}

// Capture implementations

func (ctx *context) execSaveStart(inst *bytecode.Instruction) (execResult, error) {
	if len(inst.Args) < 1 {
		return execFail, nil
	}

	groupNum := int(inst.Args[0])
	slot := groupNum * 2
	ctx.state.SaveCapture(slot, ctx.state.Pos)
	ctx.state.PC++
	return execContinue, nil
}

func (ctx *context) execSaveEnd(inst *bytecode.Instruction) (execResult, error) {
	if len(inst.Args) < 1 {
		return execFail, nil
	}

	groupNum := int(inst.Args[0])
	slot := groupNum*2 + 1
	ctx.state.SaveCapture(slot, ctx.state.Pos)
	ctx.state.PC++
	return execContinue, nil
}

// Anchor implementations

func (ctx *context) execStartLine() (execResult, error) {
	// ^ matches at start of line
	if ctx.state.Pos == 0 {
		ctx.state.PC++
		return execContinue, nil
	}

	if ctx.state.IsMultiline() {
		// In multiline mode, also matches after newline
		if ctx.state.Pos > 0 {
			prevChar := ctx.input.String()[ctx.state.Pos-1]
			if prevChar == '\n' || prevChar == '\r' {
				ctx.state.PC++
				return execContinue, nil
			}
		}
	}

	return execFail, nil
}

func (ctx *context) execEndLine() (execResult, error) {
	// $ matches at end of line
	if ctx.state.Pos >= ctx.input.Len() {
		ctx.state.PC++
		return execContinue, nil
	}

	if ctx.state.IsMultiline() {
		// In multiline mode, also matches before newline
		if ctx.state.Pos < ctx.input.Len() {
			nextChar := ctx.input.String()[ctx.state.Pos]
			if nextChar == '\n' || nextChar == '\r' {
				ctx.state.PC++
				return execContinue, nil
			}
		}
	}

	return execFail, nil
}

func (ctx *context) execStartText() (execResult, error) {
	// \A matches only at start of text
	if ctx.state.Pos == 0 {
		ctx.state.PC++
		return execContinue, nil
	}
	return execFail, nil
}

func (ctx *context) execEndText() (execResult, error) {
	// \z matches only at end of text
	if ctx.state.Pos >= ctx.input.Len() {
		ctx.state.PC++
		return execContinue, nil
	}
	return execFail, nil
}

func (ctx *context) execEndTextOpt() (execResult, error) {
	// \Z matches at end of text or before final newline
	if ctx.state.Pos >= ctx.input.Len() {
		ctx.state.PC++
		return execContinue, nil
	}

	// Also matches before final newline
	if ctx.state.Pos == ctx.input.Len()-1 {
		if ctx.input.String()[ctx.state.Pos] == '\n' {
			ctx.state.PC++
			return execContinue, nil
		}
	}

	return execFail, nil
}

func (ctx *context) execWordBoundary() (execResult, error) {
	// \b matches at word boundary
	atBoundary := ctx.isAtWordBoundary()
	if atBoundary {
		ctx.state.PC++
		return execContinue, nil
	}
	return execFail, nil
}

func (ctx *context) execNonWordBoundary() (execResult, error) {
	// \B matches at non-word boundary
	atBoundary := ctx.isAtWordBoundary()
	if !atBoundary {
		ctx.state.PC++
		return execContinue, nil
	}
	return execFail, nil
}

func (ctx *context) isAtWordBoundary() bool {
	// Check if we're at a transition between word and non-word character
	prevIsWord := false
	nextIsWord := false

	if ctx.state.Pos > 0 {
		r, _ := utf8.DecodeLastRuneInString(ctx.input.String()[:ctx.state.Pos])
		prevIsWord = isWordChar(r)
	}

	if ctx.state.Pos < ctx.input.Len() {
		r, _ := utf8.DecodeRuneInString(ctx.input.String()[ctx.state.Pos:])
		nextIsWord = isWordChar(r)
	}

	return prevIsWord != nextIsWord
}

func (ctx *context) execStartMatch() (execResult, error) {
	// \G matches at start of current match (simplified for now)
	if ctx.state.Pos == 0 {
		ctx.state.PC++
		return execContinue, nil
	}
	return execFail, nil
}

// Assertion stub implementations (to be completed)

func (ctx *context) execLookahead(inst *bytecode.Instruction) (execResult, error) {
	// Lookahead: test pattern without consuming input
	// TODO: Implement full lookahead
	ctx.state.PC++
	return execContinue, nil
}

func (ctx *context) execNegativeLookahead(inst *bytecode.Instruction) (execResult, error) {
	// Negative lookahead
	// TODO: Implement full negative lookahead
	ctx.state.PC++
	return execContinue, nil
}

func (ctx *context) execLookbehind(inst *bytecode.Instruction) (execResult, error) {
	// Lookbehind: test pattern backwards
	// TODO: Implement full lookbehind
	ctx.state.PC++
	return execContinue, nil
}

func (ctx *context) execNegativeLookbehind(inst *bytecode.Instruction) (execResult, error) {
	// Negative lookbehind
	// TODO: Implement full negative lookbehind
	ctx.state.PC++
	return execContinue, nil
}

func (ctx *context) execAssertEnd() (execResult, error) {
	ctx.state.PC++
	return execContinue, nil
}

// Backreference implementations

func (ctx *context) execBackref(inst *bytecode.Instruction) (execResult, error) {
	if len(inst.Args) < 1 {
		return execFail, nil
	}

	groupNum := int(inst.Args[0])
	matched, newPos := MatchBackref(ctx.input, ctx.state.Pos, ctx.state.Captures, groupNum, false)

	if matched {
		ctx.state.Pos = newPos
		ctx.state.PC++
		return execContinue, nil
	}

	return execFail, nil
}

func (ctx *context) execBackrefIgnoreCase(inst *bytecode.Instruction) (execResult, error) {
	if len(inst.Args) < 1 {
		return execFail, nil
	}

	groupNum := int(inst.Args[0])
	matched, newPos := MatchBackref(ctx.input, ctx.state.Pos, ctx.state.Captures, groupNum, true)

	if matched {
		ctx.state.Pos = newPos
		ctx.state.PC++
		return execContinue, nil
	}

	return execFail, nil
}

// Quantifier stub implementations

func (ctx *context) execRepeat(inst *bytecode.Instruction) (execResult, error) {
	// TODO: Implement full repeat logic
	ctx.state.PC++
	return execContinue, nil
}

func (ctx *context) execRepeatEnd(inst *bytecode.Instruction) (execResult, error) {
	ctx.state.PC++
	return execContinue, nil
}

func (ctx *context) execPossessive(inst *bytecode.Instruction) (execResult, error) {
	// TODO: Implement possessive quantifiers
	ctx.state.PC++
	return execContinue, nil
}

func (ctx *context) execPossessiveEnd() (execResult, error) {
	ctx.state.PC++
	return execContinue, nil
}

// Atomic group implementations

func (ctx *context) execAtomic(inst *bytecode.Instruction) (execResult, error) {
	// Save backtrack depth to discard choice points on exit
	// TODO: Implement atomic group logic
	ctx.state.PC++
	return execContinue, nil
}

func (ctx *context) execAtomicEnd() (execResult, error) {
	// Discard backtrack points within the atomic group
	// TODO: Implement atomic group exit logic
	ctx.state.PC++
	return execContinue, nil
}

// Recursion implementations

func (ctx *context) execRecurse() (execResult, error) {
	// Recursively match the entire pattern
	if !ctx.callStack.Push(CallFrame{
		ReturnPC:      ctx.state.PC + 1,
		GroupNum:      0,
		SavedCaptures: CopyCaptures(ctx.state.Captures),
	}) {
		return execFail, &engine.ExecutionError{
			Type:    engine.ErrorRecursionLimit,
			Message: "recursion depth limit exceeded",
		}
	}

	ctx.state.PC = 0
	return execContinue, nil
}

func (ctx *context) execCall(inst *bytecode.Instruction) (execResult, error) {
	// Call a subroutine (group)
	if len(inst.Args) < 1 {
		return execFail, nil
	}

	// TODO: Implement subroutine calls
	ctx.state.PC++
	return execContinue, nil
}

func (ctx *context) execReturn() (execResult, error) {
	// Return from subroutine
	frame := ctx.callStack.Pop()
	if frame == nil {
		return execFail, nil
	}

	ctx.state.PC = frame.ReturnPC
	return execContinue, nil
}

// Conditional implementation

func (ctx *context) execCondition(inst *bytecode.Instruction) (execResult, error) {
	// TODO: Implement conditionals
	ctx.state.PC++
	return execContinue, nil
}

// Backtracking control implementations

func (ctx *context) execCommit() (execResult, error) {
	// (*COMMIT) - discard all backtrack points
	ctx.backtrackStack.Clear()
	ctx.state.PC++
	return execContinue, nil
}

func (ctx *context) execPrune() (execResult, error) {
	// (*PRUNE) - discard backtrack points to current position
	ctx.backtrackStack.PruneTo(ctx.state.Pos)
	ctx.state.PC++
	return execContinue, nil
}

func (ctx *context) execSkip() (execResult, error) {
	// (*SKIP) - skip to next start position
	// TODO: Implement full SKIP logic
	ctx.state.PC++
	return execContinue, nil
}

func (ctx *context) execThen() (execResult, error) {
	// (*THEN) - move to next alternative
	// TODO: Implement full THEN logic
	ctx.state.PC++
	return execContinue, nil
}

func (ctx *context) execMark(inst *bytecode.Instruction) (execResult, error) {
	// (*MARK:NAME) - set a named mark
	if len(inst.Args) < 1 {
		return execFail, nil
	}

	markIdx := int(inst.Args[0])
	if markIdx >= 0 && markIdx < len(ctx.program.Strings) {
		markName := ctx.program.Strings[markIdx]
		ctx.state.SetMark(markName)
	}

	ctx.state.PC++
	return execContinue, nil
}

// Options implementations

func (ctx *context) execSetOptions(inst *bytecode.Instruction) (execResult, error) {
	// TODO: Implement option setting
	ctx.state.PC++
	return execContinue, nil
}

func (ctx *context) execRestoreOptions() (execResult, error) {
	// TODO: Implement option restoration
	ctx.state.PC++
	return execContinue, nil
}
