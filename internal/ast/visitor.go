package ast

// Visitor provides an interface for traversing and transforming the AST.
//
// The Visitor pattern allows operations to be performed on AST nodes without
// modifying the node types themselves. This is useful for analysis, optimization,
// and code generation.
//
// Each Visit method is called when visiting the corresponding node type.
// The method should return true to continue traversing child nodes, or false
// to skip them.
type Visitor interface {
	VisitLiteral(*Literal) bool
	VisitDot(*Dot) bool
	VisitCharClass(*CharClass) bool
	VisitShorthandClass(*ShorthandClass) bool
	VisitQuantifier(*Quantifier) bool
	VisitGroup(*Group) bool
	VisitAlternation(*Alternation) bool
	VisitConcat(*Concat) bool
	VisitAnchor(*Anchor) bool
	VisitAssertion(*Assertion) bool
	VisitBackreference(*Backreference) bool
	VisitSubroutine(*Subroutine) bool
	VisitConditional(*Conditional) bool
	VisitBacktrackControl(*BacktrackControl) bool
	VisitModifier(*Modifier) bool
	VisitBranchReset(*BranchReset) bool
	VisitComment(*Comment) bool
	VisitNewlineSeq(*NewlineSeq) bool
	VisitEmptyExpr(*EmptyExpr) bool
}

// Walk traverses the AST rooted at node, calling visitor methods for each node.
//
// If a visitor method returns false, Walk skips the children of that node.
// Walk does not traverse nil nodes.
func Walk(node Expr, visitor Visitor) {
	if node == nil {
		return
	}

	switch n := node.(type) {
	case *Literal:
		visitor.VisitLiteral(n)

	case *Dot:
		visitor.VisitDot(n)

	case *CharClass:
		visitor.VisitCharClass(n)

	case *ShorthandClass:
		visitor.VisitShorthandClass(n)

	case *Quantifier:
		if visitor.VisitQuantifier(n) {
			Walk(n.Expr, visitor)
		}

	case *Group:
		if visitor.VisitGroup(n) {
			Walk(n.Expr, visitor)
		}

	case *Alternation:
		if visitor.VisitAlternation(n) {
			for _, alt := range n.Alternatives {
				Walk(alt, visitor)
			}
		}

	case *Concat:
		if visitor.VisitConcat(n) {
			for _, expr := range n.Exprs {
				Walk(expr, visitor)
			}
		}

	case *Anchor:
		visitor.VisitAnchor(n)

	case *Assertion:
		if visitor.VisitAssertion(n) {
			Walk(n.Expr, visitor)
		}

	case *Backreference:
		visitor.VisitBackreference(n)

	case *Subroutine:
		visitor.VisitSubroutine(n)

	case *Conditional:
		if visitor.VisitConditional(n) {
			Walk(n.TrueExpr, visitor)
			if n.FalseExpr != nil {
				Walk(n.FalseExpr, visitor)
			}
		}

	case *BacktrackControl:
		visitor.VisitBacktrackControl(n)

	case *Modifier:
		if visitor.VisitModifier(n) && n.Expr != nil {
			Walk(n.Expr, visitor)
		}

	case *BranchReset:
		if visitor.VisitBranchReset(n) {
			Walk(n.Expr, visitor)
		}

	case *Comment:
		visitor.VisitComment(n)

	case *NewlineSeq:
		visitor.VisitNewlineSeq(n)

	case *EmptyExpr:
		visitor.VisitEmptyExpr(n)
	}
}

// BaseVisitor provides default implementations for all visitor methods.
//
// Embedding this in a custom visitor allows you to only override the methods
// you care about, with all others defaulting to continue traversal.
type BaseVisitor struct{}

func (v *BaseVisitor) VisitLiteral(*Literal) bool                   { return true }
func (v *BaseVisitor) VisitDot(*Dot) bool                           { return true }
func (v *BaseVisitor) VisitCharClass(*CharClass) bool               { return true }
func (v *BaseVisitor) VisitShorthandClass(*ShorthandClass) bool     { return true }
func (v *BaseVisitor) VisitQuantifier(*Quantifier) bool             { return true }
func (v *BaseVisitor) VisitGroup(*Group) bool                       { return true }
func (v *BaseVisitor) VisitAlternation(*Alternation) bool           { return true }
func (v *BaseVisitor) VisitConcat(*Concat) bool                     { return true }
func (v *BaseVisitor) VisitAnchor(*Anchor) bool                     { return true }
func (v *BaseVisitor) VisitAssertion(*Assertion) bool               { return true }
func (v *BaseVisitor) VisitBackreference(*Backreference) bool       { return true }
func (v *BaseVisitor) VisitSubroutine(*Subroutine) bool             { return true }
func (v *BaseVisitor) VisitConditional(*Conditional) bool           { return true }
func (v *BaseVisitor) VisitBacktrackControl(*BacktrackControl) bool { return true }
func (v *BaseVisitor) VisitModifier(*Modifier) bool                 { return true }
func (v *BaseVisitor) VisitBranchReset(*BranchReset) bool           { return true }
func (v *BaseVisitor) VisitComment(*Comment) bool                   { return true }
func (v *BaseVisitor) VisitNewlineSeq(*NewlineSeq) bool             { return true }
func (v *BaseVisitor) VisitEmptyExpr(*EmptyExpr) bool               { return true }

