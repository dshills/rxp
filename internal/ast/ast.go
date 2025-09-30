// Package ast defines the Abstract Syntax Tree for PCRE2 regular expressions.
//
// The AST represents a fully parsed regular expression pattern as a tree of nodes.
// Each node type represents a different syntactic construct (literals, character
// classes, quantifiers, groups, etc.).
//
// The AST is the intermediate representation between the parser and the compiler.
// It preserves all semantic information from the pattern and is designed to be
// easy to traverse and transform.
package ast

import "fmt"

// Node is the base interface for all AST nodes.
//
// All node types implement this interface, allowing generic tree traversal
// and transformation.
type Node interface {
	// String returns a human-readable representation of the node for debugging.
	String() string

	// Position returns the byte offset of this node in the original pattern.
	Position() int
}

// BaseNode contains fields common to all nodes.
type BaseNode struct {
	// Pos is the byte offset in the original pattern.
	Pos int
}

// Position returns the byte offset of this node in the original pattern.
func (b BaseNode) Position() int {
	return b.Pos
}

// Expr represents any expression node in the AST.
//
// This includes literals, character classes, groups, alternations, etc.
type Expr interface {
	Node
	exprNode()
}

// Literal represents a literal character or string.
type Literal struct {
	BaseNode
	// Value is the literal rune or rune sequence.
	Value []rune
}

func (l *Literal) exprNode() {}
func (l *Literal) String() string {
	return fmt.Sprintf("Literal(%q)", string(l.Value))
}

// Dot represents the . metacharacter (matches any character).
type Dot struct {
	BaseNode
}

func (d *Dot) exprNode() {}
func (d *Dot) String() string {
	return "Dot"
}

// CharClass represents a character class [...].
type CharClass struct {
	BaseNode
	// Negated indicates if this is a negated class [^...].
	Negated bool
	// Ranges contains the character ranges in this class.
	Ranges []CharRange
	// Classes contains nested character classes (POSIX, Unicode properties).
	Classes []CharClassItem
}

func (c *CharClass) exprNode() {}
func (c *CharClass) String() string {
	if c.Negated {
		return fmt.Sprintf("CharClass(negated, %d ranges, %d classes)", len(c.Ranges), len(c.Classes))
	}
	return fmt.Sprintf("CharClass(%d ranges, %d classes)", len(c.Ranges), len(c.Classes))
}

// CharRange represents a single character or a range of characters.
type CharRange struct {
	// Start is the first character in the range.
	Start rune
	// End is the last character in the range (same as Start for single chars).
	End rune
}

func (r CharRange) String() string {
	if r.Start == r.End {
		return fmt.Sprintf("%q", r.Start)
	}
	return fmt.Sprintf("%q-%q", r.Start, r.End)
}

// CharClassItem represents items that can appear in character classes.
type CharClassItem interface {
	charClassItem()
	String() string
}

// POSIXClass represents a POSIX character class like [:alpha:].
type POSIXClass struct {
	// Name is the POSIX class name (alpha, digit, etc.).
	Name string
	// Negated indicates if this is [:^name:].
	Negated bool
}

func (p *POSIXClass) charClassItem() {}
func (p *POSIXClass) String() string {
	if p.Negated {
		return fmt.Sprintf("POSIX(^%s)", p.Name)
	}
	return fmt.Sprintf("POSIX(%s)", p.Name)
}

// UnicodeProperty represents a Unicode property like \p{Lu} or \p{Script=Greek}.
type UnicodeProperty struct {
	// Name is the property name or category.
	Name string
	// Value is the property value (for properties like Script=Greek).
	Value string
	// Negated indicates if this is \P{...}.
	Negated bool
}

func (u *UnicodeProperty) charClassItem() {}
func (u *UnicodeProperty) String() string {
	if u.Value != "" {
		if u.Negated {
			return fmt.Sprintf("Unicode(^%s=%s)", u.Name, u.Value)
		}
		return fmt.Sprintf("Unicode(%s=%s)", u.Name, u.Value)
	}
	if u.Negated {
		return fmt.Sprintf("Unicode(^%s)", u.Name)
	}
	return fmt.Sprintf("Unicode(%s)", u.Name)
}

