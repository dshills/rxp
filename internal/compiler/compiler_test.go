package compiler

import (
	"strings"
	"testing"

	"github.com/dshills/rxp/internal/ast"
	"github.com/dshills/rxp/internal/bytecode"
)

// TestCompileLiteral tests compilation of literal characters.
func TestCompileLiteral(t *testing.T) {
	tests := []struct {
		name  string
		input *ast.Literal
		want  bytecode.Opcode
	}{
		{
			name:  "single character",
			input: &ast.Literal{Value: []rune{'a'}},
			want:  bytecode.OpChar,
		},
		{
			name:  "multiple characters",
			input: &ast.Literal{Value: []rune{'a', 'b', 'c'}},
			want:  bytecode.OpString,
		},
		{
			name:  "empty literal",
			input: &ast.Literal{Value: []rune{}},
			want:  bytecode.OpMatch, // Should emit nothing, just match
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := New()
			prog, err := c.Compile(tt.input, Options{
				Pattern:    "test",
				GroupCount: 1,
			})
			if err != nil {
				t.Fatalf("Compile() error = %v", err)
			}

			if len(prog.Instructions) == 0 {
				t.Fatal("no instructions generated")
			}

			// Last instruction should always be OpMatch
			if prog.Instructions[len(prog.Instructions)-1].Op != bytecode.OpMatch {
				t.Errorf("last instruction should be OpMatch")
			}

			// Check first instruction (if any before match)
			if len(prog.Instructions) > 1 {
				if prog.Instructions[0].Op != tt.want {
					t.Errorf("Compile() first opcode = %v, want %v", prog.Instructions[0].Op, tt.want)
				}
			}
		})
	}
}

// TestCompileDot tests compilation of dot metacharacter.
func TestCompileDot(t *testing.T) {
	c := New()
	dot := &ast.Dot{}

	prog, err := c.Compile(dot, Options{
		Pattern:    ".",
		GroupCount: 1,
	})
	if err != nil {
		t.Fatalf("Compile() error = %v", err)
	}

	if len(prog.Instructions) < 2 {
		t.Fatal("expected at least 2 instructions")
	}

	if prog.Instructions[0].Op != bytecode.OpAny {
		t.Errorf("expected OpAny, got %v", prog.Instructions[0].Op)
	}
}

// TestCompileCharClass tests compilation of character classes.
func TestCompileCharClass(t *testing.T) {
	tests := []struct {
		name    string
		input   *ast.CharClass
		wantOp  bytecode.Opcode
		wantNeg bool
	}{
		{
			name: "positive class",
			input: &ast.CharClass{
				Negated: false,
				Ranges: []ast.CharRange{
					{Start: 'a', End: 'z'},
				},
			},
			wantOp:  bytecode.OpClass,
			wantNeg: false,
		},
		{
			name: "negated class",
			input: &ast.CharClass{
				Negated: true,
				Ranges: []ast.CharRange{
					{Start: 'a', End: 'z'},
				},
			},
			wantOp:  bytecode.OpNClass,
			wantNeg: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := New()
			prog, err := c.Compile(tt.input, Options{
				Pattern:    "test",
				GroupCount: 1,
			})
			if err != nil {
				t.Fatalf("Compile() error = %v", err)
			}

			if len(prog.Instructions) < 1 {
				t.Fatal("no instructions generated")
			}

			if prog.Instructions[0].Op != tt.wantOp {
				t.Errorf("expected %v, got %v", tt.wantOp, prog.Instructions[0].Op)
			}

			if len(prog.Classes) == 0 {
				t.Fatal("no character classes in program")
			}

			if prog.Classes[0].Negated != tt.wantNeg {
				t.Errorf("expected Negated=%v, got %v", tt.wantNeg, prog.Classes[0].Negated)
			}
		})
	}
}

