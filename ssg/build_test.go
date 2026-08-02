package ssg_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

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
}
