package rxp

import (
	"testing"
)

// TestNewMatch tests Match creation.
func TestNewMatch(t *testing.T) {
	subject := "hello world"
	groups := []Group{
		{Start: 0, End: 11, subject: subject},
		{Start: 0, End: 5, subject: subject},
	}
	named := map[string]int{"word": 1}

	m := NewMatch(subject, groups, named)
	if m == nil {
		t.Fatal("NewMatch returned nil")
	}

	if m.Text() != "hello world" {
		t.Errorf("Text() = %q, want %q", m.Text(), "hello world")
	}
	if m.Start() != 0 {
		t.Errorf("Start() = %d, want 0", m.Start())
	}
	if m.End() != 11 {
		t.Errorf("End() = %d, want 11", m.End())
	}
}

// TestMatchGroups tests group access.
func TestMatchGroups(t *testing.T) {
	subject := "test123"
	groups := []Group{
		{Start: 0, End: 7, subject: subject},
		{Start: 0, End: 4, subject: subject},
		{Start: 4, End: 7, subject: subject},
	}

	m := NewMatch(subject, groups, nil)

	if count := m.GroupCount(); count != 3 {
		t.Errorf("GroupCount() = %d, want 3", count)
	}

	g, ok := m.Group(1)
	if !ok {
		t.Error("Group(1) not found")
	}
	if g.Text() != "test" {
		t.Errorf("Group(1).Text() = %q, want %q", g.Text(), "test")
	}

	g, ok = m.Group(2)
	if !ok {
		t.Error("Group(2) not found")
	}
	if g.Text() != "123" {
		t.Errorf("Group(2).Text() = %q, want %q", g.Text(), "123")
	}

	// Test out of range
	_, ok = m.Group(10)
	if ok {
		t.Error("Group(10) should not be found")
	}
}

// TestMatchNamed tests named group access.
func TestMatchNamed(t *testing.T) {
	subject := "user@example.com"
	groups := []Group{
		{Start: 0, End: 16, subject: subject},
		{Start: 0, End: 4, subject: subject},
		{Start: 5, End: 16, subject: subject},
	}
	named := map[string]int{
		"user":   1,
		"domain": 2,
	}

	m := NewMatch(subject, groups, named)

	user, ok := m.Named("user")
	if !ok {
		t.Error("Named('user') not found")
	}
	if user.Text() != "user" {
		t.Errorf("Named('user').Text() = %q, want %q", user.Text(), "user")
	}

	domain, ok := m.Named("domain")
	if !ok {
		t.Error("Named('domain') not found")
	}
	if domain.Text() != "example.com" {
		t.Errorf("Named('domain').Text() = %q, want %q", domain.Text(), "example.com")
	}

	// Test non-existent name
	_, ok = m.Named("nonexistent")
	if ok {
		t.Error("Named('nonexistent') should not be found")
	}
}

// TestMatchNamedGroups tests NamedGroups method.
func TestMatchNamedGroups(t *testing.T) {
	subject := "test"
	groups := []Group{
		{Start: 0, End: 4, subject: subject},
		{Start: 0, End: 2, subject: subject},
	}
	named := map[string]int{"first": 1}

	m := NewMatch(subject, groups, named)

	namedGroups := m.NamedGroups()
	if len(namedGroups) != 1 {
		t.Errorf("NamedGroups() returned %d groups, want 1", len(namedGroups))
	}

	g, ok := namedGroups["first"]
	if !ok {
		t.Error("NamedGroups()['first'] not found")
	}
	if g.Text() != "te" {
		t.Errorf("NamedGroups()['first'].Text() = %q, want %q", g.Text(), "te")
	}
}

// TestMatchGroupNames tests GroupNames method.
func TestMatchGroupNames(t *testing.T) {
	subject := "test"
	groups := []Group{{Start: 0, End: 4, subject: subject}}
	named := map[string]int{
		"first":  1,
		"second": 2,
	}

	m := NewMatch(subject, groups, named)

	names := m.GroupNames()
	if len(names) != 2 {
		t.Errorf("GroupNames() returned %d names, want 2", len(names))
	}

	// Check that both names are present
	found := make(map[string]bool)
	for _, name := range names {
		found[name] = true
	}
	if !found["first"] || !found["second"] {
		t.Error("GroupNames() missing expected names")
	}
}

// TestGroupText tests Group text extraction.
func TestGroupText(t *testing.T) {
	subject := "hello world"
	g := NewGroup(0, 5, subject)

	if g.Text() != "hello" {
		t.Errorf("Text() = %q, want %q", g.Text(), "hello")
	}
	if !g.IsSet() {
		t.Error("IsSet() = false, want true")
	}
	if g.Len() != 5 {
		t.Errorf("Len() = %d, want 5", g.Len())
	}
}

// TestGroupUnset tests unset group behavior.
func TestGroupUnset(t *testing.T) {
	g := Group{Start: -1, End: -1, subject: "test"}

	if g.Text() != "" {
		t.Errorf("Unset group Text() = %q, want empty", g.Text())
	}
	if g.IsSet() {
		t.Error("Unset group IsSet() = true, want false")
	}
	if g.Len() != 0 {
		t.Errorf("Unset group Len() = %d, want 0", g.Len())
	}
}

// TestGroupEdgeCases tests edge cases in group text extraction.
func TestGroupEdgeCases(t *testing.T) {
	subject := "test"

	// Out of bounds end
	g := Group{Start: 0, End: 100, subject: subject}
	if g.Text() != "test" {
		t.Errorf("Out of bounds end: Text() = %q, want %q", g.Text(), "test")
	}

	// Out of bounds start
	g = Group{Start: 100, End: 100, subject: subject}
	if g.Text() != "" {
		t.Errorf("Out of bounds start: Text() = %q, want empty", g.Text())
	}

	// Empty group
	g = Group{Start: 2, End: 2, subject: subject}
	if g.Text() != "" {
		t.Errorf("Empty group: Text() = %q, want empty", g.Text())
	}
	if g.Len() != 0 {
		t.Errorf("Empty group: Len() = %d, want 0", g.Len())
	}
}
