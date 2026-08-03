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

// Build turns a sourceDir (templates/, partials/, static/, sapling.yaml)
// into a compiled theme written to destDir on the real filesystem, with
// minification enabled.
func Build(sourceDir, destDir string) error {
	return BuildFS(sourceDir, afero.NewOsFs(), destDir, Options{Minify: true})
}

// BuildFS is Build with the output filesystem and options made explicit.
// destFs/destRoot is where rendered pages and copied static files are
// written; sourceDir is always read from the real OS filesystem, since
// it's the user's actual theme project on disk.
func BuildFS(sourceDir string, destFs afero.Fs, destRoot string, opts Options) error {
	destRoot = filepath.ToSlash(destRoot)

	cfg, err := LoadConfig(sourceDir)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	templatesDir := filepath.Join(sourceDir, "templates")
	staticDir := filepath.Join(sourceDir, "static")

	names, err := discoverTemplates(templatesDir)
	if err != nil {
		return fmt.Errorf("discover templates: %w", err)
	}

	if err := destFs.MkdirAll(destRoot, 0o755); err != nil {
		return err
	}

	// The loader root is the theme root (not templatesDir), so
	// {% include "partials/header.twig" %} resolves alongside
	// "templates/index.twig".
	eng := sapling.New(sapling.NewFilesystemLoader(sourceDir))
	for _, name := range names {
		if err := renderTemplateFS(eng, name, cfg, destFs, destRoot, opts); err != nil {
			return fmt.Errorf("render %q: %w", name, err)
		}
	}

	if err := copyDirFS(staticDir, destFs, destRoot, opts); err != nil {
		return fmt.Errorf("copy static: %w", err)
	}

	return nil
}

// discoverTemplates walks templatesDir for .twig files, returning their
// names relative to templatesDir's parent (e.g. "templates/basket.twig")
// — directly usable as both the sapling engine's template name (whose
// loader root is the theme root) and outputPathForTemplate's input.
func discoverTemplates(templatesDir string) ([]string, error) {
	info, err := os.Stat(templatesDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("%s does not exist", templatesDir)
		}
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s is not a directory", templatesDir)
	}

	themeRoot := filepath.Dir(templatesDir)
	var names []string
	err = filepath.WalkDir(templatesDir, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if strings.HasPrefix(d.Name(), ".") && p != templatesDir {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(d.Name(), ".") || strings.ToLower(filepath.Ext(d.Name())) != ".twig" {
			return nil
		}
		rel, err := filepath.Rel(themeRoot, p)
		if err != nil {
			return err
		}
		names = append(names, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		return nil, err
	}
	return names, nil
}

// renderTemplateFS renders one top-level theme template (e.g.
// "templates/basket.twig") to its pretty-URL output path, with the
// theme's own config as the only real context; everything else
// (store/basket/package/customer) a template references is left as an
// undefined placeholder until a Tebex compatibility layer supplies it.
func renderTemplateFS(eng *sapling.Sapling, name string, cfg *Config, destFs afero.Fs, destRoot string, opts Options) error {
	var buf bytes.Buffer
	if err := eng.Render(&buf, name, map[string]any{"theme": cfg}); err != nil {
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

	outPath := outputPathForTemplate(destRoot, name)
	if err := destFs.MkdirAll(path.Dir(outPath), 0o755); err != nil {
		return err
	}
	return afero.WriteFile(destFs, outPath, data, 0o644)
}

// outputPathForTemplate maps a template name (relative to the theme
// root, e.g. "templates/basket.twig") to a pretty-URL output path:
// "<destRoot>/basket/index.html". "templates/index.twig" maps to
// "<destRoot>/index.html", and nested template paths are preserved
// ("templates/legal/terms.twig" -> "<destRoot>/legal/terms/index.html").
func outputPathForTemplate(destRoot, name string) string {
	rel := strings.TrimSuffix(strings.TrimPrefix(name, "templates/"), ".twig")
	if rel == "index" {
		return path.Join(destRoot, "index.html")
	}
	return path.Join(destRoot, rel, "index.html")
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
