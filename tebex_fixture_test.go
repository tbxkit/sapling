package sapling_test

import (
	"fmt"
	"testing"

	"github.com/tbxkit/sapling"
)

// This file simulates how a future Tebex compatibility layer will expose
// store/basket/package/customer data to templates, entirely through the
// engine's public extension points (AddGlobal, AttrGetter, AddFilter).
// None of the types below are known to the sapling package — they exist
// only here, in a _test.go file, to validate that those extension points
// are sufficient for the real compatibility layer to be built later
// without any change to the engine:
//
//	Sapling engine
//	      |
//	Tebex compatibility layer   (not built yet)
//	      |
//	store, basket, package, customer, checkout context   (simulated here)

// testStore stands in for a future Tebex store context: {{ store.name }}.
type testStore struct {
	Name   string
	Domain string
}

func (s testStore) GetAttr(name string) (any, bool) {
	switch name {
	case "name":
		return s.Name, true
	case "domain":
		return s.Domain, true
	}
	return nil, false
}

// testMoney stands in for a price/amount value that itself has structured
// attributes ({{ package.price.amount }}) but also needs to print sensibly
// on its own ({{ package.price }}) — the latter works for free because
// toDisplayString falls back to fmt's Stringer support for unrecognized
// types, no engine change required.
type testMoney struct {
	Amount   float64
	Currency string
}

func (m testMoney) GetAttr(name string) (any, bool) {
	switch name {
	case "amount":
		return m.Amount, true
	case "currency":
		return m.Currency, true
	}
	return nil, false
}

func (m testMoney) String() string { return fmt.Sprintf("%.2f %s", m.Amount, m.Currency) }

// testPackage stands in for a purchasable Tebex package: {{ package.price }}.
type testPackage struct {
	Name  string
	Price testMoney
}

func (p testPackage) GetAttr(name string) (any, bool) {
	switch name {
	case "name":
		return p.Name, true
	case "price":
		return p.Price, true
	}
	return nil, false
}

// testBasketItem is one line of a basket: {{ item.name }} inside a
// {% for item in basket.items %} loop.
type testBasketItem struct {
	Name     string
	Quantity int
	Price    testMoney
}

func (i testBasketItem) GetAttr(name string) (any, bool) {
	switch name {
	case "name":
		return i.Name, true
	case "quantity":
		return i.Quantity, true
	case "price":
		return i.Price, true
	}
	return nil, false
}

// testBasket exposes Items as a plain Go slice via GetAttr("items") — the
// engine's existing sequence iteration (reflect-based, unrelated to
// AttrGetter) handles the {% for %} over it without any special casing,
// and each yielded element is itself an AttrGetter.
type testBasket struct {
	Items []testBasketItem
}

func (b testBasket) GetAttr(name string) (any, bool) {
	switch name {
	case "items":
		return b.Items, true
	case "count":
		return len(b.Items), true
	}
	return nil, false
}

// testCustomer stands in for the logged-in customer on a checkout page.
type testCustomer struct {
	Name  string
	Email string
}

func (c testCustomer) GetAttr(name string) (any, bool) {
	switch name {
	case "name":
		return c.Name, true
	case "email":
		return c.Email, true
	}
	return nil, false
}

// TestTebexLikeContext_StoreBasketPackage renders the exact shape of
// template the real Tebex compatibility layer will need to support:
// store.name, an iterated basket.items, and package.price. store is
// registered as an engine global (long-lived, one per storefront); basket
// and package are render vars (per-request data) — mirroring how a real
// compatibility layer would most plausibly wire these up.
func TestTebexLikeContext_StoreBasketPackage(t *testing.T) {
	tpl := `<h1>{{ store.name }}</h1>
{% for item in basket.items %}
{{ item.name }}
{% endfor %}
{{ package.price }}`

	loader := sapling.MapLoader{"storefront.twig": tpl}
	eng := sapling.New(loader)
	eng.AddGlobal("store", testStore{Name: "Acme Game Store", Domain: "acme.tebex.io"})

	basket := testBasket{Items: []testBasketItem{
		{Name: "Sword of Testing", Quantity: 1, Price: testMoney{Amount: 4.99, Currency: "USD"}},
		{Name: "Shield of Coverage", Quantity: 2, Price: testMoney{Amount: 9.99, Currency: "USD"}},
	}}
	pkg := testPackage{Name: "Sword of Testing", Price: testMoney{Amount: 4.99, Currency: "USD"}}

	out := mustRender(t, eng, "storefront.twig", map[string]any{
		"basket":  basket,
		"package": pkg,
	})

	assertContains(t, out, "Acme Game Store")
	assertContains(t, out, "Sword of Testing")
	assertContains(t, out, "Shield of Coverage")
	assertContains(t, out, "4.99 USD")
}

// TestTebexLikeContext_NestedAttributes exercises chained attribute
// access through two levels of AttrGetter: package.price.amount and
// package.price.currency.
func TestTebexLikeContext_NestedAttributes(t *testing.T) {
	loader := sapling.MapLoader{"price.twig": "{{ package.price.amount }} {{ package.price.currency }}"}
	eng := sapling.New(loader)
	pkg := testPackage{Name: "VIP Rank", Price: testMoney{Amount: 19.99, Currency: "EUR"}}

	out := mustRender(t, eng, "price.twig", map[string]any{"package": pkg})
	if out != "19.99 EUR" {
		t.Errorf("price.twig = %q, want %q", out, "19.99 EUR")
	}
}

// TestTebexLikeContext_CheckoutWithFilter combines a checkout-shaped
// render context (customer + basket + a computed total) with a custom
// filter written directly against the fixture's structured type, proving
// AddFilter and AttrGetter compose for a realistic template without the
// engine ever seeing testMoney/testCustomer/testBasket.
func TestTebexLikeContext_CheckoutWithFilter(t *testing.T) {
	loader := sapling.MapLoader{
		"checkout.twig": "{{ customer.name }} checking out {{ basket.count }} item(s) totalling {{ total|money }}",
	}
	eng := sapling.New(loader)
	eng.AddFilter("money", func(v any, args []any) (any, error) {
		m, ok := v.(testMoney)
		if !ok {
			return nil, fmt.Errorf("money filter: expected testMoney, got %T", v)
		}
		return fmt.Sprintf("$%.2f", m.Amount), nil
	})

	out := mustRender(t, eng, "checkout.twig", map[string]any{
		"customer": testCustomer{Name: "Jane Doe", Email: "jane@example.com"},
		"basket":   testBasket{Items: []testBasketItem{{Name: "Rank", Quantity: 1, Price: testMoney{Amount: 9.99, Currency: "USD"}}}},
		"total":    testMoney{Amount: 9.99, Currency: "USD"},
	})

	assertContains(t, out, "Jane Doe")
	assertContains(t, out, "checking out 1 item(s)")
	assertContains(t, out, "$9.99")
}

// TestTebexLikeContext_AttrGetterBlocksMethodCalls confirms the safety
// boundary holds for Tebex-shaped fixture data specifically: a legacy
// theme template can read store.name but can't reach around it to call
// an arbitrary Go method via call syntax.
func TestTebexLikeContext_AttrGetterBlocksMethodCalls(t *testing.T) {
	loader := sapling.MapLoader{"bad.twig": "{{ store.name() }}"}
	eng := sapling.New(loader)
	eng.AddGlobal("store", testStore{Name: "Acme Game Store"})

	if _, err := eng.RenderString("bad.twig", nil); err == nil {
		t.Fatal("expected an error calling method-syntax on a Tebex-shaped AttrGetter value, got nil")
	}
}