// ShorthandClass represents shorthand character classes like \d, \w, \s.
type ShorthandClass struct {
	BaseNode
	// Type specifies which shorthand (d, D, w, W, s, S, h, H, v, V).
	Type ShorthandType
}

// ShorthandType specifies the type of shorthand character class.
type ShorthandType int

const (
	ShorthandDigit      ShorthandType = iota // \d
	ShorthandNonDigit                        // \D
	ShorthandWord                            // \w
	ShorthandNonWord                         // \W
	ShorthandSpace                           // \s
	ShorthandNonSpace                        // \S
	ShorthandHSpace                          // \h (horizontal whitespace)
	ShorthandNonHSpace                       // \H
	ShorthandVSpace                          // \v (vertical whitespace)
	ShorthandNonVSpace                       // \V
	ShorthandNonNewline                      // \N
)

func (s *ShorthandClass) exprNode() {}
func (s *ShorthandClass) String() string {
	names := []string{"\\d", "\\D", "\\w", "\\W", "\\s", "\\S", "\\h", "\\H", "\\v", "\\V", "\\N"}
	if int(s.Type) < len(names) {
		return names[s.Type]
	}
	return "Shorthand(?)"
}

// Quantifier represents a quantified expression (*, +, ?, {n,m}).
type Quantifier struct {
	BaseNode
	// Expr is the expression being quantified.
	Expr Expr
	// Min is the minimum number of repetitions.
	Min int
	// Max is the maximum number of repetitions (-1 for unlimited).
	Max int
	// Greedy indicates if this is a greedy quantifier.
	Greedy bool
	// Possessive indicates if this is a possessive quantifier.
	Possessive bool
}

func (q *Quantifier) exprNode() {}
func (q *Quantifier) String() string {
	mode := "greedy"
	if q.Possessive {
		mode = "possessive"
	} else if !q.Greedy {
		mode = "lazy"
	}
	if q.Max < 0 {
		return fmt.Sprintf("Quantifier(%d+, %s)", q.Min, mode)
	}
	if q.Min == q.Max {
		return fmt.Sprintf("Quantifier(%d, %s)", q.Min, mode)
	}
	return fmt.Sprintf("Quantifier(%d-%d, %s)", q.Min, q.Max, mode)
}

// Group represents a grouped expression.
type Group struct {
	BaseNode
	// Type specifies the group type.
	Type GroupType
	// Expr is the expression inside the group.
	Expr Expr
	// Number is the capture group number (0 for non-capturing).
	Number int
	// Name is the group name (empty for unnamed groups).
	Name string
}

// GroupType specifies the type of group.
type GroupType int

const (
	GroupCapture    GroupType = iota // (...)
	GroupNonCapture                  // (?:...)
	GroupAtomic                      // (?>...)
	GroupNamed                       // (?<name>...) or (?'name'...)
)

func (g *Group) exprNode() {}
func (g *Group) String() string {
	switch g.Type {
	case GroupCapture:
		return fmt.Sprintf("Group(capture #%d)", g.Number)
	case GroupNonCapture:
		return "Group(non-capturing)"
	case GroupAtomic:
		return "Group(atomic)"
	case GroupNamed:
		return fmt.Sprintf("Group(named %q #%d)", g.Name, g.Number)
	default:
		return "Group(?)"
	}
}

// Alternation represents a choice between alternatives (a|b|c).
type Alternation struct {
	BaseNode
	// Alternatives contains the alternative expressions.
	Alternatives []Expr
}

func (a *Alternation) exprNode() {}
func (a *Alternation) String() string {
	return fmt.Sprintf("Alternation(%d alternatives)", len(a.Alternatives))
}