// TestCompileShorthand tests compilation of shorthand character classes.
func TestCompileShorthand(t *testing.T) {
	tests := []struct {
		name   string
		input  ast.ShorthandType
		wantOp bytecode.Opcode
	}{
		{name: "digit", input: ast.ShorthandDigit, wantOp: bytecode.OpDigit},
		{name: "non-digit", input: ast.ShorthandNonDigit, wantOp: bytecode.OpNonDigit},
		{name: "word", input: ast.ShorthandWord, wantOp: bytecode.OpWord},
		{name: "non-word", input: ast.ShorthandNonWord, wantOp: bytecode.OpNonWord},
		{name: "space", input: ast.ShorthandSpace, wantOp: bytecode.OpSpace},
		{name: "non-space", input: ast.ShorthandNonSpace, wantOp: bytecode.OpNonSpace},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := New()
			input := &ast.ShorthandClass{Type: tt.input}
			prog, err := c.Compile(input, Options{
				Pattern:    "test",
				GroupCount: 1,
			})
			if err != nil {
				t.Fatalf("Compile() error = %v", err)
			}

			if prog.Instructions[0].Op != tt.wantOp {
				t.Errorf("expected %v, got %v", tt.wantOp, prog.Instructions[0].Op)
			}
		})
	}
}

// TestCompileQuantifier tests compilation of quantifiers.
func TestCompileQuantifier(t *testing.T) {
	tests := []struct {
		name      string
		input     *ast.Quantifier
		wantSplit bool
	}{
		{
			name: "fixed repetition {3}",
			input: &ast.Quantifier{
				Expr:   &ast.Literal{Value: []rune{'a'}},
				Min:    3,
				Max:    3,
				Greedy: true,
			},
			wantSplit: false, // Should emit 3 copies
		},
		{
			name: "optional ?",
			input: &ast.Quantifier{
				Expr:   &ast.Literal{Value: []rune{'a'}},
				Min:    0,
				Max:    1,
				Greedy: true,
			},
			wantSplit: true,
		},
		{
			name: "one or more +",
			input: &ast.Quantifier{
				Expr:   &ast.Literal{Value: []rune{'a'}},
				Min:    1,
				Max:    -1,
				Greedy: true,
			},
			wantSplit: true,
		},
		{
			name: "zero or more *",
			input: &ast.Quantifier{
				Expr:   &ast.Literal{Value: []rune{'a'}},
				Min:    0,
				Max:    -1,
				Greedy: true,
			},
			wantSplit: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := New()
			prog, err := c.Compile(tt.input, Options{
				Pattern:    "test",
				GroupCount: 1,
			})
			if err != nil {
				t.Fatalf("Compile() error = %v", err)
			}

			hasSplit := false
			for _, inst := range prog.Instructions {
				if inst.Op == bytecode.OpSplit {
					hasSplit = true
					break
				}
			}

			if hasSplit != tt.wantSplit {
				t.Errorf("wantSplit=%v, got hasSplit=%v", tt.wantSplit, hasSplit)
			}
		})
	}
}

// TestCompilePossessiveQuantifier tests compilation of possessive quantifiers.
func TestCompilePossessiveQuantifier(t *testing.T) {
	c := New()
	input := &ast.Quantifier{
		Expr:       &ast.Literal{Value: []rune{'a'}},
		Min:        0,
		Max:        -1,
		Greedy:     true,
		Possessive: true,
	}

	prog, err := c.Compile(input, Options{
		Pattern:    "a*+",
		GroupCount: 1,
	})
	if err != nil {
		t.Fatalf("Compile() error = %v", err)
	}

	// Should have OpPossessive and OpPossessiveEnd
	hasPossessive := false
	hasPossessiveEnd := false
	for _, inst := range prog.Instructions {
		if inst.Op == bytecode.OpPossessive {
			hasPossessive = true
		}
		if inst.Op == bytecode.OpPossessiveEnd {
			hasPossessiveEnd = true
		}
	}

	if !hasPossessive {
		t.Error("expected OpPossessive instruction")
	}
	if !hasPossessiveEnd {
		t.Error("expected OpPossessiveEnd instruction")
	}
}

