package sapling

import (
	"fmt"
	"strconv"
)

// compiledTemplate is the parsed form of a single template source file,
// before inheritance resolution.
type compiledTemplate struct {
	Name    string
	Extends Expr
	Uses    []*useNode
	Blocks  map[string]*blockNode
	Macros  map[string]*macroNode
	Body    []Node
}

// compile lexes and parses template source into a compiledTemplate. eng
// supplies any custom tags registered via AddTag; built-in tags parse
// without needing it.
func compile(eng *Sapling, name, src string) (*compiledTemplate, error) {
	toks, err := lex(name, src)
	if err != nil {
		return nil, err
	}
	p := &parser{eng: eng, name: name, toks: toks}
	body, stop, err := p.parseNodes()
	if err != nil {
		return nil, err
	}
	if stop != "" {
		return nil, p.errorf(p.cur().line, "unexpected tag %q", stop)
	}

	ct := &compiledTemplate{
		Name:   name,
		Blocks: map[string]*blockNode{},
		Macros: map[string]*macroNode{},
		Body:   body,
	}
	for _, n := range body {
		switch t := n.(type) {
		case *extendsNode:
			if ct.Extends != nil {
				return nil, p.errorf(t.Line, "a template can only extend one parent")
			}
			ct.Extends = t.Parent
		case *useNode:
			ct.Uses = append(ct.Uses, t)
		}
	}
	collectDefs(body, ct.Blocks, ct.Macros)
	return ct, nil
}

func collectDefs(nodes []Node, blocks map[string]*blockNode, macros map[string]*macroNode) {
	for _, n := range nodes {
		switch t := n.(type) {
		case *blockNode:
			blocks[t.Name] = t
			collectDefs(t.Body, blocks, macros)
		case *macroNode:
			macros[t.Name] = t
		case *ifNode:
			for _, b := range t.Branches {
				collectDefs(b.Body, blocks, macros)
			}
			collectDefs(t.Else, blocks, macros)
		case *forNode:
			collectDefs(t.Body, blocks, macros)
			collectDefs(t.Else, blocks, macros)
		case *setNode:
			collectDefs(t.Body, blocks, macros)
		}
	}
}

type parser struct {
	eng  *Sapling
	name string
	toks []token
	pos  int
}

func (p *parser) cur() token {
	if p.pos >= len(p.toks) {
		return token{kind: tokEOF}
	}
	return p.toks[p.pos]
}

func (p *parser) advance() token {
	t := p.cur()
	if p.pos < len(p.toks) {
		p.pos++
	}
	return t
}

func (p *parser) errorf(line int, format string, args ...any) error {
	return &TemplateError{Template: p.name, Line: line, Msg: fmt.Sprintf(format, args...)}
}

func (p *parser) expectKind(kind tokenKind, what string) (token, error) {
	if p.cur().kind != kind {
		return token{}, p.errorf(p.cur().line, "expected %s, got %q", what, p.cur().val)
	}
	return p.advance(), nil
}

func (p *parser) expectName() (string, error) {
	t, err := p.expectKind(tokName, "identifier")
	if err != nil {
		return "", err
	}
	return t.val, nil
}

func (p *parser) expectKeyword(kw string) error {
	if p.cur().kind != tokName || p.cur().val != kw {
		return p.errorf(p.cur().line, "expected %q, got %q", kw, p.cur().val)
	}
	p.advance()
	return nil
}

func (p *parser) expectPunct(val string) error {
	if p.cur().kind != tokPunctuation || p.cur().val != val {
		return p.errorf(p.cur().line, "expected %q, got %q", val, p.cur().val)
	}
	p.advance()
	return nil
}

func (p *parser) expectBlockEnd() error {
	if p.cur().kind != tokBlockEnd {
		return p.errorf(p.cur().line, "expected %%}, got %q", p.cur().val)
	}
	p.advance()
	return nil
}

func (p *parser) isName(val string) bool {
	return p.cur().kind == tokName && p.cur().val == val
}

func (p *parser) isPunct(val string) bool {
	return p.cur().kind == tokPunctuation && p.cur().val == val
}

func (p *parser) isOp(val string) bool {
	return p.cur().kind == tokOperator && p.cur().val == val
}

