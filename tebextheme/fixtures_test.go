package tebextheme_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tbxkit/sapling"
	"github.com/tbxkit/sapling/tebextheme"
)

// realFixturesJSON is a plausible fixtures.json — a populated store with
// one category and two packages (one discounted), a basket holding one of
// those packages, and no logged-in customer — shaped like the confirmed
// Tebex-Legacy-Render context, not a synthetic minimal case.
const realFixturesJSON = `{
  "store": {
    "name": "Acme Game Store",
    "currency": "USD",
    "categories": [
      {
        "id": 1,
        "slug": "ranks",
        "name": "Ranks",
        "packages": [
          {"id": 201, "identifier": "vip-rank", "name": "VIP Rank", "price": 9.99},
          {"id": 202, "identifier": "mvp-rank", "name": "MVP Rank", "price": 19.99, "discount": {"applied": true, "original": 24.99}}
        ]
      }
    ]
  },
  "categories": [{"id": 1, "slug": "ranks", "name": "Ranks"}],
  "category": {
    "id": 1,
    "slug": "ranks",
    "name": "Ranks",
    "packages": [
      {"id": 201, "identifier": "vip-rank", "name": "VIP Rank", "price": 9.99},
      {"id": 202, "identifier": "mvp-rank", "name": "MVP Rank", "price": 19.99, "discount": {"applied": true, "original": 24.99}}
    ]
  },
  "package": {"id": 201, "identifier": "vip-rank", "name": "VIP Rank", "price": 9.99, "purchasable": true},
  "basket": {
    "currency": "USD",
    "price": 9.99,
    "packages": [
      {"id": 201, "identifier": "vip-rank", "name": "VIP Rank", "price": 9.99, "quantity": 1}
    ]
  }
}`

// TestLoadFixtures confirms LoadFixtures parses a real, populated
// fixtures.json into the expected typed shape.
func TestLoadFixtures(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "fixtures.json"), []byte(realFixturesJSON), 0o644); err != nil {
		t.Fatal(err)
	}

	f, err := tebextheme.LoadFixtures(dir)
	if err != nil {
		t.Fatalf("LoadFixtures: %v", err)
	}
	if f == nil {
		t.Fatal("LoadFixtures returned nil Fixtures for a theme that has one")
	}

	if f.Store == nil || f.Store.Name != "Acme Game Store" {
		t.Errorf("Store = %+v, want Name Acme Game Store", f.Store)
	}
	if len(f.Store.Categories) != 1 || f.Store.Categories[0].Name != "Ranks" {
		t.Fatalf("Store.Categories = %+v, want one Ranks category", f.Store.Categories)
	}
	pkgs := f.Store.Categories[0].Packages
	if len(pkgs) != 2 || pkgs[0].Name != "VIP Rank" || pkgs[1].Name != "MVP Rank" {
		t.Fatalf("Store.Categories[0].Packages = %+v, want VIP Rank and MVP Rank", pkgs)
	}
	if pkgs[1].Discount == nil || !pkgs[1].Discount.Applied || pkgs[1].Discount.Original != 24.99 {
		t.Errorf("MVP Rank discount = %+v, want applied with original 24.99", pkgs[1].Discount)
	}

	if f.Category == nil || f.Category.Slug != "ranks" {
		t.Errorf("Category = %+v, want slug ranks", f.Category)
	}
	if len(f.Categories) != 1 || f.Categories[0].Slug != "ranks" {
		t.Errorf("Categories = %+v, want one ranks entry", f.Categories)
	}
	if f.Package == nil || f.Package.Identifier != "vip-rank" || !f.Package.Purchasable {
		t.Errorf("Package = %+v, want purchasable vip-rank", f.Package)
	}
	if f.Basket == nil || f.Basket.Price != 9.99 || len(f.Basket.Packages) != 1 {
		t.Fatalf("Basket = %+v, want price 9.99 with one package", f.Basket)
	}
	if f.Basket.Packages[0].Quantity != 1 {
		t.Errorf("Basket.Packages[0].Quantity = %d, want 1", f.Basket.Packages[0].Quantity)
	}
	if f.Customer != nil {
		t.Errorf("Customer = %+v, want nil (fixtures.json above has no logged-in customer)", f.Customer)
	}
}

