package tebextheme_test

import (
	"strings"
	"testing"

	"github.com/tbxkit/sapling"
	"github.com/tbxkit/sapling/tebextheme"
)

// This file exercises the error/edge-case branches functions.go's happy
// path tests (tebextheme_test.go) don't reach — wrong argument types,
// missing arguments, and value edge cases (negative amounts, zero).

func TestMoneyFilterNonNumeric(t *testing.T) {
	loader := sapling.MapLoader{"t.twig": `{{ "not a number"|money }}`}
	eng := sapling.New(loader)
	tebextheme.Register(eng, tebextheme.Options{})
	if _, err := eng.RenderString("t.twig", nil); err == nil {
		t.Fatal("expected an error for money on a non-numeric value")
	}
}

// TestNilRendersEmpty covers a value the theme's data leaves out: money
// and __() render nothing for it instead of aborting the page, and don't
// make up a price or text. The result is an ordinary empty string, so a
// |default fallback still applies.
func TestNilRendersEmpty(t *testing.T) {
	cases := []struct {
		expr string
		want string
	}{
		{"basket.price|money", ""},
		{"null|money", ""},
		{"basket.price|money|default('free')", "free"},
		{"__(page.title)", ""},
		{"__(null)", ""},
		{"__(page.title)|default('Home')", "Home"},
		{"asset(store.logo)", ""}, // not the bare base URL, which is no asset
		{"asset(null)|default('/none.png')", "/none.png"},
		{"_p(page.title, 3)", ""},
		{"_p(':count items', basket.count)", " items"},
	}
	for _, c := range cases {
		eng := sapling.New(sapling.MapLoader{"t.twig": "[{{ " + c.expr + " }}]"})
		tebextheme.Register(eng, tebextheme.Options{Translations: map[string]string{"": "wrong"}})
		if out := mustRender(t, eng, "t.twig", nil); out != "["+c.want+"]" {
			t.Errorf("%s = %q, want %q", c.expr, out, "["+c.want+"]")
		}
	}
}

// TestWrongTypesStillError confirms only nil is let through: any other
// value money or __() can't handle is a mistake in the theme, and is
// reported as one.
func TestWrongTypesStillError(t *testing.T) {
	for _, expr := range []string{
		"''|money", "true|money", "[]|money", "{}|money", "__(5)", "__(true)", "__([])",
		"'9,99'|money", "'9.99 USD'|money", "'nan'|money", "'inf'|money", "'0x10'|money", "'.'|money",
		"asset(true)", "_p(5, 1)",
	} {
		eng := sapling.New(sapling.MapLoader{"t.twig": "{{ " + expr + " }}"})
		tebextheme.Register(eng, tebextheme.Options{})
		if out, err := eng.RenderString("t.twig", nil); err == nil {
			t.Errorf("%s = %q, want an error", expr, out)
		}
	}
}

// TestMoneyFilterNumericString covers a price that arrives as text, as
// JSON prices often do, or that was already formatted once.
func TestMoneyFilterNumericString(t *testing.T) {
	for expr, want := range map[string]string{
		"'9.99'|money":               "9.99",
		"'5'|money":                  "5.00",
		"'-5.5'|money":               "-5.50",
		"' 7.1 '|money":              "7.10",
		"'.5'|money":                 "0.50",
		"9.99|money|money":           "9.99",
		"('2' * 1.5)|money":          "3.00",
		"(1|number_format(2))|money": "1.00",
		"[p, '1']|join('')|money":    "21.00",
		"'1e3'|money":                "1000.00",
	} {
		eng := sapling.New(sapling.MapLoader{"t.twig": "{{ " + expr + " }}"})
		tebextheme.Register(eng, tebextheme.Options{})
		if out := mustRender(t, eng, "t.twig", map[string]any{"p": 2}); out != want {
			t.Errorf("%s = %q, want %q", expr, out, want)
		}
	}
}

// TestUnsupportedFunctions confirms path() and query() fail with an error
// that says why, instead of a guess at what Tebex would print.
func TestUnsupportedFunctions(t *testing.T) {
	for _, name := range []string{"path", "query"} {
		eng := sapling.New(sapling.MapLoader{"t.twig": "{{ " + name + "('page') }}"})
		tebextheme.Register(eng, tebextheme.Options{})
		_, err := eng.RenderString("t.twig", nil)
		if err == nil || !strings.Contains(err.Error(), name+"(): not supported") {
			t.Errorf("%s(): err = %v, want it to say the function is not supported", name, err)
		}
	}
}

func TestMoneyFilterNegativeAndZero(t *testing.T) {
	loader := sapling.MapLoader{"t.twig": `{{ neg|money }} {{ zero|money }}`}
	eng := sapling.New(loader)
	tebextheme.Register(eng, tebextheme.Options{})
	out := mustRender(t, eng, "t.twig", map[string]any{"neg": -5.5, "zero": 0.0})
	if out != "-5.50 0.00" {
		t.Errorf("money on negative/zero = %q, want %q", out, "-5.50 0.00")
	}
}

