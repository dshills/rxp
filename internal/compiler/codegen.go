package compiler

import (
	"github.com/dshills/rxp/internal/ast"
	"github.com/dshills/rxp/internal/bytecode"
)

// codeGenerator implements the CodeGenerator interface.
type codeGenerator struct {
	instructions []bytecode.Instruction
	program      *bytecode.Program
	pattern      string
	groupCount   int
	namedGroups  map[string]int
}

// newCodeGenerator creates a new code generator.
func newCodeGenerator() *codeGenerator {
	return &codeGenerator{
		instructions: make([]bytecode.Instruction, 0, 64),
		program:      bytecode.NewProgram(nil),
		namedGroups:  make(map[string]int),
	}
}

// emit emits an instruction with the given opcode and arguments.
func (g *codeGenerator) emit(op bytecode.Opcode, args ...int32) int {
	offset := len(g.instructions)
	g.instructions = append(g.instructions, bytecode.NewInstruction(op, args...))
	return offset
}

// EmitChar emits instructions to match a character.
func (g *codeGenerator) EmitChar(ch rune, ignoreCase bool) {
	if ignoreCase {
		g.emit(bytecode.OpCharIgnoreCase, int32(ch))
	} else {
		g.emit(bytecode.OpChar, int32(ch))
	}
}

// EmitString emits instructions to match a literal string.
func (g *codeGenerator) EmitString(s string, ignoreCase bool) {
	if len(s) == 0 {
		return
	}

	// Add string to program strings
	strIdx := g.program.AddString(s)

	if ignoreCase {
		g.emit(bytecode.OpStringIgnoreCase, int32(len(s)), int32(strIdx))
	} else {
		g.emit(bytecode.OpString, int32(len(s)), int32(strIdx))
	}
}

// EmitClass emits instructions to match a character class.
func (g *codeGenerator) EmitClass(class *ast.CharClass) {
	// Convert AST character class to bytecode character class
	bcClass := bytecode.CharClass{
		Negated: class.Negated,
		Ranges:  make([]bytecode.RuneRange, 0, len(class.Ranges)),
		Unicode: make([]bytecode.UnicodeProperty, 0),
		POSIX:   make([]bytecode.POSIXClass, 0),
	}

	// Add ranges
	for _, r := range class.Ranges {
		bcClass.Ranges = append(bcClass.Ranges, bytecode.RuneRange{
			Start: r.Start,
			End:   r.End,
		})
	}

	// Add nested classes
	for _, item := range class.Classes {
		switch it := item.(type) {
		case *ast.POSIXClass:
			bcClass.POSIX = append(bcClass.POSIX, bytecode.POSIXClass{
				Name:    it.Name,
				Negated: it.Negated,
			})
		case *ast.UnicodeProperty:
			bcClass.Unicode = append(bcClass.Unicode, bytecode.UnicodeProperty{
				Name:    it.Name,
				Value:   it.Value,
				Negated: it.Negated,
			})
		}
	}

	// Add class to program
	classIdx := g.program.AddClass(bcClass)

	// Emit instruction
	if class.Negated {
		g.emit(bytecode.OpNClass, int32(classIdx))
	} else {
		g.emit(bytecode.OpClass, int32(classIdx))
	}
}

// EmitAnchor emits instructions for an anchor.
func (g *codeGenerator) EmitAnchor(anchor ast.AnchorType) {
	var op bytecode.Opcode

	switch anchor {
	case ast.AnchorStartLine:
		op = bytecode.OpStartLine
	case ast.AnchorEndLine:
		op = bytecode.OpEndLine
	case ast.AnchorStartText:
		op = bytecode.OpStartText
	case ast.AnchorEndText:
		op = bytecode.OpEndText
	case ast.AnchorEndTextOpt:
		op = bytecode.OpEndTextOpt
	case ast.AnchorWordBound:
		op = bytecode.OpWordBoundary
	case ast.AnchorNonWordBound:
		op = bytecode.OpNonWordBoundary
	case ast.AnchorStartMatch:
		op = bytecode.OpStartMatch
	default:
		// Unknown anchor, emit fail
		op = bytecode.OpFail
	}

	g.emit(op)
}

// EmitJump emits an unconditional jump instruction.
// Returns the offset of the jump instruction for later patching.
func (g *codeGenerator) EmitJump() int {
	return g.emit(bytecode.OpJump, 0)
}

// EmitSplit emits a split instruction for alternation.
// Returns the offset of the split instruction for later patching.
func (g *codeGenerator) EmitSplit() int {
	return g.emit(bytecode.OpSplit, 0, 0)
}

// PatchJump patches a jump instruction at the given offset to jump to the target.
func (g *codeGenerator) PatchJump(offset int, target int) {
	if offset < 0 || offset >= len(g.instructions) {
		return
	}
	// Compute relative offset
	relOffset := target - offset
	g.instructions[offset].Args[0] = int32(relOffset)
}

// PatchSplit patches a split instruction at the given offset with the two targets.
func (g *codeGenerator) PatchSplit(offset, target1, target2 int) {
	if offset < 0 || offset >= len(g.instructions) {
		return
	}
	// Compute relative offsets
	relOffset1 := target1 - offset
	relOffset2 := target2 - offset
	g.instructions[offset].Args[0] = int32(relOffset1)
	g.instructions[offset].Args[1] = int32(relOffset2)
}

// EmitMatch emits a match instruction to indicate successful completion.
func (g *codeGenerator) EmitMatch() {
	g.emit(bytecode.OpMatch)
}

// EmitSaveStart emits an instruction to save the start of a capture group.
func (g *codeGenerator) EmitSaveStart(groupNum int) {
	g.emit(bytecode.OpSaveStart, int32(groupNum))
}

// EmitSaveEnd emits an instruction to save the end of a capture group.
func (g *codeGenerator) EmitSaveEnd(groupNum int) {
	g.emit(bytecode.OpSaveEnd, int32(groupNum))
}

// CurrentOffset returns the current bytecode offset.
func (g *codeGenerator) CurrentOffset() int {
	return len(g.instructions)
}

// Program returns the generated bytecode program.
func (g *codeGenerator) Program() *bytecode.Program {
	g.program.Instructions = g.instructions
	return g.program
}

// Label represents a forward jump target that will be resolved later.
type Label struct {
	offset int
}

// NewLabel creates a new unresolved label.
func (g *codeGenerator) NewLabel() *Label {
	return &Label{offset: -1}
}

// Mark marks a label at the current position.
func (g *codeGenerator) Mark(label *Label) {
	label.offset = g.CurrentOffset()
}

// IsMarked returns true if the label has been marked.
func (label *Label) IsMarked() bool {
	return label.offset >= 0
}

// Offset returns the offset of the label.
func (label *Label) Offset() int {
	return label.offset
}
