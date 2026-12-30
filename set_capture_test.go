package sapling_test

import (
	"fmt"
	"testing"

	"github.com/tbxkit/sapling"
)

// TestSafeStringsActAsStrings confirms markup-safe values (the result of
// raw, escape, a macro or a captured set) are ordinary strings to
// everything except printing: they compare, measure, test and pass to
// functions the way the same text would.
func TestSafeStringsActAsStrings(t *testing.T) {
	cases := []struct {
		expr string
		want string
	}{
		{"('a'|raw) == 'a'", "true"},
		{"'a' == ('a'|raw)", "true"},
		{"('a'|raw) != 'a'", "false"},
		{"('5'|raw) + 1", "6"},
		{"('a'|raw) < 'b'", "true"},
		{"'b' in ('abc'|raw)", "true"},
		{"('b'|raw) in 'abc'", "true"},
		{"('b'|raw) in ['a', 'b']", "true"},
		{"('abc'|raw)|length", "3"},
		{"('abc'|raw)|first", "a"},
		{"('abc'|raw)[:2]", "ab"},
		{"(''|raw) ? 'y' : 'n'", "n"},
		{"(''|raw) is empty", "true"},
		{"(''|raw)|default('d')", "d"},
		{"m[('k'|raw)]", "v"},
		{"typeof('a'|raw)", "string"},
		{"'x'|typed('a'|raw)", "string string"},
		{"('x'|raw)|typed('a')", "string string"},
		// Printing is where the difference must survive.
		{"('<b>'|raw)|default('d')", "<b>"},
		{"missing|default('<b>'|raw)", "<b>"},
		{"true ? ('<b>'|raw) : ''", "<b>"},
		{"('<b>'|raw)|upper", "&lt;B&gt;"},
	}
	for _, c := range cases {
		eng := sapling.New(sapling.MapLoader{"t.twig": "{{ " + c.expr + " }}"})
		eng.AddFunction("typeof", func(a []any) (any, error) { return fmt.Sprintf("%T", a[0]), nil })
		eng.AddFilter("typed", func(v any, a []any) (any, error) { return fmt.Sprintf("%T %T", v, a[0]), nil })
		got, err := eng.RenderString("t.twig", map[string]any{"m": map[string]any{"k": "v"}})
		if err != nil || got != c.want {
			t.Errorf("%s = %q, %v, want %q", c.expr, got, err, c.want)
		}
	}
}

// TestSetCapture covers {% set x %}...{% endset %}, which assigns the
// rendered body instead of an expression.
func TestSetCapture(t *testing.T) {
	cases := []struct {
		name string
		tpl  string
		want string
	}{
		{"text", "{% set x %}hello{% endset %}[{{ x }}]", "[hello]"},
		{"prints nothing itself", "a{% set x %}hello{% endset %}b", "ab"},
		{"markup is not escaped again", "{% set x %}<b>{{ name }}</b>{% endset %}{{ x }}", "<b>Ada</b>"},
		{"values inside are still escaped", "{% set x %}<b>{{ evil }}</b>{% endset %}{{ x }}", "<b>&lt;i&gt;</b>"},
		{"tags in the body", "{% set x %}{% for i in 1..3 %}{{ i }}{% endfor %}{% endset %}{{ x }}", "123"},
		{"nested", "{% set x %}a{% set y %}b{% endset %}{{ y }}c{% endset %}{{ x }}{{ y }}", "abcb"},
		{"set inside is visible after", "{% set x %}{% set y = 'z' %}{% endset %}{{ y }}", "z"},
		{"empty is falsy", "{% set x %}{% endset %}{{ x ? 'y' : 'n' }}", "n"},
		{"reads its own old value", "{% set x = 'a' %}{% set x %}{{ x }}b{% endset %}{{ x }}", "ab"},
		{"scoped to a loop", "{% for i in 1..2 %}{% set x %}{{ i }}{% endset %}{{ x }}{% endfor %}[{{ x }}]", "12[]"},
		{"whitespace control", "{%- set x -%} a {%- endset -%} [{{ x }}]", "[a]"},
		{"expression form", "{% set x = '<b>' %}{{ x }}", "&lt;b&gt;"},
	}
	for _, c := range cases {
		eng := sapling.New(sapling.MapLoader{"t.twig": c.tpl})
		got, err := eng.RenderString("t.twig", map[string]any{"name": "Ada", "evil": "<i>"})
		if err != nil || got != c.want {
			t.Errorf("%s: %q, %v, want %q", c.name, got, err, c.want)
		}
	}
}

// TestSetCaptureWithInheritance covers captures at the top level of a
// template that extends another: those run while the chain is resolved,
// not while the page renders, and must escape just the same.
func TestSetCaptureWithInheritance(t *testing.T) {
	eng := sapling.New(sapling.MapLoader{
		"base.twig":  `{% block body %}{% endblock %}|{% set box %}[{% block box %}base{% endblock %}]{% endset %}{{ box }}`,
		"child.twig": `{% extends "base.twig" %}{% set x %}<b>{{ evil }}</b>{% endset %}{% block body %}{{ x }}{% endblock %}{% block box %}{{ parent() }}+child{% endblock %}`,
	})
	got := mustRender(t, eng, "child.twig", map[string]any{"evil": "<i>"})
	if want := "<b>&lt;i&gt;</b>|[base+child]"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSetCaptureErrors(t *testing.T) {
	for _, tpl := range []string{
		"{% set x %}a",
		"{% set x %}a{% endif %}",
		"{% set x %}{{ 1|nope }}{% endset %}",
		"{% set %}a{% endset %}",
		"{% endset %}",
	} {
		eng := sapling.New(sapling.MapLoader{"t.twig": tpl})
		if got, err := eng.RenderString("t.twig", nil); err == nil {
			t.Errorf("%s = %q, want an error", tpl, got)
		}
	}
}

func TestSetCaptureWithoutAutoescape(t *testing.T) {
	eng := sapling.New(sapling.MapLoader{"t.twig": "{% set x %}{{ evil }}{% endset %}{{ x }}"}, sapling.WithAutoescape(false))
	if got := mustRender(t, eng, "t.twig", map[string]any{"evil": "<i>"}); got != "<i>" {
		t.Errorf("got %q, want %q", got, "<i>")
	}
}