// parseNodes parses statements until it hits EOF or a block tag whose name
// is in stopTags. It returns the accumulated nodes and, if stopped by a
// tag, that tag's name (with the cursor positioned just after the tag
// name token). If stopTags is empty, EOF is the only valid terminator.
func (p *parser) parseNodes(stopTags ...string) ([]Node, string, error) {
	var nodes []Node
	for {
		t := p.cur()
		switch t.kind {
		case tokEOF:
			if len(stopTags) > 0 {
				return nil, "", p.errorf(t.line, "unexpected end of template, expected one of %v", stopTags)
			}
			return nodes, "", nil
		case tokText:
			p.advance()
			nodes = append(nodes, &textNode{baseNode{t.line}, t.val})
		case tokVarStart:
			p.advance()
			expr, err := p.parseExpression()
			if err != nil {
				return nil, "", err
			}
			if err := func() error {
				if p.cur().kind != tokVarEnd {
					return p.errorf(p.cur().line, "expected }}, got %q", p.cur().val)
				}
				p.advance()
				return nil
			}(); err != nil {
				return nil, "", err
			}
			nodes = append(nodes, &printNode{baseNode{t.line}, expr})
		case tokBlockStart:
			p.advance()
			tagTok, err := p.expectKind(tokName, "tag name")
			if err != nil {
				return nil, "", err
			}
			for _, s := range stopTags {
				if s == tagTok.val {
					return nodes, tagTok.val, nil
				}
			}
			node, err := p.parseTag(tagTok)
			if err != nil {
				return nil, "", err
			}
			nodes = append(nodes, node)
		default:
			return nil, "", p.errorf(t.line, "unexpected token %q", t.val)
		}
	}
}

func (p *parser) parseTag(tagTok token) (Node, error) {
	line := tagTok.line
	switch tagTok.val {
	case "if":
		return p.parseIf(line)
	case "for":
		return p.parseFor(line)
	case "block":
		return p.parseBlock(line)
	case "extends":
		return p.parseExtends(line)
	case "use":
		return p.parseUse(line)
	case "import":
		return p.parseImport(line)
	case "from":
		return p.parseFrom(line)
	case "macro":
		return p.parseMacro(line)
	case "set":
		return p.parseSet(line)
	case "include":
		return p.parseInclude(line)
	default:
		if p.eng != nil {
			if tp, ok := p.eng.tags[tagTok.val]; ok {
				return tp.Parse(&TagContext{p: p})
			}
		}
		return nil, p.errorf(line, "unknown tag %q", tagTok.val)
	}
}

func (p *parser) parseIf(line int) (Node, error) {
	cond, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	if err := p.expectBlockEnd(); err != nil {
		return nil, err
	}
	body, stop, err := p.parseNodes("elseif", "else", "endif")
	if err != nil {
		return nil, err
	}
	n := &ifNode{baseNode: baseNode{line}, Branches: []ifBranch{{Cond: cond, Body: body}}}
	for stop == "elseif" {
		c, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		if err := p.expectBlockEnd(); err != nil {
			return nil, err
		}
		b, s2, err := p.parseNodes("elseif", "else", "endif")
		if err != nil {
			return nil, err
		}
		n.Branches = append(n.Branches, ifBranch{Cond: c, Body: b})
		stop = s2
	}
	if stop == "else" {
		if err := p.expectBlockEnd(); err != nil {
			return nil, err
		}
		b, s3, err := p.parseNodes("endif")
		if err != nil {
			return nil, err
		}
		n.Else = b
		stop = s3
	}
	if err := p.expectBlockEnd(); err != nil {
		return nil, err
	}
	return n, nil
}

func (p *parser) parseFor(line int) (Node, error) {
	first, err := p.expectName()
	if err != nil {
		return nil, err
	}
	keyName, valName := "", first
	if p.isPunct(",") {
		p.advance()
		valName, err = p.expectName()
		if err != nil {
			return nil, err
		}
		keyName = first
	}
	if err := p.expectKeyword("in"); err != nil {
		return nil, err
	}
	seq, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	if err := p.expectBlockEnd(); err != nil {
		return nil, err
	}
	body, stop, err := p.parseNodes("else", "endfor")
	if err != nil {
		return nil, err
	}
	n := &forNode{baseNode: baseNode{line}, KeyName: keyName, ValName: valName, Seq: seq, Body: body}
	if stop == "else" {
		if err := p.expectBlockEnd(); err != nil {
			return nil, err
		}
		elseBody, s2, err := p.parseNodes("endfor")
		if err != nil {
			return nil, err
		}
		n.Else = elseBody
		stop = s2
	}
	_ = stop
	if err := p.expectBlockEnd(); err != nil {
		return nil, err
	}
	return n, nil
}

