package ssg_test

import (
	iofs "io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/spf13/afero"

	"github.com/tbxkit/sapling"
	"github.com/tbxkit/sapling/ssg"
)

// TestBuildFSExtraStatic confirms Options.ExtraStatic merges an
// application-supplied fs.FS into a build's static output, under its map
// key as a destination prefix, alongside the theme's own static/ output —
// this is the generic hook cmd/sapling uses to inject tebextheme.Assets()
// without ssg needing to import tebextheme.
func TestBuildFSExtraStatic(t *testing.T) {
	extra := fstest.MapFS{
		"widget.js": &fstest.MapFile{Data: []byte("console.log('widget')")},
	}

	destFs := afero.NewMemMapFs()
	opts := ssg.Options{ExtraStatic: map[string]iofs.FS{"vendor": extra}}
	if err := ssg.BuildFS(filepath.Join("testdata", "site"), destFs, "/", opts); err != nil {
		t.Fatalf("BuildFS: %v", err)
	}

	widget, err := afero.ReadFile(destFs, "/vendor/widget.js")
	if err != nil {
		t.Fatalf("read /vendor/widget.js: %v", err)
	}
	if !strings.Contains(string(widget), "console.log") {
		t.Errorf("widget.js = %q, missing expected content", widget)
	}

	// The theme's own static/ output must still be there too.
	if exists, _ := afero.Exists(destFs, "/robots.txt"); !exists {
		t.Error("expected theme's own static/robots.txt to still be copied")
	}
}

// TestBuildFSExtend confirms Options.Extend registers additional
// filters/functions/tags/globals on the engine BuildFS constructs, before
// any template renders — the generic hook cmd/sapling uses to wire in
// tebextheme.Register without ssg needing to import tebextheme. shout is a
// synthetic filter, not anything Tebex-specific: this test only proves the
// mechanism, not any particular vendor's vocabulary.
func TestBuildFSExtend(t *testing.T) {
	src := t.TempDir()
	if err := os.MkdirAll(filepath.Join(src, "templates"), 0o755); err != nil {
		t.Fatal(err)
	}
	tpl := "{{ \"hi\"|shout }}"
	if err := os.WriteFile(filepath.Join(src, "templates", "index.twig"), []byte(tpl), 0o644); err != nil {
		t.Fatal(err)
	}

	shout := func(eng *sapling.Sapling) {
		eng.AddFilter("shout", func(v any, _ []any) (any, error) {
			return strings.ToUpper(v.(string)) + "!", nil
		})
	}

	fs := afero.NewMemMapFs()
	opts := ssg.Options{Extend: shout}
	if err := ssg.BuildFS(src, fs, "/", opts); err != nil {
		t.Fatalf("BuildFS with Extend: %v", err)
	}

	home, err := afero.ReadFile(fs, "/index.html")
	if err != nil {
		t.Fatalf("read /index.html: %v", err)
	}
	if !strings.Contains(string(home), "HI!") {
		t.Errorf("home page = %q, want it to contain the Extend-registered filter's output HI!", home)
	}

	// Without Extend, the same template must fail: shout is genuinely
	// undefined on a bare engine, not silently ignored.
	if err := ssg.BuildFS(src, afero.NewMemMapFs(), "/", ssg.Options{}); err == nil {
		t.Error("expected BuildFS without Extend to fail on the undefined shout filter")
	}
}

