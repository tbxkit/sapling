// Package tebexruntime is a vanilla-JS browser runtime (no build step, no
// npm dependency) for basket mutations and checkout against the public
// Tebex Headless API — for a site Sapling has already compiled to static
// HTML, running entirely client-side once that page is in a visitor's
// browser.
//
// # This is not part of the compiler
//
// Sapling compiles Tebex Twig themes into static sites; it is not a
// storefront runtime, commerce SDK, or browser framework. Nothing in
// sapling, ssg, or tebextheme imports this package, and no CLI command
// registers it automatically — sapling build/serve/validate never look at
// it. It exists as an optional, separately-versioned companion for an
// application that wants one, wired in explicitly by that application the
// same way it would wire in any other extra static asset (see
// ssg.Options.ExtraStatic).
//
// Why it exists at all: a real, in-production Tebex theme's own JS (see
// github.com/BuycraftPlugin/webstore-templates) is written against a live,
// session-aware backend — every basket action there is a same-origin fetch
// to routes like /checkout/packages/add/{id}/{type}, which only exist
// because a server holding Tebex's private API credentials re-renders Twig
// on every request. A Sapling build has no such backend, so that exact
// script can't run unmodified against static output. This package
// reimplements the same DOM contract (.product-actions[data-package],
// .quantity-field, button.open-basket, a.remove, button.checkout, ...)
// against the Tebex Headless API instead, which is designed to be called
// straight from a browser with only a public store token.
//
// headless-client.js is a thin, mechanical mirror of the public Headless
// API OpenAPI schema (https://github.com/tebexio/TebexHeadless-OpenAPI) —
// every method name matches that schema's operationId. Once a generated
// client exists for that schema, this file's internals should delegate to
// it rather than duplicate it further; see its own header comment.
package tebexruntime

import "embed"

//go:embed *.js
var files embed.FS

// Assets returns the embedded JS runtime (tebex-checkout.js,
// headless-client.js, basket.js) as a read-only fs.FS. A caller that wants
// it in a build's static output can merge it in via
// ssg.Options.ExtraStatic — sapling build does not do this by default.
func Assets() embed.FS {
	return files
}
