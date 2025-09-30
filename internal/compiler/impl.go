package compiler

import (
	"fmt"

	"github.com/dshills/rxp/internal/ast"
	"github.com/dshills/rxp/internal/bytecode"
)

// compiler implements the Compiler interface.
type compiler struct {
	gen      *codeGenerator
	analyzer Analyzer
	opts     Options // Current compilation options
}

// New creates a new compiler instance.
func New() Compiler {
	return &compiler{
		analyzer: &analyzer{},
	}
}

// Compile compiles an AST expression into bytecode.
func (c *compiler) Compile(expr ast.Expr, opts Options) (*bytecode.Program, error) {
	// Store options for use during compilation
	c.opts = opts

	// Initialize code generator
	c.gen = newCodeGenerator()
	c.gen.pattern = opts.Pattern
	c.gen.groupCount = opts.GroupCount
	c.gen.namedGroups = opts.NamedGroups

	// Emit save start for group 0 (whole match)
	c.gen.EmitSaveStart(0)

	// Compile the expression
	if err := c.compileExpr(expr); err != nil {
		return nil, err
	}

	// Emit save end for group 0 and match instruction
	c.gen.EmitSaveEnd(0)
	c.gen.EmitMatch()

	// Get the generated program
	prog := c.gen.Program()
	prog.GroupCount = opts.GroupCount
	prog.NamedGroups = opts.NamedGroups
	prog.Pattern = opts.Pattern

	// Set option flags
	var flags bytecode.OptionsFlags
	if opts.CaseInsensitive {
		flags |= bytecode.FlagCaseInsensitive
	}
	if opts.Multiline {
		flags |= bytecode.FlagMultiline
	}
	if opts.DotAll {
		flags |= bytecode.FlagDotAll
	}
	if opts.Extended {
		flags |= bytecode.FlagExtended
	}
	if opts.Ungreedy {
		flags |= bytecode.FlagUngreedy
	}
	prog.Flags = flags

	// Apply optimizations if enabled
	if opts.EnableOptimizations {
		var err error
		prog, err = c.Optimize(prog)
		if err != nil {
			return nil, err
		}
	}

	// Validate the program
	if err := prog.Validate(); err != nil {
		return nil, &CompileError{
			Pattern: opts.Pattern,
			Message: "invalid program generated",
			Cause:   err,
		}
	}

	return prog, nil
}

// compileExpr compiles an expression recursively.
func (c *compiler) compileExpr(expr ast.Expr) error {
	if expr == nil {
		return nil
	}

	switch e := expr.(type) {
	case *ast.Literal:
		return c.compileLiteral(e)
	case *ast.Dot:
		return c.compileDot(e)
	case *ast.CharClass:
		return c.compileCharClass(e)
	case *ast.ShorthandClass:
		return c.compileShorthand(e)
	case *ast.Quantifier:
		return c.compileQuantifier(e)
	case *ast.Group:
		return c.compileGroup(e)
	case *ast.Alternation:
		return c.compileAlternation(e)
	case *ast.Concat:
		return c.compileConcat(e)
	case *ast.Anchor:
		return c.compileAnchor(e)
	case *ast.Assertion:
		return c.compileAssertion(e)
	case *ast.Backreference:
		return c.compileBackreference(e)
	case *ast.Subroutine:
		return c.compileSubroutine(e)
	case *ast.Conditional:
		return c.compileConditional(e)
	case *ast.BacktrackControl:
		return c.compileBacktrackControl(e)
	case *ast.NewlineSeq:
		return c.compileNewlineSeq(e)
	case *ast.EmptyExpr:
		// Empty expression compiles to nothing
		return nil
	case *ast.Modifier:
		return c.compileModifier(e)
	case *ast.Comment:
		// Comments don't generate any code
		return nil
	default:
		return &CompileError{
			Pattern: c.gen.pattern,
			Message: fmt.Sprintf("unsupported AST node type: %T", expr),
			Node:    expr,
		}
	}
}

