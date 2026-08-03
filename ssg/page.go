package ssg

import (
	"bytes"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/gosimple/slug"
	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/renderer/html"
)

var markdown = goldmark.New(
	goldmark.WithExtensions(
		extension.GFM,
		highlighting.NewHighlighting(
			highlighting.WithStyle(chromaStyleName),
			highlighting.WithFormatOptions(chromahtml.WithClasses(true)),
		),
	),
	goldmark.WithRendererOptions(html.WithUnsafe()),
)

// Page is a single content page: a leaf page, a section index, or the
// site home.
type Page struct {
	Title   string
	Date    time.Time
	Draft   bool
	Slug    string
	Weight  int
	Section string
	Kind    string // "home", "section", or "page"
	URLPath string // absolute, slash-terminated, e.g. "/posts/hello/"
	Params  map[string]any
	Content string // rendered HTML
	File    string // path relative to content/

	// twigBody holds the front-matter-stripped source of a .twig content
	// file, pending a deferred render (it needs `page`/`site` in scope,
	// which don't exist yet at parse time — see renderTwigContent in
	// build.go). nil for Markdown pages, whose Content is already final.
	twigBody *string
}

// Permalink returns the page's URL path. It exists so templates can use
// either `page.URLPath` or `page.Permalink()`.
func (p *Page) Permalink() string { return p.URLPath }

// contentExts are the recognized content file extensions, most-preferred
// first: sapling is Twig-first, with Markdown as a convenience for
// prose-heavy pages.
var contentExts = map[string]bool{".twig": true, ".md": true}

// parsePage parses a single content file (Markdown or Twig) at
// contentDir/relPath.
func parsePage(contentDir, relPath string) (*Page, error) {
	data, err := os.ReadFile(filepath.Join(contentDir, relPath))
	if err != nil {
		return nil, err
	}
	meta, body, err := splitFrontMatter(data)
	if err != nil {
		return nil, err
	}
	if meta == nil {
		meta = map[string]any{}
	}

	var contentHTML string
	var twigBody *string
	if strings.EqualFold(path.Ext(relPath), ".twig") {
		src := string(body)
		twigBody = &src // rendered later, once `site` exists; see BuildFS
	} else {
		var buf bytes.Buffer
		if err := markdown.Convert(body, &buf); err != nil {
			return nil, err
		}
		contentHTML = buf.String()
	}

	relSlash := filepath.ToSlash(relPath)
	dir := path.Dir(relSlash)
	if dir == "." {
		dir = ""
	}
	dir = slugifyPath(dir)
	base := path.Base(relSlash)
	nameNoExt := strings.TrimSuffix(base, path.Ext(base))
	isIndex := nameNoExt == "_index"

	slugCandidate := nameNoExt
	if s, ok := meta["slug"].(string); ok && s != "" {
		slugCandidate = s
	}
	slugVal := slug.Make(slugCandidate)

	var urlPath string
	var kind string
	var section string
	switch {
	case isIndex && dir == "":
		urlPath = "/"
		kind = "home"
	case isIndex:
		urlPath = "/" + dir + "/"
		kind = "section"
		section = strings.SplitN(dir, "/", 2)[0]
	default:
		if dir == "" {
			urlPath = "/" + slugVal + "/"
		} else {
			urlPath = "/" + dir + "/" + slugVal + "/"
			section = strings.SplitN(dir, "/", 2)[0]
		}
		kind = "page"
	}

	title := titleFromMeta(meta, nameNoExt)
	weight, _ := toIntAny(meta["weight"])

	return &Page{
		Title:    title,
		Date:     parseDate(meta["date"]),
		Draft:    isTruthyAny(meta["draft"]),
		Slug:     slugVal,
		Weight:   weight,
		Section:  section,
		Kind:     kind,
		URLPath:  urlPath,
		Params:   meta,
		Content:  contentHTML,
		File:     relSlash,
		twigBody: twigBody,
	}, nil
}

// slugifyPath normalizes each "/"-separated segment of a content-relative
// directory path through slug.Make, so accented, spaced, or mixed-case
// folder names produce clean ASCII kebab-case URL segments too.
func slugifyPath(p string) string {
	if p == "" {
		return ""
	}
	parts := strings.Split(p, "/")
	for i, part := range parts {
		parts[i] = slug.Make(part)
	}
	return strings.Join(parts, "/")
}

func titleFromMeta(meta map[string]any, fallback string) string {
	if v, ok := meta["title"].(string); ok && v != "" {
		return v
	}
	return fallback
}

func parseDate(v any) time.Time {
	switch t := v.(type) {
	case time.Time:
		return t
	case string:
		for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05", "2006-01-02 15:04:05", "2006-01-02"} {
			if parsed, err := time.Parse(layout, t); err == nil {
				return parsed
			}
		}
	}
	return time.Time{}
}

func isTruthyAny(v any) bool {
	b, ok := v.(bool)
	return ok && b
}

func toIntAny(v any) (int, bool) {
	switch t := v.(type) {
	case int:
		return t, true
	case int64:
		return int(t), true
	case float64:
		return int(t), true
	}
	return 0, false
}