// Concat represents a sequence of expressions.
type Concat struct {
	BaseNode
	// Exprs contains the expressions in sequence.
	Exprs []Expr
}

func (c *Concat) exprNode() {}
func (c *Concat) String() string {
	return fmt.Sprintf("Concat(%d items)", len(c.Exprs))
}

// Anchor represents an anchor assertion.
type Anchor struct {
	BaseNode
	// Type specifies the anchor type.
	Type AnchorType
}

// AnchorType specifies the type of anchor.
type AnchorType int

const (
	AnchorStartLine    AnchorType = iota // ^ (start of line)
	AnchorEndLine                        // $ (end of line)
	AnchorStartText                      // \A (start of text)
	AnchorEndText                        // \z (end of text)
	AnchorEndTextOpt                     // \Z (end of text or before final newline)
	AnchorWordBound                      // \b (word boundary)
	AnchorNonWordBound                   // \B (non-word boundary)
	AnchorStartMatch                     // \G (start of match)
)

func (a *Anchor) exprNode() {}
func (a *Anchor) String() string {
	names := []string{"^", "$", "\\A", "\\z", "\\Z", "\\b", "\\B", "\\G"}
	if int(a.Type) < len(names) {
		return names[a.Type]
	}
	return "Anchor(?)"
}

// Assertion represents a lookahead or lookbehind assertion.
type Assertion struct {
	BaseNode
	// Type specifies the assertion type.
	Type AssertionType
	// Expr is the expression to assert.
	Expr Expr
}

// AssertionType specifies the type of assertion.
type AssertionType int

const (
	AssertLookahead          AssertionType = iota // (?=...)
	AssertNegativeLookahead                       // (?!...)
	AssertLookbehind                              // (?<=...)
	AssertNegativeLookbehind                      // (?<!...)
)

func (a *Assertion) exprNode() {}
func (a *Assertion) String() string {
	names := []string{"(?=...)", "(?!...)", "(?<=...)", "(?<!...)"}
	if int(a.Type) < len(names) {
		return names[a.Type]
	}
	return "Assertion(?)"
}

// Backreference represents a backreference to a capture group.
type Backreference struct {
	BaseNode
	// Number is the group number (0 means reference by name).
	Number int
	// Name is the group name (empty if referencing by number).
	Name string
}

func (b *Backreference) exprNode() {}
func (b *Backreference) String() string {
	if b.Name != "" {
		return fmt.Sprintf("Backref(%q)", b.Name)
	}
	return fmt.Sprintf("Backref(#%d)", b.Number)
}

// Subroutine represents a subroutine call to another group.
type Subroutine struct {
	BaseNode
	// Number is the group number to call (0 means call by name, -1 means recurse whole pattern).
	Number int
	// Name is the group name to call (empty if calling by number).
	Name string
}

func (s *Subroutine) exprNode() {}
func (s *Subroutine) String() string {
	if s.Number < 0 {
		return "Subroutine(recurse)"
	}
	if s.Name != "" {
		return fmt.Sprintf("Subroutine(%q)", s.Name)
	}
	return fmt.Sprintf("Subroutine(#%d)", s.Number)
}

// Conditional represents a conditional pattern (?(condition)yes|no).
type Conditional struct {
	BaseNode
	// Condition specifies what to test.
	Condition Condition
	// TrueExpr is the expression to match if the condition is true.
	TrueExpr Expr
	// FalseExpr is the expression to match if the condition is false (may be nil).
	FalseExpr Expr
}

func (c *Conditional) exprNode() {}
func (c *Conditional) String() string {
	if c.FalseExpr != nil {
		return "Conditional(if/then/else)"
	}
	return "Conditional(if/then)"
}

// Condition represents the condition in a conditional pattern.
type Condition interface {
	conditionNode()
	String() string
}

// GroupCondition tests if a group participated in the match.
type GroupCondition struct {
	// Number is the group number (0 means test by name).
	Number int
	// Name is the group name (empty if testing by number).
	Name string
}

