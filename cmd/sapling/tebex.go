package main

import (
	"fmt"

	"github.com/tbxkit/sapling"
	"github.com/tbxkit/sapling/tebextheme"
)

// tebexExtend loads sourceDir's schema.json (if it has one — see
// tebextheme.LoadSchema) and returns the composition-boundary hook
// ssg.Options.Extend and ssg.Validate's extend parameter both take: a
// closure that registers tebextheme's Tebex-specific filters and
// functions (money, asset, config, __, _p) on an engine, with config()
// backed by the theme's own declared schema.json defaults when it has
// one. This is the only place in the CLI that knows about tebextheme —
// ssg and the sapling engine itself never do.
//
// A malformed schema.json is returned as an error here rather than
// silently ignored, since config() would otherwise build on data the
// theme never actually declared.
func tebexExtend(sourceDir string) (func(*sapling.Sapling), error) {
	schema, err := tebextheme.LoadSchema(sourceDir)
	if err != nil {
		return nil, fmt.Errorf("load schema.json: %w", err)
	}

	return func(eng *sapling.Sapling) {
		tebextheme.Register(eng, tebextheme.Options{Config: schema.Defaults()})
	}, nil
}
