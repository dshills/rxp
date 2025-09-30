package parser

import (
	"testing"

	"github.com/dshills/rxp/internal/ast"
)

func TestParseSimpleLiteral(t *testing.T) {
	p := New()
	expr, err := p.Parse("hello", Options{})
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	// Should be a concat of literals
	if concat, ok := expr.(*ast.Concat); ok {
		if len(concat.Exprs) != 5 {
			t.Errorf("Expected 5 literals, got %d", len(concat.Exprs))
		}
	} else if lit, ok := expr.(*ast.Literal); ok {
		// Single literal
		if string(lit.Value) != "hello" {
			t.Errorf("Expected 'hello', got %q", string(lit.Value))
		}
	} else {
		t.Errorf("Expected Concat or Literal, got %T", expr)
	}
}

func TestParseDot(t *testing.T) {
	p := New()
	expr, err := p.Parse(".", Options{})
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if _, ok := expr.(*ast.Dot); !ok {
		t.Errorf("Expected Dot, got %T", expr)
	}
}

func TestParseQuantifiers(t *testing.T) {
	tests := []struct {
		pattern string
		min     int
		max     int
		greedy  bool
	}{
		{"a*", 0, -1, true},
		{"a+", 1, -1, true},
		{"a?", 0, 1, true},
		{"a{3}", 3, 3, true},
		{"a{3,}", 3, -1, true},
		{"a{3,5}", 3, 5, true},
		{"a*?", 0, -1, false},
		{"a+?", 1, -1, false},
		{"a??", 0, 1, false},
	}

	p := New()
	for _, tt := range tests {
		t.Run(tt.pattern, func(t *testing.T) {
			expr, err := p.Parse(tt.pattern, Options{})
			if err != nil {
				t.Fatalf("Parse failed: %v", err)
			}

			q, ok := expr.(*ast.Quantifier)
			if !ok {
				t.Fatalf("Expected Quantifier, got %T", expr)
			}

			if q.Min != tt.min {
				t.Errorf("Expected min=%d, got %d", tt.min, q.Min)
			}
			if q.Max != tt.max {
				t.Errorf("Expected max=%d, got %d", tt.max, q.Max)
			}
			if q.Greedy != tt.greedy {
				t.Errorf("Expected greedy=%v, got %v", tt.greedy, q.Greedy)
			}
		})
	}
}

func TestParseCharClass(t *testing.T) {
	tests := []struct {
		pattern string
		negated bool
	}{
		{"[abc]", false},
		{"[^abc]", true},
		{"[a-z]", false},
		{"[a-zA-Z0-9]", false},
	}

	p := New()
	for _, tt := range tests {
		t.Run(tt.pattern, func(t *testing.T) {
			expr, err := p.Parse(tt.pattern, Options{})
			if err != nil {
				t.Fatalf("Parse failed: %v", err)
			}

			cc, ok := expr.(*ast.CharClass)
			if !ok {
				t.Fatalf("Expected CharClass, got %T", expr)
			}

			if cc.Negated != tt.negated {
				t.Errorf("Expected negated=%v, got %v", tt.negated, cc.Negated)
			}
		})
	}
}

func TestParseGroups(t *testing.T) {
	tests := []struct {
		pattern   string
		groupType ast.GroupType
	}{
		{"(abc)", ast.GroupCapture},
		{"(?:abc)", ast.GroupNonCapture},
		{"(?>abc)", ast.GroupAtomic},
	}

	p := New()
	for _, tt := range tests {
		t.Run(tt.pattern, func(t *testing.T) {
			expr, err := p.Parse(tt.pattern, Options{})
			if err != nil {
				t.Fatalf("Parse failed: %v", err)
			}

			g, ok := expr.(*ast.Group)
			if !ok {
				t.Fatalf("Expected Group, got %T", expr)
			}

			if g.Type != tt.groupType {
				t.Errorf("Expected type=%v, got %v", tt.groupType, g.Type)
			}
		})
	}
}

func TestParseAlternation(t *testing.T) {
	p := New()
	expr, err := p.Parse("a|b|c", Options{})
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	alt, ok := expr.(*ast.Alternation)
	if !ok {
		t.Fatalf("Expected Alternation, got %T", expr)
	}

	if len(alt.Alternatives) != 3 {
		t.Errorf("Expected 3 alternatives, got %d", len(alt.Alternatives))
	}
}

