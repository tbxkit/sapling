package ssg

import (
	"bytes"

	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/styles"
)

// chromaStyleName must match the style passed to the goldmark
// highlighting extension in page.go, so the CSS classes chroma emits
// inline line up with the stylesheet generated here.
const chromaStyleName = "github"

// chromaCSS renders the CSS for chromaStyleName's token classes, for
// fenced code blocks highlighted with class-based (not inline-style)
// output.
func chromaCSS() ([]byte, error) {
	style := styles.Get(chromaStyleName)
	if style == nil {
		style = styles.Fallback
	}
	formatter := chromahtml.New(chromahtml.WithClasses(true))
	var buf bytes.Buffer
	if err := formatter.WriteCSS(&buf, style); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
