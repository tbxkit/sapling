package sapling

import (
	"bytes"
	"io"
	"sync"
)

// Sapling is a template engine instance: a Loader plus a cache of parsed
// templates and the registered filters/tests/functions/tags/globals
// available to every template it renders.
type Sapling struct {
	loader Loader

	mu    sync.RWMutex
	cache map[string]*compiledTemplate

	filters   map[string]FilterFunc
	tests     map[string]TestFunc
	functions map[string]FunctionFunc
	tags      map[string]TagParser
	globals   map[string]any

	// autoescape controls whether {{ }} output is HTML-escaped by
	// default; see WithAutoescape.
	autoescape bool
}

// Option configures a Sapling engine at construction time.
type Option func(*Sapling)

// WithAutoescape sets whether {{ }} output is HTML-escaped by default
// (true, the default set by New). Real Tebex themes are written against
// autoescaping being on — they use |raw explicitly wherever a value is
// meant to be rendered as trusted HTML (e.g. {{ store.css|raw }}) — so
// disabling it is only useful for non-HTML output (plain text templates,
// for example) or engines that want to opt out entirely.
func WithAutoescape(on bool) Option {
	return func(eng *Sapling) { eng.autoescape = on }
}

// New creates an engine that loads templates from loader. Builtin
// filters, tests, and functions are registered by default, and output is
// autoescaped by default (see WithAutoescape).
func New(loader Loader, opts ...Option) *Sapling {
	eng := &Sapling{
		loader:     loader,
		cache:      map[string]*compiledTemplate{},
		filters:    defaultFilters(),
		tests:      defaultTests(),
		functions:  defaultFunctions(),
		tags:       map[string]TagParser{},
		globals:    map[string]any{},
		autoescape: true,
	}
	for _, opt := range opts {
		opt(eng)
	}
	eng.filters["nl2br"] = filterNl2br(eng.autoescape)
	return eng
}

// AddFilter registers or overrides a filter available to all templates.
func (eng *Sapling) AddFilter(name string, fn FilterFunc) { eng.filters[name] = fn }

// AddTest registers or overrides an `is` test available to all templates.
func (eng *Sapling) AddTest(name string, fn TestFunc) { eng.tests[name] = fn }

// AddFunction registers or overrides a bare function() available to all
// templates.
func (eng *Sapling) AddFunction(name string, fn FunctionFunc) { eng.functions[name] = fn }

// Render renders the named template with vars as its top-level context,
// writing output to w.
func (eng *Sapling) Render(w io.Writer, name string, vars map[string]any) error {
	return eng.renderNamed(name, vars, w)
}

// RenderString is a convenience wrapper around Render that returns the
// output as a string.
func (eng *Sapling) RenderString(name string, vars map[string]any) (string, error) {
	var buf bytes.Buffer
	if err := eng.Render(&buf, name, vars); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// getCompiled returns the parsed form of name, loading and parsing it (and
// caching the result) on first use.
func (eng *Sapling) getCompiled(name string) (*compiledTemplate, error) {
	eng.mu.RLock()
	ct, ok := eng.cache[name]
	eng.mu.RUnlock()
	if ok {
		return ct, nil
	}

	eng.mu.Lock()
	defer eng.mu.Unlock()
	if ct, ok := eng.cache[name]; ok {
		return ct, nil
	}

	tpl, err := eng.loader.Load(name)
	if err != nil {
		return nil, err
	}
	src, err := io.ReadAll(tpl.Content)
	if err != nil {
		return nil, err
	}
	ct, err = compile(eng, name, string(src))
	if err != nil {
		return nil, err
	}
	eng.cache[name] = ct
	return ct, nil
}