func TestMoneyFilterIntTypes(t *testing.T) {
	loader := sapling.MapLoader{"t.twig": `{{ a|money }} {{ b|money }}`}
	eng := sapling.New(loader)
	tebextheme.Register(eng, tebextheme.Options{})
	out := mustRender(t, eng, "t.twig", map[string]any{"a": int(5), "b": int64(7)})
	if out != "5.00 7.00" {
		t.Errorf("money on int/int64 = %q, want %q", out, "5.00 7.00")
	}
}

func TestAssetFuncNoArgs(t *testing.T) {
	loader := sapling.MapLoader{"t.twig": `{{ asset() }}`}
	eng := sapling.New(loader)
	tebextheme.Register(eng, tebextheme.Options{})
	if _, err := eng.RenderString("t.twig", nil); err == nil {
		t.Fatal("expected an error for asset() with no arguments")
	}
}

func TestAssetFuncNonStringArg(t *testing.T) {
	loader := sapling.MapLoader{"t.twig": `{{ asset(5) }}`}
	eng := sapling.New(loader)
	tebextheme.Register(eng, tebextheme.Options{})
	if _, err := eng.RenderString("t.twig", nil); err == nil {
		t.Fatal("expected an error for asset() with a non-string argument")
	}
}

func TestAssetFuncBaseURLWithTrailingSlash(t *testing.T) {
	// A theme author is as likely to configure "https://cdn.example.com/"
	// as "https://cdn.example.com" — both must produce exactly one slash
	// before the asset name, not zero or two.
	loader := sapling.MapLoader{"t.twig": `{{ asset("style.css") }}`}
	eng := sapling.New(loader)
	tebextheme.Register(eng, tebextheme.Options{AssetBaseURL: "https://cdn.example.com/"})
	if out := mustRender(t, eng, "t.twig", nil); out != "https://cdn.example.com/style.css" {
		t.Errorf("asset() with a trailing-slash base = %q, want https://cdn.example.com/style.css", out)
	}
}

func TestAssetFuncNameWithLeadingSlash(t *testing.T) {
	loader := sapling.MapLoader{"t.twig": `{{ asset("/style.css") }}`}
	eng := sapling.New(loader)
	tebextheme.Register(eng, tebextheme.Options{AssetBaseURL: "https://cdn.example.com"})
	if out := mustRender(t, eng, "t.twig", nil); out != "https://cdn.example.com/style.css" {
		t.Errorf("asset(with leading slash) = %q, want https://cdn.example.com/style.css", out)
	}
}

func TestConfigFuncNoArgs(t *testing.T) {
	loader := sapling.MapLoader{"t.twig": `{{ config() }}`}
	eng := sapling.New(loader)
	tebextheme.Register(eng, tebextheme.Options{})
	if _, err := eng.RenderString("t.twig", nil); err == nil {
		t.Fatal("expected an error for config() with no arguments")
	}
}

func TestConfigFuncNilMap(t *testing.T) {
	// A theme with no schema.json at all (tebexExtend registers with a
	// nil/empty Config map in that case) — config() must degrade to nil,
	// not panic on a nil map read.
	loader := sapling.MapLoader{"t.twig": `{{ config("anything") is defined }}`}
	eng := sapling.New(loader)
	tebextheme.Register(eng, tebextheme.Options{Config: nil})
	if out := mustRender(t, eng, "t.twig", nil); out != "false" {
		t.Errorf("config() against a nil map = %q, want false (not a panic)", out)
	}
}

func TestTranslateFuncNoArgs(t *testing.T) {
	loader := sapling.MapLoader{"t.twig": `{{ __() }}`}
	eng := sapling.New(loader)
	tebextheme.Register(eng, tebextheme.Options{})
	if _, err := eng.RenderString("t.twig", nil); err == nil {
		t.Fatal("expected an error for __() with no arguments")
	}
}

func TestPluralFuncTooFewArgs(t *testing.T) {
	loader := sapling.MapLoader{"t.twig": `{{ _p(":count items") }}`}
	eng := sapling.New(loader)
	tebextheme.Register(eng, tebextheme.Options{})
	if _, err := eng.RenderString("t.twig", nil); err == nil {
		t.Fatal("expected an error for _p() with only one argument")
	}
}

func TestPluralFuncMultipleCountOccurrences(t *testing.T) {
	loader := sapling.MapLoader{"t.twig": `{{ _p(":count of :count items", 5) }}`}
	eng := sapling.New(loader)
	tebextheme.Register(eng, tebextheme.Options{})
	if out := mustRender(t, eng, "t.twig", nil); out != "5 of 5 items" {
		t.Errorf("_p() with repeated :count = %q, want %q", out, "5 of 5 items")
	}
}