// compileLiteral compiles a literal character or string.
func (c *compiler) compileLiteral(lit *ast.Literal) error {
	if len(lit.Value) == 0 {
		return nil
	}

	// Check if case-insensitive flag is set
	ignoreCase := c.opts.CaseInsensitive

	if len(lit.Value) == 1 {
		c.gen.EmitChar(lit.Value[0], ignoreCase)
	} else {
		c.gen.EmitString(string(lit.Value), ignoreCase)
	}

	return nil
}

// compileDot compiles the . metacharacter.
func (c *compiler) compileDot(dot *ast.Dot) error {
	// In DOTALL mode, . matches any character including newlines
	if c.opts.DotAll {
		c.gen.emit(bytecode.OpAnyNL)
	} else {
		c.gen.emit(bytecode.OpAny)
	}
	return nil
}

// compileCharClass compiles a character class.
func (c *compiler) compileCharClass(cc *ast.CharClass) error {
	// Build the bytecode character class
	class := bytecode.CharClass{
		Negated: cc.Negated,
		Ranges:  make([]bytecode.RuneRange, 0, len(cc.Ranges)),
		Unicode: make([]bytecode.UnicodeProperty, 0),
		POSIX:   make([]bytecode.POSIXClass, 0),
	}

	// Add ranges
	for _, r := range cc.Ranges {
		class.Ranges = append(class.Ranges, bytecode.RuneRange{
			Start: r.Start,
			End:   r.End,
		})
	}

	// Add nested classes
	for _, item := range cc.Classes {
		switch it := item.(type) {
		case *ast.POSIXClass:
			class.POSIX = append(class.POSIX, bytecode.POSIXClass{
				Name:    it.Name,
				Negated: it.Negated,
			})
		case *ast.UnicodeProperty:
			class.Unicode = append(class.Unicode, bytecode.UnicodeProperty{
				Name:    it.Name,
				Value:   it.Value,
				Negated: it.Negated,
			})
		}
	}

	// Add class to program
	classIdx := c.gen.program.AddClass(class)

	// Emit instruction
	if cc.Negated {
		c.gen.emit(bytecode.OpNClass, int32(classIdx))
	} else {
		c.gen.emit(bytecode.OpClass, int32(classIdx))
	}

	return nil
}

// compileShorthand compiles a shorthand character class.
func (c *compiler) compileShorthand(sh *ast.ShorthandClass) error {
	switch sh.Type {
	case ast.ShorthandDigit:
		c.gen.emit(bytecode.OpDigit)
	case ast.ShorthandNonDigit:
		c.gen.emit(bytecode.OpNonDigit)
	case ast.ShorthandWord:
		c.gen.emit(bytecode.OpWord)
	case ast.ShorthandNonWord:
		c.gen.emit(bytecode.OpNonWord)
	case ast.ShorthandSpace:
		c.gen.emit(bytecode.OpSpace)
	case ast.ShorthandNonSpace:
		c.gen.emit(bytecode.OpNonSpace)
	case ast.ShorthandHSpace:
		c.gen.emit(bytecode.OpHSpace)
	case ast.ShorthandNonHSpace:
		c.gen.emit(bytecode.OpNonHSpace)
	case ast.ShorthandVSpace:
		c.gen.emit(bytecode.OpVSpace)
	case ast.ShorthandNonVSpace:
		c.gen.emit(bytecode.OpNonVSpace)
	case ast.ShorthandNonNewline:
		c.gen.emit(bytecode.OpNonNewline)
	default:
		return &CompileError{
			Pattern: c.gen.pattern,
			Message: fmt.Sprintf("unknown shorthand type: %d", sh.Type),
			Node:    sh,
		}
	}
	return nil
}

