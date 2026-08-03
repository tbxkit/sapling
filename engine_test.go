package sapling_test

import (
	"strings"
	"testing"

	"github.com/tbxkit/sapling"
)

type kv struct {
	Key   string
	Value int
}

func mustRender(t *testing.T, eng *sapling.Sapling, name string, vars map[string]any) string {
	t.Helper()
	out, err := eng.RenderString(name, vars)
	if err != nil {
		t.Fatalf("render %s: %v", name, err)
	}
	return out
}

func assertContains(t *testing.T, out, want string) {
	t.Helper()
	if !strings.Contains(out, want) {
		t.Errorf("expected output to contain %q, got:\n%s", want, out)
	}
}

func assertNotContains(t *testing.T, out, notWant string) {
	t.Helper()
	if strings.Contains(out, notWant) {
		t.Errorf("expected output NOT to contain %q, got:\n%s", notWant, out)
	}
}

func newTestEngine() *sapling.Sapling {
	return sapling.New(sapling.NewFilesystemLoader("testdata"))
}

// main.txt.twig extends base.txt.twig and uses parts.txt.twig: verifies
// block override, inheriting unoverridden parent blocks, and pulling in
// blocks via `use`.
func TestExtendsAndUse(t *testing.T) {
	eng := newTestEngine()
	out := mustRender(t, eng, "main.txt.twig", nil)

	assertContains(t, out, "This is a document.")
	assertContains(t, out, "Hello")                         // overridden title
	assertContains(t, out, "An introduction to the topic.") // inherited from base
	assertContains(t, out, "The body of this topic.")       // inherited from base
	assertContains(t, out, "Another section")               // pulled in via use
	assertContains(t, out, "Some extra information.")       // pulled in via use
	assertContains(t, out, "Still nobody knows.")           // overridden conclusion
	assertContains(t, out, "Some kind of footer.")          // inherited from base
}

// parent.txt.twig exercises parent(): title concatenates with the base
// block's content, while blocks that redefine (shadow) a used block and
// then call parent() should climb past the used definition straight to
// the base template's (empty) definition.
func TestParentCall(t *testing.T) {
	eng := newTestEngine()
	out := mustRender(t, eng, "parent.txt.twig", nil)

	assertContains(t, out, "This is a document.")
	assertContains(t, out, "Not A title")      // "Not " + parent() -> base's "A title"
	assertContains(t, out, "Testing parent()") // literal text, not a call
	assertContains(t, out, "This is a test")

	// secondary_title/secondary_body/conclusion/footer are redefined
	// (shadowing the `use`d parts.txt.twig blocks) and call parent() or
	// are empty, so parts.txt.twig's and base's non-empty text must not
	// leak through.
	assertNotContains(t, out, "Another section")
	assertNotContains(t, out, "Some extra information.")
	assertNotContains(t, out, "A conclusion.")
	assertNotContains(t, out, "Some kind of footer.")
}

// other.txt.twig exercises `import ... as` and `from ... import`, calling
// the same macro both ways, including `for key, val in seq` unpacking
// over a slice of structs accessed via .Key/.Value.
func TestImportAndMacros(t *testing.T) {
	eng := newTestEngine()
	vars := map[string]any{
		"title_first":  "First Section",
		"title_second": "Second Section",
		"value_first":  []kv{{Key: "a", Value: 1}, {Key: "b", Value: 2}},
		"value_second": []kv{{Key: "c", Value: 3}},
	}
	out := mustRender(t, eng, "other.txt.twig", vars)

	assertContains(t, out, "First Section")
	assertContains(t, out, "Second Section")
	assertContains(t, out, "a: 1 (0)")
	assertContains(t, out, "b: 2 (1)")
	assertContains(t, out, "c: 3 (0)")
}

