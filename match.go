package rxp

// Match represents a successful pattern match with captured groups.
//
// A Match contains the overall matched text and all captured groups
// (both numbered and named). The group at index 0 is always the entire match.
type Match struct {
	// subject is the original text that was matched against.
	// We store a reference to avoid copying large strings.
	subject string

	// groups contains all captured groups including the overall match at index 0.
	groups []Group

	// named maps named group names to their group indices.
	named map[string]int
}

// Group represents a single captured group within a match.
//
// A group has a start and end position within the matched text,
// and can extract its text on demand.
type Group struct {
	// Start is the byte offset of the start of the group in the subject string.
	// -1 indicates the group did not participate in the match.
	Start int

	// End is the byte offset of the end of the group in the subject string.
	// -1 indicates the group did not participate in the match.
	End int

	// subject is a reference to the original matched string for lazy text extraction.
	subject string
}

// NewMatch creates a new Match with the given groups and named group mapping.
//
// The groups slice must have at least one element (the overall match).
// The named map may be nil if there are no named groups.
func NewMatch(subject string, groups []Group, named map[string]int) *Match {
	return &Match{
		subject: subject,
		groups:  groups,
		named:   named,
	}
}

// Text returns the complete matched text.
//
// This is equivalent to calling Group(0).Text().
func (m *Match) Text() string {
	if len(m.groups) == 0 {
		return ""
	}
	return m.groups[0].Text()
}

// Start returns the start position of the match in the subject string.
//
// This is equivalent to calling Group(0).Start.
func (m *Match) Start() int {
	if len(m.groups) == 0 {
		return -1
	}
	return m.groups[0].Start
}

// End returns the end position of the match in the subject string.
//
// This is equivalent to calling Group(0).End.
func (m *Match) End() int {
	if len(m.groups) == 0 {
		return -1
	}
	return m.groups[0].End
}

// Groups returns all captured groups including the overall match.
//
// The returned slice includes group 0 (the entire match) and all capturing groups.
// Groups that did not participate in the match will have Start and End set to -1.
func (m *Match) Groups() []Group {
	// Return a copy to prevent modification of internal state
	result := make([]Group, len(m.groups))
	copy(result, m.groups)
	return result
}

// Group returns the capture group at the specified index.
//
// Index 0 is the entire match. Capturing groups are numbered starting from 1.
// Returns false if the index is out of range.
//
// If the group did not participate in the match (e.g., it was in an unmatched
// alternative), the returned Group will have Start and End set to -1.
func (m *Match) Group(index int) (Group, bool) {
	if index < 0 || index >= len(m.groups) {
		return Group{Start: -1, End: -1}, false
	}
	return m.groups[index], true
}

// Named returns the named capture group with the specified name.
//
// Returns false if no group with that name exists.
//
// If the group did not participate in the match (e.g., it was in an unmatched
// alternative), the returned Group will have Start and End set to -1.
func (m *Match) Named(name string) (Group, bool) {
	if m.named == nil {
		return Group{Start: -1, End: -1}, false
	}
	index, ok := m.named[name]
	if !ok {
		return Group{Start: -1, End: -1}, false
	}
	return m.Group(index)
}

// GroupCount returns the number of capture groups in the match.
//
// This includes group 0 (the entire match), so the minimum value is 1.
// The actual number of capturing groups in the pattern is GroupCount() - 1.
func (m *Match) GroupCount() int {
	return len(m.groups)
}

// NamedGroups returns a map of all named groups in the pattern.
//
// The returned map is a copy and modifications will not affect the Match.
// If there are no named groups, returns an empty map (not nil).
func (m *Match) NamedGroups() map[string]Group {
	result := make(map[string]Group)
	if m.named == nil {
		return result
	}
	for name, index := range m.named {
		if index >= 0 && index < len(m.groups) {
			result[name] = m.groups[index]
		}
	}
	return result
}

// GroupNames returns a slice of all named group names in the pattern.
//
// The order of names is unspecified. If there are no named groups,
// returns an empty slice (not nil).
func (m *Match) GroupNames() []string {
	if m.named == nil {
		return []string{}
	}
	names := make([]string, 0, len(m.named))
	for name := range m.named {
		names = append(names, name)
	}
	return names
}

// Text returns the text content of the group.
//
// Returns an empty string if the group did not participate in the match
// (Start == -1 or End == -1).
func (g Group) Text() string {
	if g.Start < 0 || g.End < 0 || g.Start > g.End {
		return ""
	}
	if g.Start >= len(g.subject) {
		return ""
	}
	end := g.End
	if end > len(g.subject) {
		end = len(g.subject)
	}
	return g.subject[g.Start:end]
}

// IsSet returns true if the group participated in the match.
//
// A group that was in an unmatched alternative or an optional construct
// that was not matched will return false.
func (g Group) IsSet() bool {
	return g.Start >= 0 && g.End >= 0
}

// Len returns the length of the group in bytes.
//
// Returns 0 if the group did not participate in the match.
func (g Group) Len() int {
	if !g.IsSet() {
		return 0
	}
	return g.End - g.Start
}

// NewGroup creates a new Group with the given positions and subject.
//
// This is primarily used internally by the engine but is exported for
// testing and advanced use cases.
func NewGroup(start, end int, subject string) Group {
	return Group{
		Start:   start,
		End:     end,
		subject: subject,
	}
}