func (p *parser) parseBlock(line int) (Node, error) {
	name, err := p.expectName()
	if err != nil {
		return nil, err
	}
	if err := p.expectBlockEnd(); err != nil {
		return nil, err
	}
	body, _, err := p.parseNodes("endblock")
	if err != nil {
		return nil, err
	}
	if p.cur().kind == tokName {
		p.advance() // optional repeated block name
	}
	if err := p.expectBlockEnd(); err != nil {
		return nil, err
	}
	return &blockNode{baseNode: baseNode{line}, Name: name, Body: body}, nil
}

func (p *parser) parseExtends(line int) (Node, error) {
	parent, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	if err := p.expectBlockEnd(); err != nil {
		return nil, err
	}
	return &extendsNode{baseNode: baseNode{line}, Parent: parent}, nil
}

func (p *parser) parseUse(line int) (Node, error) {
	tmpl, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	n := &useNode{baseNode: baseNode{line}, Template: tmpl}
	if p.isName("with") {
		p.advance()
		for {
			from, err := p.expectName()
			if err != nil {
				return nil, err
			}
			if err := p.expectKeyword("as"); err != nil {
				return nil, err
			}
			to, err := p.expectName()
			if err != nil {
				return nil, err
			}
			n.Aliases = append(n.Aliases, useAlias{From: from, To: to})
			if p.isPunct(",") {
				p.advance()
				continue
			}
			break
		}
	}
	if err := p.expectBlockEnd(); err != nil {
		return nil, err
	}
	return n, nil
}

func (p *parser) parseImport(line int) (Node, error) {
	tmpl, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	if err := p.expectKeyword("as"); err != nil {
		return nil, err
	}
	alias, err := p.expectName()
	if err != nil {
		return nil, err
	}
	if err := p.expectBlockEnd(); err != nil {
		return nil, err
	}
	return &importNode{baseNode: baseNode{line}, Template: tmpl, Alias: alias}, nil
}

func (p *parser) parseFrom(line int) (Node, error) {
	tmpl, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	if err := p.expectKeyword("import"); err != nil {
		return nil, err
	}
	n := &fromNode{baseNode: baseNode{line}, Template: tmpl}
	for {
		name, err := p.expectName()
		if err != nil {
			return nil, err
		}
		alias := name
		if p.isName("as") {
			p.advance()
			alias, err = p.expectName()
			if err != nil {
				return nil, err
			}
		}
		n.Imports = append(n.Imports, fromImport{Name: name, Alias: alias})
		if p.isPunct(",") {
			p.advance()
			continue
		}
		break
	}
	if err := p.expectBlockEnd(); err != nil {
		return nil, err
	}
	return n, nil
}

func (p *parser) parseMacro(line int) (Node, error) {
	name, err := p.expectName()
	if err != nil {
		return nil, err
	}
	if err := p.expectPunct("("); err != nil {
		return nil, err
	}
	var params []macroParam
	for !p.isPunct(")") {
		pname, err := p.expectName()
		if err != nil {
			return nil, err
		}
		var def Expr
		if p.isOp("=") {
			p.advance()
			def, err = p.parseExpression()
			if err != nil {
				return nil, err
			}
		}
		params = append(params, macroParam{Name: pname, Default: def})
		if p.isPunct(",") {
			p.advance()
			continue
		}
		break
	}
	if err := p.expectPunct(")"); err != nil {
		return nil, err
	}
	if err := p.expectBlockEnd(); err != nil {
		return nil, err
	}
	body, _, err := p.parseNodes("endmacro")
	if err != nil {
		return nil, err
	}
	if p.cur().kind == tokName {
		p.advance()
	}
	if err := p.expectBlockEnd(); err != nil {
		return nil, err
	}
	return &macroNode{baseNode: baseNode{line}, Name: name, Params: params, Body: body}, nil
}

