package sapling_test

import (
	"strings"
	"testing"

	"github.com/tbxkit/sapling"
)

// renderExpr is a small helper for one-expression-per-test cases: it
// wraps expr in {{ }} and renders it against vars.
func renderExpr(t *testing.T, expr string, vars map[string]any) (string, error) {
	t.Helper()
	loader := sapling.MapLoader{"t.twig": "{{ " + expr + " }}"}
	eng := sapling.New(loader)
	return eng.RenderString("t.twig", vars)
}

func mustRenderExpr(t *testing.T, expr string, vars map[string]any) string {
	t.Helper()
	out, err := renderExpr(t, expr, vars)
	if err != nil {
		t.Fatalf("render %q: %v", expr, err)
	}
	return out
}

// --- division ---

func TestDivision(t *testing.T) {
	cases := []struct {
		expr string
		want string
	}{
		{"10 / 4", "2.5"},  // / always produces a float, even when both operands are ints
		{"10 / 5", "2"},    // exact division renders without a trailing .0 (toDisplayString formats float64 with -1 precision)
		{"10 // 4", "2"},   // floor division truncates toward negative infinity
		{"-10 // 4", "-3"}, // floor, not truncation toward zero
		{"7.5 / 2.5", "3"},
	}
	for _, c := range cases {
		if got := mustRenderExpr(t, c.expr, nil); got != c.want {
			t.Errorf("%s = %q, want %q", c.expr, got, c.want)
		}
	}
}

func TestDivisionByZero(t *testing.T) {
	if _, err := renderExpr(t, "1 / 0", nil); err == nil {
		t.Fatal("expected an error for 1 / 0")
	}
	if _, err := renderExpr(t, "1 // 0", nil); err == nil {
		t.Fatal("expected an error for 1 // 0")
	}
}

func TestDivisionNonNumeric(t *testing.T) {
	if _, err := renderExpr(t, `"a" / 2`, nil); err == nil {
		t.Fatal("expected an error dividing a non-numeric string")
	}
}

// --- modulo ---

func TestModulo(t *testing.T) {
	cases := []struct {
		expr string
		want string
	}{
		{"7 % 3", "1"},
		{"6 % 3", "0"},
		{"-7 % 3", "-1"}, // truncated (Go/PHP semantics), not floored
		{"7.5 % 2", "1.5"},
	}
	for _, c := range cases {
		if got := mustRenderExpr(t, c.expr, nil); got != c.want {
			t.Errorf("%s = %q, want %q", c.expr, got, c.want)
		}
	}
}

func TestModuloByZero(t *testing.T) {
	if _, err := renderExpr(t, "1 % 0", nil); err == nil {
		t.Fatal("expected an error for 1 % 0")
	}
	if _, err := renderExpr(t, "1.0 % 0", nil); err == nil {
		t.Fatal("expected an error for 1.0 % 0")
	}
}

// --- power ---

func TestPower(t *testing.T) {
	cases := []struct {
		expr string
		want string
	}{
		{"2 ** 3", "8"},
		{"2 ** 0", "1"},
		{"2 ** -1", "0.5"},
		{"2.5 ** 2", "6.25"},
	}
	for _, c := range cases {
		if got := mustRenderExpr(t, c.expr, nil); got != c.want {
			t.Errorf("%s = %q, want %q", c.expr, got, c.want)
		}
	}
}

// --- in / not in ---

func TestInOperatorString(t *testing.T) {
	if got := mustRenderExpr(t, `"ell" in "hello"`, nil); got != "true" {
		t.Errorf(`"ell" in "hello" = %q, want true`, got)
	}
	if got := mustRenderExpr(t, `"xyz" in "hello"`, nil); got != "false" {
		t.Errorf(`"xyz" in "hello" = %q, want false`, got)
	}
}

func TestInOperatorArray(t *testing.T) {
	if got := mustRenderExpr(t, `2 in [1, 2, 3]`, nil); got != "true" {
		t.Errorf("2 in [1,2,3] = %q, want true", got)
	}
	if got := mustRenderExpr(t, `5 in [1, 2, 3]`, nil); got != "false" {
		t.Errorf("5 in [1,2,3] = %q, want false", got)
	}
}

func TestNotInOperator(t *testing.T) {
	if got := mustRenderExpr(t, `5 not in [1, 2, 3]`, nil); got != "true" {
		t.Errorf("5 not in [1,2,3] = %q, want true", got)
	}
	if got := mustRenderExpr(t, `2 not in [1, 2, 3]`, nil); got != "false" {
		t.Errorf("2 not in [1,2,3] = %q, want false", got)
	}
}

func TestInOperatorVar(t *testing.T) {
	// The exact shape Tebex theme source uses for category/permission
	// checks: `{% if package.id in basket.packages %}`.
	got := mustRenderExpr(t, "id in ids", map[string]any{
		"id":  int64(2),
		"ids": []any{int64(1), int64(2), int64(3)},
	})
	if got != "true" {
		t.Errorf("id in ids = %q, want true", got)
	}
}

func TestInOperatorNilContainer(t *testing.T) {
	got := mustRenderExpr(t, "x in missing", map[string]any{"x": int64(1)})
	if got != "false" {
		t.Errorf("x in <nil> = %q, want false, not an error", got)
	}
}

// --- operator precedence sanity, since these are all new code paths ---

func TestArithmeticPrecedence(t *testing.T) {
	cases := []struct {
		expr string
		want string
	}{
		{"2 + 3 * 4", "14"},
		{"(2 + 3) * 4", "20"},
		{"2 ** 3 ** 2", "512"}, // right-associative: 2 ** (3 ** 2) = 2**9
		{"10 % 3 + 1", "2"},
	}
	for _, c := range cases {
		if got := mustRenderExpr(t, c.expr, nil); got != c.want {
			t.Errorf("%s = %q, want %q", c.expr, got, c.want)
		}
	}
}

func TestNumericStringCoercionInAllOperators(t *testing.T) {
	// doc.go's own documented example: quantity (int) * price (numeric
	// string, as a formatting filter would produce it).
	vars := map[string]any{"qty": int64(3), "price": "4.99"}
	if got := mustRenderExpr(t, "qty * price", vars); !strings.HasPrefix(got, "14.97") {
		t.Errorf("qty * price = %q, want it to start with 14.97", got)
	}
	if got := mustRenderExpr(t, `"10" / "4"`, nil); got != "2.5" {
		t.Errorf(`"10" / "4" = %q, want 2.5`, got)
	}
	if got := mustRenderExpr(t, `"7" % "3"`, nil); got != "1" {
		t.Errorf(`"7" %% "3" = %q, want 1`, got)
	}
}
