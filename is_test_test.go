package sapling_test

import (
	"testing"

	"github.com/tbxkit/sapling"
)

// This file exercises the `is` test operator end to end — parsing
// (parseIs), negation (`is not`), and every default test — none of which
// any other test in the suite exercised before this file existed.

func TestIsDefined(t *testing.T) {
	if got := mustRenderExpr(t, "x is defined", map[string]any{"x": int64(1)}); got != "true" {
		t.Errorf("x is defined (set) = %q, want true", got)
	}
	if got := mustRenderExpr(t, "x is defined", nil); got != "false" {
		t.Errorf("x is defined (unset) = %q, want false", got)
	}
}

// TestIsDefinedDoesNotDistinguishExplicitNil locks in a deliberate,
// documented simplification (see the "defined" comment in
// defaultTests, builtins.go): a variable explicitly set to nil and one
// never set at all are indistinguishable here, unlike real Twig's
// context-key-presence semantics for `defined`. This test exists so that
// distinction changing is a deliberate decision, not a silent drift.
func TestIsDefinedDoesNotDistinguishExplicitNil(t *testing.T) {
	neverSet := mustRenderExpr(t, "x is defined", nil)
	explicitNil := mustRenderExpr(t, "x is defined", map[string]any{"x": nil})
	if neverSet != "false" || explicitNil != "false" || neverSet != explicitNil {
		t.Errorf("never-set = %q, explicit-nil = %q, want both false and equal", neverSet, explicitNil)
	}
}

func TestIsNotDefined(t *testing.T) {
	if got := mustRenderExpr(t, "x is not defined", nil); got != "true" {
		t.Errorf("x is not defined (unset) = %q, want true", got)
	}
	if got := mustRenderExpr(t, "x is not defined", map[string]any{"x": int64(1)}); got != "false" {
		t.Errorf("x is not defined (set) = %q, want false", got)
	}
}

func TestIsEmpty(t *testing.T) {
	cases := []struct {
		vars map[string]any
		want string
	}{
		{map[string]any{"x": ""}, "true"},
		{map[string]any{"x": []any{}}, "true"},
		{map[string]any{"x": "hi"}, "false"},
		{map[string]any{"x": []any{1}}, "false"},
	}
	for _, c := range cases {
		if got := mustRenderExpr(t, "x is empty", c.vars); got != c.want {
			t.Errorf("x is empty (%v) = %q, want %q", c.vars["x"], got, c.want)
		}
	}
}

func TestIsNull(t *testing.T) {
	if got := mustRenderExpr(t, "x is null", map[string]any{"x": nil}); got != "true" {
		t.Errorf("nil is null = %q, want true", got)
	}
	if got := mustRenderExpr(t, "x is none", map[string]any{"x": nil}); got != "true" {
		t.Errorf("nil is none = %q, want true", got)
	}
	if got := mustRenderExpr(t, "x is null", map[string]any{"x": int64(0)}); got != "false" {
		t.Errorf("0 is null = %q, want false", got)
	}
}

func TestIsEvenOdd(t *testing.T) {
	if got := mustRenderExpr(t, "x is even", map[string]any{"x": int64(4)}); got != "true" {
		t.Errorf("4 is even = %q, want true", got)
	}
	if got := mustRenderExpr(t, "x is odd", map[string]any{"x": int64(4)}); got != "false" {
		t.Errorf("4 is odd = %q, want false", got)
	}
	if got := mustRenderExpr(t, "x is odd", map[string]any{"x": int64(3)}); got != "true" {
		t.Errorf("3 is odd = %q, want true", got)
	}
}

func TestIsIterable(t *testing.T) {
	if got := mustRenderExpr(t, "x is iterable", map[string]any{"x": []any{1, 2}}); got != "true" {
		t.Errorf("[1,2] is iterable = %q, want true", got)
	}
	if got := mustRenderExpr(t, "x is iterable", map[string]any{"x": int64(1)}); got != "false" {
		t.Errorf("1 is iterable = %q, want false", got)
	}
}

