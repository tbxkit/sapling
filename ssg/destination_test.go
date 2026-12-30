package ssg_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/afero"

	"github.com/tbxkit/sapling/ssg"
)

// writeFiles creates files (slash-separated path -> content) under root.
func writeFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// snapshot returns every file under root with its content.
func snapshot(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(p)
		out[p] = string(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// TestBuildRefusesDestinationInTheme covers destinations that would mix
// output into the theme's own sources: overwriting them, or having the
// next build read the output back as pages. Each must be refused before
// anything is written.
func TestBuildRefusesDestinationInTheme(t *testing.T) {
	flat := map[string]string{"theme/index.html": "home", "theme/about.html": "about"}
	structured := map[string]string{
		"theme/templates/index.html": "home",
		"theme/partials/a.twig":      "a",
		"theme/static/a.txt":         "a",
	}
	cases := []struct {
		name  string
		files map[string]string
		dest  string
	}{
		{"flat: the theme itself", flat, "theme"},
		{"flat: a folder in it", flat, "theme/public"},
		{"flat: a deep new folder in it", flat, "theme/a/b/c"},
		{"flat: spelled indirectly", flat, "other/../theme/public"},
		{"flat: a page landing in it from the parent folder", map[string]string{"theme/index.html": "home", "theme/theme.html": "x"}, "."},
		{"templates", structured, "theme/templates"},
		{"in templates", structured, "theme/templates/out"},
		{"partials", structured, "theme/partials"},
		{"static", structured, "theme/static/out"},
		{"a page landing in templates", map[string]string{"theme/templates/index.html": "home", "theme/templates/templates.html": "x"}, "theme"},
		{"a static file landing in templates", map[string]string{"theme/templates/index.html": "home", "theme/static/templates/index.html": "x"}, "theme"},
		{"a static file landing on the config", map[string]string{"theme/templates/index.html": "home", "theme/sapling.yaml": "name: a", "theme/static/sapling.yaml": "x"}, "theme"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			writeFiles(t, root, c.files)
			before := snapshot(t, root)

			dest := root + string(filepath.Separator) + filepath.FromSlash(c.dest)
			err := ssg.BuildFS(filepath.Join(root, "theme"), afero.NewOsFs(), dest, ssg.Options{})
			if err == nil || !strings.Contains(err.Error(), "outside the theme") {
				t.Errorf("err = %v, want a refusal that says to build outside the theme", err)
			}
			after := snapshot(t, root)
			if len(after) != len(before) {
				t.Errorf("files after = %v, want only the original %v", after, before)
			}
			for p, content := range before {
				if after[p] != content {
					t.Errorf("%s changed from %q to %q", p, content, after[p])
				}
			}
		})
	}
}

// TestBuildRefusesDestinationThroughSymlink confirms a link into the theme
// is recognized for what it is.
func TestBuildRefusesDestinationThroughSymlink(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{"theme/index.html": "home"})
	link := filepath.Join(root, "link")
	if err := os.Symlink(filepath.Join(root, "theme"), link); err != nil {
		t.Skipf("can't create symlinks here: %v", err)
	}
	if err := ssg.BuildFS(filepath.Join(root, "theme"), afero.NewOsFs(), filepath.Join(link, "public"), ssg.Options{}); err == nil {
		t.Error("expected a build through a link into the theme to be refused")
	}
}

// TestBuildAllowsOtherDestinations confirms the guard leaves ordinary
// destinations alone, including building twice into the same one.
func TestBuildAllowsOtherDestinations(t *testing.T) {
	flat := map[string]string{"theme/index.html": "home", "theme/about.html": "about"}
	structured := map[string]string{"theme/templates/index.twig": "home", "theme/static/a.txt": "a"}
	cases := []struct {
		name  string
		files map[string]string
		dest  string
	}{
		{"flat: next to the theme", flat, "public"},
		{"flat: a similar name", flat, "theme-public"},
		{"flat: the parent folder", flat, "."},
		{"public in the theme", structured, "theme/public"},
		{"the theme root", structured, "theme"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			writeFiles(t, root, c.files)
			dest := filepath.Join(root, filepath.FromSlash(c.dest))
			var counts []int
			for range 2 {
				if err := ssg.BuildFS(filepath.Join(root, "theme"), afero.NewOsFs(), dest, ssg.Options{}); err != nil {
					t.Fatalf("BuildFS: %v", err)
				}
				counts = append(counts, len(snapshot(t, root)))
			}
			if counts[0] != counts[1] {
				t.Errorf("second build left %d files, want the same %d as the first", counts[1], counts[0])
			}
		})
	}
}