func (p *parser) parseSet(line int) (Node, error) {
	n := &setNode{baseNode: baseNode{line}}
	for {
		name, err := p.expectName()
		if err != nil {
			return nil, err
		}
		n.Names = append(n.Names, name)
		if !p.isPunct(",") {
			break
		}
		p.advance()
	}

	if p.cur().kind == tokBlockEnd {
		if len(n.Names) > 1 {
			return nil, p.errorf(line, "a set block can only assign one variable, got %d", len(n.Names))
		}
		p.advance()
		body, _, err := p.parseNodes("endset")
		if err != nil {
			return nil, err
		}
		n.Body = body
		if err := p.expectBlockEnd(); err != nil {
			return nil, err
		}
		return n, nil
	}

	if !p.isOp("=") {
		return nil, p.errorf(p.cur().line, "expected '=', got %q", p.cur().val)
	}
	p.advance()
	for {
		val, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		n.Values = append(n.Values, val)
		if !p.isPunct(",") {
			break
		}
		p.advance()
	}
	if len(n.Names) != len(n.Values) {
		return nil, p.errorf(line, "set has %d variable(s) but %d value(s)", len(n.Names), len(n.Values))
	}
	if err := p.expectBlockEnd(); err != nil {
		return nil, err
	}
	return n, nil
}

func (p *parser) parseInclude(line int) (Node, error) {
	tmpl, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	n := &includeNode{baseNode: baseNode{line}, Template: tmpl}
	for {
		switch {
		case p.isName("with"):
			p.advance()
			w, err := p.parseExpression()
			if err != nil {
				return nil, err
			}
			n.With = w
		case p.isName("ignore"):
			p.advance()
			if err := p.expectKeyword("missing"); err != nil {
				return nil, err
			}
			n.IgnoreMissing = true
		case p.isName("only"):
			p.advance()
			n.Only = true
		default:
			if err := p.expectBlockEnd(); err != nil {
				return nil, err
			}
			return n, nil
		}
	}
}

// --- expressions ---

func (p *parser) parseExpression() (Expr, error) {
	return p.parseConditional()
}

func (p *parser) parseConditional() (Expr, error) {
	cond, err := p.parseNullCoalesce()
	if err != nil {
		return nil, err
	}
	if p.isOp("?:") {
		line := p.cur().line
		p.advance()
		no, err := p.parseConditional()
		if err != nil {
			return nil, err
		}
		return &conditionalExpr{baseExpr{line}, cond, nil, no}, nil
	}
	if p.isOp("?") {
		line := p.cur().line
		p.advance()
		// support Twig's `cond ? : else` (empty "yes" branch same as elvis)
		if p.isPunct(":") {
			p.advance()
			no, err := p.parseConditional()
			if err != nil {
				return nil, err
			}
			return &conditionalExpr{baseExpr{line}, cond, nil, no}, nil
		}
		yes, err := p.parseConditional()
		if err != nil {
			return nil, err
		}
		// support Twig's `cond ? yes` (omitted "no" branch is an empty string)
		if !p.isPunct(":") {
			return &conditionalExpr{baseExpr{line}, cond, yes, &literalExpr{baseExpr{line}, ""}}, nil
		}
		p.advance()
		no, err := p.parseConditional()
		if err != nil {
			return nil, err
		}
		return &conditionalExpr{baseExpr{line}, cond, yes, no}, nil
	}
	return cond, nil
}

func (p *parser) parseNullCoalesce() (Expr, error) {
	left, err := p.parseOr()
	if err != nil {
		return nil, err
	}
	for p.isOp("??") {
		line := p.cur().line
		p.advance()
		right, err := p.parseOr()
		if err != nil {
			return nil, err
		}
		left = &binaryExpr{baseExpr{line}, "??", left, right}
	}
	return left, nil
}

func (p *parser) parseOr() (Expr, error) {
	left, err := p.parseAnd()
	if err != nil {
		return nil, err
	}
	for p.isName("or") {
		line := p.cur().line
		p.advance()
		right, err := p.parseAnd()
		if err != nil {
			return nil, err
		}
		left = &binaryExpr{baseExpr{line}, "or", left, right}
	}
	return left, nil
}

