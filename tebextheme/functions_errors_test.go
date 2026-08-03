package tebextheme_test

import (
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