// Transformer is a visitor that can replace nodes during traversal.
//
// Each Transform method should return the replacement node (which may be the
// same as the input node if no transformation is needed), or nil to remove
// the node.
type Transformer interface {
	TransformLiteral(*Literal) Expr
	TransformDot(*Dot) Expr
	TransformCharClass(*CharClass) Expr
	TransformShorthandClass(*ShorthandClass) Expr
	TransformQuantifier(*Quantifier) Expr
	TransformGroup(*Group) Expr
	TransformAlternation(*Alternation) Expr
	TransformConcat(*Concat) Expr
	TransformAnchor(*Anchor) Expr
	TransformAssertion(*Assertion) Expr
	TransformBackreference(*Backreference) Expr
	TransformSubroutine(*Subroutine) Expr
	TransformConditional(*Conditional) Expr
	TransformBacktrackControl(*BacktrackControl) Expr
	TransformModifier(*Modifier) Expr
	TransformBranchReset(*BranchReset) Expr
	TransformComment(*Comment) Expr
	TransformNewlineSeq(*NewlineSeq) Expr
	TransformEmptyExpr(*EmptyExpr) Expr
}

// Transform applies transformations to the AST rooted at node.
//
// The transformer is applied bottom-up, so children are transformed before
// their parents. This allows parent transformations to operate on already-
// transformed children.
//
// Returns the transformed node, which may be a completely different node
// or nil if the node was removed.
func Transform(node Expr, transformer Transformer) Expr {
	if node == nil {
		return nil
	}

	// First, recursively transform children
	switch n := node.(type) {
	case *Quantifier:
		n.Expr = Transform(n.Expr, transformer)
		return transformer.TransformQuantifier(n)

	case *Group:
		n.Expr = Transform(n.Expr, transformer)
		return transformer.TransformGroup(n)

	case *Alternation:
		for i := range n.Alternatives {
			n.Alternatives[i] = Transform(n.Alternatives[i], transformer)
		}
		return transformer.TransformAlternation(n)

	case *Concat:
		for i := range n.Exprs {
			n.Exprs[i] = Transform(n.Exprs[i], transformer)
		}
		return transformer.TransformConcat(n)

	case *Assertion:
		n.Expr = Transform(n.Expr, transformer)
		return transformer.TransformAssertion(n)

	case *Conditional:
		n.TrueExpr = Transform(n.TrueExpr, transformer)
		if n.FalseExpr != nil {
			n.FalseExpr = Transform(n.FalseExpr, transformer)
		}
		return transformer.TransformConditional(n)

	case *Modifier:
		if n.Expr != nil {
			n.Expr = Transform(n.Expr, transformer)
		}
		return transformer.TransformModifier(n)

	case *BranchReset:
		n.Expr = Transform(n.Expr, transformer)
		return transformer.TransformBranchReset(n)

	case *Literal:
		return transformer.TransformLiteral(n)

	case *Dot:
		return transformer.TransformDot(n)

	case *CharClass:
		return transformer.TransformCharClass(n)

	case *ShorthandClass:
		return transformer.TransformShorthandClass(n)

	case *Anchor:
		return transformer.TransformAnchor(n)

	case *Backreference:
		return transformer.TransformBackreference(n)

	case *Subroutine:
		return transformer.TransformSubroutine(n)

	case *BacktrackControl:
		return transformer.TransformBacktrackControl(n)

	case *Comment:
		return transformer.TransformComment(n)

	case *NewlineSeq:
		return transformer.TransformNewlineSeq(n)

	case *EmptyExpr:
		return transformer.TransformEmptyExpr(n)

	default:
		return node
	}
}

// BaseTransformer provides default implementations that return the node unchanged.
type BaseTransformer struct{}

func (t *BaseTransformer) TransformLiteral(n *Literal) Expr                   { return n }
func (t *BaseTransformer) TransformDot(n *Dot) Expr                           { return n }
func (t *BaseTransformer) TransformCharClass(n *CharClass) Expr               { return n }
func (t *BaseTransformer) TransformShorthandClass(n *ShorthandClass) Expr     { return n }
func (t *BaseTransformer) TransformQuantifier(n *Quantifier) Expr             { return n }
func (t *BaseTransformer) TransformGroup(n *Group) Expr                       { return n }
func (t *BaseTransformer) TransformAlternation(n *Alternation) Expr           { return n }
func (t *BaseTransformer) TransformConcat(n *Concat) Expr                     { return n }
func (t *BaseTransformer) TransformAnchor(n *Anchor) Expr                     { return n }
func (t *BaseTransformer) TransformAssertion(n *Assertion) Expr               { return n }
func (t *BaseTransformer) TransformBackreference(n *Backreference) Expr       { return n }
func (t *BaseTransformer) TransformSubroutine(n *Subroutine) Expr             { return n }
func (t *BaseTransformer) TransformConditional(n *Conditional) Expr           { return n }
func (t *BaseTransformer) TransformBacktrackControl(n *BacktrackControl) Expr { return n }
func (t *BaseTransformer) TransformModifier(n *Modifier) Expr                 { return n }
func (t *BaseTransformer) TransformBranchReset(n *BranchReset) Expr           { return n }
func (t *BaseTransformer) TransformComment(n *Comment) Expr                   { return n }
func (t *BaseTransformer) TransformNewlineSeq(n *NewlineSeq) Expr             { return n }
func (t *BaseTransformer) TransformEmptyExpr(n *EmptyExpr) Expr               { return n }
