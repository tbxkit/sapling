package tebextheme

import (
	"io/fs"

	"github.com/tbxkit/sapling/tebextheme/assets"
)

// Assets returns tebextheme's embedded browser JS runtime (tebex-checkout.js,
// headless-client.js, basket.js) as an fs.FS, ready to merge into a build's
// static output via ssg.Options.ExtraStatic. See tebextheme/assets/*.js for
// the runtime itself and doc.go for why it exists.
func Assets() fs.FS {
	return assets.FS()
}