// TestCompileGroup tests compilation of groups.
func TestCompileGroup(t *testing.T) {
	tests := []struct {
		name         string
		input        *ast.Group
		wantSave     bool
		wantAtomic   bool
		wantGroupNum int
	}{
		{
			name: "capturing group",
			input: &ast.Group{
				Type:   ast.GroupCapture,
				Expr:   &ast.Literal{Value: []rune{'a'}},
				Number: 1,
			},
			wantSave:     true,
			wantAtomic:   false,
			wantGroupNum: 1,
		},
		{
			name: "non-capturing group",
			input: &ast.Group{
				Type: ast.GroupNonCapture,
				Expr: &ast.Literal{Value: []rune{'a'}},
			},
			wantSave:   false,
			wantAtomic: false,
		},
		{
			name: "atomic group",
			input: &ast.Group{
				Type: ast.GroupAtomic,
				Expr: &ast.Literal{Value: []rune{'a'}},
			},
			wantSave:   false,
			wantAtomic: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := New()
			prog, err := c.Compile(tt.input, Options{
				Pattern:    "test",
				GroupCount: 2,
			})
			if err != nil {
				t.Fatalf("Compile() error = %v", err)
			}

			hasSaveStart := false
			hasSaveEnd := false
			hasAtomic := false

			for _, inst := range prog.Instructions {
				if inst.Op == bytecode.OpSaveStart {
					hasSaveStart = true
					if tt.wantSave && len(inst.Args) > 0 {
						if inst.Args[0] != int32(tt.wantGroupNum) {
							t.Errorf("expected group num %d, got %d", tt.wantGroupNum, inst.Args[0])
						}
					}
				}
				if inst.Op == bytecode.OpSaveEnd {
					hasSaveEnd = true
				}
				if inst.Op == bytecode.OpAtomic {
					hasAtomic = true
				}
			}

			if hasSaveStart != tt.wantSave {
				t.Errorf("wantSave=%v, got hasSaveStart=%v", tt.wantSave, hasSaveStart)
			}
			if hasSaveEnd != tt.wantSave {
				t.Errorf("wantSave=%v, got hasSaveEnd=%v", tt.wantSave, hasSaveEnd)
			}
			if hasAtomic != tt.wantAtomic {
				t.Errorf("wantAtomic=%v, got hasAtomic=%v", tt.wantAtomic, hasAtomic)
			}
		})
	}
}

// TestCompileAlternation tests compilation of alternation.
func TestCompileAlternation(t *testing.T) {
	c := New()
	input := &ast.Alternation{
		Alternatives: []ast.Expr{
			&ast.Literal{Value: []rune{'a'}},
			&ast.Literal{Value: []rune{'b'}},
			&ast.Literal{Value: []rune{'c'}},
		},
	}

	prog, err := c.Compile(input, Options{
		Pattern:    "a|b|c",
		GroupCount: 1,
	})
	if err != nil {
		t.Fatalf("Compile() error = %v", err)
	}

	// Should have split and jump instructions
	splitCount := 0
	jumpCount := 0
	for _, inst := range prog.Instructions {
		if inst.Op == bytecode.OpSplit {
			splitCount++
		}
		if inst.Op == bytecode.OpJump {
			jumpCount++
		}
	}

	// For 3 alternatives, we need 2 splits
	if splitCount != 2 {
		t.Errorf("expected 2 splits, got %d", splitCount)
	}

	// Should have jumps to skip other alternatives
	if jumpCount < 2 {
		t.Errorf("expected at least 2 jumps, got %d", jumpCount)
	}
}

// TestCompileConcat tests compilation of concatenation.
func TestCompileConcat(t *testing.T) {
	c := New()
	input := &ast.Concat{
		Exprs: []ast.Expr{
			&ast.Literal{Value: []rune{'a'}},
			&ast.Literal{Value: []rune{'b'}},
			&ast.Literal{Value: []rune{'c'}},
		},
	}

	prog, err := c.Compile(input, Options{
		Pattern:    "abc",
		GroupCount: 1,
	})
	if err != nil {
		t.Fatalf("Compile() error = %v", err)
	}

	// Should have 3 char instructions (or optimized to 1 string)
	charCount := 0
	stringCount := 0
	for _, inst := range prog.Instructions {
		if inst.Op == bytecode.OpChar {
			charCount++
		}
		if inst.Op == bytecode.OpString {
			stringCount++
		}
	}

	// Either 3 chars or 1 string (after optimization)
	if charCount != 3 && stringCount != 1 {
		t.Errorf("expected 3 chars or 1 string, got %d chars and %d strings", charCount, stringCount)
	}
}

