package tebextheme_test

import (
	"testing"

	"github.com/tbxkit/sapling"
	"github.com/tbxkit/sapling/tebextheme"
)

func mustRender(t *testing.T, eng *sapling.Sapling, name string, vars map[string]any) string {
	t.Helper()
	out, err := eng.RenderString(name, vars)
	if err != nil {
		t.Fatalf("render %s: %v", name, err)
	}
	return out
}

// TestMoneyFilter checks the exact behavior Tebex's own docs document:
// {{ 1|money }} -> "1.00" — plain 2-decimal formatting.
func TestMoneyFilter(t *testing.T) {
	loader := sapling.MapLoader{"t.twig": `{{ 1|money }}`}
	eng := sapling.New(loader)
	tebextheme.Register(eng, tebextheme.Options{})

	if out := mustRender(t, eng, "t.twig", nil); out != "1.00" {
		t.Errorf("1|money = %q, want %q", out, "1.00")
	}
}

// TestMoneyFilterOnArbitraryData confirms the filter works on plain
// numeric values regardless of where they came from — a map, a struct
// field, an SDK model — since this package never owns the data shape
// itself, only the formatting.
func TestMoneyFilterOnArbitraryData(t *testing.T) {
	loader := sapling.MapLoader{"t.twig": `{{ package.price|money }}`}
	eng := sapling.New(loader)
	tebextheme.Register(eng, tebextheme.Options{})

	out := mustRender(t, eng, "t.twig", map[string]any{
		"package": map[string]any{"price": 19.5},
	})
	if out != "19.50" {
		t.Errorf("package.price|money = %q, want %q", out, "19.50")
	}
}

// TestAssetFunc checks asset() joins against the configured base URL.
func TestAssetFunc(t *testing.T) {
	loader := sapling.MapLoader{
		"withBase.twig": `{{ asset("style.css") }}`,
		"noBase.twig":   `{{ asset("style.css") }}`,
	}
	eng := sapling.New(loader)
	tebextheme.Register(eng, tebextheme.Options{AssetBaseURL: "https://cdn.example.com/assets"})

	if out := mustRender(t, eng, "withBase.twig", nil); out != "https://cdn.example.com/assets/style.css" {
		t.Errorf("asset() = %q", out)
	}

	engNoBase := sapling.New(loader)
	tebextheme.Register(engNoBase, tebextheme.Options{})
	if out := mustRender(t, engNoBase, "noBase.twig", nil); out != "/style.css" {
		t.Errorf("asset() with no base = %q, want %q", out, "/style.css")
	}
}

// TestConfigFunc checks config() looks values up from the supplied map,
// mirroring {{ config("header-colour") }}.
func TestConfigFunc(t *testing.T) {
	loader := sapling.MapLoader{"t.twig": `{{ config("header-colour") }}|{{ config("missing")|default("none") }}`}
	eng := sapling.New(loader)
	tebextheme.Register(eng, tebextheme.Options{Config: map[string]any{"header-colour": "blue"}})

	if out := mustRender(t, eng, "t.twig", nil); out != "blue|none" {
		t.Errorf("config() = %q, want %q", out, "blue|none")
	}
}

// TestTranslateFunc checks __() looks up the dictionary and falls back to
// the key itself when untranslated, matching {{ __('Redeem coupons / gift cards') }}.
func TestTranslateFunc(t *testing.T) {
	loader := sapling.MapLoader{"t.twig": `{{ __("Redeem") }}|{{ __("Untranslated Key") }}`}
	eng := sapling.New(loader)
	tebextheme.Register(eng, tebextheme.Options{Translations: map[string]string{"Redeem": "Einlösen"}})

	if out := mustRender(t, eng, "t.twig", nil); out != "Einlösen|Untranslated Key" {
		t.Errorf("__() = %q", out)
	}
}

// TestPluralFunc checks _p() substitutes :count, matching
// {{ _p(":count items", count) }}.
func TestPluralFunc(t *testing.T) {
	loader := sapling.MapLoader{"t.twig": `{{ _p(":count items", count) }}`}
	eng := sapling.New(loader)
	tebextheme.Register(eng, tebextheme.Options{})

	if out := mustRender(t, eng, "t.twig", map[string]any{"count": 3}); out != "3 items" {
		t.Errorf("_p() = %q, want %q", out, "3 items")
	}
}
