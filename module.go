package sapling

import "fmt"

// templateLevel is one template file's contribution to a resolved
// inheritance chain: its own compiled form, the blocks it effectively
// contributes (its own blocks layered over any it pulled in via `use`),
// and the local variable scope built from executing its top-level set/
// import/from statements.
type templateLevel struct {
	tmpl            *compiledTemplate
	effectiveBlocks map[string]*blockNode
	localScope      *scope
}

// renderPlan is a fully resolved extends chain for one entrypoint
// template: the chain from root ancestor to the entrypoint itself, and a
// flattened, most-derived-first list of definitions for every block name
// that appears anywhere in the chain.
type renderPlan struct {
	chain     []*templateLevel
	blockDefs map[string][]blockDef
}

// buildRenderPlan resolves name's extends chain (if any) and `use`
// pull-ins, and prepares each level's local scope by executing its
// top-level set/import/from statements against renderScope (engine
// globals plus this render's vars — see renderNamed).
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
		level := &templateLevel{tmpl: ct, effectiveBlocks: map[string]*blockNode{}}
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

	// Local scopes are built after every level exists, since a chain of
	// length 1 is common and there is no cross-level dependency required
	// (each level only executes its own top-level set/import/from).
	for _, level := range plan.chain {
		sc := newScope(renderScope)
		st := &execState{eng: eng, out: discardWriter{}, scope: sc, plan: plan, autoescape: eng.autoescape}
		for _, n := range level.tmpl.Body {
			switch n.(type) {
			case *setNode, *importNode, *fromNode:
				if err := st.execNode(n); err != nil {
					return nil, err
				}
			}
		}
		level.localScope = sc
	}

	// Most-derived first: walk leaf -> root.
	for i := len(plan.chain) - 1; i >= 0; i-- {
		level := plan.chain[i]
		for name, node := range level.effectiveBlocks {
			plan.blockDefs[name] = append(plan.blockDefs[name], blockDef{level: level, node: node})
		}
	}

	return plan, nil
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
