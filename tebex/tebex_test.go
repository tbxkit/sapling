package tebex_test

import (
	"strings"
	"testing"

	"github.com/tbxkit/sapling"
	"github.com/tbxkit/sapling/tebex"
)

func mustRender(t *testing.T, eng *sapling.Sapling, name string, vars map[string]any) string {
	t.Helper()
	out, err := eng.RenderString(name, vars)
	if err != nil {
		t.Fatalf("render %s: %v", name, err)
	}
	return out
}

// TestStoreBasketPackage renders the same store/basket/package-shaped
// template real Tebex themes use, now against this package's real
// exported types instead of a test-only fixture.
func TestStoreBasketPackage(t *testing.T) {
	tpl := `<h1>{{ store.name }}</h1>
{% for package in basket.packages %}{{ package.name }} - {{ package.price|money }} {{ basket.currency }}
{% endfor %}Total: {{ basket.price|money }}`

	loader := sapling.MapLoader{"basket.twig": tpl}
	eng := sapling.New(loader)
	eng.AddGlobal("store", tebex.Store{Name: "Acme Game Store", Currency: "USD"})
	tebex.Register(eng, tebex.Options{})

	out := mustRender(t, eng, "basket.twig", map[string]any{
		"basket": tebex.Basket{
			Currency: "USD",
			Price:    19.98,
			Packages: []tebex.Package{
				{Name: "Sword of Testing", Price: 4.99},
				{Name: "Shield of Coverage", Price: 14.99},
			},
		},
	})

	assertContains(t, out, "Acme Game Store")
	assertContains(t, out, "Sword of Testing - 4.99 USD")
	assertContains(t, out, "Shield of Coverage - 14.99 USD")
	assertContains(t, out, "Total: 19.98")
}

// TestPackageDiscountAndImage exercises the nested package.discount.* and
// package.image.* attribute chains seen in real category/checkout pages.
func TestPackageDiscountAndImage(t *testing.T) {
	tpl := `{% if package.discount.applied %}<del>{{ package.discount.original|money }}</del>{% endif %}
{{ package.price|money }}
<img src="{{ package.image.url }}">`

	loader := sapling.MapLoader{"pkg.twig": tpl}
	eng := sapling.New(loader)
	tebex.Register(eng, tebex.Options{})

	out := mustRender(t, eng, "pkg.twig", map[string]any{
		"package": tebex.Package{
			Name:     "VIP Rank",
			Price:    9.99,
			Discount: tebex.Discount{Applied: true, Original: 19.99},
			Image:    tebex.Image{URL: "https://example.com/vip.png"},
		},
	})

	assertContains(t, out, "<del>19.99</del>")
	assertContains(t, out, "9.99")
	assertContains(t, out, `src="https://example.com/vip.png"`)
}

// TestBasketLoginState exercises the basket.username/basket.ign login-state
// check real themes use in place of a separate customer object.
func TestBasketLoginState(t *testing.T) {
	tpl := `{% if basket.username %}Welcome, {{ basket.ign }}{% else %}Guest{% endif %}`
	loader := sapling.MapLoader{"header.twig": tpl}
	eng := sapling.New(loader)

	loggedIn := mustRender(t, eng, "header.twig", map[string]any{
		"basket": tebex.Basket{Username: "jane", IGN: "JaneDoe"},
	})
	if loggedIn != "Welcome, JaneDoe" {
		t.Errorf("logged-in header = %q, want %q", loggedIn, "Welcome, JaneDoe")
	}

	guest := mustRender(t, eng, "header.twig", map[string]any{"basket": tebex.Basket{}})
	if guest != "Guest" {
		t.Errorf("guest header = %q, want %q", guest, "Guest")
	}
}

// TestMoneyFilter checks the exact behavior Tebex's own docs document:
// {{ 1|money }} -> "1.00" — plain 2-decimal formatting.
func TestMoneyFilter(t *testing.T) {
	loader := sapling.MapLoader{"t.twig": `{{ 1|money }}`}
	eng := sapling.New(loader)
	tebex.Register(eng, tebex.Options{})

	if out := mustRender(t, eng, "t.twig", nil); out != "1.00" {
		t.Errorf("1|money = %q, want %q", out, "1.00")
	}
}

// TestAssetFunc checks asset() joins against the configured base URL.
func TestAssetFunc(t *testing.T) {
	loader := sapling.MapLoader{
		"withBase.twig": `{{ asset("style.css") }}`,
		"noBase.twig":   `{{ asset("style.css") }}`,
	}
	eng := sapling.New(loader)
	tebex.Register(eng, tebex.Options{AssetBaseURL: "https://cdn.example.com/assets"})

	if out := mustRender(t, eng, "withBase.twig", nil); out != "https://cdn.example.com/assets/style.css" {
		t.Errorf("asset() = %q", out)
	}

	engNoBase := sapling.New(loader)
	tebex.Register(engNoBase, tebex.Options{})
	if out := mustRender(t, engNoBase, "noBase.twig", nil); out != "/style.css" {
		t.Errorf("asset() with no base = %q, want %q", out, "/style.css")
	}
}

// TestConfigFunc checks config() looks values up from the supplied map,
// mirroring {{ config("header-colour") }}.
func TestConfigFunc(t *testing.T) {
	loader := sapling.MapLoader{"t.twig": `{{ config("header-colour") }}|{{ config("missing")|default("none") }}`}
	eng := sapling.New(loader)
	tebex.Register(eng, tebex.Options{Config: map[string]any{"header-colour": "blue"}})

	if out := mustRender(t, eng, "t.twig", nil); out != "blue|none" {
		t.Errorf("config() = %q, want %q", out, "blue|none")
	}
}

// TestTranslateFunc checks __() looks up the dictionary and falls back to
// the key itself when untranslated, matching {{ __('Redeem coupons / gift cards') }}.
func TestTranslateFunc(t *testing.T) {
	loader := sapling.MapLoader{"t.twig": `{{ __("Redeem") }}|{{ __("Untranslated Key") }}`}
	eng := sapling.New(loader)
	tebex.Register(eng, tebex.Options{Translations: map[string]string{"Redeem": "Einlösen"}})

	if out := mustRender(t, eng, "t.twig", nil); out != "Einlösen|Untranslated Key" {
		t.Errorf("__() = %q", out)
	}
}

// TestPluralFunc checks _p() substitutes :count, matching
// {{ _p(":count items", count) }}.
func TestPluralFunc(t *testing.T) {
	loader := sapling.MapLoader{"t.twig": `{{ _p(":count items", count) }}`}
	eng := sapling.New(loader)
	tebex.Register(eng, tebex.Options{})

	if out := mustRender(t, eng, "t.twig", map[string]any{"count": 3}); out != "3 items" {
		t.Errorf("_p() = %q, want %q", out, "3 items")
	}
}

func assertContains(t *testing.T, out, want string) {
	t.Helper()
	if !strings.Contains(out, want) {
		t.Errorf("expected output to contain %q, got:\n%s", want, out)
	}
}
