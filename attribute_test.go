package sapling_test

import (
	"strings"
	"testing"

	"github.com/tbxkit/sapling"
)

// This file covers Twig's attribute(object, name, arguments) function. It
// must resolve exactly like `.`/`[]` does (see attrs_test.go), since it is
// only another spelling of the same lookup for a name known at render time.

func TestAttributeFunction(t *testing.T) {
	vars := map[string]any{
		"m":    map[string]any{"a": "x", "with-dash": "y", "zero": 0},
		"ints": map[int]string{1: "one"},
		"list": []any{"first", "second"},
		"w":    widget{Name: "gizmo"},
		"pw":   &widget{Name: "gizmo"},
		"s":    attrGetterStore{Name: "acme"},
		"key":  "a",
	}
	cases := []struct {
		expr string
		want string
	}{
		{"attribute(m, 'a')", "x"},
		{"attribute(m, key)", "x"},
		{"attribute(m, 'with-dash')", "y"},
		{"attribute(ints, 1)", "one"},
		{"attribute(list, 1)", "second"},
		{"attribute(w, 'Name')", "gizmo"},
		{"attribute(pw, 'Name')", "gizmo"},
		{"attribute(w, 'Permalink')", "/widgets/gizmo"},
		{"attribute(s, 'name')", "acme"},
		{"attribute(m, 'a') ? 'yes' : ''", "yes"},
		{"attribute(m, 'zero') ? 'yes' : 'no'", "no"},

		// arguments turn a name that isn't an attribute into a method call.
		{"attribute(w, 'Greet', ['Hi'])", "Hi, gizmo"},
		{"attribute(w, 'Add', [2, 3])", "5"},
		{"attribute(w, 'Permalink', [])", "/widgets/gizmo"},
		{"attribute(w, 'Name', null)", "gizmo"},
		// A plain attribute ignores arguments, as in Twig.
		{"attribute(m, 'a', ['ignored'])", "x"},
		{"attribute(s, 'name', ['ignored'])", "acme"},
	}
	for _, c := range cases {
		if got := mustRenderExpr(t, c.expr, vars); got != c.want {
			t.Errorf("%s = %q, want %q", c.expr, got, c.want)
		}
	}
}

// TestAttributeFunctionMissing confirms a missing attribute is null, not
// an error — the same leniency `m.nope` already has.
func TestAttributeFunctionMissing(t *testing.T) {
	vars := map[string]any{
		"m":    map[string]any{"a": "x"},
		"list": []any{"first"},
		"w":    widget{Name: "gizmo"},
		"s":    attrGetterStore{Name: "acme"},
	}
	for _, args := range []string{
		"m, 'nope'", "m, missing", "missing, 'a'", "list, 5", "w, 'Nope'", "w, 'Greet'", "s, 'nope'",
	} {
		expr := "[attribute(" + args + ") is null, attribute(" + args + ") ? 'y' : 'n']|join(',')"
		if got := mustRenderExpr(t, expr, vars); got != "true,n" {
			t.Errorf("%s = %q, want %q", expr, got, "true,n")
		}
	}
}

// TestAttributeFunctionKeepsAttrGetterProtection confirms attribute() is
// not a way around AttrGetter: neither a Go method nor a Go field the type
// didn't expose itself may be reached, with or without arguments.
func TestAttributeFunctionKeepsAttrGetterProtection(t *testing.T) {
	for _, s := range []any{attrGetterStore{Name: "acme"}, &attrGetterStore{Name: "acme"}} {
		vars := map[string]any{"s": s}
		for _, expr := range []string{
			"attribute(s, 'Method')", "attribute(s, 'Method', [])", "attribute(s, 'Name')", "attribute(s, 0)",
		} {
			if got := mustRenderExpr(t, expr, vars); got != "" {
				t.Errorf("%s = %q, want nothing", expr, got)
			}
		}
		out, err := renderExpr(t, "attribute(s, 'Method', ['x'])", vars)
		if err == nil {
			t.Fatalf("attribute(s, 'Method', ['x']) = %q, want an error", out)
		}
		if !strings.Contains(err.Error(), "only exposes attributes") {
			t.Errorf("err = %q, want the same error as s.Method('x')", err)
		}
	}
}

// TestAttributeFunctionCallsMacro confirms a macro chosen by name renders
// like ui.hello('Ada') does.
func TestAttributeFunctionCallsMacro(t *testing.T) {
	eng := sapling.New(sapling.MapLoader{
		"ui.twig": `{% macro hello(name) %}<b>{{ name|default('nobody') }}</b>{% endmacro %}`,
		"t.twig":  `{% import "ui.twig" as ui %}{{ attribute(ui, 'hello', ['Ada']) }}{{ attribute(ui, 'hello') }}`,
	})
	if got := mustRender(t, eng, "t.twig", nil); got != "<b>Ada</b><b>nobody</b>" {
		t.Errorf("attribute() on a macro namespace = %q", got)
	}
}

func TestAttributeFunctionErrors(t *testing.T) {
	vars := map[string]any{"m": map[string]any{"a": "x"}, "w": widget{Name: "gizmo"}}
	for _, expr := range []string{
		"attribute()",
		"attribute(m)",
		"attribute(m, 'a', [], 1)",
		"attribute(w, 'Greet', 'Hi')",
		"attribute(w, 'Nope', ['Hi'])",
	} {
		if out, err := renderExpr(t, expr, vars); err == nil {
			t.Errorf("%s = %q, want an error", expr, out)
		}
	}
}
