// Package assets embeds the vanilla-JS runtime tebextheme ships for making
// a Sapling-built static Tebex theme function in the browser: basket
// mutations and checkout, talking directly to the public Tebex Headless API
// (see headless-client.js) since a static build has no backend of its own
// to mediate them. See ../doc.go for why this exists and what it
// deliberately doesn't do.
package assets

import "embed"

//go:embed *.js
var files embed.FS

// FS returns the embedded JS runtime (tebex-checkout.js, headless-client.js,
// basket.js) as a read-only fs.FS, ready to be merged into a build's static
// output — see ssg.Options.ExtraStatic.
func FS() embed.FS {
	return files
}
