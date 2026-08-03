package sapling_test

import (
	"testing"

	"github.com/tbxkit/sapling"
)

// Engine globals sit beneath render vars, which sit beneath local scope
// (set, block/loop bodies) — see the package doc on sapling.
func TestGlobalsPriority(t *testing.T) {
	loader := sapling.MapLoader{
		"global.twig": "{{ name }}",
		"local.twig":  "{% set name = 'local' %}{{ name }}",
	}
	eng := sapling.New(loader)
	eng.AddGlobal("name", "global")

	if out := mustRender(t, eng, "global.twig", nil); out != "global" {
		t.Errorf("global alone = %q, want %q", out, "global")
	}
	if out := mustRender(t, eng, "global.twig", map[string]any{"name": "render"}); out != "render" {
		t.Errorf("render var should shadow global: got %q, want %q", out, "render")
	}
	if out := mustRender(t, eng, "local.twig", map[string]any{"name": "render"}); out != "local" {
		t.Errorf("local set should shadow render var: got %q, want %q", out, "local")
	}
}

// repeatTag implements {% repeat n %}...{% endrepeat %}, entirely outside
// the sapling package, to prove a custom tag needs no parser.go/exec.go
// changes: it renders its body n times.
type repeatTag struct{}

func (repeatTag) Tag() string { return "repeat" }

func (repeatTag) Parse(tc *sapling.TagContext) (sapling.Node, error) {
	line := tc.Line()
	count, err := tc.ParseExpression()
	if err != nil {
		return nil, err
	}
	if err := tc.ExpectBlockEnd(); err != nil {
		return nil, err
	}
	body, _, err := tc.ParseBody("endrepeat")
	if err != nil {
		return nil, err
	}
	if err := tc.ExpectBlockEnd(); err != nil {
		return nil, err
	}
	return &repeatNode{TagNode: sapling.NewTagNode(line), Count: count, Body: body}, nil
}

type repeatNode struct {
	sapling.TagNode
	Count sapling.Expr
	Body  []sapling.Node
}

func (n *repeatNode) Exec(rc *sapling.RenderContext) error {
	v, err := rc.Eval(n.Count)
	if err != nil {
		return err
	}
	count, ok := v.(int64)
	if !ok {
		return &sapling.TemplateError{Msg: "repeat: count must be an integer"}
	}
	for i := int64(0); i < count; i++ {
		if err := rc.ExecBody(n.Body); err != nil {
			return err
		}
	}
	return nil
}

func TestCustomTag(t *testing.T) {
	loader := sapling.MapLoader{"repeat.twig": "{% repeat 3 %}{{ item }} {% endrepeat %}"}
	eng := sapling.New(loader)
	eng.AddTag(repeatTag{})

	out := mustRender(t, eng, "repeat.twig", map[string]any{"item": "hi"})
	if out != "hi hi hi " {
		t.Errorf("repeat.twig = %q, want %q", out, "hi hi hi ")
	}
}

// product implements AttrGetter to exercise the safe, external-data
// integration path described in the package doc: bare attribute access
// goes through GetAttr, and reflection (including method-call syntax) is
// never used against it.
type product struct{ name string }

func (p product) GetAttr(name string) (any, bool) {
	if name == "name" {
		return p.name, true
	}
	return nil, false
}

func TestAttrGetter(t *testing.T) {
	item := product{name: "Widget"}

	loader := sapling.MapLoader{"attr.twig": "{{ item.name }}"}
	eng := sapling.New(loader)
	if out := mustRender(t, eng, "attr.twig", map[string]any{"item": item}); out != "Widget" {
		t.Errorf("attr.twig = %q, want %q", out, "Widget")
	}

	callLoader := sapling.MapLoader{"call.twig": "{{ item.name() }}"}
	callEng := sapling.New(callLoader)
	if _, err := callEng.RenderString("call.twig", map[string]any{"item": item}); err == nil {
		t.Fatal("expected an error calling method-syntax on an AttrGetter value, got nil")
	}
}
