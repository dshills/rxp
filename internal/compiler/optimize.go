package compiler

import (
	"github.com/dshills/rxp/internal/bytecode"
)

// optimizer implements optimization passes on bytecode programs.
type optimizer struct{}

// Optimize applies an optimization pass to the program.
func (o *optimizer) Optimize(prog *bytecode.Program) (*bytecode.Program, error) {
	return prog, nil
}

// Name returns the name of this optimizer.
func (o *optimizer) Name() string {
	return "optimizer"
}

// optimizeLiterals combines adjacent literal character instructions into strings.
func (o *optimizer) optimizeLiterals(prog *bytecode.Program) (*bytecode.Program, error) {
	if len(prog.Instructions) < 2 {
		return prog, nil
	}

	newInsts := make([]bytecode.Instruction, 0, len(prog.Instructions))
	i := 0

	for i < len(prog.Instructions) {
		inst := prog.Instructions[i]

		// Check if this is a character instruction
		if inst.Op == bytecode.OpChar || inst.Op == bytecode.OpCharIgnoreCase {
			// Look ahead for more character instructions
			chars := []rune{rune(inst.Args[0])}
			ignoreCase := inst.Op == bytecode.OpCharIgnoreCase
			j := i + 1

			// Collect consecutive character instructions (same case sensitivity)
			for j < len(prog.Instructions) {
				nextInst := prog.Instructions[j]
				if nextInst.Op == bytecode.OpChar && !ignoreCase {
					chars = append(chars, rune(nextInst.Args[0]))
					j++
				} else if nextInst.Op == bytecode.OpCharIgnoreCase && ignoreCase {
					chars = append(chars, rune(nextInst.Args[0]))
					j++
				} else {
					break
				}
			}

			// If we collected multiple characters, emit a string instruction
			if len(chars) >= 3 {
				str := string(chars)
				strIdx := prog.AddString(str)
				if ignoreCase {
					newInsts = append(newInsts, bytecode.NewInstruction(
						bytecode.OpStringIgnoreCase,
						int32(len(chars)),
						int32(strIdx),
					))
				} else {
					newInsts = append(newInsts, bytecode.NewInstruction(
						bytecode.OpString,
						int32(len(chars)),
						int32(strIdx),
					))
				}
				i = j
				continue
			}
		}

		// No optimization, keep instruction
		newInsts = append(newInsts, inst)
		i++
	}

	prog.Instructions = newInsts
	return prog, nil
}

// optimizeJumps performs jump threading and eliminates redundant jumps.
func (o *optimizer) optimizeJumps(prog *bytecode.Program) (*bytecode.Program, error) {
	if len(prog.Instructions) < 2 {
		return prog, nil
	}

	changed := true
	maxIterations := 10
	iteration := 0

	// Iterate until no more changes or max iterations reached
	for changed && iteration < maxIterations {
		changed = false
		iteration++

		for i := 0; i < len(prog.Instructions); i++ {
			inst := &prog.Instructions[i]

			if inst.Op == bytecode.OpJump {
				// Jump threading: if target is another jump, jump directly to final target
				target := i + int(inst.Args[0])
				if target >= 0 && target < len(prog.Instructions) {
					targetInst := prog.Instructions[target]
					if targetInst.Op == bytecode.OpJump {
						// Thread through the intermediate jump
						finalTarget := target + int(targetInst.Args[0])
						inst.Args[0] = int32(finalTarget - i)
						changed = true
					} else if targetInst.Op == bytecode.OpNop {
						// Skip over nops
						newTarget := target + 1
						inst.Args[0] = int32(newTarget - i)
						changed = true
					}
				}
			} else if inst.Op == bytecode.OpSplit {
				// Optimize split targets
				for argIdx := 0; argIdx < 2; argIdx++ {
					target := i + int(inst.Args[argIdx])
					if target >= 0 && target < len(prog.Instructions) {
						targetInst := prog.Instructions[target]
						if targetInst.Op == bytecode.OpJump {
							// Thread through the intermediate jump
							finalTarget := target + int(targetInst.Args[0])
							inst.Args[argIdx] = int32(finalTarget - i)
							changed = true
						} else if targetInst.Op == bytecode.OpNop {
							// Skip over nops
							newTarget := target + 1
							inst.Args[argIdx] = int32(newTarget - i)
							changed = true
						}
					}
				}
			}
		}
	}

	return prog, nil
}

