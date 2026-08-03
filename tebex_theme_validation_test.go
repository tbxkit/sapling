package sapling_test

import (
	"testing"

	"github.com/tbxkit/sapling"
	"github.com/tbxkit/sapling/tebex"
)

// This file is Phase 4 of the Tebex compatibility work: validating the
// engine (autoescaping) and the tebex compatibility layer together
// against template text built directly from confirmed real-theme
// constructs (a real, in-production Tebex theme's layout/category/
// checkout/options pages), rather than against synthetic single-feature
// cases. Its job is to find gaps; it only asserts what it actually found,
// not a wishlist of hoped-for behavior.
//
// It deliberately renders through sapling.New + tebex.Register directly,
// not through ssg.BuildFS: BuildFS currently has no hook for injecting
// store/basket/package context into a build (it only ever supplies
// {"theme": cfg}), and adding one is a real API-surface decision, not a
// confirmed bug this validation pass uncovered — see the phase summary.

// TestRealTheme_LayoutAndCategoryListing mirrors layout.html + category.html:
// a base layout with a content block, extended by a page that lists
// packages with name truncation, a struck-through original price behind
// package.discount.applied, and money-formatted prices — real theme code
// verbatim uses `{% for package in category.packages %}`; this uses a
// plain `packages` var instead, since a Category type isn't part of this
// package's deliberately narrow, evidence-based scope (see tebex/doc.go).
func TestRealTheme_LayoutAndCategoryListing(t *testing.T) {
	loader := sapling.MapLoader{
		"layout.html": `<!doctype html>
<html><head><title>{{ store.name }}</title></head>
<body>
{% block content %}{% endblock %}
</body></html>`,
		"category.html": `{% extends "layout.html" %}
{% block content %}
<div class="list-packages">
{% for package in packages %}
<div class="package">
   <span class="name">{{ package.name[:20] }}</span>
   {% if package.discount.applied %}<del>{{ package.discount.original|money }}</del>{% endif %}
   <span class="price">{{ package.price|money }} <small>{{ basket.currency }}</small></span>
</div>
{% endfor %}
</div>
{% endblock %}`,
	}
	eng := sapling.New(loader)
	eng.AddGlobal("store", tebex.Store{Name: "Acme Game Store"})
	tebex.Register(eng, tebex.Options{})

	out := mustRender(t, eng, "category.html", map[string]any{
		"basket": tebex.Basket{Currency: "USD"},
		"packages": []tebex.Package{
			{Name: "Diamond VIP Rank Ultra Supreme Bundle", Price: 9.99, Discount: tebex.Discount{Applied: true, Original: 19.99}},
			{Name: "Basic Rank", Price: 4.99},
		},
	})

	assertContains(t, out, "Acme Game Store")
	assertContains(t, out, "Diamond VIP Rank Ult") // [:20]-truncated
	assertContains(t, out, "<del>19.99</del>")
	assertContains(t, out, "9.99 <small>USD</small>")
	assertContains(t, out, "Basic Rank")
	assertNotContains(t, out, "<del>4.99</del>") // no discount on the second package
}

