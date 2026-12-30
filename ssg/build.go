package ssg

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/spf13/afero"

	"github.com/tbxkit/sapling"
)

// Options controls optional build behavior.
type Options struct {
	// Minify runs rendered HTML and copied/generated CSS/JS through
	// tdewolff/minify before writing.
	Minify bool

	// ExtraStatic merges additional file sources into a build's static
	// output, each under destRoot joined with its map key as a path
	// prefix (an empty-string key merges directly into destRoot). ssg
	// itself has no opinion on what these sources are — the theme's own
	// static/ directory (copied unconditionally, see BuildFS) is handled
	// separately from this. This exists so an application built on ssg
	// can inject its own asset bundles (e.g. a Go embed.FS) into a build
	// without ssg needing to know anything about them.
	ExtraStatic map[string]fs.FS

	// Extend, if set, is called on the engine BuildFS constructs right
	// after creation, before anything is rendered — the hook a caller
	// uses to register additional filters/functions/tags/globals (e.g. a
	// Tebex compatibility layer) without ssg needing to know what they
	// are or where they come from. Validate applies it too.
	Extend func(*sapling.Sapling)

	// ExtraVars merges additional render vars into every page's context
	// alongside "theme" (see renderTemplateFS), the same kind of generic,
	// ssg-doesn't-need-to-understand-it hook Extend and ExtraStatic are:
	// a caller (e.g. a Tebex compatibility layer supplying store/basket/
	// package/customer preview data from a fixtures.json) can inject
	// arbitrary page context without ssg needing to know what "fixtures"
	// or "Tebex" means. Nil (the default) adds nothing, so a theme that
	// doesn't use this builds exactly as it did before ExtraVars existed.
	ExtraVars map[string]any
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
// it's the user's actual theme project on disk. A destination that would
// put output among the theme's own sources is refused before anything is
// written; see checkDestination.
func BuildFS(sourceDir string, destFs afero.Fs, destRoot string, opts Options) error {
	destRoot = filepath.ToSlash(destRoot)

	if err := checkSourceDir(sourceDir); err != nil {
		return err
	}

	cfg, err := LoadConfig(sourceDir)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	names, err := discoverTemplates(sourceDir)
	if err != nil {
		return fmt.Errorf("discover templates: %w", err)
	}
	if err := checkDuplicateOutputs(destRoot, names); err != nil {
		return err
	}
	if err := checkDestination(sourceDir, destFs, destRoot, names, opts); err != nil {
		return err
	}

	if err := destFs.MkdirAll(destRoot, 0o755); err != nil {
		return err
	}

	// The loader root is always the theme root, so both conventions
	// discoverTemplates supports resolve extends/include correctly:
	// {% include "partials/header.twig" %} alongside "templates/index.twig"
	// in Sapling's own starter-theme layout, or {% include "header_1.html" %}
	// alongside sibling "category.html" in a flat, real-Tebex-theme export.
	eng := sapling.New(sapling.NewFilesystemLoader(sourceDir))
	if opts.Extend != nil {
		opts.Extend(eng)
	}
	for _, name := range names {
		if err := renderTemplateFS(eng, name, cfg, destFs, destRoot, opts); err != nil {
			return fmt.Errorf("render %q: %w", name, err)
		}
	}

	return copyStatic(sourceDir, destFs, destRoot, opts)
}

// copyStatic writes a build's static output: the theme's own static/
// directory, then every opts.ExtraStatic source.
func copyStatic(sourceDir string, destFs afero.Fs, destRoot string, opts Options) error {
	if err := copyFS(os.DirFS(filepath.Join(sourceDir, "static")), destFs, destRoot, opts); err != nil {
		return fmt.Errorf("copy static: %w", err)
	}

	for prefix, srcFS := range opts.ExtraStatic {
		if err := copyFS(srcFS, destFs, path.Join(destRoot, prefix), opts); err != nil {
			return fmt.Errorf("copy extra static %q: %w", prefix, err)
		}
	}

	return nil
}

// checkSourceDir reports a clear, actionable error if sourceDir doesn't
// exist or isn't a directory, instead of letting a later os/filepath call
// surface a raw, OS-specific error (e.g. "GetFileAttributesEx ...: The
// system cannot find the path specified.") to the CLI user.
func checkSourceDir(sourceDir string) error {
	info, err := os.Stat(sourceDir)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("theme directory %q does not exist", sourceDir)
		}
		return fmt.Errorf("theme directory %q: %w", sourceDir, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("theme directory %q is not a directory", sourceDir)
	}
	return nil
}

