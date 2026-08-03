package sapling_test

import (
	"testing"

	"github.com/tbxkit/sapling"
	"github.com/tbxkit/sapling/tebextheme"
)

// This file validates the engine (autoescaping, slice syntax, PHP date
// formatting, numeric-string coercion) and the tebextheme package's
// filter/function registration together, against template text built
// directly from confirmed real-theme constructs (a real, in-production
// Tebex theme's layout/category/checkout/options pages). It only asserts
// what it actually found, not a wishlist of hoped-for behavior.
//
// Store/basket/package data is passed in as plain maps rather than any
// package-owned type: neither sapling nor tebextheme owns a Store,
// Basket, or Package shape — that's a Tebex API model, which belongs to
// a generated OpenAPI SDK once one exists, not to this engine or its
// theme-convention helpers. Using plain maps here proves the actual
// contract directly: the engine renders whatever data an application
// hands it, and tebextheme only ever touches the filter/function
// vocabulary (money, asset, config, __, _p), never the data itself.
//
// It deliberately renders through sapling.New + tebextheme.Register
// directly, not through ssg.BuildFS: BuildFS has no hook yet for
// injecting this kind of context into a build, and adding one is a
// separate, not-yet-decided piece of work.

// TestRealTheme_LayoutAndCategoryListing mirrors layout.html + category.html:
// a base layout with a content block, extended by a page that lists
// packages with name truncation, a struck-through original price behind
// package.discount.applied, and money-formatted prices — real theme code
// verbatim uses `{% for package in category.packages %}`; this uses a
// plain `packages` var instead, since no Category shape exists to loop
// over here (that's the future SDK's concern, not this test's).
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
	eng.AddGlobal("store", map[string]any{"name": "Acme Game Store"})
	tebextheme.Register(eng, tebextheme.Options{})

	out := mustRender(t, eng, "category.html", map[string]any{
		"basket": map[string]any{"currency": "USD"},
		"packages": []map[string]any{
			{
				"name":     "Diamond VIP Rank Ultra Supreme Bundle",
				"price":    9.99,
				"discount": map[string]any{"applied": true, "original": 19.99},
			},
			{"name": "Basic Rank", "price": 4.99},
		},
	})

	assertContains(t, out, "Acme Game Store")
	assertContains(t, out, "Diamond VIP Rank Ult") // [:20]-truncated
	assertContains(t, out, "<del>19.99</del>")
	assertContains(t, out, "9.99 <small>USD</small>")
	assertContains(t, out, "Basic Rank")
	assertNotContains(t, out, "<del>4.99</del>") // no discount key on the second package
}

// TestRealTheme_CheckoutBasketLoop mirrors checkout.html's basket table:
// name truncation, a disableQuantity ternary-shaped branch choosing
// between a flat price and quantity*price, and a final "Pay X" total —
// all through package.quantity * package.price|money, whose precedence
// (filter binds tighter than *) and numeric-string coercion the engine
// already handles; this just confirms it holds up in a realistic,
// multi-line template.
func TestRealTheme_CheckoutBasketLoop(t *testing.T) {
	tpl := `{% for package in basket.packages %}
{{ package.name[:20] }}: {% if package.disableQuantity %}{{ package.price|money }}{% else %}{{ package.quantity * package.price|money }}{% endif %} {{ basket.currency }}
{% endfor %}Pay {{ basket.price|money }} {{ basket.currency }}`

	loader := sapling.MapLoader{"checkout.html": tpl}
	eng := sapling.New(loader)
	tebextheme.Register(eng, tebextheme.Options{})

	out := mustRender(t, eng, "checkout.html", map[string]any{
		"basket": map[string]any{
			"currency": "USD",
			"price":    29.97,
			"packages": []map[string]any{
				{"name": "Sword of Testing", "price": 4.99, "quantity": 3},
				{"name": "Lifetime VIP (one-time)", "price": 14.99, "quantity": 1, "disableQuantity": true},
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
// escaping — proving autoescaping (default-on, |raw opt-out) works the
// way a real layout.html needs regardless of what store.* is backed by.
func TestRealTheme_RawCSSAndAutoescapedName(t *testing.T) {
	tpl := `<title>{{ store.name }}</title>
<style>{{ store.css|raw }}</style>`

	loader := sapling.MapLoader{"layout.html": tpl}
	eng := sapling.New(loader)
	eng.AddGlobal("store", map[string]any{
		"name": `Joe's Shop & Sons`,
		"css":  `body { color: red; } /* a & b */`,
	})

	out := mustRender(t, eng, "layout.html", nil)
	assertContains(t, out, "Joe&#39;s Shop &amp; Sons")
	assertContains(t, out, "body { color: red; } /* a & b */") // unescaped, via |raw
}
