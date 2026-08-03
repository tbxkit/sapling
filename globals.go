package sapling

// AddGlobal registers a value available as name to every template this
// engine renders, regardless of what's passed to Render. Globals sit
// beneath render vars and local scope in lookup priority (see the package
// doc), so a template or a Render call can always shadow one locally.
//
// This is the intended integration point for a context provider (e.g. a
// future Tebex compatibility layer) to expose long-lived, render-agnostic
// values like `store` or `basket` without the engine knowing what they
// are.
func (eng *Sapling) AddGlobal(name string, val any) { eng.globals[name] = val }