// TestRealTheme_CheckoutBasketLoop mirrors checkout.html's basket table:
// name truncation, a disableQuantity ternary-shaped branch choosing
// between a flat price and quantity*price, and a final "Pay X" total —
// all through package.quantity * package.price|money, whose precedence
// (filter binds tighter than *) is itself one of the compatibility
// details Phase 1 of the engine work already covers; this just confirms
// it holds up in a realistic, multi-line template.
func TestRealTheme_CheckoutBasketLoop(t *testing.T) {
	tpl := `{% for package in basket.packages %}
{{ package.name[:20] }}: {% if package.disableQuantity %}{{ package.price|money }}{% else %}{{ package.quantity * package.price|money }}{% endif %} {{ basket.currency }}
{% endfor %}Pay {{ basket.price|money }} {{ basket.currency }}`

	loader := sapling.MapLoader{"checkout.html": tpl}
	eng := sapling.New(loader)
	tebex.Register(eng, tebex.Options{})

	out := mustRender(t, eng, "checkout.html", map[string]any{
		"basket": tebex.Basket{
			Currency: "USD",
			Price:    29.97,
			Packages: []tebex.Package{
				{Name: "Sword of Testing", Price: 4.99, Quantity: 3},
				{Name: "Lifetime VIP (one-time)", Price: 14.99, Quantity: 1, DisableQuantity: true},
			},
		},
	})

	assertContains(t, out, "Sword of Testing: 14.97 USD")     // 3 * 4.99
	assertContains(t, out, "Lifetime VIP (one-ti: 14.99 USD") // [:20]-truncated, disableQuantity -> flat price
	assertContains(t, out, "Pay 29.97 USD")
}

// TestRealTheme_OptionsPageElseifChain mirrors options.html's per-variable
// elseif chain (dropdown / a specific named variable / plain text input),
// combined with a ternary inside an HTML attribute
// (option.default == true ? 'selected' : ”) and string concatenation via
// ~ — all inside a single form, matching the shape (not the exact markup)
// of a real options page.
func TestRealTheme_OptionsPageElseifChain(t *testing.T) {
	tpl := `{% for variable in variables %}
{% if variable.type == "dropdown" %}
<select name="variables[{{ variable.id }}]">
{% for option in variable.options %}
<option value="{{ option.id }}" {{ option.default == true ? 'selected' : '' }}>{{ option.name }}</option>
{% endfor %}
</select>
{% elseif variable.id == "discord_id" %}
<input readonly value="{{ variable.value ? "Logged in as " ~ variable.tag : "Not logged in" }}">
{% else %}
<input type="text" name="variables[{{ variable.id }}]" placeholder="{{ variable.description }}">
{% endif %}
{% endfor %}`

	loader := sapling.MapLoader{"options.html": tpl}
	eng := sapling.New(loader)

	out := mustRender(t, eng, "options.html", map[string]any{
		"variables": []map[string]any{
			{
				"type": "dropdown",
				"id":   "1",
				"options": []map[string]any{
					{"id": "a", "name": "A & B Pack", "default": true},
					{"id": "b", "name": "Solo Pack", "default": false},
				},
			},
			{"id": "discord_id", "value": true, "tag": "Player#1234"},
			{"id": "notes", "description": "Anything else?"},
		},
	})

	assertContains(t, out, `name="variables[1]"`)
	assertContains(t, out, `value="a" selected`)
	assertContains(t, out, "A &amp; B Pack") // autoescaped inside option text
	assertContains(t, out, `value="b" >`)    // not selected -> empty string, no "selected"
	assertContains(t, out, "Logged in as Player#1234")
	assertContains(t, out, `placeholder="Anything else?"`)
}

// TestRealTheme_RawCSSAndAutoescapedName mirrors <style>{{ store.css|raw }}</style>
// alongside a plain {{ store.name }} that contains characters needing
// escaping — proving Phase 1 (autoescape default-on, |raw opt-out) and
// Phase 3 (Store type) compose exactly the way a real layout.html does.
func TestRealTheme_RawCSSAndAutoescapedName(t *testing.T) {
	tpl := `<title>{{ store.name }}</title>
<style>{{ store.css|raw }}</style>`

	loader := sapling.MapLoader{"layout.html": tpl}
	eng := sapling.New(loader)
	eng.AddGlobal("store", tebex.Store{
		Name: `Joe's Shop & Sons`,
		CSS:  `body { color: red; } /* a & b */`,
	})

	out := mustRender(t, eng, "layout.html", nil)
	assertContains(t, out, "Joe&#39;s Shop &amp; Sons")
	assertContains(t, out, "body { color: red; } /* a & b */") // unescaped, via |raw
}
