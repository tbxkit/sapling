package sapling_test

import (
	"strings"
	"testing"

	"github.com/tbxkit/sapling"
)

// This file exercises attrs.go's reflection-based attribute resolution
// (struct fields, zero-arg methods, typed map keys) and eval.go's
// explicit obj.method(args) call syntax — real integration points for
// handing Go structs to the engine (see tebex_fixture_test.go for the
// storefront-shaped version of this), but not exercised at this
// package's unit level before this file existed.

type widget struct {
	Name string
}

// Permalink is a zero-arg, one-return method — the exact shape
// resolveAttr's callZeroArgAttrMethod exists to let bare `w.Permalink`
// reach without parens.
func (w widget) Permalink() string { return "/widgets/" + w.Name }

// Greet takes an argument, so it can only be reached via explicit
// obj.method(args) call syntax (evalGetAttr -> callAttr -> callMethod),
// never as a bare attribute.
func (w widget) Greet(greeting string) string { return greeting + ", " + w.Name }

// Add exercises callMethod's numeric argument conversion: a Sapling
// int64 literal passed where the method wants a plain int.
func (w widget) Add(a, b int) int { return a + b }

func TestStructFieldAccess(t *testing.T) {
	got := mustRenderExpr(t, "w.Name", map[string]any{"w": widget{Name: "gizmo"}})
	if got != "gizmo" {
		t.Errorf("w.Name = %q, want gizmo", got)
	}
}

func TestStructFieldAccessThroughPointer(t *testing.T) {
	got := mustRenderExpr(t, "w.Name", map[string]any{"w": &widget{Name: "gizmo"}})
	if got != "gizmo" {
		t.Errorf("(&w).Name = %q, want gizmo", got)
	}
}

func TestZeroArgMethodAsBareAttribute(t *testing.T) {
	got := mustRenderExpr(t, "w.Permalink", map[string]any{"w": widget{Name: "gizmo"}})
	if got != "/widgets/gizmo" {
		t.Errorf("w.Permalink (no parens) = %q, want /widgets/gizmo", got)
	}
}

func TestMethodCallWithArgs(t *testing.T) {
	got := mustRenderExpr(t, `w.Greet("Hi")`, map[string]any{"w": widget{Name: "gizmo"}})
	if got != "Hi, gizmo" {
		t.Errorf(`w.Greet("Hi") = %q, want "Hi, gizmo"`, got)
	}
}

func TestMethodCallNumericArgConversion(t *testing.T) {
	// Template numeric literals are int64/float64; Add wants plain int.
	// callMethod must convert, not fail.
	got := mustRenderExpr(t, "w.Add(2, 3)", map[string]any{"w": widget{Name: "gizmo"}})
	if got != "5" {
		t.Errorf("w.Add(2, 3) = %q, want 5", got)
	}
}

func TestMethodCallUnknownMethod(t *testing.T) {
	if _, err := renderExpr(t, "w.NoSuchMethod()", map[string]any{"w": widget{Name: "gizmo"}}); err == nil {
		t.Fatal("expected an error calling an unknown method")
	}
}

func TestMethodCallOnNil(t *testing.T) {
	if _, err := renderExpr(t, "w.Greet(\"hi\")", map[string]any{"w": nil}); err == nil {
		t.Fatal("expected an error calling a method on nil")
	}
}

func TestNilPointerFieldAccess(t *testing.T) {
	// A nil *widget must resolve to "not found" (false), not panic.
	var w *widget
	got := mustRenderExpr(t, "w.Name is defined", map[string]any{"w": w})
	if got != "false" {
		t.Errorf("nil pointer field access = %q, want false, not a panic", got)
	}
}

func TestTypedIntKeyMapAccess(t *testing.T) {
	// A Go map[int]string, indexed by a Sapling int64 literal — exercises
	// mapIndex's numeric-kind key conversion (isNumericKind).
	m := map[int]string{1: "one", 2: "two"}
	got := mustRenderExpr(t, "m[1]", map[string]any{"m": m})
	if got != "one" {
		t.Errorf("map[int]string indexed by an int64 literal = %q, want one", got)
	}
}

func TestTypedIntKeyMapAccessMiss(t *testing.T) {
	m := map[int]string{1: "one"}
	got := mustRenderExpr(t, "m[99] is defined", map[string]any{"m": m})
	if got != "false" {
		t.Errorf("missing typed map key = %q, want false", got)
	}
}

func TestAttrGetterBlocksMethodCallSyntax(t *testing.T) {
	// callAttr's documented rule: a type that implements AttrGetter
	// can't also be reached via obj.method(args) reflection, even if it
	// happens to have a same-named Go method.
	got := mustRenderExpr(t, "s.name", map[string]any{"s": attrGetterStore{Name: "acme"}})
	if got != "acme" {
		t.Errorf("AttrGetter attribute access = %q, want acme", got)
	}
	if _, err := renderExpr(t, "s.Method()", map[string]any{"s": attrGetterStore{Name: "acme"}}); err == nil {
		t.Fatal("expected an error: AttrGetter types must not be reachable via obj.method() call syntax")
	}
}

type attrGetterStore struct{ Name string }

func (s attrGetterStore) GetAttr(name string) (any, bool) {
	if name == "name" {
		return s.Name, true
	}
	return nil, false
}

// Method exists so TestAttrGetterBlocksMethodCallSyntax can prove it's
// unreachable through the engine despite existing on the Go type.
func (s attrGetterStore) Method() string { return "should not be reachable" }

var _ sapling.AttrGetter = attrGetterStore{}

// Sum exercises callMethod's variadic handling.
func (w widget) Sum(base int, more ...int) int {
	for _, n := range more {
		base += n
	}
	return base
}

// TestMethodCallWrongArguments confirms a call a Go method can't accept is
// a template error with a line number. It used to panic inside reflect,
// taking the whole program down.
func TestMethodCallWrongArguments(t *testing.T) {
	vars := map[string]any{"w": widget{Name: "gizmo"}}
	for expr, want := range map[string]string{
		"w.Greet()":                         `method "Greet" expects 1 argument(s), got 0`,
		"w.Greet('a', 'b')":                 `method "Greet" expects 1 argument(s), got 2`,
		"w.Permalink('a')":                  `method "Permalink" expects 0 argument(s), got 1`,
		"w.Sum()":                           `method "Sum" expects at least 1 argument(s), got 0`,
		"w.Add('x', 2)":                     `method "Add": argument 1: cannot use string as int`,
		"w.Sum(1, 2, 'x')":                  `method "Sum": argument 3: cannot use string as int`,
		"attribute(w, 'Greet', ['a', 'b'])": `method "Greet" expects 1 argument(s), got 2`,
	} {
		out, err := renderExpr(t, expr, vars)
		if err == nil {
			t.Errorf("%s = %q, want an error", expr, out)
			continue
		}
		if !strings.Contains(err.Error(), want) {
			t.Errorf("%s: err = %q, want it to contain %q", expr, err, want)
		}
	}
}

func TestMethodCallVariadic(t *testing.T) {
	vars := map[string]any{"w": widget{Name: "gizmo"}}
	for expr, want := range map[string]string{
		"w.Sum(1)":          "1",
		"w.Sum(1, 2, 3)":    "6",
		"w.Sum(1, 2, null)": "3", // null is the parameter type's zero value, as for any other parameter
	} {
		if got := mustRenderExpr(t, expr, vars); got != want {
			t.Errorf("%s = %q, want %q", expr, got, want)
		}
	}
}