func (p *parser) parseAnd() (Expr, error) {
	left, err := p.parseNot()
	if err != nil {
		return nil, err
	}
	for p.isName("and") {
		line := p.cur().line
		p.advance()
		right, err := p.parseNot()
		if err != nil {
			return nil, err
		}
		left = &binaryExpr{baseExpr{line}, "and", left, right}
	}
	return left, nil
}

func (p *parser) parseNot() (Expr, error) {
	if p.isName("not") {
		line := p.cur().line
		p.advance()
		e, err := p.parseNot()
		if err != nil {
			return nil, err
		}
		return &unaryExpr{baseExpr{line}, "not", e}, nil
	}
	return p.parseComparison()
}

var comparisonOps = map[string]bool{"==": true, "!=": true, "<": true, ">": true, "<=": true, ">=": true}

func (p *parser) parseComparison() (Expr, error) {
	left, err := p.parseRange()
	if err != nil {
		return nil, err
	}
	for {
		line := p.cur().line
		if p.cur().kind == tokOperator && comparisonOps[p.cur().val] {
			op := p.advance().val
			right, err := p.parseRange()
			if err != nil {
				return nil, err
			}
			left = &binaryExpr{baseExpr{line}, op, left, right}
			continue
		}
		if p.isName("not") {
			save := p.pos
			p.advance()
			if p.isName("in") {
				p.advance()
				right, err := p.parseRange()
				if err != nil {
					return nil, err
				}
				left = &binaryExpr{baseExpr{line}, "not in", left, right}
				continue
			}
			p.pos = save
		}
		if p.isName("in") {
			p.advance()
			right, err := p.parseRange()
			if err != nil {
				return nil, err
			}
			left = &binaryExpr{baseExpr{line}, "in", left, right}
			continue
		}
		if p.isName("is") {
			left, err = p.parseIs(left)
			if err != nil {
				return nil, err
			}
			continue
		}
		break
	}
	return left, nil
}

func (p *parser) parseIs(node Expr) (Expr, error) {
	line := p.cur().line
	p.advance() // "is"
	negated := false
	if p.isName("not") {
		negated = true
		p.advance()
	}
	name, err := p.expectName()
	if err != nil {
		return nil, err
	}
	var args []Expr
	if p.isPunct("(") {
		args, _, err = p.parseArgs(false)
		if err != nil {
			return nil, err
		}
	}
	return &testExpr{baseExpr{line}, node, name, args, negated}, nil
}

func (p *parser) parseRange() (Expr, error) {
	left, err := p.parseConcat()
	if err != nil {
		return nil, err
	}
	if p.isOp("..") {
		line := p.cur().line
		p.advance()
		right, err := p.parseConcat()
		if err != nil {
			return nil, err
		}
		return &binaryExpr{baseExpr{line}, "..", left, right}, nil
	}
	return left, nil
}

func (p *parser) parseConcat() (Expr, error) {
	left, err := p.parseAdditive()
	if err != nil {
		return nil, err
	}
	for p.isOp("~") {
		line := p.cur().line
		p.advance()
		right, err := p.parseAdditive()
		if err != nil {
			return nil, err
		}
		left = &binaryExpr{baseExpr{line}, "~", left, right}
	}
	return left, nil
}

func (p *parser) parseAdditive() (Expr, error) {
	left, err := p.parseMultiplicative()
	if err != nil {
		return nil, err
	}
	for p.isOp("+") || p.isOp("-") {
		line := p.cur().line
		op := p.advance().val
		right, err := p.parseMultiplicative()
		if err != nil {
			return nil, err
		}
		left = &binaryExpr{baseExpr{line}, op, left, right}
	}
	return left, nil
}

func (p *parser) parseMultiplicative() (Expr, error) {
	left, err := p.parseUnary()
	if err != nil {
		return nil, err
	}
	for p.isOp("*") || p.isOp("/") || p.isOp("//") || p.isOp("%") {
		line := p.cur().line
		op := p.advance().val
		right, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		left = &binaryExpr{baseExpr{line}, op, left, right}
	}
	return left, nil
}

func (p *parser) parseUnary() (Expr, error) {
	if p.isOp("-") || p.isOp("+") {
		line := p.cur().line
		op := p.advance().val
		e, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		return &unaryExpr{baseExpr{line}, op, e}, nil
	}
	return p.parsePower()
}

