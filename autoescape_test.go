package sapling_test

import (
	"testing"

	"github.com/tbxkit/sapling"
)

// TestAutoescapeDefault confirms {{ }} output is HTML-escaped by default —
// the behavior real Tebex themes are written against: they explicitly mark
// trusted HTML blocks with |raw (e.g. {{ store.css|raw }}), which only
// makes sense if plain {{ value }} output is escaped.
func TestAutoescapeDefault(t *testing.T) {
	loader := sapling.MapLoader{"t.twig": `{{ name }}`}
	eng := sapling.New(loader)

	out := mustRender(t, eng, "t.twig", map[string]any{"name": `Joe's Shop & <Fun> "Stuff"`})
	want := `Joe&#39;s Shop &amp; &lt;Fun&gt; &#34;Stuff&#34;`
	if out != want {
		t.Errorf("t.twig = %q, want %q", out, want)
	}
}

// TestAutoescapeRawBypasses confirms |raw opts a value out of escaping,
// matching every real-theme use of {{ x|raw }} for pre-rendered HTML.
func TestAutoescapeRawBypasses(t *testing.T) {
	loader := sapling.MapLoader{"t.twig": `{{ html|raw }}`}
	eng := sapling.New(loader)

	out := mustRender(t, eng, "t.twig", map[string]any{"html": `<b>bold</b> & fancy`})
	if out != `<b>bold</b> & fancy` {
		t.Errorf("t.twig = %q, want raw passthrough", out)
	}
}

// TestAutoescapeExplicitEscapeFilter confirms |escape and |e produce
// escaped output and, since they mark the result as already-safe, are not
// escaped a second time by the print itself.
func TestAutoescapeExplicitEscapeFilter(t *testing.T) {
	loader := sapling.MapLoader{
		"escape.twig": `{{ name|escape }}`,
		"e.twig":      `{{ name|e }}`,
	}
	eng := sapling.New(loader)
	vars := map[string]any{"name": `A & B`}

	want := `A &amp; B`
	if out := mustRender(t, eng, "escape.twig", vars); out != want {
		t.Errorf("escape.twig = %q, want %q", out, want)
	}
	if out := mustRender(t, eng, "e.twig", vars); out != want {
		t.Errorf("e.twig = %q, want %q", out, want)
	}
}

// TestWithAutoescapeFalse confirms the engine-wide opt-out restores
// pre-Phase-1 unescaped output, for non-HTML use (e.g. plain text
// templates) or engines that want to disable it entirely.
func TestWithAutoescapeFalse(t *testing.T) {
	loader := sapling.MapLoader{"t.twig": `{{ name }}`}
	eng := sapling.New(loader, sapling.WithAutoescape(false))

	out := mustRender(t, eng, "t.twig", map[string]any{"name": `A & B`})
	if out != `A & B` {
		t.Errorf("t.twig = %q, want unescaped %q", out, `A & B`)
	}
}

// TestAutoescapeNoDoubleEscapeOnParentCall guards against a specific trap
// introduced by autoescaping: parent() re-renders the parent block's body
// into a string that the caller then typically prints again (e.g. `Not
// {{ parent() }}`). The parent block's own {{ raw_amp }} already went
// through escaping once when it was rendered; printing the string
// parent() returns must not escape it a second time. (The parent block
// deliberately contains an expression, not literal text — literal
// template text is never escaped in the first place, so it wouldn't
// exercise this trap.)
func TestAutoescapeNoDoubleEscapeOnParentCall(t *testing.T) {
	loader := sapling.MapLoader{
		"base.twig": `{% block title %}{{ raw_amp }}{% endblock %}`,
		"child.twig": `{% extends "base.twig" %}
{% block title %}Not {{ parent() }}{% endblock %}`,
	}
	eng := sapling.New(loader)

	out := mustRender(t, eng, "child.twig", map[string]any{"raw_amp": "A & B"})
	want := "Not A &amp; B"
	if out != want {
		t.Errorf("child.twig = %q, want %q (parent() output must not be double-escaped)", out, want)
	}
}

// TestAutoescapeNoDoubleEscapeOnMacroCall is the same trap for macro
// output: the macro body's own {{ }} already escaped its content, so the
// string the macro call returns must not be escaped again when printed.
func TestAutoescapeNoDoubleEscapeOnMacroCall(t *testing.T) {
	loader := sapling.MapLoader{
		"macros.twig": `{% macro greet(name) %}Hello {{ name }}{% endmacro %}`,
		"t.twig": `{% import "macros.twig" as m %}
{{ m.greet(name) }}`,
	}
	eng := sapling.New(loader)

	out := mustRender(t, eng, "t.twig", map[string]any{"name": "A & B"})
	if out != "\nHello A &amp; B" {
		t.Errorf("t.twig = %q, want %q", out, "\nHello A &amp; B")
	}
}

// TestAutoescapeFilterChainAfterRaw confirms a non-escaping-aware filter
// applied after |raw still sees plain text content (the safety marker
// doesn't need to survive that — only |raw/|escape/|e themselves mark
// output safe), matching the engine's intentionally simple (not
// context-aware) autoescaping model documented on safeHTML.
func TestAutoescapeFilterChainAfterRaw(t *testing.T) {
	loader := sapling.MapLoader{"t.twig": `{{ html|raw|upper }}`}
	eng := sapling.New(loader)

	out := mustRender(t, eng, "t.twig", map[string]any{"html": "<b>hi</b>"})
	// upper() is not escaping-aware, so its output goes through the
	// normal (autoescaped) print path — this documents that behavior
	// rather than asserting it's ideal.
	want := "&lt;B&gt;HI&lt;/B&gt;"
	if out != want {
		t.Errorf("t.twig = %q, want %q", out, want)
	}
}
