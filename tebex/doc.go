// Package tebex is a small, optional compatibility layer that exposes
// exactly the data shapes and functions real Tebex Twig themes reference
// — store.*, basket.*, package.*, the `money` filter, `asset()`/
// `config()`/`__()`/`_p()` — through the sapling engine's own public
// extension points (AttrGetter, AddFilter, AddFunction). It is not part
// of the engine: sapling has no knowledge of this package, and nothing
// here reaches into sapling's internals.
//
// It is also not a Tebex API client. Every type here is a plain data
// holder the calling application populates however it likes (a real
// Tebex integration, a hand-built fixture, anything); every function
// here is a thin, mechanical wrapper (URL-joining, map lookup, 2-decimal
// formatting) with no network calls, no session/request state, and no
// bundled translation or currency data. Business logic — what a basket
// actually contains, what a translation actually says — is the caller's
// responsibility, not this package's.
//
// # Scope
//
// Only shapes and functions confirmed against real Tebex theme source
// (see the package-level field comments) are included:
//
//   - Store: name, currency, logo, favicon, css, useCheckout, googleAnalytics.
//   - Basket: packages, price, currency, ign (in-game name), username/login state.
//   - Package: id, name, price, currency, image, description, discount, quantity.
//   - Functions/filters: asset(), config(), money, __(), _p().
//
// Deliberately not included, as speculative rather than evidence-based:
// category/checkout/module/coupon/gift-card shapes, live currency
// conversion, real translation data, and session/request state. Adding
// those without a confirmed real-theme shape to build them from would be
// exactly the kind of API-recreation this package avoids.
package tebex