// compileQuantifier compiles a quantified expression.
func (c *compiler) compileQuantifier(q *ast.Quantifier) error {
	// Handle possessive quantifiers specially
	if q.Possessive {
		return c.compilePossessiveQuantifier(q)
	}

	// For {0,0}, emit nothing
	if q.Min == 0 && q.Max == 0 {
		return nil
	}

	// For {n,n}, emit n copies
	if q.Min == q.Max {
		for i := 0; i < q.Min; i++ {
			if err := c.compileExpr(q.Expr); err != nil {
				return err
			}
		}
		return nil
	}

	// For {n,m} where n > 0, emit n required copies followed by (m-n) optional
	loopStart := c.gen.CurrentOffset()
	for i := 0; i < q.Min; i++ {
		if err := c.compileExpr(q.Expr); err != nil {
			return err
		}
	}

	// Now handle the optional part
	remaining := q.Max - q.Min
	if q.Max < 0 {
		// Unbounded: {n,} -> add looping split
		if q.Min == 0 {
			// For {0,} (star), need to emit the expression in the loop
			return c.compileUnboundedLoop(q, false)
		} else {
			// For {n,} where n>0, we've already emitted n copies.
			// Just add a split to loop back to the last copy.
			split := c.gen.EmitSplit()
			end := c.gen.CurrentOffset()
			if q.Greedy {
				// Greedy: try looping back first
				c.gen.PatchSplit(split, loopStart, end)
			} else {
				// Lazy: try exiting first
				c.gen.PatchSplit(split, end, loopStart)
			}
			return nil
		}
	}

	// Bounded optional repetitions
	for i := 0; i < remaining; i++ {
		if q.Greedy {
			// Greedy: try to match, but allow skip
			split := c.gen.EmitSplit()
			if err := c.compileExpr(q.Expr); err != nil {
				return err
			}
			end := c.gen.CurrentOffset()
			// Split goes to expr (already there) or end
			c.gen.PatchSplit(split, split+1, end)
		} else {
			// Lazy: try to skip, but allow match
			split := c.gen.EmitSplit()
			skipTarget := c.gen.EmitJump()
			if err := c.compileExpr(q.Expr); err != nil {
				return err
			}
			end := c.gen.CurrentOffset()
			c.gen.PatchSplit(split, skipTarget, split+2)
			c.gen.PatchJump(skipTarget, end)
		}
	}

	return nil
}

// compileUnboundedLoop compiles an unbounded loop (*, +, {n,}).
// alreadyEmitted is unused; kept for API compatibility.
func (c *compiler) compileUnboundedLoop(q *ast.Quantifier, alreadyEmitted bool) error {
	start := c.gen.CurrentOffset()

	if q.Greedy {
		// Greedy loop:
		//   L1: <expr>
		//       split L1, L2  (try again or exit)
		//   L2: ...
		if err := c.compileExpr(q.Expr); err != nil {
			return err
		}
		split := c.gen.EmitSplit()
		end := c.gen.CurrentOffset()
		// Split back to start, or continue to end
		c.gen.PatchSplit(split, start, end)
	} else {
		// Lazy loop:
		//   L1: split L2, L3  (try exit or continue)
		//   L3: <expr>
		//       jump L1
		//   L2: ...
		split := c.gen.EmitSplit()
		if err := c.compileExpr(q.Expr); err != nil {
			return err
		}
		jump := c.gen.EmitJump()
		end := c.gen.CurrentOffset()
		c.gen.PatchSplit(split, end, split+1)
		c.gen.PatchJump(jump, start)
	}

	return nil
}

// compilePossessiveQuantifier compiles a possessive quantifier.
func (c *compiler) compilePossessiveQuantifier(q *ast.Quantifier) error {
	// Possessive quantifiers match as much as possible without giving back
	// They are implemented using OpPossessive/OpPossessiveEnd
	possessive := c.gen.emit(bytecode.OpPossessive, 0)

	// Emit the quantified expression as if greedy
	greedy := *q
	greedy.Possessive = false
	greedy.Greedy = true
	if err := c.compileQuantifier(&greedy); err != nil {
		return err
	}

	c.gen.emit(bytecode.OpPossessiveEnd)
	end := c.gen.CurrentOffset()

	// Patch the possessive instruction to point to end
	c.gen.instructions[possessive].Args[0] = int32(end - possessive)

	return nil
}

