package tebextheme_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tbxkit/sapling"
	"github.com/tbxkit/sapling/tebextheme"
)

func TestTranslationParameters(t *testing.T) {
	for src, want := range map[string]string{
		`_p(":count item for :amount :currency", 2, {"count": 2, "amount": 9.5|money, "currency": "EUR"})`: "2 item for 9.50 EUR",
		`_p("There is :payment_count matching payment", 3, {"payment_count": 3})`:                          "There is 3 matching payment",
		`_p(":count of :countdown", 1, {"countdown": 9})`:                                                  "1 of 9",
		`_p(":a", 1, {"a": ":count"})`:                                                                     ":count",
		`__("Hi :name, :missing", {"name": "Bo"})`:                                                         "Hi Bo, :missing",
		`__("Hi :name", {"name": missing})`:                                                                "Hi ",
		`__("Hi :name", null)`:                                                                             "Hi :name",
		`__("Hi :name", {"name": "<b>"})`:                                                                  "Hi &lt;b&gt;",
	} {
		eng := sapling.New(sapling.MapLoader{"t": "{{ " + src + " }}"})
		tebextheme.Register(eng, tebextheme.Options{})
		got, err := eng.RenderString("t", nil)
		if err != nil || got != want {
			t.Errorf("%s = %q, %v, want %q", src, got, err, want)
		}
	}
}

// Themes read fields the Fixture types don't model. Dropping those would
// render the wrong branch without any warning.
func TestFixturesKeepUnknownFields(t *testing.T) {
	dir := t.TempDir()
	data := `{
	  "store": {"name": "S", "currencies": [{"code": "EUR"}], "categories": [{"id": 1, "extra": "c", "packages": [{"id": 2, "basket": true, "image": {"url": "/a.png"}}]}]},
	  "basket": {"packages": [{"id": 2, "image": "/b.png"}], "gameCurrency": "x"},
	  "page": {"slug": "home", "message": {"icon": "i"}},
	  "index": {"title": "t"}, "customer": {"id": 7},
	  "package": {"discount": {"percentage": 10}},
	  "minSpend": 5
	}`
	if err := os.WriteFile(filepath.Join(dir, "fixtures.json"), []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	f, err := tebextheme.LoadFixtures(dir)
	if err != nil {
		t.Fatal(err)
	}
	const src = `{{ store.name }} {{ store.currencies[0].code }} {{ store.categories[0].extra }}` +
		` {{ store.categories[0].packages[0].basket ? "in" : "out" }} {{ store.categories[0].packages[0].image.url }}` +
		` {{ basket.packages[0].image }} {{ basket.gameCurrency }} {{ page.slug }} {{ page.message.icon }}` +
		` {{ index.title }} {{ customer.id }} {{ package.discount.percentage }} {{ minSpend }}`
	got, err := sapling.New(sapling.MapLoader{"t": src}).RenderString("t", f.RenderVars())
	if want := "S EUR c in /a.png /b.png x home i t 7 10 5"; err != nil || got != want {
		t.Errorf("got %q, %v, want %q", got, err, want)
	}
}
