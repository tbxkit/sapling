package sapling_test

import (
	"strings"
	"testing"

	"github.com/tbxkit/sapling"
)

// This file exercises lexer.go's comment handling and whitespace-control
// trimming ({%- -%}, {{- -}}, {#- -#}) — real Twig syntax heavily used
// in real themes to keep generated HTML clean, but never exercised by
// any other test in the suite before this file existed — plus the
// lexer's error paths (unclosed tag/comment, unterminated string,
// unexpected character).

func renderSrc(t *testing.T, src string, vars map[string]any) (string, error) {
	t.Helper()
	loader := sapling.MapLoader{"t.twig": src}
	eng := sapling.New(loader)
	return eng.RenderString("t.twig", vars)
}

func mustRenderSrc(t *testing.T, src string, vars map[string]any) string {
	t.Helper()
	out, err := renderSrc(t, src, vars)
	if err != nil {
		t.Fatalf("render %q: %v", src, err)
	}
	return out
}

// --- comments ---

func TestComment(t *testing.T) {
	if got := mustRenderSrc(t, "a{# a comment #}b", nil); got != "ab" {
		t.Errorf("comment = %q, want ab", got)
	}
}

func TestCommentProducesNoOutputEvenWithExpressionLikeContent(t *testing.T) {
	// Comment bodies aren't parsed as expressions at all — {{ }} inside
	// one must not be evaluated.
	if got := mustRenderSrc(t, "x{# {{ 1/0 }} #}y", nil); got != "xy" {
		t.Errorf("comment with expression-like content = %q, want xy (never evaluated)", got)
	}
}

func TestCommentSpansNewlinesWithoutBreakingLineNumbers(t *testing.T) {
	src := "a\n{# line 2\nline 3\nline 4 #}\n{{ 1/0 }}"
	_, err := renderSrc(t, src, nil)
	if err == nil {
		t.Fatal("expected a division-by-zero error")
	}
	// The division is on line 5 (1-indexed): a, {#.., line3, line4 #}, {{1/0}}.
	if !strings.Contains(err.Error(), "line 5:") {
		t.Errorf("err = %q, want it to report line 5 (comment must not desync line counting)", err)
	}
}

func TestCommentTrimLeft(t *testing.T) {
	if got := mustRenderSrc(t, "a   {#- comment #}b", nil); got != "ab" {
		t.Errorf("{#- trim-left comment = %q, want ab", got)
	}
}

func TestCommentTrimRight(t *testing.T) {
	if got := mustRenderSrc(t, "a{# comment -#}   b", nil); got != "ab" {
		t.Errorf("-#} trim-right comment = %q, want ab", got)
	}
}

func TestUnclosedComment(t *testing.T) {
	if _, err := renderSrc(t, "a{# never closed", nil); err == nil {
		t.Fatal("expected an error for an unclosed comment")
	}
}

// --- tag whitespace control ---

func TestVarTagTrimLeft(t *testing.T) {
	got := mustRenderSrc(t, "a   {{- x }}", map[string]any{"x": "Y"})
	if got != "aY" {
		t.Errorf("{{- trim-left = %q, want aY", got)
	}
}

func TestVarTagTrimRight(t *testing.T) {
	got := mustRenderSrc(t, "{{ x -}}   b", map[string]any{"x": "Y"})
	if got != "Yb" {
		t.Errorf("-}} trim-right = %q, want Yb", got)
	}
}

func TestBlockTagTrimBothSides(t *testing.T) {
	// The canonical real-world use: a for loop with whitespace control on
	// both tags so the loop's own indentation/newlines don't leak into
	// output.
	src := "<ul>\n  {%- for i in [1, 2, 3] -%}\n  <li>{{ i }}</li>\n  {%- endfor -%}\n</ul>"
	got := mustRenderSrc(t, src, nil)
	want := "<ul><li>1</li><li>2</li><li>3</li></ul>"
	if got != want {
		t.Errorf("whitespace-controlled for loop = %q, want %q", got, want)
	}
}

func TestUnclosedTag(t *testing.T) {
	if _, err := renderSrc(t, "{{ x", nil); err == nil {
		t.Fatal("expected an error for an unclosed {{ tag")
	}
	if _, err := renderSrc(t, "{% if x %}body", nil); err == nil {
		t.Fatal("expected an error for an unclosed {% if with no {% endif %}")
	}
}

// --- string literals ---

func TestStringEscapes(t *testing.T) {
	// |raw isolates string-literal escape parsing from autoescaping
	// (already covered by autoescape_test.go) — without it, "it's" would
	// correctly come out HTML-escaped as it&#39;s, which would be testing
	// the wrong thing here.
	if got := mustRenderSrc(t, `{{ "a\nb"|raw }}`, nil); got != "a\nb" {
		t.Errorf(`"a\n b" = %q, want a literal newline`, got)
	}
	if got := mustRenderSrc(t, `{{ "a\tb"|raw }}`, nil); got != "a\tb" {
		t.Errorf(`"a\t b" = %q, want a literal tab`, got)
	}
	if got := mustRenderSrc(t, `{{ 'it\'s'|raw }}`, nil); got != "it's" {
		t.Errorf(`'it\'s' = %q, want "it's"`, got)
	}
}

func TestUnterminatedStringLiteral(t *testing.T) {
	if _, err := renderSrc(t, `{{ "never closed }}`, nil); err == nil {
		t.Fatal("expected an error for an unterminated string literal")
	}
}

func TestUnexpectedCharacter(t *testing.T) {
	if _, err := renderSrc(t, "{{ x @ y }}", nil); err == nil {
		t.Fatal("expected an error for an unexpected character '@'")
	}
}
