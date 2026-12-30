package sapling

// Node is a statement-level AST node.
type Node interface {
	nodeLine() int
}

type baseNode struct{ Line int }

func (b baseNode) nodeLine() int { return b.Line }

// textNode is raw, verbatim output.
type textNode struct {
	baseNode
	Text string
}

// printNode outputs the result of evaluating an expression: {{ expr }}.
type printNode struct {
	baseNode
	Expr Expr
}

// ifNode implements if/elseif/else.
type ifNode struct {
	baseNode
	Branches []ifBranch
	Else     []Node
}

type ifBranch struct {
	Cond Expr
	Body []Node
}

// forNode implements {% for key, val in seq %}...{% else %}...{% endfor %}.
type forNode struct {
	baseNode
	KeyName string // may be empty
	ValName string
	Seq     Expr
	Body    []Node
	Else    []Node
}

// setNode implements {% set a, b = expr, expr %}, with as many Values as
// Names, and {% set name %}...{% endset %}, with one name and no Values.
type setNode struct {
	baseNode
	Names  []string
	Values []Expr
	Body   []Node
}

// blockNode implements {% block name %}...{% endblock %}.
type blockNode struct {
	baseNode
	Name string
	Body []Node
}

// extendsNode implements {% extends "parent" %}.
type extendsNode struct {
	baseNode
	Parent Expr
}

// useAlias renames an imported block: {% use "x" with a as b %}.
type useAlias struct {
	From string
	To   string
}

// useNode implements {% use "template" %} (horizontal reuse).
type useNode struct {
	baseNode
	Template Expr
	Aliases  []useAlias
}

// importNode implements {% import "template" as name %}.
type importNode struct {
	baseNode
	Template Expr
	Alias    string
}

// fromImport is a single `name` or `name as alias` in a from-import.
type fromImport struct {
	Name  string
	Alias string
}

// fromNode implements {% from "template" import a, b as c %}.
type fromNode struct {
	baseNode
	Template Expr
	Imports  []fromImport
}

// macroParam is a macro parameter with an optional default value.
type macroParam struct {
	Name    string
	Default Expr // may be nil
}

// macroNode implements {% macro name(params) %}...{% endmacro %}.
type macroNode struct {
	baseNode
	Name   string
	Params []macroParam
	Body   []Node
}

// includeNode implements {% include "template" [with expr] [only] [ignore missing] %}.
type includeNode struct {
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

// literalExpr is a constant: nil, bool, int, float, or string.
type literalExpr struct {
	baseExpr
	Value any
}

// nameExpr references a variable by name.
type nameExpr struct {
	baseExpr
	Name string
}

// getAttrExpr unifies `.` and `[]` access, and optional call arguments for
// method/macro calls: obj.attr, obj[attr], obj.method(args), ui.macro(args).
type getAttrExpr struct {
	baseExpr
	Node      Expr
	Attr      Expr
	Args      []Expr
	IsCall    bool
	NamedArgs map[string]Expr
}

// arrayExpr is a list literal: [1, 2, 3].
type arrayExpr struct {
	baseExpr
	Items []Expr
}

// hashExpr is a map literal: {a: 1, "b": 2}.
type hashExpr struct {
	baseExpr
	Keys   []Expr
	Values []Expr
}

// binaryExpr is a binary operation.
type binaryExpr struct {
	baseExpr
	Op    string
	Left  Expr
	Right Expr
}

// unaryExpr is a unary operation: not, -, +.
type unaryExpr struct {
	baseExpr
	Op   string
	Expr Expr
}

// conditionalExpr is a ternary/elvis: cond ? yes : no, cond ? yes, or
// cond ?: no.
type conditionalExpr struct {
	baseExpr
	Cond Expr
	Yes  Expr // may be nil for elvis (cond ?: no)
	No   Expr // the empty string literal for cond ? yes
}

// filterExpr applies a filter: node|name(args).
type filterExpr struct {
	baseExpr
	Node Expr
	Name string
	Args []Expr
}

// testExpr applies a test: node is [not] name(args).
type testExpr struct {
	baseExpr
	Node    Expr
	Name    string
	Args    []Expr
	Negated bool
}

// funcCallExpr is a bare function call: range(1, 10).
type funcCallExpr struct {
	baseExpr
	Name string
	Args []Expr
}

// parentCallExpr implements parent() inside a block.
type parentCallExpr struct {
	baseExpr
}