func (p *parser) parsePower() (Expr, error) {
	left, err := p.parsePostfix()
	if err != nil {
		return nil, err
	}
	if p.isOp("**") {
		line := p.cur().line
		p.advance()
		// The right operand goes through parseUnary, not parsePower
		// directly, so a signed exponent (2 ** -1) parses: parseUnary
		// consumes a leading -/+ if present, and falls through to
		// parsePower otherwise — which is what keeps ** right-associative
		// (2 ** 3 ** 2 == 2 ** (3 ** 2)) for the common unsigned case.
		right, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		return &binaryExpr{baseExpr{line}, "**", left, right}, nil
	}
	return left, nil
}

func (p *parser) parsePostfix() (Expr, error) {
	node, err := p.parsePrimary()
	if err != nil {
		return nil, err
	}
	for {
		switch {
		case p.isPunct("."):
			line := p.cur().line
			p.advance()
			attrName, err := p.expectName()
			if err != nil {
				return nil, err
			}
			ga := &getAttrExpr{baseExpr: baseExpr{line}, Node: node, Attr: &literalExpr{baseExpr{line}, attrName}}
			if p.isPunct("(") {
				args, named, err := p.parseArgs(true)
				if err != nil {
					return nil, err
				}
				ga.Args = args
				ga.NamedArgs = named
				ga.IsCall = true
			}
			node = ga
		case p.isPunct("["):
			n, err := p.parseIndexOrSlice(node)
			if err != nil {
				return nil, err
			}
			node = n
		case p.isPunct("|"):
			line := p.cur().line
			p.advance()
			name, err := p.expectName()
			if err != nil {
				return nil, err
			}
			var args []Expr
			if p.isPunct("(") {
				args, _, err = p.parseArgs(false)
				if err != nil {
					return nil, err
				}
			}
			node = &filterExpr{baseExpr{line}, node, name, args}
		default:
			return node, nil
		}
	}
}

// parseIndexOrSlice parses the bracketed suffix that follows node: either a
// plain index (`node[expr]`, unchanged behavior) or Twig slice syntax
// (`node[start:length]`, `node[:length]`, `node[start:]`, `node[:]`). Slice
// syntax is desugared into the existing `slice` filter (equivalent to
// `node|slice(start, length)`) rather than a new AST/eval path, so runtime
// behavior — including the string-vs-sequence handling — is exactly what
// filterExpr("slice") already does. The second slice operand is a length,
// matching Twig's own `[start:length]` notation (e.g. `name[:20]` keeps the
// first 20 elements), not an end index.
func (p *parser) parseIndexOrSlice(node Expr) (Expr, error) {
	line := p.cur().line
	p.advance() // '['

	var start Expr
	if !p.isPunct(":") {
		var err error
		start, err = p.parseExpression()
		if err != nil {
			return nil, err
		}
	}

	if p.isPunct(":") {
		p.advance()
		if start == nil {
			start = &literalExpr{baseExpr{line}, int64(0)}
		}
		args := []Expr{start}
		if !p.isPunct("]") {
			length, err := p.parseExpression()
			if err != nil {
				return nil, err
			}
			args = append(args, length)
		}
		if err := p.expectPunct("]"); err != nil {
			return nil, err
		}
		return &filterExpr{baseExpr{line}, node, "slice", args}, nil
	}

	if start == nil {
		return nil, p.errorf(line, "expected expression or ':' after '['")
	}
	if err := p.expectPunct("]"); err != nil {
		return nil, err
	}
	return &getAttrExpr{baseExpr: baseExpr{line}, Node: node, Attr: start}, nil
}

// parseArgs parses a parenthesized, comma-separated argument list. When
// allowNamed is true, `name: expr` arguments are collected separately.
func (p *parser) parseArgs(allowNamed bool) ([]Expr, map[string]Expr, error) {
	if err := p.expectPunct("("); err != nil {
		return nil, nil, err
	}
	var positional []Expr
	var named map[string]Expr
	for !p.isPunct(")") {
		if allowNamed && p.cur().kind == tokName && p.pos+1 < len(p.toks) && p.toks[p.pos+1].kind == tokPunctuation && p.toks[p.pos+1].val == ":" {
			name := p.advance().val
			p.advance() // ':'
			v, err := p.parseExpression()
			if err != nil {
				return nil, nil, err
			}
			if named == nil {
				named = map[string]Expr{}
			}
			named[name] = v
		} else {
			v, err := p.parseExpression()
			if err != nil {
				return nil, nil, err
			}
			positional = append(positional, v)
		}
		if p.isPunct(",") {
			p.advance()
			continue
		}
		break
	}
	if err := p.expectPunct(")"); err != nil {
		return nil, nil, err
	}
	return positional, named, nil
}