func TestParseAnchors(t *testing.T) {
	tests := []struct {
		pattern    string
		anchorType ast.AnchorType
	}{
		{"^", ast.AnchorStartLine},
		{"$", ast.AnchorEndLine},
		{"\\A", ast.AnchorStartText},
		{"\\z", ast.AnchorEndText},
		{"\\Z", ast.AnchorEndTextOpt},
		{"\\b", ast.AnchorWordBound},
		{"\\B", ast.AnchorNonWordBound},
		{"\\G", ast.AnchorStartMatch},
	}

	p := New()
	for _, tt := range tests {
		t.Run(tt.pattern, func(t *testing.T) {
			expr, err := p.Parse(tt.pattern, Options{})
			if err != nil {
				t.Fatalf("Parse failed: %v", err)
			}

			a, ok := expr.(*ast.Anchor)
			if !ok {
				t.Fatalf("Expected Anchor, got %T", expr)
			}

			if a.Type != tt.anchorType {
				t.Errorf("Expected type=%v, got %v", tt.anchorType, a.Type)
			}
		})
	}
}

func TestParseAssertions(t *testing.T) {
	tests := []struct {
		pattern       string
		assertionType ast.AssertionType
	}{
		{"(?=abc)", ast.AssertLookahead},
		{"(?!abc)", ast.AssertNegativeLookahead},
		{"(?<=abc)", ast.AssertLookbehind},
		{"(?<!abc)", ast.AssertNegativeLookbehind},
	}

	p := New()
	for _, tt := range tests {
		t.Run(tt.pattern, func(t *testing.T) {
			expr, err := p.Parse(tt.pattern, Options{})
			if err != nil {
				t.Fatalf("Parse failed: %v", err)
			}

			a, ok := expr.(*ast.Assertion)
			if !ok {
				t.Fatalf("Expected Assertion, got %T", expr)
			}

			if a.Type != tt.assertionType {
				t.Errorf("Expected type=%v, got %v", tt.assertionType, a.Type)
			}
		})
	}
}

func TestParseComplexPattern(t *testing.T) {
	pattern := "^(https?)://([a-z0-9.-]+)(:[0-9]+)?(/.*)?$"
	p := New()
	_, err := p.Parse(pattern, Options{})
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		pattern string
		desc    string
	}{
		{"(abc", "unclosed group"},
		{"abc)", "unmatched closing paren"},
		{"[abc", "unclosed character class"},
		{"a{", "incomplete quantifier"},
		{"a{3,2}", "invalid quantifier range"},
	}

	p := New()
	for _, tt := range tests {
		t.Run(tt.desc, func(t *testing.T) {
			_, err := p.Parse(tt.pattern, Options{})
			if err == nil {
				t.Errorf("Expected error for %q, got nil", tt.pattern)
			}
		})
	}
}

func TestGroupNumbering(t *testing.T) {
	pattern := "(a)(b)(c)"
	p := New()
	expr, err := p.Parse(pattern, Options{})
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	// Verify group numbers
	concat, ok := expr.(*ast.Concat)
	if !ok {
		t.Fatalf("Expected Concat, got %T", expr)
	}

	for i, subExpr := range concat.Exprs {
		g, ok := subExpr.(*ast.Group)
		if !ok {
			t.Fatalf("Expected Group at index %d, got %T", i, subExpr)
		}

		expectedNum := i + 1
		if g.Number != expectedNum {
			t.Errorf("Expected group number %d, got %d", expectedNum, g.Number)
		}
	}
}

func TestNamedGroups(t *testing.T) {
	pattern := "(?<year>\\d{4})-(?<month>\\d{2})-(?<day>\\d{2})"
	p := New()
	_, err := p.Parse(pattern, Options{})
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
}

func TestBackreferences(t *testing.T) {
	tests := []string{
		"(a)\\1",
		"(?<name>a)\\k<name>",
		"(a)\\g{1}",
	}

	p := New()
	for _, pattern := range tests {
		t.Run(pattern, func(t *testing.T) {
			_, err := p.Parse(pattern, Options{})
			if err != nil {
				t.Fatalf("Parse failed: %v", err)
			}
		})
	}
}

func BenchmarkParse(b *testing.B) {
	patterns := []string{
		"hello",
		"^[a-z]+$",
		"(https?)://([a-z0-9.-]+)(:[0-9]+)?(/.*)?",
		"(?<year>\\d{4})-(?<month>\\d{2})-(?<day>\\d{2})",
	}

	p := New()
	for _, pattern := range patterns {
		b.Run(pattern, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				_, err := p.Parse(pattern, Options{})
				if err != nil {
					b.Fatalf("Parse failed: %v", err)
				}
			}
		})
	}
}
