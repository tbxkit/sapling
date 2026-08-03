package main

import (
	"io/fs"

	"github.com/tbxkit/sapling/tebextheme"
)

// tebexExtraStatic merges tebextheme's embedded browser JS runtime into
// every build under /tebex/, alongside the theme's own static/ output.
func tebexExtraStatic() map[string]fs.FS {
	return map[string]fs.FS{"tebex": tebextheme.Assets()}
}
