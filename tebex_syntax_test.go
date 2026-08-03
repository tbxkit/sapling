package sapling_test

import (
	"strconv"
	"testing"
	"time"

	"github.com/tbxkit/sapling"
)

// --- slice syntax ---

// TestIndexingRegression locks in that plain `expr[i]` / `expr["key"]`
// access (maps, slices, strings) is unaffected by adding slice-syntax
// parsing to the same `[` postfix position.
func TestIndexingRegression(t *testing.T) {
	loader := sapling.MapLoader{
		"str.twig":   `{{ s[1] }}`,
		"slice.twig": `{{ items[2] }}`,
		"map.twig":   `{{ m["b"] }}`,
		"dyn.twig":   `{{ m[key] }}`,
	}
	eng := sapling.New(loader)

	if out := mustRender(t, eng, "str.twig", map[string]any{"s": "hello"}); out != "e" {
		t.Errorf("str.twig = %q, want %q", out, "e")
	}
	if out := mustRender(t, eng, "slice.twig", map[string]any{"items": []any{"a", "b", "c"}}); out != "c" {
		t.Errorf("slice.twig = %q, want %q", out, "c")
	}
	if out := mustRender(t, eng, "map.twig", map[string]any{"m": map[string]any{"a": 1, "b": 2}}); out != "2" {
		t.Errorf("map.twig = %q, want %q", out, "2")
	}
	if out := mustRender(t, eng, "dyn.twig", map[string]any{"m": map[string]any{"a": 1, "b": 2}, "key": "a"}); out != "1" {
		t.Errorf("dyn.twig = %q, want %q", out, "1")
	}
}

// TestSliceSyntax exercises all four slice-notation shapes Twig supports —
// [start:length], [:length], [start:], [:] — over both a string and a
// sequence, checking they match the pre-existing `slice` filter's own
// (start, length) semantics exactly (slice syntax is parsed straight into
// a `slice` filter call; this both confirms the desugaring and guards
// against the two ever drifting apart).
func TestSliceSyntax(t *testing.T) {
	loader := sapling.MapLoader{
		"startLength.twig": `{{ s[1:3] }}`,
		"lengthOnly.twig":  `{{ s[:3] }}`,
		"startOnly.twig":   `{{ s[1:] }}`,
		"full.twig":        `{{ s[:] }}`,

		"seqStartLength.twig": `{{ items[1:3]|join(',') }}`,
		"seqLengthOnly.twig":  `{{ items[:2]|join(',') }}`,
		"seqStartOnly.twig":   `{{ items[2:]|join(',') }}`,
		"seqFull.twig":        `{{ items[:]|join(',') }}`,

		"equivFilter.twig": `{{ s|slice(1, 3) }}`,
	}
	eng := sapling.New(loader)
	vars := map[string]any{"s": "hello", "items": []any{"a", "b", "c", "d", "e"}}

	cases := map[string]string{
		"startLength.twig": "ell",
		"lengthOnly.twig":  "hel",
		"startOnly.twig":   "ello",
		"full.twig":        "hello",

		"seqStartLength.twig": "b,c,d",
		"seqLengthOnly.twig":  "a,b",
		"seqStartOnly.twig":   "c,d,e",
		"seqFull.twig":        "a,b,c,d,e",
	}
	for name, want := range cases {
		if out := mustRender(t, eng, name, vars); out != want {
			t.Errorf("%s = %q, want %q", name, out, want)
		}
	}

	// [1:3] must produce byte-for-byte the same result as the equivalent
	// explicit |slice(1, 3) call.
	sliceOut := mustRender(t, eng, "startLength.twig", vars)
	filterOut := mustRender(t, eng, "equivFilter.twig", vars)
	if sliceOut != filterOut {
		t.Errorf("s[1:3] = %q, but s|slice(1,3) = %q; slice syntax should desugar identically", sliceOut, filterOut)
	}
}

// TestSliceSyntaxOnGetAttrChain confirms slice syntax composes with normal
// attribute access, matching real theme usage like `package.name[:20]`.
func TestSliceSyntaxOnGetAttrChain(t *testing.T) {
	loader := sapling.MapLoader{"pkg.twig": `{{ package.name[:20] }}`}
	eng := sapling.New(loader)

	out := mustRender(t, eng, "pkg.twig", map[string]any{
		"package": map[string]any{"name": "Diamond VIP Rank Ultra Supreme Bundle"},
	})
	if out != "Diamond VIP Rank Ult" {
		t.Errorf("pkg.twig = %q, want %q", out, "Diamond VIP Rank Ult")
	}

	// A name shorter than the slice length must not be padded or error.
	short := mustRender(t, eng, "pkg.twig", map[string]any{
		"package": map[string]any{"name": "VIP"},
	})
	if short != "VIP" {
		t.Errorf("pkg.twig(short) = %q, want %q", short, "VIP")
	}
}

// --- PHP/Twig date formatting ---