// A handful of direct, whitespace-insensitive checks on core language
// features not exercised by the testdata fixtures: control flow,
// operators, and filters.
func TestCoreLanguageFeatures(t *testing.T) {
	loader := sapling.MapLoader{
		"if.twig":     "{% if x > 5 %}big{% elseif x > 0 %}small{% else %}non-positive{% endif %}",
		"for.twig":    "{% for i in 1..3 %}{{ i }}{% endfor %}",
		"filter.twig": "{{ name|upper }} has {{ items|length }} items: {{ items|join(', ') }}",
		"set.twig":    "{% set greeting = 'hi ' ~ name %}{{ greeting }}",
	}
	eng := sapling.New(loader)

	if out := mustRender(t, eng, "if.twig", map[string]any{"x": 10}); out != "big" {
		t.Errorf("if.twig(x=10) = %q, want %q", out, "big")
	}
	if out := mustRender(t, eng, "if.twig", map[string]any{"x": 2}); out != "small" {
		t.Errorf("if.twig(x=2) = %q, want %q", out, "small")
	}
	if out := mustRender(t, eng, "if.twig", map[string]any{"x": -1}); out != "non-positive" {
		t.Errorf("if.twig(x=-1) = %q, want %q", out, "non-positive")
	}
	if out := mustRender(t, eng, "for.twig", nil); out != "123" {
		t.Errorf("for.twig = %q, want %q", out, "123")
	}
	if out := mustRender(t, eng, "filter.twig", map[string]any{"name": "ada", "items": []any{"x", "y"}}); out != "ADA has 2 items: x, y" {
		t.Errorf("filter.twig = %q", out)
	}
	if out := mustRender(t, eng, "set.twig", map[string]any{"name": "world"}); out != "hi world" {
		t.Errorf("set.twig = %q", out)
	}
}

// TestNumericStringCoercion locks in PHP/Twig's loose "numeric string"
// arithmetic and comparison semantics: real Tebex theme code multiplies
// an int directly by the *string* a formatting filter produces —
// checkout.html's {{ package.quantity * package.price|money }}, where
// |money returns e.g. "4.99" — and PHP-backed Twig coerces that back
// into a number rather than erroring, unlike Go's own strict typing.
// Non-numeric strings must still behave as before (no coercion, no
// panic, same error/comparison path as any other non-numeric value).
func TestNumericStringCoercion(t *testing.T) {
	loader := sapling.MapLoader{
		"mul.twig":        `{{ qty * price }}`,
		"eq.twig":         `{{ a == b }}`,
		"cmp.twig":        `{{ a > b }}`,
		"nonNumeric.twig": `{{ n == "abc" }}`,
	}
	eng := sapling.New(loader)

	if out := mustRender(t, eng, "mul.twig", map[string]any{"qty": 3, "price": "4.99"}); out != "14.97" {
		t.Errorf("qty(3) * price(%q) = %q, want %q", "4.99", out, "14.97")
	}
	if out := mustRender(t, eng, "eq.twig", map[string]any{"a": "04", "b": "4"}); out != "true" {
		t.Errorf(`"04" == "4" = %q, want %q (PHP-style numeric string equality)`, out, "true")
	}
	// "10" > "9" is false lexicographically but true numerically — PHP
	// (and therefore real Twig) compares numeric strings numerically.
	if out := mustRender(t, eng, "cmp.twig", map[string]any{"a": "10", "b": "9"}); out != "true" {
		t.Errorf(`"10" > "9" = %q, want %q (PHP-style numeric string comparison)`, out, "true")
	}
	// A non-numeric string must not be coerced; it still compares (or
	// fails to) exactly as before this change.
	if out := mustRender(t, eng, "nonNumeric.twig", map[string]any{"n": 5}); out != "false" {
		t.Errorf(`5 == "abc" = %q, want %q`, out, "false")
	}
	if _, err := eng.RenderString("mul.twig", map[string]any{"qty": 3, "price": "not-a-number"}); err == nil {
		t.Error("expected an error multiplying by a non-numeric string, got nil")
	}
}