// compileGroup compiles a group.
func (c *compiler) compileGroup(g *ast.Group) error {
	switch g.Type {
	case ast.GroupCapture, ast.GroupNamed:
		// Capturing group: save start, compile expr, save end
		c.gen.EmitSaveStart(g.Number)
		if err := c.compileExpr(g.Expr); err != nil {
			return err
		}
		c.gen.EmitSaveEnd(g.Number)
		return nil

	case ast.GroupNonCapture:
		// Non-capturing: just compile the expression
		return c.compileExpr(g.Expr)

	case ast.GroupAtomic:
		// Atomic group: no backtracking within
		atomic := c.gen.emit(bytecode.OpAtomic, 0)
		if err := c.compileExpr(g.Expr); err != nil {
			return err
		}
		c.gen.emit(bytecode.OpAtomicEnd)
		end := c.gen.CurrentOffset()
		c.gen.instructions[atomic].Args[0] = int32(end - atomic)
		return nil

	default:
		return &CompileError{
			Pattern: c.gen.pattern,
			Message: fmt.Sprintf("unknown group type: %d", g.Type),
			Node:    g,
		}
	}
}

// compileAlternation compiles an alternation (a|b|c).
func (c *compiler) compileAlternation(alt *ast.Alternation) error {
	if len(alt.Alternatives) == 0 {
		return nil
	}

	if len(alt.Alternatives) == 1 {
		return c.compileExpr(alt.Alternatives[0])
	}

	// For multiple alternatives:
	//   split L1, L2
	// L1: <alt1>
	//     jump END
	// L2: split L3, L4
	// L3: <alt2>
	//     jump END
	// L4: <alt3>
	// END: ...

	var jumps []int
	n := len(alt.Alternatives)

	for i := 0; i < n-1; i++ {
		split := c.gen.EmitSplit()

		// Compile this alternative
		if err := c.compileExpr(alt.Alternatives[i]); err != nil {
			return err
		}

		// Jump to end
		jump := c.gen.EmitJump()
		jumps = append(jumps, jump)

		nextAlt := c.gen.CurrentOffset()

		// Patch split: first branch is right after split, second is next alternative
		c.gen.PatchSplit(split, split+1, nextAlt)
	}

	// Last alternative (no split needed)
	if err := c.compileExpr(alt.Alternatives[n-1]); err != nil {
		return err
	}

	// Patch all jumps to end
	end := c.gen.CurrentOffset()
	for _, jump := range jumps {
		c.gen.PatchJump(jump, end)
	}

	return nil
}

// compileConcat compiles a concatenation of expressions.
func (c *compiler) compileConcat(concat *ast.Concat) error {
	for _, expr := range concat.Exprs {
		if err := c.compileExpr(expr); err != nil {
			return err
		}
	}
	return nil
}

// compileAnchor compiles an anchor.
func (c *compiler) compileAnchor(anchor *ast.Anchor) error {
	c.gen.EmitAnchor(anchor.Type)
	return nil
}

