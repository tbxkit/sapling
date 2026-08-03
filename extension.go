package sapling

// AddTag registers a custom {% tagname ... %} statement. Built-in tags
// (if/for/block/extends/use/import/from/macro/set/include) are always
// parsed first; a custom tag is only consulted when the tag name doesn't
// match one of those, so registering one never requires a parser or
// executor change.
func (eng *Sapling) AddTag(tp TagParser) { eng.tags[tp.Tag()] = tp }

// TagParser implements a custom {% tagname ... %} statement: it consumes
// the tag's own syntax (via TagContext) right after the tag name token,
// and returns the AST node that represents it. If the tag has a body, the
// returned node should implement ExecutableNode so it knows how to render
// itself; a bodyless tag can also implement ExecutableNode directly.
type TagParser interface {
	// Tag is the bare tag name, e.g. "cache" for {% cache %}...{% endcache %}.
	Tag() string
	Parse(tc *TagContext) (Node, error)
}

// TagContext is the parse-time API available to a TagParser. It wraps the
// engine's internal parser just enough to consume a custom tag's syntax
// and body, without exposing lexer/parser internals.
type TagContext struct{ p *parser }

// Line returns the current token's source line.
func (tc *TagContext) Line() int { return tc.p.cur().line }

// ParseExpression parses one Twig expression (the same grammar used for
// {{ ... }} and every built-in tag's arguments).
func (tc *TagContext) ParseExpression() (Expr, error) { return tc.p.parseExpression() }

// ExpectBlockEnd consumes the tag's closing %} (or -%}).
func (tc *TagContext) ExpectBlockEnd() error { return tc.p.expectBlockEnd() }

// ExpectName consumes and returns an identifier token.
func (tc *TagContext) ExpectName() (string, error) { return tc.p.expectName() }

// ExpectKeyword consumes a specific bare-word token (e.g. "in", "as").
func (tc *TagContext) ExpectKeyword(kw string) error { return tc.p.expectKeyword(kw) }

// IsName reports whether the current token is the bare word val, without
// consuming it.
func (tc *TagContext) IsName(val string) bool { return tc.p.isName(val) }

// IsPunct reports whether the current token is the punctuation val,
// without consuming it.
func (tc *TagContext) IsPunct(val string) bool { return tc.p.isPunct(val) }

// ParseBody parses statements until it hits EOF or a block tag whose name
// is in stopTags, returning the accumulated nodes and (if stopped by a
// tag) that tag's name, with the cursor positioned just after the tag
// name token — the same primitive the built-in if/for use for their
// elseif/else/endif- and else/endfor-style bodies. Call it again with a
// different stopTags set to keep consuming subsequent sections.
func (tc *TagContext) ParseBody(stopTags ...string) (body []Node, stop string, err error) {
	return tc.p.parseNodes(stopTags...)
}

// Errorf builds a TemplateError anchored to the current token's line.
func (tc *TagContext) Errorf(format string, args ...any) error {
	return tc.p.errorf(tc.p.cur().line, format, args...)
}

// ExecutableNode lets a custom tag's own AST node execute itself, so
// registering a tag never requires a change to the engine's built-in
// execution switch. A node type returned by a TagParser should embed
// TagNode (to satisfy Node) and implement Exec.
type ExecutableNode interface {
	Node
	Exec(rc *RenderContext) error
}

// TagNode is an embeddable base for a custom tag's AST node. Node's own
// line-tracking method is unexported (only types in this package could
// otherwise implement it), so a node type defined outside this package
// embeds TagNode, constructed with NewTagNode, to satisfy Node:
//
//	type upperNode struct {
//	    sapling.TagNode
//	    Body []sapling.Node
//	}
type TagNode struct{ line int }

// NewTagNode builds a TagNode anchored to line (typically tc.Line() at
// the point a TagParser starts parsing its tag).
func NewTagNode(line int) TagNode { return TagNode{line: line} }

func (n TagNode) nodeLine() int { return n.line }

// RenderContext is the execution-time API available to an
// ExecutableNode, wrapping the engine's internal execution state just
// enough to write output, evaluate expressions, run a nested body, and
// read/write the current variable scope.
type RenderContext struct{ st *execState }

// Write appends s to the template's output.
func (rc *RenderContext) Write(s string) error {
	_, err := rc.st.out.Write([]byte(s))
	return err
}

// Eval evaluates an expression against the current scope.
func (rc *RenderContext) Eval(e Expr) (any, error) { return rc.st.eval(e) }

// ExecBody executes a sequence of nodes (e.g. a custom tag's parsed
// body) against the current scope and output.
func (rc *RenderContext) ExecBody(nodes []Node) error { return rc.st.execNodes(nodes) }

// Get reads a variable from the current scope chain (local scope, then
// render vars, then engine globals).
func (rc *RenderContext) Get(name string) (any, bool) { return rc.st.scope.get(name) }

// Set writes a variable into the current (innermost) scope level.
func (rc *RenderContext) Set(name string, v any) { rc.st.scope.set(name, v) }