// discoverTemplates finds a theme's page templates, supporting two
// on-disk conventions:
//
//   - Sapling's own starter-theme layout (see example/): a templates/
//     subdirectory holds every routable page; partials/ (not walked
//     here — it's only ever reached via {% include %}) holds includes.
//   - A real Tebex theme export: a flat directory where page and
//     non-page files sit as siblings — layout.html, index.html,
//     category.html, header_1.html, module.*.html, etc., all in one
//     directory, with no templates/ subdirectory at all.
//
// discoverTemplates picks whichever convention the theme actually uses
// (templates/ present -> first convention, absent -> flat) rather than
// requiring the caller to say which. Either way, returned names are
// relative to sourceDir and directly usable as both the engine's
// template name (loader root is always sourceDir) and
// outputPathForTemplate's input.
//
// layout.* and module.*.* files are discovered (so {% extends %}/
// {% include %} can still reach them) but never returned as their own
// page — matching Tebex's own docs, which call out layout.html and
// module.*.html specifically as non-public templates. Any other
// discovered file is treated as a routable page; a real theme's
// include-only partials (header_1.html and similar) aren't otherwise
// distinguishable from pages by name alone, so — like Tebex's own docs —
// this doesn't try to guess beyond that documented pair. A static
// compile of such a file just renders in isolation, which is a known,
// acceptable limitation of statically compiling a normally-dynamic
// storefront.
func discoverTemplates(sourceDir string) ([]string, error) {
	walkRoot := filepath.Join(sourceDir, "templates")
	if info, err := os.Stat(walkRoot); err != nil || !info.IsDir() {
		if err != nil && !os.IsNotExist(err) {
			return nil, err
		}
		walkRoot = sourceDir
	}
	flat := walkRoot == sourceDir

	var names []string
	err := filepath.WalkDir(walkRoot, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p == walkRoot {
				return nil
			}
			if strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			// In flat mode there's no templates/partials/static split,
			// so skip sourceDir's other known non-page directories
			// explicitly instead of walking into them.
			if flat {
				switch d.Name() {
				case "partials", "static", "schemas", "themes":
					return filepath.SkipDir
				}
			}
			return nil
		}
		if strings.HasPrefix(d.Name(), ".") || !isTemplateExt(d.Name()) || isNonPageTemplate(d.Name()) {
			return nil
		}
		rel, err := filepath.Rel(sourceDir, p)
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

// checkDuplicateOutputs reports an error if two or more discovered
// templates would render to the same output path — most commonly
// index.twig and index.html both present (both strip to the "index"
// stem outputPathForTemplate builds a path from). Without this check,
// whichever template happened to sort last in filepath.WalkDir's
// lexical order would silently overwrite the other's rendered output
// with no error or warning; a compiler must never silently discard a
// source file.
func checkDuplicateOutputs(destRoot string, names []string) error {
	byOutput := map[string][]string{}
	for _, name := range names {
		out := outputPathForTemplate(destRoot, name)
		byOutput[out] = append(byOutput[out], name)
	}
	var outputs []string
	for out, srcs := range byOutput {
		if len(srcs) > 1 {
			outputs = append(outputs, out)
		}
	}
	if len(outputs) == 0 {
		return nil
	}
	sort.Strings(outputs)
	out := outputs[0]
	srcs := byOutput[out]
	sort.Strings(srcs)
	return fmt.Errorf("%s and %s both render to %s — rename one of them", srcs[0], srcs[1], out)
}

// isTemplateExt reports whether name's extension marks it as a Twig
// template — ".twig" (Sapling's own convention) or ".html" (the
// extension real Tebex theme exports use for Twig-flavored markup).
func isTemplateExt(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".twig", ".html":
		return true
	}
	return false
}

// isNonPageTemplate reports whether name is one of the two file-name
// patterns Tebex's own docs call out as non-public: the theme's single
// layout file, or a module partial.
func isNonPageTemplate(name string) bool {
	stem := strings.TrimSuffix(name, filepath.Ext(name))
	return stem == "layout" || strings.HasPrefix(name, "module.")
}

// renderTemplateFS renders one top-level theme template (e.g.
// "templates/basket.twig") to its pretty-URL output path, with the
// theme's own config plus opts.ExtraVars as context; anything a template
// references beyond that (store/basket/package/customer, absent an
// ExtraVars-supplying caller) is left as an undefined placeholder.
func renderTemplateFS(eng *sapling.Sapling, name string, cfg *Config, destFs afero.Fs, destRoot string, opts Options) error {
	// ExtraVars is copied in first and "theme" set after, so a
	// fixtures.json (or any other ExtraVars source) can never shadow the
	// theme's own config — theme stays authoritative regardless of what
	// an ExtraVars key happens to be named.
	vars := make(map[string]any, len(opts.ExtraVars)+1)
	for k, v := range opts.ExtraVars {
		vars[k] = v
	}
	vars["theme"] = cfg

	var buf bytes.Buffer
	if err := eng.Render(&buf, name, vars); err != nil {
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
// root, e.g. "templates/basket.twig" or, for a flat real-Tebex-theme
// layout, "category.html") to a pretty-URL output path:
// "<destRoot>/basket/index.html" or "<destRoot>/category/index.html".
// An "index" name maps to "<destRoot>/index.html", and nested template
// paths are preserved ("templates/legal/terms.twig" ->
// "<destRoot>/legal/terms/index.html").
func outputPathForTemplate(destRoot, name string) string {
	rel := strings.TrimPrefix(name, "templates/")
	rel = strings.TrimSuffix(rel, filepath.Ext(rel))
	if rel == "index" {
		return path.Join(destRoot, "index.html")
	}
	return path.Join(destRoot, rel, "index.html")
}

// copyFS copies every file in srcFS into destFs under destRoot, minifying
// CSS/JS along the way when opts.Minify is set. srcFS not existing at all
// (fs.ErrNotExist from its root) is not an error — e.g. a theme with no
// static/ directory — but srcFS existing as a non-directory is refused by
// fs.WalkDir itself.
func copyFS(srcFS fs.FS, destFs afero.Fs, destRoot string, opts Options) error {
	info, err := fs.Stat(srcFS, ".")
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return err
	}
	if !info.IsDir() {
		return nil
	}
	return fs.WalkDir(srcFS, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p == "." {
			return nil
		}
		target := path.Join(destRoot, filepath.ToSlash(p))
		if d.IsDir() {
			return destFs.MkdirAll(target, 0o755)
		}

		data, err := fs.ReadFile(srcFS, p)
		if err != nil {
			return err
		}
		if opts.Minify {
			if mediatype, ok := mediaTypeByExt(filepath.Ext(p)); ok {
				minified, err := minifyBytes(mediatype, data)
				if err != nil {
					return fmt.Errorf("minify %s: %w", p, err)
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