// This is the real-world shape: {% if package.gift is defined and package.gift %}.
func TestIsDefinedInIfCondition(t *testing.T) {
	loader := sapling.MapLoader{
		"t.twig": `{% if flag is defined and flag %}on{% else %}off{% endif %}`,
	}
	eng := sapling.New(loader)

	if out := mustRender(t, eng, "t.twig", map[string]any{"flag": true}); out != "on" {
		t.Errorf("flag=true -> %q, want on", out)
	}
	if out := mustRender(t, eng, "t.twig", nil); out != "off" {
		t.Errorf("flag unset -> %q, want off", out)
	}
}

// TestCustomTest confirms AddTest (a documented extension point,
// previously exercised by zero tests) actually reaches `is` syntax.
func TestCustomTest(t *testing.T) {
	loader := sapling.MapLoader{"t.twig": `{{ x is positive }}`}
	eng := sapling.New(loader)
	eng.AddTest("positive", func(v any, args []any) (bool, error) {
		f, ok := v.(int64)
		return ok && f > 0, nil
	})

	if out := mustRender(t, eng, "t.twig", map[string]any{"x": int64(5)}); out != "true" {
		t.Errorf("5 is positive = %q, want true", out)
	}
	if out := mustRender(t, eng, "t.twig", map[string]any{"x": int64(-5)}); out != "false" {
		t.Errorf("-5 is positive = %q, want false", out)
	}
}

func TestUnknownTestErrors(t *testing.T) {
	if _, err := renderExpr(t, "x is nonexistent_test", map[string]any{"x": int64(1)}); err == nil {
		t.Fatal("expected an error for an unregistered test")
	}
}

// --- array / hash literals ---

func TestArrayLiteral(t *testing.T) {
	if got := mustRenderExpr(t, "[1, 2, 3]|join(',')", nil); got != "1,2,3" {
		t.Errorf("[1,2,3]|join = %q, want 1,2,3", got)
	}
	if got := mustRenderExpr(t, "[][0] is defined", nil); got != "false" {
		t.Errorf("empty array indexing = %q, want false (not an error)", got)
	}
}

func TestArrayLiteralInForLoop(t *testing.T) {
	loader := sapling.MapLoader{"t.twig": `{% for x in [10, 20, 30] %}{{ x }}-{% endfor %}`}
	eng := sapling.New(loader)
	if out := mustRender(t, eng, "t.twig", nil); out != "10-20-30-" {
		t.Errorf("for x in [10,20,30] -> %q, want 10-20-30-", out)
	}
}

func TestArrayLiteralNested(t *testing.T) {
	if got := mustRenderExpr(t, "[1, 2][1]", nil); got != "2" {
		t.Errorf("[1,2][1] = %q, want 2", got)
	}
}

func TestHashLiteral(t *testing.T) {
	if got := mustRenderExpr(t, `{a: 1, b: 2}.a`, nil); got != "1" {
		t.Errorf(`{a:1,b:2}.a = %q, want 1`, got)
	}
	if got := mustRenderExpr(t, `{a: 1, b: 2}["b"]`, nil); got != "2" {
		t.Errorf(`{a:1,b:2}["b"] = %q, want 2`, got)
	}
}

func TestHashLiteralStringKey(t *testing.T) {
	if got := mustRenderExpr(t, `{"header-colour": "blue"}["header-colour"]`, nil); got != "blue" {
		t.Errorf(`hash literal with a hyphenated string key = %q, want blue`, got)
	}
}

func TestHashLiteralInForLoop(t *testing.T) {
	// keys() + iteration is exactly the shape a Tebex config schema's
	// "values" map might be walked in.
	loader := sapling.MapLoader{"t.twig": `{% for k in {a: 1, b: 2}|keys %}{{ k }}{% endfor %}`}
	eng := sapling.New(loader)
	out := mustRender(t, eng, "t.twig", nil)
	if out != "ab" {
		t.Errorf("keys of {a:1,b:2} -> %q, want ab (sorted)", out)
	}
}
