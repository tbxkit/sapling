package sapling

import (
	"errors"
	"html"
	"io"
	"strings"
)

// renderNamed resolves name's inheritance chain and renders it to out.
// The scope chain has, outermost first: engine globals (AddGlobal), then
// vars (this call's render-specific variables), then the local scope
// (set/import/from, block/loop bodies). A name defined at an
// inner level always shadows the same name at an outer one — see the
// package doc for the full priority rule. It is the shared entrypoint
// used by both Sapling.Render and {% include %}.
func (eng *Sapling) renderNamed(name string, vars map[string]any, out io.Writer) error {
	globals := newScope(nil)
	for k, v := range eng.globals {
		globals.set(k, v)
	}
	renderScope := newScope(globals)
	for k, v := range vars {
		renderScope.set(k, v)
	}
	plan, err := eng.buildRenderPlan(name, renderScope)
	if err != nil {
		return err
	}
	root := plan.chain[0]
	st := &execState{eng: eng, out: out, scope: plan.context, plan: plan, autoescape: eng.autoescape}
	return root.execTopLevel(st, root.tmpl.Body)
}

func (st *execState) execNodes(nodes []Node) error {
	for _, n := range nodes {
		if err := st.execNode(n); err != nil {
			return err
		}
	}
	return nil
}

func (st *execState) execNode(n Node) error {
	switch t := n.(type) {
	case *textNode:
		_, err := io.WriteString(st.out, t.Text)
		return err

	case *printNode:
		v, err := st.eval(t.Expr)
		if err != nil {
			return err
		}
		_, err = io.WriteString(st.out, st.display(v))
		return err

	case *ifNode:
		for _, br := range t.Branches {
			v, err := st.eval(br.Cond)
			if err != nil {
				return err
			}
			if isTruthy(v) {
				return st.execNodes(br.Body)
			}
		}
		if t.Else != nil {
			return st.execNodes(t.Else)
		}
		return nil

	case *forNode:
		return st.execFor(t)

	case *setNode:
		if len(t.Values) == 0 {
			// The body's own {{ }} output is escaped as it is captured, so
			// the result is safe to print, as Twig treats it.
			var buf strings.Builder
			if err := st.withOut(&buf).execNodes(t.Body); err != nil {
				return err
			}
			st.scope.set(t.Names[0], safeHTML(buf.String()))
			return nil
		}
		// Evaluated before any is assigned, so {% set a, b = b, a %} swaps.
		values := make([]any, len(t.Values))
		for i, e := range t.Values {
			v, err := st.eval(e)
			if err != nil {
				return err
			}
			values[i] = v
		}
		for i, name := range t.Names {
			st.scope.set(name, values[i])
		}
		return nil

	case *blockNode:
		return st.execBlock(t)

	case *extendsNode, *useNode, *macroNode:
		return nil // handled structurally by buildRenderPlan / compile

	case *importNode:
		return st.execImport(t)

	case *fromNode:
		return st.execFrom(t)

	case *includeNode:
		return st.execInclude(t)

	default:
		if en, ok := n.(ExecutableNode); ok {
			return en.Exec(&RenderContext{st: st})
		}
		return &TemplateError{Msg: "unsupported node type in exec"}
	}
}

// display renders v the way {{ }} does: safeHTML (from |raw or
// |escape/|e) is written verbatim, since it's already known-safe; every
// other value is HTML-escaped when the engine's autoescape is on, and
// passed through as plain text otherwise.
func (st *execState) display(v any) string {
	if sh, ok := v.(safeHTML); ok {
		return string(sh)
	}
	s := toDisplayString(v)
	if st.autoescape {
		return html.EscapeString(s)
	}
	return s
}

func (st *execState) execBlock(t *blockNode) error {
	var defs []blockDef
	if st.plan != nil {
		defs = st.plan.blockDefs[t.Name]
	}
	if len(defs) == 0 {
		return st.execNodes(t.Body)
	}
	top := defs[0]
	childScope := top.level.blockScope(st.scope)
	frame := &blockFrame{name: t.Name, index: 0, defs: defs}
	return st.withScope(childScope).withFrame(frame).execNodes(top.node.Body)
}

func (st *execState) execFor(t *forNode) error {
	seq, err := st.eval(t.Seq)
	if err != nil {
		return err
	}
	items, ok := iterateSeq(seq)
	if !ok || len(items) == 0 {
		if t.Else != nil {
			return st.execNodes(t.Else)
		}
		return nil
	}
	// Every round shares one scope, so a variable set in one is still there
	// in the next.
	n := len(items)
	child := newScope(st.scope)
	for i, it := range items {
		if t.KeyName != "" {
			child.set(t.KeyName, it.Key)
		}
		child.set(t.ValName, it.Val)
		child.set("loop", map[string]any{
			"index":     i + 1,
			"index0":    i,
			"revindex":  n - i,
			"revindex0": n - i - 1,
			"first":     i == 0,
			"last":      i == n-1,
			"length":    n,
		})
		if err := st.withScope(child).execNodes(t.Body); err != nil {
			return err
		}
	}
	// Afterwards, only variables that existed before the loop keep what it
	// set them to. The loop's own variables always go back to what they were.
	for name, v := range child.vars {
		if name == t.KeyName || name == t.ValName || name == "loop" {
			continue
		}
		if _, ok := st.scope.get(name); ok {
			st.scope.set(name, v)
		}
	}
	return nil
}

func (st *execState) execImport(t *importNode) error {
	name, err := st.evalTemplateName(t.Template)
	if err != nil {
		return err
	}
	ct, err := st.eng.getCompiled(name)
	if err != nil {
		return err
	}
	ns := macroNamespace{}
	for mname, mnode := range ct.Macros {
		ns[mname] = &macroValue{eng: st.eng, node: mnode}
	}
	st.scope.set(t.Alias, ns)
	return nil
}

func (st *execState) execFrom(t *fromNode) error {
	name, err := st.evalTemplateName(t.Template)
	if err != nil {
		return err
	}
	ct, err := st.eng.getCompiled(name)
	if err != nil {
		return err
	}
	for _, imp := range t.Imports {
		mnode, ok := ct.Macros[imp.Name]
		if !ok {
			return &TemplateError{Template: name, Line: t.Line, Msg: "macro \"" + imp.Name + "\" not found"}
		}
		st.scope.set(imp.Alias, &macroValue{eng: st.eng, node: mnode})
	}
	return nil
}

func (st *execState) execInclude(t *includeNode) error {
	name, err := st.evalTemplateName(t.Template)
	if err != nil {
		return err
	}
	if _, err := st.eng.getCompiled(name); err != nil {
		var nf *NotFoundError
		if t.IgnoreMissing && errors.As(err, &nf) {
			return nil
		}
		return err
	}

	var vars map[string]any
	if t.Only {
		vars = map[string]any{}
	} else {
		vars = st.scope.flatten()
	}
	if t.With != nil {
		extra, err := st.eval(t.With)
		if err != nil {
			return err
		}
		m, ok := extra.(map[string]any)
		if !ok {
			return &TemplateError{Line: t.Line, Msg: "include 'with' expression must be a hash"}
		}
		for k, v := range m {
			vars[k] = v
		}
	}
	return st.eng.renderNamed(name, vars, st.out)
}

func (st *execState) evalTemplateName(e Expr) (string, error) {
	v, err := st.eval(e)
	if err != nil {
		return "", err
	}
	s, ok := unwrapSafe(v).(string)
	if !ok {
		return "", &TemplateError{Line: e.exprLine(), Msg: "expected a string template name"}
	}
	return s, nil
}