// TestBuildFSExtraVars confirms Options.ExtraVars merges additional render
// vars into every page's context alongside "theme" — the generic hook
// cmd/sapling uses to inject tebextheme's fixture data (store/basket/
// package/...) without ssg needing to know what "fixtures" or "Tebex"
// means. greeting is a synthetic var, not anything Tebex-specific: this
// test only proves the mechanism.
func TestBuildFSExtraVars(t *testing.T) {
	src := t.TempDir()
	if err := os.MkdirAll(filepath.Join(src, "templates"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "templates", "index.twig"), []byte("{{ greeting }} {{ theme.name }}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "sapling.yaml"), []byte("name: ExtraVars Theme\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	fs := afero.NewMemMapFs()
	opts := ssg.Options{ExtraVars: map[string]any{"greeting": "hi"}}
	if err := ssg.BuildFS(src, fs, "/", opts); err != nil {
		t.Fatalf("BuildFS with ExtraVars: %v", err)
	}

	home, err := afero.ReadFile(fs, "/index.html")
	if err != nil {
		t.Fatalf("read /index.html: %v", err)
	}
	if !strings.Contains(string(home), "hi ExtraVars Theme") {
		t.Errorf("home page = %q, want ExtraVars merged alongside theme", home)
	}

	// Without ExtraVars, greeting is genuinely undefined — same
	// "not silently ignored" guarantee TestBuildFSExtend checks for Extend.
	plain := afero.NewMemMapFs()
	if err := ssg.BuildFS(src, plain, "/", ssg.Options{}); err != nil {
		t.Fatalf("BuildFS without ExtraVars: %v", err)
	}
	home, err = afero.ReadFile(plain, "/index.html")
	if err != nil {
		t.Fatalf("read /index.html: %v", err)
	}
	if strings.Contains(string(home), "hi ") {
		t.Errorf("home page = %q, want greeting to render empty without ExtraVars", home)
	}
}

// TestBuildFSExtraVarsCannotOverrideTheme confirms an ExtraVars entry
// named "theme" can never shadow the theme's own Config — theme stays
// authoritative regardless of what an ExtraVars source (e.g. a
// fixtures.json with an accidental top-level "theme" key) supplies.
func TestBuildFSExtraVarsCannotOverrideTheme(t *testing.T) {
	src := t.TempDir()
	if err := os.MkdirAll(filepath.Join(src, "templates"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "templates", "index.twig"), []byte("{{ theme.name }}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "sapling.yaml"), []byte("name: Real Theme\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	fs := afero.NewMemMapFs()
	opts := ssg.Options{ExtraVars: map[string]any{"theme": "not the real theme"}}
	if err := ssg.BuildFS(src, fs, "/", opts); err != nil {
		t.Fatalf("BuildFS: %v", err)
	}

	home, err := afero.ReadFile(fs, "/index.html")
	if err != nil {
		t.Fatalf("read /index.html: %v", err)
	}
	if !strings.Contains(string(home), "Real Theme") {
		t.Errorf("home page = %q, want theme.name to still resolve to the real Config, not the ExtraVars override", home)
	}
}

func mustReadFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(data)
}

func TestBuild(t *testing.T) {
	dest := t.TempDir()
	if err := ssg.Build(filepath.Join("testdata", "site"), dest); err != nil {
		t.Fatalf("Build: %v", err)
	}

	home := mustReadFile(t, filepath.Join(dest, "index.html"))
	if !strings.Contains(home, "My Test Theme") {
		t.Errorf("home page missing theme name, got:\n%s", home)
	}
	if !strings.Contains(home, "A theme fixture for testing") {
		t.Errorf("home page missing theme tagline, got:\n%s", home)
	}
	if !strings.Contains(home, "site-header") {
		t.Errorf("home page missing partials/header.twig include, got:\n%s", home)
	}

	basket := mustReadFile(t, filepath.Join(dest, "basket", "index.html"))
	if !strings.Contains(basket, "Your basket is empty.") {
		t.Errorf("basket page missing empty-basket placeholder, got:\n%s", basket)
	}

	robots := mustReadFile(t, filepath.Join(dest, "robots.txt"))
	if !strings.Contains(robots, "User-agent: *") {
		t.Errorf("static file not copied correctly, got:\n%s", robots)
	}
}

// TestBuildFSInMemory exercises BuildFS directly against an in-memory
// afero.Fs (the same path sapling serve uses for fast rebuilds), rather
// than the real OS filesystem Build wraps.
func TestBuildFSInMemory(t *testing.T) {
	fs := afero.NewMemMapFs()
	if err := ssg.BuildFS(filepath.Join("testdata", "site"), fs, "/", ssg.Options{}); err != nil {
		t.Fatalf("BuildFS: %v", err)
	}

	home, err := afero.ReadFile(fs, "/index.html")
	if err != nil {
		t.Fatalf("read /index.html from memory fs: %v", err)
	}
	if !strings.Contains(string(home), "My Test Theme") {
		t.Errorf("in-memory home page missing theme name, got:\n%s", home)
	}

	exists, err := afero.Exists(fs, "/basket/index.html")
	if err != nil || !exists {
		t.Errorf("expected /basket/index.html to exist in memory fs, exists=%v err=%v", exists, err)
	}
}

// TestBuildFlatTebexLayout builds ssg/testdata/flat-site, a fixture
// shaped like a real Tebex theme export: a flat directory (no templates/
// subdirectory) mixing page files (index.html, category.html) with
// Tebex's own documented non-public files (layout.html, which every page
// extends, and module.example.html) — all using the .html extension real
// Tebex themes use, not .twig.
func TestBuildFlatTebexLayout(t *testing.T) {
	fs := afero.NewMemMapFs()
	if err := ssg.BuildFS(filepath.Join("testdata", "flat-site"), fs, "/", ssg.Options{}); err != nil {
		t.Fatalf("BuildFS: %v", err)
	}

	home, err := afero.ReadFile(fs, "/index.html")
	if err != nil {
		t.Fatalf("read /index.html: %v", err)
	}
	if !strings.Contains(string(home), "Flat Test Theme") {
		t.Errorf("home page missing theme name, got:\n%s", home)
	}
	if !strings.Contains(string(home), "site-header") {
		t.Errorf("home page missing layout.html's included header_1.html, got:\n%s", home)
	}
	if !strings.Contains(string(home), "A flat, real-Tebex-theme-shaped fixture") {
		t.Errorf("home page missing its own block content, got:\n%s", home)
	}

	category, err := afero.ReadFile(fs, "/category/index.html")
	if err != nil {
		t.Fatalf("read /category/index.html: %v", err)
	}
	if !strings.Contains(string(category), "Category page") {
		t.Errorf("category page missing its own block content, got:\n%s", category)
	}
	if !strings.Contains(string(category), "site-header") {
		t.Errorf("category page missing layout.html's included header_1.html, got:\n%s", category)
	}

	// layout.html and module.example.html are Tebex's own documented
	// non-public files: reachable via extends/include (proven above by
	// index.html and category.html both pulling in layout.html), but
	// never emitted as a standalone page of their own.
	if exists, _ := afero.Exists(fs, "/layout/index.html"); exists {
		t.Error("layout.html must not be rendered as its own standalone page")
	}
	if exists, _ := afero.DirExists(fs, "/module.example"); exists {
		t.Error("module.example.html must not be rendered as its own standalone page")
	}

	// header_1.html has no Tebex-documented non-public naming convention
	// (unlike layout.html/module.*.html), so it's discovered as a page
	// like any other file and rendered standalone too. This is a known,
	// accepted limitation of statically compiling a normally-dynamic
	// storefront — see discoverTemplates' doc comment — not a bug.
	if exists, _ := afero.Exists(fs, "/header_1/index.html"); !exists {
		t.Error("expected header_1.html to still be discovered as a page (documented limitation)")
	}
}

// TestMinifyReducesSize builds the same fixture site with and without
// minification and checks the minified output is meaningfully smaller,
// for both a rendered template and a copied static asset.
func TestMinifyReducesSize(t *testing.T) {
	plain := afero.NewMemMapFs()
	if err := ssg.BuildFS(filepath.Join("testdata", "site"), plain, "/", ssg.Options{Minify: false}); err != nil {
		t.Fatalf("BuildFS (unminified): %v", err)
	}
	minified := afero.NewMemMapFs()
	if err := ssg.BuildFS(filepath.Join("testdata", "site"), minified, "/", ssg.Options{Minify: true}); err != nil {
		t.Fatalf("BuildFS (minified): %v", err)
	}

	plainHTML, err := afero.ReadFile(plain, "/index.html")
	if err != nil {
		t.Fatalf("read unminified /index.html: %v", err)
	}
	minifiedHTML, err := afero.ReadFile(minified, "/index.html")
	if err != nil {
		t.Fatalf("read minified /index.html: %v", err)
	}
	if len(minifiedHTML) >= len(plainHTML) {
		t.Errorf("expected minified index.html (%d bytes) to be smaller than unminified (%d bytes)", len(minifiedHTML), len(plainHTML))
	}

	plainCSS, err := afero.ReadFile(plain, "/css/style.css")
	if err != nil {
		t.Fatalf("read unminified style.css: %v", err)
	}
	minifiedCSS, err := afero.ReadFile(minified, "/css/style.css")
	if err != nil {
		t.Fatalf("read minified style.css: %v", err)
	}
	if len(minifiedCSS) >= len(plainCSS) {
		t.Errorf("expected minified style.css (%d bytes) to be smaller than unminified (%d bytes)", len(minifiedCSS), len(plainCSS))
	}
}