func (p *parser) parsePrimary() (Expr, error) {
	t := p.cur()
	switch t.kind {
	case tokNumber:
		p.advance()
		if containsByte(t.val, '.') {
			f, err := strconv.ParseFloat(t.val, 64)
			if err != nil {
				return nil, p.errorf(t.line, "invalid number %q", t.val)
			}
			return &literalExpr{baseExpr{t.line}, f}, nil
		}
		i, err := strconv.ParseInt(t.val, 10, 64)
		if err != nil {
			return nil, p.errorf(t.line, "invalid number %q", t.val)
		}
		return &literalExpr{baseExpr{t.line}, i}, nil
	case tokString:
		p.advance()
		return &literalExpr{baseExpr{t.line}, t.val}, nil
	case tokName:
		switch t.val {
		case "true", "True":
			p.advance()
			return &literalExpr{baseExpr{t.line}, true}, nil
		case "false", "False":
			p.advance()
			return &literalExpr{baseExpr{t.line}, false}, nil
		case "null", "none", "None", "Null":
			p.advance()
			return &literalExpr{baseExpr{t.line}, nil}, nil
		}
		p.advance()
		if t.val == "parent" && p.isPunct("(") {
			p.advance()
			if err := p.expectPunct(")"); err != nil {
				return nil, err
			}
			return &parentCallExpr{baseExpr{t.line}}, nil
		}
		if p.isPunct("(") {
			args, _, err := p.parseArgs(false)
			if err != nil {
				return nil, err
			}
			return &funcCallExpr{baseExpr{t.line}, t.val, args}, nil
		}
		return &nameExpr{baseExpr{t.line}, t.val}, nil
	case tokPunctuation:
		switch t.val {
		case "(":
			p.advance()
			e, err := p.parseExpression()
			if err != nil {
				return nil, err
			}
			if err := p.expectPunct(")"); err != nil {
				return nil, err
			}
			return e, nil
		case "[":
			return p.parseArrayLiteral()
		case "{":
			return p.parseHashLiteral()
		}
	}
	return nil, p.errorf(t.line, "unexpected token %q", t.val)
}

func (p *parser) parseArrayLiteral() (Expr, error) {
	line := p.cur().line
	p.advance() // [
	var items []Expr
	for !p.isPunct("]") {
		v, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		items = append(items, v)
		if p.isPunct(",") {
			p.advance()
			continue
		}
		break
	}
	if err := p.expectPunct("]"); err != nil {
		return nil, err
	}
	return &arrayExpr{baseExpr{line}, items}, nil
}

func (p *parser) parseHashLiteral() (Expr, error) {
	line := p.cur().line
	p.advance() // {
	h := &hashExpr{baseExpr: baseExpr{line}}
	for !p.isPunct("}") {
		var key Expr
		if p.cur().kind == tokName {
			kt := p.advance()
			key = &literalExpr{baseExpr{kt.line}, kt.val}
		} else if p.cur().kind == tokString {
			kt := p.advance()
			key = &literalExpr{baseExpr{kt.line}, kt.val}
		} else {
			k, err := p.parseExpression()
			if err != nil {
				return nil, err
			}
			key = k
		}
		if !p.isPunct(":") {
			return nil, p.errorf(p.cur().line, "expected ':' in hash literal, got %q", p.cur().val)
		}
		p.advance()
		v, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		h.Keys = append(h.Keys, key)
		h.Values = append(h.Values, v)
		if p.isPunct(",") {
			p.advance()
			continue
		}
		break
	}
	if err := p.expectPunct("}"); err != nil {
		return nil, err
	}
	return h, nil
}

func containsByte(s string, b byte) bool {
	for i := 0; i < len(s); i++ {
		if s[i] == b {
			return true
		}
	}
	return false
}
