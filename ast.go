package sapling

// Node is a statement-level AST node.
type Node interface {
	nodeLine() int
}

type baseNode struct{ Line int }

func (b baseNode) nodeLine() int { return b.Line }

// TextNode is raw, verbatim output.
type TextNode struct {
	baseNode
	Text string
}

// PrintNode outputs the result of evaluating an expression: {{ expr }}.
type PrintNode struct {
	baseNode
	Expr Expr
}

// IfNode implements if/elseif/else.
type IfNode struct {
	baseNode
	Branches []IfBranch
	Else     []Node
}

type IfBranch struct {
	Cond Expr
	Body []Node
}

// ForNode implements {% for key, val in seq %}...{% else %}...{% endfor %}.
type ForNode struct {
	baseNode
	KeyName string // may be empty
	ValName string
	Seq     Expr
	Body    []Node
	Else    []Node
}

// SetNode implements {% set name = expr %}.
type SetNode struct {
	baseNode
	Name string
	Expr Expr
}

// BlockNode implements {% block name %}...{% endblock %}.
type BlockNode struct {
	baseNode
	Name string
	Body []Node
}

// ExtendsNode implements {% extends "parent" %}.
type ExtendsNode struct {
	baseNode
	Parent Expr
}

// UseAlias renames an imported block: {% use "x" with a as b %}.
type UseAlias struct {
	From string
	To   string
}

// UseNode implements {% use "template" %} (horizontal reuse).
type UseNode struct {
	baseNode
	Template Expr
	Aliases  []UseAlias
}

// ImportNode implements {% import "template" as name %}.
type ImportNode struct {
	baseNode
	Template Expr
	Alias    string
}

// FromImport is a single `name` or `name as alias` in a from-import.
type FromImport struct {
	Name  string
	Alias string
}

// FromNode implements {% from "template" import a, b as c %}.
type FromNode struct {
	baseNode
	Template Expr
	Imports  []FromImport
}

// MacroParam is a macro parameter with an optional default value.
type MacroParam struct {
	Name    string
	Default Expr // may be nil
}

// MacroNode implements {% macro name(params) %}...{% endmacro %}.
type MacroNode struct {
	baseNode
	Name   string
	Params []MacroParam
	Body   []Node
}

// IncludeNode implements {% include "template" [with expr] [only] [ignore missing] %}.
type IncludeNode struct {
	baseNode
	Template      Expr
	With          Expr // may be nil; a hash/map expression
	Only          bool
	IgnoreMissing bool
}

// Expr is an expression-level AST node.
type Expr interface {
	exprLine() int
}

type baseExpr struct{ Line int }

func (b baseExpr) exprLine() int { return b.Line }

// LiteralExpr is a constant: nil, bool, int, float, or string.
type LiteralExpr struct {
	baseExpr
	Value any
}

// NameExpr references a variable by name.
type NameExpr struct {
	baseExpr
	Name string
}

// GetAttrExpr unifies `.` and `[]` access, and optional call arguments for
// method/macro calls: obj.attr, obj[attr], obj.method(args), ui.macro(args).
type GetAttrExpr struct {
	baseExpr
	Node      Expr
	Attr      Expr
	Args      []Expr
	IsCall    bool
	NamedArgs map[string]Expr
}

// ArrayExpr is a list literal: [1, 2, 3].
type ArrayExpr struct {
	baseExpr
	Items []Expr
}

// HashExpr is a map literal: {a: 1, "b": 2}.
type HashExpr struct {
	baseExpr
	Keys   []Expr
	Values []Expr
}

// BinaryExpr is a binary operation.
type BinaryExpr struct {
	baseExpr
	Op    string
	Left  Expr
	Right Expr
}

// UnaryExpr is a unary operation: not, -, +.
type UnaryExpr struct {
	baseExpr
	Op   string
	Expr Expr
}

// ConditionalExpr is a ternary/elvis: cond ? yes : no, or cond ?: no.
type ConditionalExpr struct {
	baseExpr
	Cond Expr
	Yes  Expr // may be nil for elvis (cond ?: no)
	No   Expr
}

// FilterExpr applies a filter: node|name(args).
type FilterExpr struct {
	baseExpr
	Node Expr
	Name string
	Args []Expr
}

// TestExpr applies a test: node is [not] name(args).
type TestExpr struct {
	baseExpr
	Node    Expr
	Name    string
	Args    []Expr
	Negated bool
}

// FuncCallExpr is a bare function call: range(1, 10).
type FuncCallExpr struct {
	baseExpr
	Name string
	Args []Expr
}

// ParentCallExpr implements parent() inside a block.
type ParentCallExpr struct {
	baseExpr
}