// TestCompileAnchors tests compilation of anchors.
func TestCompileAnchors(t *testing.T) {
	tests := []struct {
		name   string
		input  ast.AnchorType
		wantOp bytecode.Opcode
	}{
		{name: "start line", input: ast.AnchorStartLine, wantOp: bytecode.OpStartLine},
		{name: "end line", input: ast.AnchorEndLine, wantOp: bytecode.OpEndLine},
		{name: "start text", input: ast.AnchorStartText, wantOp: bytecode.OpStartText},
		{name: "end text", input: ast.AnchorEndText, wantOp: bytecode.OpEndText},
		{name: "word boundary", input: ast.AnchorWordBound, wantOp: bytecode.OpWordBoundary},
		{name: "non-word boundary", input: ast.AnchorNonWordBound, wantOp: bytecode.OpNonWordBoundary},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := New()
			input := &ast.Anchor{Type: tt.input}
			prog, err := c.Compile(input, Options{
				Pattern:    "test",
				GroupCount: 1,
			})
			if err != nil {
				t.Fatalf("Compile() error = %v", err)
			}

			if prog.Instructions[0].Op != tt.wantOp {
				t.Errorf("expected %v, got %v", tt.wantOp, prog.Instructions[0].Op)
			}
		})
	}
}

// TestCompileAssertion tests compilation of lookahead/lookbehind.
func TestCompileAssertion(t *testing.T) {
	tests := []struct {
		name      string
		input     *ast.Assertion
		wantOp    bytecode.Opcode
		wantError bool
	}{
		{
			name: "lookahead",
			input: &ast.Assertion{
				Type: ast.AssertLookahead,
				Expr: &ast.Literal{Value: []rune{'a'}},
			},
			wantOp:    bytecode.OpLookahead,
			wantError: false,
		},
		{
			name: "negative lookahead",
			input: &ast.Assertion{
				Type: ast.AssertNegativeLookahead,
				Expr: &ast.Literal{Value: []rune{'a'}},
			},
			wantOp:    bytecode.OpNegativeLookahead,
			wantError: false,
		},
		{
			name: "lookbehind fixed length",
			input: &ast.Assertion{
				Type: ast.AssertLookbehind,
				Expr: &ast.Literal{Value: []rune{'a', 'b', 'c'}},
			},
			wantOp:    bytecode.OpLookbehind,
			wantError: false,
		},
		{
			name: "lookbehind variable length error",
			input: &ast.Assertion{
				Type: ast.AssertLookbehind,
				Expr: &ast.Quantifier{
					Expr:   &ast.Literal{Value: []rune{'a'}},
					Min:    0,
					Max:    -1,
					Greedy: true,
				},
			},
			wantOp:    bytecode.OpLookbehind,
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := New()
			prog, err := c.Compile(tt.input, Options{
				Pattern:    "test",
				GroupCount: 1,
			})

			if tt.wantError {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("Compile() error = %v", err)
			}

			hasAssertion := false
			hasAssertEnd := false
			for _, inst := range prog.Instructions {
				if inst.Op == tt.wantOp {
					hasAssertion = true
				}
				if inst.Op == bytecode.OpAssertEnd {
					hasAssertEnd = true
				}
			}

			if !hasAssertion {
				t.Errorf("expected %v instruction", tt.wantOp)
			}
			if !hasAssertEnd {
				t.Error("expected OpAssertEnd instruction")
			}
		})
	}
}

// TestCompileBackreference tests compilation of backreferences.
func TestCompileBackreference(t *testing.T) {
	c := New()
	input := &ast.Backreference{
		Number: 1,
	}

	prog, err := c.Compile(input, Options{
		Pattern:    "\\1",
		GroupCount: 2,
	})
	if err != nil {
		t.Fatalf("Compile() error = %v", err)
	}

	hasBackref := false
	for _, inst := range prog.Instructions {
		if inst.Op == bytecode.OpBackref {
			hasBackref = true
			if len(inst.Args) > 0 && inst.Args[0] != 1 {
				t.Errorf("expected group 1, got %d", inst.Args[0])
			}
		}
	}

	if !hasBackref {
		t.Error("expected OpBackref instruction")
	}
}