func (g *GroupCondition) conditionNode() {}
func (g *GroupCondition) String() string {
	if g.Name != "" {
		return fmt.Sprintf("GroupCond(%q)", g.Name)
	}
	return fmt.Sprintf("GroupCond(#%d)", g.Number)
}

// DefineCondition defines subroutines (never matches, just defines).
type DefineCondition struct{}

func (d *DefineCondition) conditionNode() {}
func (d *DefineCondition) String() string {
	return "DEFINE"
}

// AssertionCondition uses an assertion as the condition.
type AssertionCondition struct {
	// Assertion is the assertion expression to test.
	Assertion *Assertion
}

func (a *AssertionCondition) conditionNode() {}
func (a *AssertionCondition) String() string {
	return fmt.Sprintf("AssertCond(%s)", a.Assertion)
}

// BacktrackControl represents backtracking control verbs.
type BacktrackControl struct {
	BaseNode
	// Type specifies the control verb type.
	Type BacktrackType
	// Name is the optional name/mark (for SKIP, THEN, MARK).
	Name string
}

// BacktrackType specifies the type of backtracking control.
type BacktrackType int

const (
	BacktrackAccept BacktrackType = iota // (*ACCEPT)
	BacktrackFail                        // (*FAIL) or (*F)
	BacktrackCommit                      // (*COMMIT)
	BacktrackPrune                       // (*PRUNE)
	BacktrackSkip                        // (*SKIP) or (*SKIP:NAME)
	BacktrackThen                        // (*THEN) or (*THEN:NAME)
	BacktrackMark                        // (*MARK:NAME)
)

func (b *BacktrackControl) exprNode() {}
func (b *BacktrackControl) String() string {
	names := []string{"ACCEPT", "FAIL", "COMMIT", "PRUNE", "SKIP", "THEN", "MARK"}
	if int(b.Type) < len(names) {
		if b.Name != "" {
			return fmt.Sprintf("(*%s:%s)", names[b.Type], b.Name)
		}
		return fmt.Sprintf("(*%s)", names[b.Type])
	}
	return "BacktrackControl(?)"
}

// Modifier represents an inline modifier group (?i), (?-i), (?i:...).
type Modifier struct {
	BaseNode
	// Add contains modifiers to enable.
	Add ModifierFlags
	// Remove contains modifiers to disable.
	Remove ModifierFlags
	// Expr is the expression to apply modifiers to (nil for global modifiers).
	Expr Expr
}

// ModifierFlags represents a set of pattern modifiers.
type ModifierFlags struct {
	CaseInsensitive bool
	Multiline       bool
	DotAll          bool
	Extended        bool
	ExtraExtended   bool
	Ungreedy        bool
	DupNames        bool
}

func (m *Modifier) exprNode() {}
func (m *Modifier) String() string {
	if m.Expr != nil {
		return "Modifier(scoped)"
	}
	return "Modifier(global)"
}

// BranchReset represents a branch reset group (?|...).
type BranchReset struct {
	BaseNode
	// Expr is the alternation inside the branch reset.
	Expr Expr
}

func (b *BranchReset) exprNode() {}
func (b *BranchReset) String() string {
	return "BranchReset"
}

// Comment represents an inline comment (?#...).
type Comment struct {
	BaseNode
	// Text is the comment text.
	Text string
}

func (c *Comment) exprNode() {}
func (c *Comment) String() string {
	return fmt.Sprintf("Comment(%q)", c.Text)
}

// NewlineSeq represents the \R escape (any Unicode newline sequence).
type NewlineSeq struct {
	BaseNode
}

func (n *NewlineSeq) exprNode() {}
func (n *NewlineSeq) String() string {
	return "\\R"
}

// EmptyExpr represents an empty expression (used in alternations like a||b).
type EmptyExpr struct {
	BaseNode
}

func (e *EmptyExpr) exprNode() {}
func (e *EmptyExpr) String() string {
	return "Empty"
}