// compileAssertion compiles a lookahead or lookbehind assertion.
func (c *compiler) compileAssertion(assert *ast.Assertion) error {
	var opcode bytecode.Opcode

	switch assert.Type {
	case ast.AssertLookahead:
		opcode = bytecode.OpLookahead
	case ast.AssertNegativeLookahead:
		opcode = bytecode.OpNegativeLookahead
	case ast.AssertLookbehind:
		opcode = bytecode.OpLookbehind
	case ast.AssertNegativeLookbehind:
		opcode = bytecode.OpNegativeLookbehind
	default:
		return &CompileError{
			Pattern: c.gen.pattern,
			Message: fmt.Sprintf("unknown assertion type: %d", assert.Type),
			Node:    assert,
		}
	}

	// For lookbehind, validate fixed length
	if assert.Type == ast.AssertLookbehind || assert.Type == ast.AssertNegativeLookbehind {
		fixedLen := c.analyzer.CalculateFixedLength(assert.Expr)
		if fixedLen < 0 {
			return &CompileError{
				Pattern: c.gen.pattern,
				Message: "lookbehind assertion must have fixed length",
				Node:    assert,
			}
		}
		// Emit with fixed length argument
		assertInst := c.gen.emit(opcode, 0, int32(fixedLen))

		// Compile the assertion expression
		if err := c.compileExpr(assert.Expr); err != nil {
			return err
		}

		c.gen.emit(bytecode.OpAssertEnd)
		end := c.gen.CurrentOffset()

		// Patch the assertion length
		c.gen.instructions[assertInst].Args[0] = int32(end - assertInst - 1)
	} else {
		// Lookahead
		assertInst := c.gen.emit(opcode, 0)

		// Compile the assertion expression
		if err := c.compileExpr(assert.Expr); err != nil {
			return err
		}

		c.gen.emit(bytecode.OpAssertEnd)
		end := c.gen.CurrentOffset()

		// Patch the assertion length
		c.gen.instructions[assertInst].Args[0] = int32(end - assertInst - 1)
	}

	return nil
}

// compileBackreference compiles a backreference.
func (c *compiler) compileBackreference(backref *ast.Backreference) error {
	groupNum := backref.Number
	if backref.Name != "" {
		// Look up named group
		var ok bool
		groupNum, ok = c.gen.namedGroups[backref.Name]
		if !ok {
			return &CompileError{
				Pattern: c.gen.pattern,
				Message: fmt.Sprintf("reference to undefined group %q", backref.Name),
				Node:    backref,
			}
		}
	}

	// TODO: Check if we're in case-insensitive mode
	c.gen.emit(bytecode.OpBackref, int32(groupNum))
	return nil
}

// compileSubroutine compiles a subroutine call.
func (c *compiler) compileSubroutine(sub *ast.Subroutine) error {
	if sub.Number < 0 {
		// Recurse entire pattern
		c.gen.emit(bytecode.OpRecurse)
		return nil
	}

	groupNum := sub.Number
	if sub.Name != "" {
		// Look up named group
		var ok bool
		groupNum, ok = c.gen.namedGroups[sub.Name]
		if !ok {
			return &CompileError{
				Pattern: c.gen.pattern,
				Message: fmt.Sprintf("call to undefined group %q", sub.Name),
				Node:    sub,
			}
		}
	}

	c.gen.emit(bytecode.OpCall, int32(groupNum))
	return nil
}

// compileConditional compiles a conditional pattern.
func (c *compiler) compileConditional(cond *ast.Conditional) error {
	// Determine condition type
	var condType bytecode.ConditionType
	var groupNum int32

	switch condVal := cond.Condition.(type) {
	case *ast.GroupCondition:
		condType = bytecode.ConditionGroup
		if condVal.Name != "" {
			var ok bool
			num, ok := c.gen.namedGroups[condVal.Name]
			if !ok {
				return &CompileError{
					Pattern: c.gen.pattern,
					Message: fmt.Sprintf("condition references undefined group %q", condVal.Name),
					Node:    cond,
				}
			}
			groupNum = int32(num)
		} else {
			groupNum = int32(condVal.Number)
		}

	case *ast.DefineCondition:
		condType = bytecode.ConditionDefine

	case *ast.AssertionCondition:
		condType = bytecode.ConditionAssertion
		// Compile assertion inline
		if err := c.compileAssertion(condVal.Assertion); err != nil {
			return err
		}

	default:
		return &CompileError{
			Pattern: c.gen.pattern,
			Message: fmt.Sprintf("unknown condition type: %T", cond.Condition),
			Node:    cond,
		}
	}

	// Emit condition instruction
	condInst := c.gen.emit(bytecode.OpCondition, int32(condType), groupNum, 0)

	// Compile true branch
	if err := c.compileExpr(cond.TrueExpr); err != nil {
		return err
	}

	if cond.FalseExpr != nil {
		// Jump over false branch
		jumpOver := c.gen.EmitJump()
		falseStart := c.gen.CurrentOffset()

		// Patch condition to jump to false branch
		c.gen.instructions[condInst].Args[2] = int32(falseStart - condInst)

		// Compile false branch
		if err := c.compileExpr(cond.FalseExpr); err != nil {
			return err
		}

		end := c.gen.CurrentOffset()
		c.gen.PatchJump(jumpOver, end)
	} else {
		// No false branch, condition jumps to end
		end := c.gen.CurrentOffset()
		c.gen.instructions[condInst].Args[2] = int32(end - condInst)
	}

	return nil
}