// TestAnalyzeFixedLength tests fixed-length analysis.
func TestAnalyzeFixedLength(t *testing.T) {
	tests := []struct {
		name  string
		input ast.Expr
		want  int
	}{
		{
			name:  "literal",
			input: &ast.Literal{Value: []rune{'a', 'b', 'c'}},
			want:  3,
		},
		{
			name:  "dot",
			input: &ast.Dot{},
			want:  1,
		},
		{
			name: "fixed quantifier",
			input: &ast.Quantifier{
				Expr:   &ast.Literal{Value: []rune{'a'}},
				Min:    3,
				Max:    3,
				Greedy: true,
			},
			want: 3,
		},
		{
			name: "variable quantifier",
			input: &ast.Quantifier{
				Expr:   &ast.Literal{Value: []rune{'a'}},
				Min:    1,
				Max:    3,
				Greedy: true,
			},
			want: -1,
		},
		{
			name: "alternation same length",
			input: &ast.Alternation{
				Alternatives: []ast.Expr{
					&ast.Literal{Value: []rune{'a', 'b'}},
					&ast.Literal{Value: []rune{'c', 'd'}},
				},
			},
			want: 2,
		},
		{
			name: "alternation different length",
			input: &ast.Alternation{
				Alternatives: []ast.Expr{
					&ast.Literal{Value: []rune{'a'}},
					&ast.Literal{Value: []rune{'b', 'c'}},
				},
			},
			want: -1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := &analyzer{}
			got := a.CalculateFixedLength(tt.input)
			if got != tt.want {
				t.Errorf("CalculateFixedLength() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestAnalyzeComplexity tests complexity estimation.
func TestAnalyzeComplexity(t *testing.T) {
	tests := []struct {
		name    string
		input   ast.Expr
		wantMin int
	}{
		{
			name:    "literal",
			input:   &ast.Literal{Value: []rune{'a', 'b', 'c'}},
			wantMin: 1,
		},
		{
			name: "unbounded quantifier",
			input: &ast.Quantifier{
				Expr:   &ast.Literal{Value: []rune{'a'}},
				Min:    0,
				Max:    -1,
				Greedy: true,
			},
			wantMin: 5, // Should be higher due to unbounded
		},
		{
			name:    "backreference",
			input:   &ast.Backreference{Number: 1},
			wantMin: 40,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := &analyzer{}
			got := a.EstimateComplexity(tt.input)
			if got < tt.wantMin {
				t.Errorf("EstimateComplexity() = %v, want at least %v", got, tt.wantMin)
			}
		})
	}
}

// TestOptimizeLiterals tests literal combining optimization.
func TestOptimizeLiterals(t *testing.T) {
	// Create a program with multiple char instructions
	prog := bytecode.NewProgram([]bytecode.Instruction{
		bytecode.NewInstruction(bytecode.OpChar, 'a'),
		bytecode.NewInstruction(bytecode.OpChar, 'b'),
		bytecode.NewInstruction(bytecode.OpChar, 'c'),
		bytecode.NewInstruction(bytecode.OpMatch),
	})

	initialLen := len(prog.Instructions)

	opt := &optimizer{}
	result, err := opt.optimizeLiterals(prog)
	if err != nil {
		t.Fatalf("optimizeLiterals() error = %v", err)
	}

	// Should combine into a string instruction
	hasString := false
	for _, inst := range result.Instructions {
		if inst.Op == bytecode.OpString {
			hasString = true
		}
	}

	if !hasString {
		t.Error("expected OpString after optimization")
	}

	// Should have fewer instructions (was 4, should be 2: string + match)
	if len(result.Instructions) >= initialLen {
		t.Errorf("optimization should reduce instruction count: before=%d, after=%d", initialLen, len(result.Instructions))
	}
}

// TestProgramValidation tests program validation.
func TestProgramValidation(t *testing.T) {
	tests := []struct {
		name      string
		prog      *bytecode.Program
		wantError bool
	}{
		{
			name: "valid program",
			prog: &bytecode.Program{
				Instructions: []bytecode.Instruction{
					bytecode.NewInstruction(bytecode.OpChar, 'a'),
					bytecode.NewInstruction(bytecode.OpMatch),
				},
				GroupCount: 1,
			},
			wantError: false,
		},
		{
			name: "missing match",
			prog: &bytecode.Program{
				Instructions: []bytecode.Instruction{
					bytecode.NewInstruction(bytecode.OpChar, 'a'),
				},
				GroupCount: 1,
			},
			wantError: true,
		},
		{
			name: "invalid string index",
			prog: &bytecode.Program{
				Instructions: []bytecode.Instruction{
					bytecode.NewInstruction(bytecode.OpString, 3, 999),
					bytecode.NewInstruction(bytecode.OpMatch),
				},
				GroupCount: 1,
				Strings:    []string{},
			},
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.prog.Validate()
			if (err != nil) != tt.wantError {
				t.Errorf("Validate() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}

// TestCompileComplexPattern tests compilation of a complex pattern.
func TestCompileComplexPattern(t *testing.T) {
	// Pattern: (a|b)+c{2,4}
	input := &ast.Concat{
		Exprs: []ast.Expr{
			&ast.Quantifier{
				Expr: &ast.Group{
					Type:   ast.GroupCapture,
					Number: 1,
					Expr: &ast.Alternation{
						Alternatives: []ast.Expr{
							&ast.Literal{Value: []rune{'a'}},
							&ast.Literal{Value: []rune{'b'}},
						},
					},
				},
				Min:    1,
				Max:    -1,
				Greedy: true,
			},
			&ast.Quantifier{
				Expr:   &ast.Literal{Value: []rune{'c'}},
				Min:    2,
				Max:    4,
				Greedy: true,
			},
		},
	}

	c := New()
	prog, err := c.Compile(input, Options{
		Pattern:             "(a|b)+c{2,4}",
		GroupCount:          2,
		EnableOptimizations: true,
	})
	if err != nil {
		t.Fatalf("Compile() error = %v", err)
	}

	// Check that program is valid
	if err := prog.Validate(); err != nil {
		t.Errorf("program validation failed: %v", err)
	}

	// Should have group save instructions
	hasSaveStart := false
	hasSaveEnd := false
	for _, inst := range prog.Instructions {
		if inst.Op == bytecode.OpSaveStart {
			hasSaveStart = true
		}
		if inst.Op == bytecode.OpSaveEnd {
			hasSaveEnd = true
		}
	}

	if !hasSaveStart || !hasSaveEnd {
		t.Error("missing capture group save instructions")
	}

	// Print disassembly for debugging
	if testing.Verbose() {
		t.Logf("Program disassembly:\n%s", prog.Disassemble())
	}
}

// TestCompileError tests error handling.
func TestCompileError(t *testing.T) {
	c := New()

	// Lookbehind with variable length should error
	input := &ast.Assertion{
		Type: ast.AssertLookbehind,
		Expr: &ast.Quantifier{
			Expr:   &ast.Literal{Value: []rune{'a'}},
			Min:    0,
			Max:    -1,
			Greedy: true,
		},
	}

	_, err := c.Compile(input, Options{
		Pattern:    "(?<=a*)",
		GroupCount: 1,
	})

	if err == nil {
		t.Error("expected error for variable-length lookbehind")
	}

	if !strings.Contains(err.Error(), "lookbehind") {
		t.Errorf("error message should mention lookbehind, got: %v", err)
	}
}

// TestCanUseDFA tests DFA compatibility detection.
func TestCanUseDFA(t *testing.T) {
	tests := []struct {
		name  string
		input ast.Expr
		want  bool
	}{
		{
			name:  "simple literal",
			input: &ast.Literal{Value: []rune{'a', 'b', 'c'}},
			want:  true,
		},
		{
			name:  "with backreference",
			input: &ast.Backreference{Number: 1},
			want:  false,
		},
		{
			name: "with assertion",
			input: &ast.Assertion{
				Type: ast.AssertLookahead,
				Expr: &ast.Literal{Value: []rune{'a'}},
			},
			want: false,
		},
		{
			name: "simple quantifier",
			input: &ast.Quantifier{
				Expr:   &ast.Literal{Value: []rune{'a'}},
				Min:    0,
				Max:    -1,
				Greedy: true,
			},
			want: true,
		},
		{
			name: "possessive quantifier",
			input: &ast.Quantifier{
				Expr:       &ast.Literal{Value: []rune{'a'}},
				Min:        0,
				Max:        -1,
				Possessive: true,
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := &analyzer{}
			got := a.CanUseDFA(tt.input)
			if got != tt.want {
				t.Errorf("CanUseDFA() = %v, want %v", got, tt.want)
			}
		})
	}
}
