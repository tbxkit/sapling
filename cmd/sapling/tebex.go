package main

import (
	"fmt"

	"github.com/tbxkit/sapling"
	"github.com/tbxkit/sapling/tebextheme"
)

// tebexExtend loads sourceDir's schema.json and fixtures.json (each
// optional — see tebextheme.LoadSchema/LoadFixtures) and returns the two
// things ssg needs to build/serve/validate a Tebex theme without ever
// importing tebextheme itself:
//
//   - the composition-boundary hook ssg.Options.Extend and ssg.Validate's
//     extend parameter both take: a closure that registers tebextheme's
//     Tebex-specific filters and functions (money, asset, config, __, _p)
//     on an engine, with config() backed by the theme's own declared
//     schema.json defaults when it has one.
//   - the render vars ssg.Options.ExtraVars takes: store/basket/package/
//     category/customer preview data flattened from the theme's own
//     fixtures.json, when it has one.
//
// This is the only place in the CLI that knows about tebextheme — ssg and
// the sapling engine itself never do.
//
// A malformed schema.json or fixtures.json is returned as an error here
// rather than silently ignored, since config() and the fixture vars would
// otherwise build on data the theme never actually declared.
func tebexExtend(sourceDir string) (func(*sapling.Sapling), map[string]any, error) {
	schema, err := tebextheme.LoadSchema(sourceDir)
	if err != nil {
		return nil, nil, fmt.Errorf("load schema.json: %w", err)
	}
	fixtures, err := tebextheme.LoadFixtures(sourceDir)
	if err != nil {
		return nil, nil, fmt.Errorf("load fixtures.json: %w", err)
	}

	extend := func(eng *sapling.Sapling) {
		tebextheme.Register(eng, tebextheme.Options{Config: schema.Defaults()})
	}
	return extend, fixtures.RenderVars(), nil
}
