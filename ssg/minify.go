package ssg

import (
	"github.com/tdewolff/minify/v2"
	"github.com/tdewolff/minify/v2/css"
	"github.com/tdewolff/minify/v2/html"
	"github.com/tdewolff/minify/v2/js"
)

var minifier = newMinifier()

func newMinifier() *minify.M {
	m := minify.New()
	m.AddFunc("text/html", html.Minify)
	m.AddFunc("text/css", css.Minify)
	m.AddFunc("application/javascript", js.Minify)
	return m
}

// minifyBytes minifies data according to mediatype: "text/html",
// "text/css", or "application/javascript".
func minifyBytes(mediatype string, data []byte) ([]byte, error) {
	return minifier.Bytes(mediatype, data)
}
