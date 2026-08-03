package ssg

import (
	"bytes"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/spf13/afero"

	"github.com/tbxkit/sapling"
)

// Options controls optional build behavior.
type Options struct {
	// Minify runs rendered HTML and copied/generated CSS/JS through
	// tdewolff/minify before writing.
	Minify bool
}

// Build turns a sourceDir (content/, layouts/, static/, sapling.yaml) into
// a static site written to destDir on the real filesystem, with
// minification enabled.
func Build(sourceDir, destDir string) error {
	return BuildFS(sourceDir, afero.NewOsFs(), destDir, Options{Minify: true})
}

// BuildFS is Build with the output filesystem and options made explicit.
// destFs/destRoot is where rendered pages, copied static files, and the
// generated syntax-highlighting stylesheet are written; sourceDir is
// always read from the real OS filesystem, since it's the user's actual
// project on disk.
func BuildFS(sourceDir string, destFs afero.Fs, destRoot string, opts Options) error {
	destRoot = filepath.ToSlash(destRoot)

	cfg, err := LoadConfig(sourceDir)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	contentDir := filepath.Join(sourceDir, "content")
	layoutsDir := filepath.Join(sourceDir, "layouts")
	staticDir := filepath.Join(sourceDir, "static")

	pages, err := loadPages(contentDir)
	if err != nil {
		return fmt.Errorf("load content: %w", err)
	}
	site := buildSite(cfg, pages)
	if err := renderTwigContent(pages, site); err != nil {
		return fmt.Errorf("render content: %w", err)
	}

	if err := destFs.MkdirAll(destRoot, 0o755); err != nil {
		return err
	}

	eng := sapling.New(sapling.NewFilesystemLoader(layoutsDir))
	for _, p := range site.AllPages {
		layoutName, ok := resolveLayout(layoutsDir, p)
		if !ok {
			return fmt.Errorf("no layout found for %q (kind=%s, section=%s)", p.File, p.Kind, p.Section)
		}
		if err := renderPageFS(eng, layoutName, p, site, destFs, destRoot, opts); err != nil {
			return fmt.Errorf("render %q: %w", p.File, err)
		}
	}

	if err := copyDirFS(staticDir, destFs, destRoot, opts); err != nil {
		return fmt.Errorf("copy static: %w", err)
	}

	if err := writeChromaCSS(destFs, destRoot, opts); err != nil {
		return fmt.Errorf("write syntax highlighting stylesheet: %w", err)
	}

	return nil
}

func loadPages(contentDir string) ([]*Page, error) {
	info, err := os.Stat(contentDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s is not a directory", contentDir)
	}

	var pages []*Page
	err = filepath.WalkDir(contentDir, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if strings.HasPrefix(d.Name(), ".") && p != contentDir {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(d.Name(), ".") || !contentExts[strings.ToLower(filepath.Ext(d.Name()))] {
			return nil
		}
		rel, err := filepath.Rel(contentDir, p)
		if err != nil {
			return err
		}
		page, err := parsePage(contentDir, rel)
		if err != nil {
			return fmt.Errorf("%s: %w", rel, err)
		}
		if page.Draft {
			return nil
		}
		pages = append(pages, page)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return pages, nil
}

// renderTwigContent renders every .twig content page's body now that
// `site` is fully built, giving it the same `page`/`site` context a
// layout gets. It mutates p.Content on the shared *Page pointers, which
// is why it must run before layout rendering — layouts print
// `page.Content` as-is, whatever the source format was.
func renderTwigContent(pages []*Page, site *Site) error {
	loader := sapling.MapLoader{}
	for _, p := range pages {
		if p.twigBody != nil {
			loader[p.File] = *p.twigBody
		}
	}
	if len(loader) == 0 {
		return nil
	}

	eng := sapling.New(loader)
	for _, p := range pages {
		if p.twigBody == nil {
			continue
		}
		var buf bytes.Buffer
		if err := eng.Render(&buf, p.File, map[string]any{"page": p, "site": site}); err != nil {
			return fmt.Errorf("%s: %w", p.File, err)
		}
		p.Content = buf.String()
	}
	return nil
}

func renderPageFS(eng *sapling.Sapling, layoutName string, p *Page, site *Site, destFs afero.Fs, destRoot string, opts Options) error {
	var buf bytes.Buffer
	if err := eng.Render(&buf, layoutName, map[string]any{"page": p, "site": site}); err != nil {
		return err
	}
	data := buf.Bytes()
	if opts.Minify {
		minified, err := minifyBytes("text/html", data)
		if err != nil {
			return fmt.Errorf("minify html: %w", err)
		}
		data = minified
	}

	outPath := path.Join(destRoot, strings.Trim(p.URLPath, "/"), "index.html")
	if err := destFs.MkdirAll(path.Dir(outPath), 0o755); err != nil {
		return err
	}
	return afero.WriteFile(destFs, outPath, data, 0o644)
}

func copyDirFS(srcDir string, destFs afero.Fs, destRoot string, opts Options) error {
	info, err := os.Stat(srcDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if !info.IsDir() {
		return nil
	}
	return filepath.WalkDir(srcDir, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(srcDir, p)
		if err != nil {
			return err
		}
		target := path.Join(destRoot, filepath.ToSlash(rel))
		if d.IsDir() {
			return destFs.MkdirAll(target, 0o755)
		}

		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if opts.Minify {
			if mediatype, ok := mediaTypeByExt(filepath.Ext(p)); ok {
				minified, err := minifyBytes(mediatype, data)
				if err != nil {
					return fmt.Errorf("minify %s: %w", rel, err)
				}
				data = minified
			}
		}

		if err := destFs.MkdirAll(path.Dir(target), 0o755); err != nil {
			return err
		}
		return afero.WriteFile(destFs, target, data, 0o644)
	})
}

func mediaTypeByExt(ext string) (string, bool) {
	switch ext {
	case ".css":
		return "text/css", true
	case ".js":
		return "application/javascript", true
	}
	return "", false
}

func writeChromaCSS(destFs afero.Fs, destRoot string, opts Options) error {
	data, err := chromaCSS()
	if err != nil {
		return err
	}
	if opts.Minify {
		minified, err := minifyBytes("text/css", data)
		if err != nil {
			return err
		}
		data = minified
	}
	target := path.Join(destRoot, "css", "chroma.css")
	if err := destFs.MkdirAll(path.Dir(target), 0o755); err != nil {
		return err
	}
	return afero.WriteFile(destFs, target, data, 0o644)
}
