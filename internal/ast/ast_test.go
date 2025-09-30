package ast

import (
	"testing"
)

// TestLiteral tests Literal node creation.
func TestLiteral(t *testing.T) {
	lit := &Literal{
		BaseNode: BaseNode{Pos: 0},
		Value:    []rune("hello"),
	}

	if lit.Position() != 0 {
		t.Errorf("Position() = %d, want 0", lit.Position())
	}

	str := lit.String()
	if str == "" {
		t.Error("String() returned empty")
	}
}

// TestCharClass tests CharClass node creation.
func TestCharClass(t *testing.T) {
	cc := &CharClass{
		BaseNode: BaseNode{Pos: 5},
		Negated:  true,
		Ranges: []CharRange{
			{Start: 'a', End: 'z'},
			{Start: 'A', End: 'Z'},
		},
	}

	if cc.Position() != 5 {
		t.Errorf("Position() = %d, want 5", cc.Position())
	}
	if !cc.Negated {
		t.Error("Negated should be true")
	}
	if len(cc.Ranges) != 2 {
		t.Errorf("len(Ranges) = %d, want 2", len(cc.Ranges))
	}
}

// TestCharRange tests CharRange string representation.
func TestCharRange(t *testing.T) {
	tests := []struct {
		r    CharRange
		want string
	}{
		{CharRange{Start: 'a', End: 'a'}, "'a'"},
		{CharRange{Start: 'a', End: 'z'}, "'a'-'z'"},
	}

	for _, tt := range tests {
		got := tt.r.String()
		if got != tt.want {
			t.Errorf("CharRange.String() = %q, want %q", got, tt.want)
		}
	}
}

// TestQuantifier tests Quantifier node creation.
func TestQuantifier(t *testing.T) {
	q := &Quantifier{
		BaseNode: BaseNode{Pos: 10},
		Expr:     &Literal{Value: []rune("a")},
		Min:      1,
		Max:      5,
		Greedy:   true,
	}

	if q.Position() != 10 {
		t.Errorf("Position() = %d, want 10", q.Position())
	}
	if q.Min != 1 {
		t.Errorf("Min = %d, want 1", q.Min)
	}
	if q.Max != 5 {
		t.Errorf("Max = %d, want 5", q.Max)
	}
}

// TestGroup tests Group node creation.
func TestGroup(t *testing.T) {
	g := &Group{
		BaseNode: BaseNode{Pos: 0},
		Type:     GroupCapture,
		Expr:     &Literal{Value: []rune("test")},
		Number:   1,
	}

	if g.Type != GroupCapture {
		t.Errorf("Type = %d, want %d", g.Type, GroupCapture)
	}
	if g.Number != 1 {
		t.Errorf("Number = %d, want 1", g.Number)
	}

	str := g.String()
	if str == "" {
		t.Error("String() returned empty")
	}
}

// TestAlternation tests Alternation node creation.
func TestAlternation(t *testing.T) {
	alt := &Alternation{
		BaseNode: BaseNode{Pos: 5},
		Alternatives: []Expr{
			&Literal{Value: []rune("foo")},
			&Literal{Value: []rune("bar")},
		},
	}

	if len(alt.Alternatives) != 2 {
		t.Errorf("len(Alternatives) = %d, want 2", len(alt.Alternatives))
	}
}

// TestConcat tests Concat node creation.
func TestConcat(t *testing.T) {
	concat := &Concat{
		BaseNode: BaseNode{Pos: 0},
		Exprs: []Expr{
			&Literal{Value: []rune("hello")},
			&Literal{Value: []rune("world")},
		},
	}

	if len(concat.Exprs) != 2 {
		t.Errorf("len(Exprs) = %d, want 2", len(concat.Exprs))
	}
}

// TestAnchor tests Anchor node creation.
func TestAnchor(t *testing.T) {
	tests := []struct {
		anchorType AnchorType
	}{
		{AnchorStartLine},
		{AnchorEndLine},
		{AnchorStartText},
		{AnchorWordBound},
	}

	for _, tt := range tests {
		a := &Anchor{
			BaseNode: BaseNode{Pos: 0},
			Type:     tt.anchorType,
		}

		if a.Type != tt.anchorType {
			t.Errorf("Type = %d, want %d", a.Type, tt.anchorType)
		}

		str := a.String()
		if str == "" {
			t.Error("String() returned empty")
		}
	}
}

// TestAssertion tests Assertion node creation.
func TestAssertion(t *testing.T) {
	tests := []struct {
		assertType AssertionType
	}{
		{AssertLookahead},
		{AssertNegativeLookahead},
		{AssertLookbehind},
		{AssertNegativeLookbehind},
	}

	for _, tt := range tests {
		a := &Assertion{
			BaseNode: BaseNode{Pos: 0},
			Type:     tt.assertType,
			Expr:     &Literal{Value: []rune("test")},
		}

		if a.Type != tt.assertType {
			t.Errorf("Type = %d, want %d", a.Type, tt.assertType)
		}
	}
}

// TestBackreference tests Backreference node creation.
func TestBackreference(t *testing.T) {
	// Numeric backreference
	br := &Backreference{
		BaseNode: BaseNode{Pos: 0},
		Number:   1,
	}
	if br.Number != 1 {
		t.Errorf("Number = %d, want 1", br.Number)
	}

	// Named backreference
	br = &Backreference{
		BaseNode: BaseNode{Pos: 0},
		Name:     "test",
	}
	if br.Name != "test" {
		t.Errorf("Name = %q, want %q", br.Name, "test")
	}
}

// TestSubroutine tests Subroutine node creation.
func TestSubroutine(t *testing.T) {
	// Recursion
	s := &Subroutine{
		BaseNode: BaseNode{Pos: 0},
		Number:   -1,
	}
	if s.Number != -1 {
		t.Errorf("Number = %d, want -1", s.Number)
	}

	// Named subroutine
	s = &Subroutine{
		BaseNode: BaseNode{Pos: 0},
		Name:     "group1",
	}
	if s.Name != "group1" {
		t.Errorf("Name = %q, want %q", s.Name, "group1")
	}
}

// TestShorthandClass tests ShorthandClass types.
func TestShorthandClass(t *testing.T) {
	tests := []ShorthandType{
		ShorthandDigit,
		ShorthandWord,
		ShorthandSpace,
	}

	for _, st := range tests {
		sc := &ShorthandClass{
			BaseNode: BaseNode{Pos: 0},
			Type:     st,
		}
		if sc.Type != st {
			t.Errorf("Type = %d, want %d", sc.Type, st)
		}
		str := sc.String()
		if str == "" {
			t.Error("String() returned empty")
		}
	}
}