// eliminateDeadCode removes unreachable instructions.
func (o *optimizer) eliminateDeadCode(prog *bytecode.Program) (*bytecode.Program, error) {
	if len(prog.Instructions) == 0 {
		return prog, nil
	}

	// Mark reachable instructions
	reachable := make([]bool, len(prog.Instructions))
	o.markReachable(prog, 0, reachable)

	// Count reachable instructions
	reachableCount := 0
	for _, r := range reachable {
		if r {
			reachableCount++
		}
	}

	// If all are reachable, no optimization needed
	if reachableCount == len(reachable) {
		return prog, nil
	}

	// Build new instruction list with only reachable instructions
	newInsts := make([]bytecode.Instruction, 0, reachableCount)
	oldToNew := make(map[int]int)

	for i, r := range reachable {
		if r {
			oldToNew[i] = len(newInsts)
			newInsts = append(newInsts, prog.Instructions[i])
		}
	}

	// Update jump targets in new instructions
	for i := range newInsts {
		inst := &newInsts[i]

		switch inst.Op {
		case bytecode.OpJump:
			// Find old target and map to new target
			oldPos := i
			// Reverse lookup old position
			for old, new := range oldToNew {
				if new == i {
					oldPos = old
					break
				}
			}
			oldTarget := oldPos + int(inst.Args[0])
			if newTarget, ok := oldToNew[oldTarget]; ok {
				inst.Args[0] = int32(newTarget - i)
			}

		case bytecode.OpSplit:
			// Update both targets
			oldPos := i
			for old, new := range oldToNew {
				if new == i {
					oldPos = old
					break
				}
			}
			for argIdx := 0; argIdx < 2; argIdx++ {
				oldTarget := oldPos + int(inst.Args[argIdx])
				if newTarget, ok := oldToNew[oldTarget]; ok {
					inst.Args[argIdx] = int32(newTarget - i)
				}
			}
		}
	}

	prog.Instructions = newInsts
	return prog, nil
}

// markReachable recursively marks all reachable instructions.
func (o *optimizer) markReachable(prog *bytecode.Program, pc int, reachable []bool) {
	if pc < 0 || pc >= len(prog.Instructions) {
		return
	}

	if reachable[pc] {
		// Already visited
		return
	}

	reachable[pc] = true
	inst := prog.Instructions[pc]

	switch inst.Op {
	case bytecode.OpMatch, bytecode.OpFail, bytecode.OpAccept:
		// Terminal instructions
		return

	case bytecode.OpJump:
		// Follow jump target
		target := pc + int(inst.Args[0])
		o.markReachable(prog, target, reachable)

	case bytecode.OpSplit:
		// Follow both split targets
		target1 := pc + int(inst.Args[0])
		target2 := pc + int(inst.Args[1])
		o.markReachable(prog, target1, reachable)
		o.markReachable(prog, target2, reachable)

	default:
		// Continue to next instruction
		o.markReachable(prog, pc+1, reachable)
	}
}

// possessify applies automatic possessification to the program.
//
// This converts greedy quantifiers to possessive where safe, improving
// performance by eliminating unnecessary backtracking.
func (o *optimizer) possessify(prog *bytecode.Program) (*bytecode.Program, error) {
	// This is a complex optimization that requires careful analysis
	// For now, we skip it and leave it for future implementation
	return prog, nil
}

// optimizeCharClasses merges overlapping character classes.
func (o *optimizer) optimizeCharClasses(prog *bytecode.Program) (*bytecode.Program, error) {
	// This optimization would merge character classes that are used multiple times
	// or simplify complex character class expressions
	// For now, we skip it
	return prog, nil
}

// peepholeOptimizations applies local peephole optimizations.
func (o *optimizer) peepholeOptimizations(prog *bytecode.Program) (*bytecode.Program, error) {
	if len(prog.Instructions) < 2 {
		return prog, nil
	}

	newInsts := make([]bytecode.Instruction, 0, len(prog.Instructions))

	for i := 0; i < len(prog.Instructions); i++ {
		inst := prog.Instructions[i]

		// Pattern: OpSplit to same target -> just jump
		if inst.Op == bytecode.OpSplit && len(inst.Args) >= 2 {
			if inst.Args[0] == inst.Args[1] {
				// Both targets are the same, convert to jump
				newInsts = append(newInsts, bytecode.NewInstruction(bytecode.OpJump, inst.Args[0]))
				continue
			}
		}

		// Pattern: OpJump to next instruction -> remove jump
		if inst.Op == bytecode.OpJump && len(inst.Args) >= 1 {
			if inst.Args[0] == 1 {
				// Jump to next instruction is a no-op
				continue
			}
		}

		// Pattern: Multiple consecutive OpNop -> single OpNop
		if inst.Op == bytecode.OpNop {
			// Check if we just added a OpNop
			if len(newInsts) > 0 && newInsts[len(newInsts)-1].Op == bytecode.OpNop {
				continue
			}
		}

		newInsts = append(newInsts, inst)
	}

	prog.Instructions = newInsts
	return prog, nil
}
