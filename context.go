package sapling

import "io"

// scope is a single level of variable bindings, chained to a parent scope
// for lookups (but never for writes — set always writes to the current
// level).
type scope struct {
	vars   map[string]any
	parent *scope
}

func newScope(parent *scope) *scope {
	return &scope{vars: map[string]any{}, parent: parent}
}

func (s *scope) get(name string) (any, bool) {
	for sc := s; sc != nil; sc = sc.parent {
		if v, ok := sc.vars[name]; ok {
			return v, true
		}
	}
	return nil, false
}

func (s *scope) set(name string, val any) {
	s.vars[name] = val
}

// flatten collapses the scope chain into a single map, parent values first
// so nearer scopes override outer ones. Used to seed included templates.
func (s *scope) flatten() map[string]any {
	var chain []*scope
	for sc := s; sc != nil; sc = sc.parent {
		chain = append(chain, sc)
	}
	out := map[string]any{}
	for i := len(chain) - 1; i >= 0; i-- {
		for k, v := range chain[i].vars {
			out[k] = v
		}
	}
	return out
}

// blockDef is one definition of a named block, anchored to the template
// level that owns it.
type blockDef struct {
	level *templateLevel
	node  *BlockNode
}

// blockFrame tracks which definition of a block is currently rendering, so
// that parent() can resolve to the next-least-derived definition.
type blockFrame struct {
	name  string
	index int
	defs  []blockDef
}

// execState carries everything statement/expression execution needs:
// where to write, the current variable scope, and (if inside a block) the
// inheritance frame used by parent().
type execState struct {
	eng        *Sapling
	out        io.Writer
	scope      *scope
	frame      *blockFrame
	plan       *renderPlan
	autoescape bool
}

func (st *execState) withScope(sc *scope) *execState {
	c := *st
	c.scope = sc
	return &c
}

func (st *execState) withOut(w io.Writer) *execState {
	c := *st
	c.out = w
	return &c
}

func (st *execState) withFrame(f *blockFrame) *execState {
	c := *st
	c.frame = f
	return &c
}
