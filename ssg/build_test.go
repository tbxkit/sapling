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
	if !strings.Contains(home, "My Test Site") {
		t.Errorf("home page missing site title, got:\n%s", home)
	}
	if !strings.Contains(home, "Welcome home.") {
		t.Errorf("home page missing content, got:\n%s", home)
	}
	if !strings.Contains(home, "Hello World") {
		t.Errorf("home page should list Hello World post, got:\n%s", home)
	}

	about := mustReadFile(t, filepath.Join(dest, "about", "index.html"))
	if !strings.Contains(about, "This is the about page.") {
		t.Errorf("about page missing content, got:\n%s", about)
	}

	posts := mustReadFile(t, filepath.Join(dest, "posts", "index.html"))
	if !strings.Contains(posts, "All posts.") || !strings.Contains(posts, "Hello World") {
		t.Errorf("posts section page missing expected content, got:\n%s", posts)
	}

	post := mustReadFile(t, filepath.Join(dest, "posts", "hello-world", "index.html"))
	if !strings.Contains(post, "<strong>first</strong>") {
		t.Errorf("post markdown not rendered to HTML, got:\n%s", post)
	}

	if _, err := os.Stat(filepath.Join(dest, "posts", "secret-draft", "index.html")); !os.IsNotExist(err) {
		t.Errorf("draft post should not be built, stat err = %v", err)
	}

	robots := mustReadFile(t, filepath.Join(dest, "robots.txt"))
	if !strings.Contains(robots, "User-agent: *") {
		t.Errorf("static file not copied correctly, got:\n%s", robots)
	}

	if _, err := os.Stat(filepath.Join(dest, "css", "chroma.css")); err != nil {
		t.Errorf("expected generated chroma.css, stat err = %v", err)
	}

	// "Café Notes.md" should normalize to a clean ASCII slug, not be
	// served under its raw accented/spaced filename.
	cafe := mustReadFile(t, filepath.Join(dest, "posts", "cafe-notes", "index.html"))
	if !strings.Contains(cafe, "Café Notes") {
		t.Errorf("cafe-notes page missing expected title, got:\n%s", cafe)
	}

	// colophon.twig is a Twig content page (not Markdown): its body must
	// be evaluated with `site` in scope, not dumped as literal text, and
	// its YAML front matter must not leak into the output.
	colophon := mustReadFile(t, filepath.Join(dest, "colophon", "index.html"))
	if !strings.Contains(colophon, "This site has 2 posts") {
		t.Errorf("twig content page did not evaluate site.Sections, got:\n%s", colophon)
	}
	if !strings.Contains(colophon, `newest being "Café Notes"`) {
		t.Errorf("twig content page did not evaluate site.Sections[\"posts\"][0], got:\n%s", colophon)
	}
	if strings.Contains(colophon, "{{") || strings.Contains(colophon, "title: Colophon") {
		t.Errorf("twig content page leaked raw template syntax or front matter, got:\n%s", colophon)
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
	if !strings.Contains(string(home), "My Test Site") {
		t.Errorf("in-memory home page missing site title, got:\n%s", home)
	}

	exists, err := afero.Exists(fs, "/posts/hello-world/index.html")
	if err != nil || !exists {
		t.Errorf("expected /posts/hello-world/index.html to exist in memory fs, exists=%v err=%v", exists, err)
	}
}

// TestMinifyReducesSize builds the same fixture site with and without
// minification and checks the minified output is meaningfully smaller.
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

	plainCSS, err := afero.ReadFile(plain, "/css/chroma.css")
	if err != nil {
		t.Fatalf("read unminified chroma.css: %v", err)
	}
	minifiedCSS, err := afero.ReadFile(minified, "/css/chroma.css")
	if err != nil {
		t.Fatalf("read minified chroma.css: %v", err)
	}
	if len(minifiedCSS) >= len(plainCSS) {
		t.Errorf("expected minified chroma.css (%d bytes) to be smaller than unminified (%d bytes)", len(minifiedCSS), len(plainCSS))
	}
}
