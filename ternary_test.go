package sapling_test

import "testing"

// TestTernaryWithoutElse covers Twig's `cond ? yes` shorthand: an omitted
// else branch yields an empty string, not null.
func TestTernaryWithoutElse(t *testing.T) {
	cases := []struct {
		expr string
		want string
	}{
		{"true ? 'disabled'", "disabled"},
		{"false ? 'disabled'", ""},
		{"missing ? 'disabled'", ""},
		{"(false ? 'a') ~ 'b'", "b"},
		{"(false ? 'a') is null", "false"}, // an empty string, not null
		{"[true ? 'a', false ? 'b', 'c']|join('-')", "a--c"},
		{"{k: true ? 'v', l: 1}.k", "v"},
		{"(false ? 'a')|default('b')", "b"},
	}
	for _, c := range cases {
		if got := mustRenderExpr(t, c.expr, nil); got != c.want {
			t.Errorf("%s = %q, want %q", c.expr, got, c.want)
		}
	}
}

// TestNestedTernaryWithoutElse pins which condition a lone `:` belongs to
// when one of two nested ternaries leaves its else branch out: the
// innermost one, as in Twig.
func TestNestedTernaryWithoutElse(t *testing.T) {
	cases := []struct {
		expr string
		want string
	}{
		{"true ? true ? 'a' : 'b'", "a"},
		{"true ? false ? 'a' : 'b'", "b"},
		{"false ? true ? 'a' : 'b'", ""},
		{"false ? 'a' : true ? 'b'", "b"},
		{"false ? 'a' : false ? 'b'", ""},
	}
	for _, c := range cases {
		if got := mustRenderExpr(t, c.expr, nil); got != c.want {
			t.Errorf("%s = %q, want %q", c.expr, got, c.want)
		}
	}
}

// TestTernaryFormsUnchanged confirms the forms that already parsed keep
// their meaning, and that a genuinely malformed ternary is still an error.
func TestTernaryFormsUnchanged(t *testing.T) {
	cases := []struct {
		expr string
		want string
	}{
		{"true ? 'a' : 'b'", "a"},
		{"false ? 'a' : 'b'", "b"},
		{"'x' ?: 'b'", "x"},
		{"'' ?: 'b'", "b"},
		{"'x' ? : 'b'", "x"},
		{"'abc'[true ? 1 : 2]", "b"},
	}
	for _, c := range cases {
		if got := mustRenderExpr(t, c.expr, nil); got != c.want {
			t.Errorf("%s = %q, want %q", c.expr, got, c.want)
		}
	}
	for _, expr := range []string{"true ?", "true ? 'a' :", "true ? 'a' 'b'"} {
		if out, err := renderExpr(t, expr, nil); err == nil {
			t.Errorf("%s = %q, want a parse error", expr, out)
		}
	}
}
