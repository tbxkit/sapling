package ssg_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/afero"

	"github.com/tbxkit/sapling/ssg"
)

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