// TestPHPDateFormat checks the date filter against PHP/Twig-style format
// tokens — the dialect real Tebex themes are authored against (Tebex's own
// docs example is `{{ now|date('Y-m-d') }}`) — rather than Go's
// reference-time layout. Expected values are derived from t.Format with the
// equivalent Go layout so this doesn't depend on manually worked-out
// calendar facts for the fixed instant below.
func TestPHPDateFormat(t *testing.T) {
	// A fixed instant, not time.Now(), for determinism. UTC avoids
	// timezone-dependent tokens depending on the test machine's locale.
	when := time.Date(2024, time.March, 5, 14, 7, 9, 0, time.UTC)

	loader := sapling.MapLoader{
		"ymd.twig":   `{{ d|date("Y-m-d") }}`,
		"dmy.twig":   `{{ d|date("d/m/Y") }}`,
		"time.twig":  `{{ d|date("H:i:s") }}`,
		"year.twig":  `{{ d|date("Y") }}`,
		"named.twig": `{{ d|date("D, d M Y") }}`,
		"full.twig":  `{{ d|date("l jS F Y") }}`,
	}
	eng := sapling.New(loader)
	vars := map[string]any{"d": when}

	cases := map[string]string{
		"ymd.twig":   when.Format("2006-01-02"),
		"dmy.twig":   when.Format("02/01/2006"),
		"time.twig":  when.Format("15:04:05"),
		"year.twig":  when.Format("2006"),
		"named.twig": when.Format("Mon, 02 Jan 2006"),
		// day 5 -> "5th"; cross-checked against Go's own weekday/month names.
		"full.twig": when.Format("Monday") + " 5th " + when.Format("January 2006"),
	}
	for name, want := range cases {
		if out := mustRender(t, eng, name, vars); out != want {
			t.Errorf("%s = %q, want %q", name, out, want)
		}
	}
}

// TestPHPDateFormatDefault confirms the no-argument `date` filter default
// still produces an ISO-style Y-m-d date (matching the previous Go-layout
// default's visible output), now via the PHP-token translator.
func TestPHPDateFormatDefault(t *testing.T) {
	when := time.Date(2024, time.March, 5, 0, 0, 0, 0, time.UTC)
	loader := sapling.MapLoader{"d.twig": `{{ d|date }}`}
	eng := sapling.New(loader)

	out := mustRender(t, eng, "d.twig", map[string]any{"d": when})
	if out != "2024-03-05" {
		t.Errorf("d|date (default) = %q, want %q", out, "2024-03-05")
	}
}

// TestDateFunctionWithFormat mirrors the example theme's footer usage,
// `{{ date()|date("Y") }}`, confirming the date() function composes with
// the now-PHP-format-aware date filter.
func TestDateFunctionWithFormat(t *testing.T) {
	loader := sapling.MapLoader{"year.twig": `{{ date()|date("Y") }}`}
	eng := sapling.New(loader)

	out := mustRender(t, eng, "year.twig", nil)
	if out != strconv.Itoa(time.Now().Year()) {
		t.Errorf("date()|date(\"Y\") = %q, want current year %d", out, time.Now().Year())
	}
}

// TestPHPDateFormatEscaping confirms a backslash-escaped literal character
// is emitted as-is rather than interpreted as a format token, matching
// PHP's own date() escaping rule.
func TestPHPDateFormatEscaping(t *testing.T) {
	when := time.Date(2024, time.March, 5, 0, 0, 0, 0, time.UTC)
	loader := sapling.MapLoader{"escaped.twig": `{{ d|date("Y \\Y") }}`}
	eng := sapling.New(loader)

	out := mustRender(t, eng, "escaped.twig", map[string]any{"d": when})
	if out != "2024 Y" {
		t.Errorf("escaped.twig = %q, want %q", out, "2024 Y")
	}
}

// --- combined real-theme-shaped pattern ---

// TestRealTebexThemePatterns renders a template shaped directly after
// constructs pulled from a real, in-production Tebex theme (Aesthe):
// truncating a package name with slice syntax, a PHP-style copyright-year
// date filter, and ordinary attribute/index access alongside both —
// exactly the mix a real `category.html`/`layout.html` pair exercises.
func TestRealTebexThemePatterns(t *testing.T) {
	tpl := `<span class="package-name">{{ package.name[:20] }}</span>
<strong>{{ package.price|default("-") }}</strong>
<p>&copy; {{ year|date("Y") }} {{ store.name }}</p>
<a href="/category/{{ category.id }}">{{ category.name }}</a>`

	loader := sapling.MapLoader{"category.html": tpl}
	eng := sapling.New(loader)

	when := time.Date(2025, time.December, 31, 23, 59, 59, 0, time.UTC)
	out := mustRender(t, eng, "category.html", map[string]any{
		"package":  map[string]any{"name": "Diamond VIP Rank Ultra Supreme Bundle", "price": nil},
		"year":     when,
		"store":    map[string]any{"name": "Acme Game Store"},
		"category": map[string]any{"id": 7, "name": "Ranks"},
	})

	assertContains(t, out, "Diamond VIP Rank Ult")
	assertContains(t, out, "-")
	assertContains(t, out, "2025 Acme Game Store")
	assertContains(t, out, `href="/category/7"`)
	assertContains(t, out, "Ranks")
}
