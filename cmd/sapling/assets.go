package main

import (
	"io/fs"

	"github.com/tbxkit/sapling/tebextheme"
)

// tebexExtraStatic is the sapling CLI's own default asset wiring: since it
// self-describes as "A Tebex Twig theme compiler" (see rootCmd in main.go),
// it — unlike the generic ssg package — is allowed to know tebextheme
// exists, and merges its embedded browser JS runtime into every build under
// /tebex/, alongside the theme's own static/ output.
func tebexExtraStatic() map[string]fs.FS {
	return map[string]fs.FS{"tebex": tebextheme.Assets()}
}
