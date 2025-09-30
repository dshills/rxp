package parser

import "fmt"

// groupTracker implements GroupTracker for tracking capture group numbering.
type groupTracker struct {
	nextNumber       int            // Next available group number
	namedGroups      map[string]int // Map of name to group number
	dupNamesAllowed  bool           // Whether duplicate names are allowed
	branchResetStack []int          // Stack of group numbers for branch reset
	inBranchReset    bool           // Whether we're in a branch reset group
}

// newGroupTracker creates a new group tracker.
func newGroupTracker(dupNamesAllowed bool) *groupTracker {
	return &groupTracker{
		nextNumber:       1, // Group 0 is the whole match
		namedGroups:      make(map[string]int),
		dupNamesAllowed:  dupNamesAllowed,
		branchResetStack: make([]int, 0),
	}
}

// NextGroupNumber returns the next available group number.
func (g *groupTracker) NextGroupNumber() int {
	return g.nextNumber
}

// RegisterGroup registers a capture group and returns its number.
func (g *groupTracker) RegisterGroup() int {
	num := g.nextNumber
	g.nextNumber++
	return num
}

// RegisterNamedGroup registers a named capture group.
func (g *groupTracker) RegisterNamedGroup(name string) (int, error) {
	// Check if name already exists
	if existing, exists := g.namedGroups[name]; exists {
		if !g.dupNamesAllowed {
			return 0, &ParseError{
				Offset:  0,
				Message: fmt.Sprintf("duplicate named group: %q (already defined as group %d)", name, existing),
			}
		}
		// In DupNames mode, reuse the existing number
		return existing, nil
	}

	num := g.nextNumber
	g.nextNumber++
	g.namedGroups[name] = num
	return num, nil
}

// GetGroupNumber returns the group number for a name, or -1 if not found.
func (g *groupTracker) GetGroupNumber(name string) int {
	if num, exists := g.namedGroups[name]; exists {
		return num
	}
	return -1
}

// GroupCount returns the total number of groups (including group 0).
func (g *groupTracker) GroupCount() int {
	return g.nextNumber
}

// NamedGroups returns a map of all named groups.
func (g *groupTracker) NamedGroups() map[string]int {
	result := make(map[string]int, len(g.namedGroups))
	for k, v := range g.namedGroups {
		result[k] = v
	}
	return result
}

// PushBranchReset begins a branch reset group.
func (g *groupTracker) PushBranchReset() {
	g.branchResetStack = append(g.branchResetStack, g.nextNumber)
	g.inBranchReset = true
}

// PopBranchReset ends a branch reset group.
func (g *groupTracker) PopBranchReset() {
	if len(g.branchResetStack) > 0 {
		g.branchResetStack = g.branchResetStack[:len(g.branchResetStack)-1]
	}
	g.inBranchReset = len(g.branchResetStack) > 0
}

// ResetAlternative resets group numbering for the next alternative in a
// branch reset group.
func (g *groupTracker) ResetAlternative() {
	if g.inBranchReset && len(g.branchResetStack) > 0 {
		// Reset to the group number at the start of the branch reset
		g.nextNumber = g.branchResetStack[len(g.branchResetStack)-1]
	}
}
