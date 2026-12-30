// Package sapling is a Twig-flavored template engine: extends/block
// inheritance, horizontal reuse (use), macros with import/from, filters,
// tests, and the usual control flow. It works standalone in any Go
// program that wants Twig-style templates; the ssg subpackage is one
// consumer of it, not the other way around.
//
// The engine has no knowledge of any specific data model — no store,
// basket, package, or anything Tebex-specific. It only knows the generic
// vocabulary listed below. A compatibility layer for a particular data
// source (Tebex or otherwise) is expected to be built entirely on top of
// these extension points, in a separate package.
//
// # Rendering pipeline
//
// A template source string is lexed (lexer.go) into tokens, parsed
// (parser.go) into an AST (ast.go), and cached as a *compiledTemplate.
// Rendering resolves the template's extends/use chain into a renderPlan
// (module.go), then walks the AST evaluating expressions (eval.go) and
// executing statements (exec.go) against an execState.
//
// # Context and scope priority
//
// Every render sees a three-tier scope chain, outermost first:
//
//  1. Engine globals, registered once via AddGlobal and shared by every
//     render.
//  2. Render vars, the map passed to Render/RenderString for this call.
//  3. Local scope: top-level set/import/from, plus nested block and
//     for-loop bodies.
//
// As in Twig, one local scope runs through a whole extends chain. A
// template that extends another first executes its own top-level
// statements, then its parent continues with the result, so a layout sees
// what its child set and can still change it. A block sees the variables as
// they are where it is printed; what it sets itself is gone afterwards. A
// for loop does change variables that existed before it, and drops the ones
// it introduced. Top-level imports stay with the template that wrote them.
//
// A name defined at an inner level shadows the same name at an outer
// one. {% include ... only %} drops render vars and local scope for the
// included template but engine globals remain visible, matching Twig.
//
// # Autoescaping
//
// {{ }} output is HTML-escaped by default, matching real Tebex themes,
// which are written assuming this and use |raw wherever a value is
// already-trusted HTML (e.g. {{ store.css|raw }}). |escape / |e also mark
// their result as safe so it isn't escaped a second time when printed. An
// engine can opt out entirely with WithAutoescape(false) — useful for
// non-HTML output such as plain-text templates. This is a single
// engine-wide on/off switch, not Twig's per-file-extension guessing:
// every real Tebex theme file is HTML, so one flag is enough.
//
// # Numeric strings
//
// Arithmetic (+ - * / // % **) and comparison (== != < > <= >=) coerce a
// well-formed numeric string (e.g. "4.99") into a number when the other
// operand is numeric, matching PHP/Twig's loose "numeric string"
// semantics — real theme code relies on this directly, multiplying a
// quantity by the string a formatting filter produces:
// {{ package.quantity * package.price|money }}. Non-numeric strings are
// unaffected.
//
// # Extension points
//
//   - AddFilter / AddTest / AddFunction register a |filter, an `is test`,
//     or a bare function(), respectively.
//   - AddGlobal registers a value visible to every template (§ above).
//   - AddTag registers a custom {% tagname %} statement via the
//     TagParser/TagContext/ExecutableNode/RenderContext types, without
//     touching the parser or executor for built-in tags.
//   - AttrGetter lets an external type fully own `obj.name` attribute
//     resolution instead of the default reflection-based field/method
//     lookup, and — since it takes over resolution entirely — also
//     blocks arbitrary obj.method(args) call-syntax reflection on that
//     type, attribute(obj, 'method', args) included. This is the
//     recommended shape for structured external data.
//   - Loader resolves a template name to its source; FilesystemLoader and
//     MapLoader are the two built-in implementations.
package sapling
