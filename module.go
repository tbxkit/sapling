package sapling

import "fmt"

// templateLevel is one template file's contribution to a resolved
// inheritance chain: its own compiled form, the blocks it effectively
// contributes (its own blocks layered over any it pulled in via `use`),
// and the macros its top-level import/from statements brought in.
type templateLevel struct {
	tmpl            *compiledTemplate
	effectiveBlocks map[string]*blockNode
	imports         map[string]any
}

// execTopLevel executes nodes from the template's top level in st,
// recording imports as it goes; see blockScope.
func (l *templateLevel) execTopLevel(st *execState, nodes []Node) error {
	for _, n := range nodes {
		if err := st.execNode(n); err != nil {
			return err
		}
		var aliases []string
		switch t := n.(type) {
		case *importNode:
			aliases = []string{t.Alias}
		case *fromNode:
			for _, imp := range t.Imports {
				aliases = append(aliases, imp.Alias)
			}
		}
		for _, alias := range aliases {
			l.imports[alias], _ = st.scope.get(alias)
		}
	}
	return nil
}

// blockScope returns the scope for running one of the level's blocks from
// caller. The block sees every variable as it is there, but a set inside
// it stays inside. Imports are different: they belong to the template that
// wrote them, so the level's own come first and two templates in a chain
// can use the same alias.
func (l *templateLevel) blockScope(caller *scope) *scope {
	return newScope(&scope{vars: l.imports, parent: caller})
}

// renderPlan is a fully resolved extends chain for one entrypoint
// template: the chain from root ancestor to the entrypoint itself, and a
// flattened, most-derived-first list of definitions for every block name
// that appears anywhere in the chain. context is the one variable scope
// the whole chain shares, as the root template will find it.
type renderPlan struct {
	chain     []*templateLevel
	blockDefs map[string][]blockDef
	context   *scope
}

// buildRenderPlan resolves name's extends chain (if any) and `use`
// pull-ins, and executes the top-level statements of every template that
// extends another, against a context on top of renderScope (engine globals
// plus this render's vars — see renderNamed). The root template's own
// statements are left to renderNamed, which runs them along with the rest
// of its body, so each statement runs once.
func (eng *Sapling) buildRenderPlan(name string, renderScope *scope) (*renderPlan, error) {
	entry, err := eng.getCompiled(name)
	if err != nil {
		return nil, err
	}

	var chain []*compiledTemplate
	seen := map[string]bool{}
	cur := entry
	for {
		chain = append([]*compiledTemplate{cur}, chain...)
		if seen[cur.Name] {
			return nil, &TemplateError{Template: cur.Name, Msg: "circular extends chain"}
		}
		seen[cur.Name] = true
		if cur.Extends == nil {
			break
		}
		parentName, err := eng.evalStaticString(cur.Extends, renderScope)
		if err != nil {
			return nil, err
		}
		parent, err := eng.getCompiled(parentName)
		if err != nil {
			return nil, err
		}
		cur = parent
	}

	plan := &renderPlan{blockDefs: map[string][]blockDef{}}
	for _, ct := range chain {
		level := &templateLevel{tmpl: ct, effectiveBlocks: map[string]*blockNode{}, imports: map[string]any{}}
		for _, u := range ct.Uses {
			usedName, err := eng.evalStaticString(u.Template, renderScope)
			if err != nil {
				return nil, err
			}
			used, err := eng.getCompiled(usedName)
			if err != nil {
				return nil, err
			}
			for bn, bnode := range used.Blocks {
				level.effectiveBlocks[bn] = bnode
			}
		}
		for bn, bnode := range ct.Blocks {
			level.effectiveBlocks[bn] = bnode
		}
		plan.chain = append(plan.chain, level)
	}

	// Most-derived first: walk leaf -> root.
	for i := len(plan.chain) - 1; i >= 0; i-- {
		level := plan.chain[i]
		for name, node := range level.effectiveBlocks {
			plan.blockDefs[name] = append(plan.blockDefs[name], blockDef{level: level, node: node})
		}
	}

	// Leaf -> root as well: like Twig, a template runs its own statements
	// and then hands its context to its parent, so a layout sees what its
	// child set and has the last word.
	plan.context = newScope(renderScope)
	st := &execState{eng: eng, out: discardWriter{}, scope: plan.context, plan: plan, autoescape: eng.autoescape}
	for i := len(plan.chain) - 1; i > 0; i-- {
		level := plan.chain[i]
		if err := level.execTopLevel(st, statements(level.tmpl.Body)); err != nil {
			return nil, err
		}
	}

	return plan, nil
}

// statements returns the part of nodes that counts at the top level of a
// template that extends another, where nothing is printed: set, import and
// from, and any if or for that contains one of those.
func statements(nodes []Node) []Node {
	var out []Node
	for _, n := range nodes {
		switch t := n.(type) {
		case *setNode, *importNode, *fromNode:
			out = append(out, n)
		case *ifNode:
			c := &ifNode{baseNode: t.baseNode, Else: statements(t.Else)}
			keep := len(c.Else) > 0
			for _, br := range t.Branches {
				body := statements(br.Body)
				keep = keep || len(body) > 0
				c.Branches = append(c.Branches, ifBranch{Cond: br.Cond, Body: body})
			}
			if keep {
				out = append(out, c)
			}
		case *forNode:
			c := *t
			c.Body, c.Else = statements(t.Body), statements(t.Else)
			if len(c.Body) > 0 || len(c.Else) > 0 {
				out = append(out, &c)
			}
		}
	}
	return out
}

// evalStaticString evaluates an expression (typically a string literal)
// used in extends/use/import/include target position, against a context
// that only has renderScope (engine globals plus render vars) available
// — no template-local variables exist yet at this point.
func (eng *Sapling) evalStaticString(e Expr, renderScope *scope) (string, error) {
	st := &execState{eng: eng, out: discardWriter{}, scope: newScope(renderScope)}
	v, err := st.eval(e)
	if err != nil {
		return "", err
	}
	s, ok := unwrapSafe(v).(string)
	if !ok {
		return "", fmt.Errorf("expected a string template name, got %T", v)
	}
	return s, nil
}

type discardWriter struct{}

func (discardWriter) Write(p []byte) (int, error) { return len(p), nil }