// TestLoadFixturesMissing confirms a theme with no fixtures.json — the
// overwhelming majority of themes — is not an error.
func TestLoadFixturesMissing(t *testing.T) {
	f, err := tebextheme.LoadFixtures(t.TempDir())
	if err != nil {
		t.Fatalf("LoadFixtures: %v", err)
	}
	if f != nil {
		t.Errorf("expected a nil Fixtures for a theme with no fixtures.json, got %+v", f)
	}
}

// TestLoadFixturesMalformed confirms invalid JSON is reported as a real
// error rather than silently treated as "no fixtures.json", matching
// LoadSchema's own malformed-JSON behavior.
func TestLoadFixturesMalformed(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "fixtures.json"), []byte("{not valid json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := tebextheme.LoadFixtures(dir); err == nil {
		t.Fatal("expected an error for malformed fixtures.json")
	}
}

// TestFixturesRenderVars confirms RenderVars flattens a populated Fixtures
// into the top-level map keys Render/RenderString expect, and that it's
// safe to call on a nil *Fixtures.
func TestFixturesRenderVars(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "fixtures.json"), []byte(realFixturesJSON), 0o644); err != nil {
		t.Fatal(err)
	}
	f, err := tebextheme.LoadFixtures(dir)
	if err != nil {
		t.Fatalf("LoadFixtures: %v", err)
	}

	vars := f.RenderVars()
	for _, key := range []string{"store", "basket", "package", "category", "categories"} {
		if _, ok := vars[key]; !ok {
			t.Errorf("RenderVars() missing key %q, got keys %v", key, keysOf(vars))
		}
	}
	for _, key := range []string{"index", "page", "customer", "modules"} {
		if _, ok := vars[key]; ok {
			t.Errorf("RenderVars() has key %q the fixtures.json never set, got %v", key, vars[key])
		}
	}

	var nilFixtures *tebextheme.Fixtures
	if got := nilFixtures.RenderVars(); len(got) != 0 {
		t.Errorf("nil Fixtures RenderVars() = %v, want empty map", got)
	}
}

// TestFixturesRenderThroughEngine confirms fixture data isn't just parsed
// correctly, but actually resolves through the engine's attribute-access
// path the way real theme templates use it: a top-level store.name, a
// {% for %} loop over category.packages with nested package.discount.applied,
// and basket.packages with the money filter applied to each line — the
// exact shapes realtheme_validation_test.go exercises with plain maps,
// now proven against the typed Fixture* structs RenderVars actually hands
// a template.
func TestFixturesRenderThroughEngine(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "fixtures.json"), []byte(realFixturesJSON), 0o644); err != nil {
		t.Fatal(err)
	}
	f, err := tebextheme.LoadFixtures(dir)
	if err != nil {
		t.Fatalf("LoadFixtures: %v", err)
	}

	tpl := `{{ store.name }}
{% for package in category.packages %}
{{ package.name }}: {{ package.price|money }}{% if package.discount.applied %} (was {{ package.discount.original|money }}){% endif %}
{% endfor %}
{% for item in basket.packages %}
basket: {{ item.name }} x{{ item.quantity }} {{ item.price|money }}
{% endfor %}
total {{ basket.price|money }} {{ basket.currency }}`

	loader := sapling.MapLoader{"t.twig": tpl}
	eng := sapling.New(loader)
	tebextheme.Register(eng, tebextheme.Options{})

	out := mustRender(t, eng, "t.twig", f.RenderVars())

	assertContains(t, out, "Acme Game Store")
	assertContains(t, out, "VIP Rank: 9.99")
	assertContains(t, out, "MVP Rank: 19.99 (was 24.99)")
	assertContains(t, out, "basket: VIP Rank x1 9.99")
	assertContains(t, out, "total 9.99 USD")
}

func assertContains(t *testing.T, out, substr string) {
	t.Helper()
	if !strings.Contains(out, substr) {
		t.Errorf("output missing %q, got:\n%s", substr, out)
	}
}

func keysOf(m map[string]any) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}
