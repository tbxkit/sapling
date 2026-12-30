// Package ssg turns a theme project on disk — templates/, partials/,
// static/, and a sapling.{yaml,yml,toml,json} config — into a static site:
// every page rendered through sapling, plus its static assets, written to
// an output directory. It supports both Sapling's own starter-theme
// layout (a templates/ subdirectory) and a real, flat Tebex theme export
// (layout.html, index.html, module.*.html, etc. as siblings); see
// discoverTemplates.
//
// Build (or BuildFS, with the output filesystem and Options made
// explicit) does the one-shot compile. Serve wraps the same pipeline into
// a dev server: it builds into memory, watches the source tree, rebuilds
// on change, and pushes a live-reload signal to connected browsers.
// Validate exercises the identical discovery, render, and static-copy
// pipeline without writing anything, to check a theme for problems ahead
// of a real build.
//
// ssg has no Tebex-specific knowledge of its own — a template that
// references store/basket/package data renders with only the theme's own
// config in scope until a caller supplies the rest. Options.Extend is the
// hook a caller uses to register a compatibility layer's filters,
// functions, and globals onto the engine before anything renders, and
// Options.ExtraVars supplies the data itself. BuildFS, Serve, and Validate
// all work with the same Options.
package ssg
