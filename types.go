package sapling

import "io"

// Template is a single template's raw source, as returned by a Loader.
type Template struct {
	Name string

	Content io.Reader
}

// StringTemplate is a convenience Template backed by an in-memory string,
// most useful for tests and MapLoader.
type StringTemplate struct {
	Name    string
	Content string
}

// Loader resolves a template name to its source. Names are
// engine-defined (e.g. "partials/header.twig") and are what
// extends/use/import/from/include reference.
type Loader interface {
	Load(name string) (*Template, error)
}