// compileBacktrackControl compiles backtracking control verbs.
func (c *compiler) compileBacktrackControl(bt *ast.BacktrackControl) error {
	switch bt.Type {
	case ast.BacktrackAccept:
		c.gen.emit(bytecode.OpAccept)
	case ast.BacktrackFail:
		c.gen.emit(bytecode.OpFail)
	case ast.BacktrackCommit:
		c.gen.emit(bytecode.OpCommit)
	case ast.BacktrackPrune:
		c.gen.emit(bytecode.OpPrune)
	case ast.BacktrackSkip:
		c.gen.emit(bytecode.OpSkip)
	case ast.BacktrackThen:
		c.gen.emit(bytecode.OpThen)
	case ast.BacktrackMark:
		// TODO: Store mark name in program
		c.gen.emit(bytecode.OpMark, 0)
	default:
		return &CompileError{
			Pattern: c.gen.pattern,
			Message: fmt.Sprintf("unknown backtrack control type: %d", bt.Type),
			Node:    bt,
		}
	}
	return nil
}

// compileNewlineSeq compiles the \R escape.
func (c *compiler) compileNewlineSeq(nl *ast.NewlineSeq) error {
	c.gen.emit(bytecode.OpNewlineSeq)
	return nil
}

// compileModifier compiles an inline modifier.
func (c *compiler) compileModifier(mod *ast.Modifier) error {
	if mod.Expr == nil {
		// Global modifier - affects parsing, not execution
		return nil
	}

	// Scoped modifier: set options, compile expression, restore
	// TODO: Convert modifier flags to OptionsFlags
	flags := bytecode.OptionsFlags(0)
	if mod.Add.CaseInsensitive {
		flags |= bytecode.FlagCaseInsensitive
	}
	if mod.Add.Multiline {
		flags |= bytecode.FlagMultiline
	}
	if mod.Add.DotAll {
		flags |= bytecode.FlagDotAll
	}

	setOpts := c.gen.emit(bytecode.OpSetOptions, int32(flags), 0)

	if err := c.compileExpr(mod.Expr); err != nil {
		return err
	}

	c.gen.emit(bytecode.OpRestoreOptions)
	end := c.gen.CurrentOffset()

	// Patch the offset to end
	c.gen.instructions[setOpts].Args[1] = int32(end - setOpts)

	return nil
}

// Optimize applies optimization passes to the program.
func (c *compiler) Optimize(prog *bytecode.Program) (*bytecode.Program, error) {
	// Create optimizer
	opt := &optimizer{}

	// Apply optimization passes
	var err error

	// Pass 1: Combine adjacent literals
	prog, err = opt.optimizeLiterals(prog)
	if err != nil {
		return nil, err
	}

	// Pass 2: Optimize jumps
	prog, err = opt.optimizeJumps(prog)
	if err != nil {
		return nil, err
	}

	// Pass 3: Dead code elimination
	prog, err = opt.eliminateDeadCode(prog)
	if err != nil {
		return nil, err
	}

	return prog, nil
}
