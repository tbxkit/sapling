// Package tebextheme registers Sapling extensions matching the Twig
// vocabulary real Tebex themes are written against — the `money` filter
// and the `asset()`/`config()`/`__()`/`_p()` functions Tebex's own docs
// document. It is not part of the engine: sapling has no knowledge of
// this package, and nothing here reaches into sapling's internals.
//
// # What this package is not
//
// It does not own any Tebex data model. There is no Store, Basket,
// Package, Category, Customer, Checkout, or Discount type here, and
// there never should be: those are Tebex API models, and once a
// generated OpenAPI SDK exists, that's where they belong — this package
// duplicating them would mean two competing definitions of the same
// shape drifting apart over time. Rendering store/basket/package data is
// entirely the calling application's job: fetch it (from the SDK, from
// hand-built fixtures, from anywhere), and hand it to the engine via its
// existing generic extension points — sapling.AddGlobal for values every
// page sees, or the vars passed to Render/RenderString for page-specific
// ones. The engine already renders maps, structs, and sapling.AttrGetter
// implementations equally well (see tebex_fixture_test.go in the root
// package for a worked example); this package has nothing to add there.
//
// It is also not a Tebex API client: every function here is a thin,
// mechanical wrapper (URL-joining, map lookup, 2-decimal formatting)
// with no network calls and no bundled translation or currency data.
// Business logic — what a translation actually says, where assets are
// actually hosted — is the caller's responsibility, configured through
// Options.
//
// # Scope
//
// Only the filter/function vocabulary confirmed against Tebex's own
// documentation and real theme source:
//
//   - money: {{ price|money }} -> "1.00" (see MoneyFilter).
//   - asset(name): joins against a configured base URL (see AssetFunc).
//   - config(key): looks up a caller-supplied config map (see ConfigFunc).
//   - __(key), _p(str, count): translation lookup / :count substitution
//     (see TranslateFunc, PluralFunc).
//
// Register wires all of these into an engine in one call.
//
// # Browser assets
//
// Assets() exposes an embedded, vanilla-JS (no build step, no npm
// dependency) runtime for basket mutations and checkout: see
// tebextheme/assets/*.js. It exists because a Sapling build is static
// HTML with no backend of its own, while a real, in-production Tebex
// theme's own JS (github.com/BuycraftPlugin/webstore-templates) is written
// against a live, session-aware backend — every basket action there is a
// same-origin fetch to routes like /checkout/packages/add/{id}/{type},
// which only exist because a server holding Tebex's private API
// credentials re-renders Twig on every request. That script cannot run
// unmodified against a static build, and building the backend it needs
// would duplicate what a live storefront server does — out of scope for a
// template engine and static compiler.
//
// tebextheme's runtime instead reimplements the same DOM contract that
// real theme is written against (.product-actions[data-package],
// .quantity-field, button.open-basket, a.remove, button.checkout, ...)
// against the public Tebex Headless API, which is designed to be called
// directly from a browser with only a public store token — no private
// credentials, no backend required. Checkout itself needs no
// reimplementation either way: both the classic webstore and this runtime
// hand off to Tebex's own hosted checkout via Tebex.js
// (Tebex.checkout.init/launch), unchanged.
package tebextheme
