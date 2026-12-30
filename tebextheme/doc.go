// Package tebextheme is compile-time Tebex theme compatibility: the Twig
// filter/function vocabulary real Tebex themes are written against (the
// `money` filter and the `asset()`/`config()`/`__()`/`_p()` functions
// Tebex's own docs document), and understanding schema.json, a real theme
// export's config-option schema (see LoadSchema), well enough to back
// config() with a theme's actual declared defaults. It is not part of the
// engine: sapling has no knowledge of this package, and nothing here
// reaches into sapling's internals.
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
// Nor is it a browser runtime: a theme's client-side basket/checkout
// behavior against a live backend is out of scope for a compiler. See the
// separate, unwired tebexruntime package if that capability is ever
// needed by an application built on top of Sapling — nothing here depends
// on it, and nothing wires it in automatically.
//
// # Scope
//
// The filter/function vocabulary confirmed against Tebex's own
// documentation and real theme source:
//
//   - money: {{ price|money }} -> "1.00", or nothing for a price that
//     isn't there (see MoneyFilter).
//   - asset(name): joins against a configured base URL (see AssetFunc).
//   - config(key): looks up a caller-supplied config map (see ConfigFunc).
//   - __(key), _p(str, count): translation lookup / :count substitution
//     (see TranslateFunc, PluralFunc).
//   - path(), query(): documented by Tebex, but not in enough detail to
//     implement, so they fail with an error saying so.
//
// Register wires all of these into an engine in one call. Separately,
// LoadSchema reads a real theme's schema.json (author/support metadata
// plus the header-grouped config options documented at
// https://docs.tebex.io/developers/templates/schema) and Schema.Defaults
// flattens it into the id -> default value map ConfigFunc expects — the
// piece that lets config() reflect an unmodified Tebex theme export's own
// declared configuration, not just a caller-supplied map.
//
// # Fixtures is not a data model either
//
// LoadFixtures (see fixtures.go) reads an opt-in fixtures.json and
// produces store/basket/package/category/customer render vars so a
// preview build looks like a populated store instead of empty
// placeholders. This might look like the Store/Basket/Package data model
// this package deliberately doesn't own — it isn't. Fixtures is
// hand-authored, disposable preview data, never fetched from a live
// Tebex backend and never wired into tebexruntime; its types are named
// Fixture* specifically so they're never confused with a future live SDK's
// real model types. It's also unrelated to schema.json/config(): schema.json
// backs theme-author-configurable settings, fixtures.json backs the
// storefront content a theme renders — independent concerns that happen to
// both be theme-root JSON files.
package tebextheme
