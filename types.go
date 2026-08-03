package sapling

import "io"

// Template is a single template's raw source, as returned by a Loader.
type Template struct {
	Name string

	Content io.Reader
}

// Loader resolves a template name to its source. Names are
// engine-defined (e.g. "partials/header.twig") and are what
// extends/use/import/from/include reference.
type Loader interface {
	Load(name string) (*Template, error)
}
