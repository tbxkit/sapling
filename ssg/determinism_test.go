package ssg_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/afero"

	"github.com/tbxkit/sapling/ssg"
)

// TestBuildFSIsDeterministic builds the same theme twice into two
// separate in-memory filesystems and confirms every output file is
// byte-for-byte identical — the "verify repeated builds produce
// identical results" requirement. Runs several times to catch anything
// order-dependent (e.g. Go map iteration) that a single run could miss
// by luck.
func TestBuildFSIsDeterministic(t *testing.T) {
	src := filepath.Join("testdata", "site")

	firstFs := afero.NewMemMapFs()
	if err := ssg.BuildFS(src, firstFs, "/", ssg.Options{Minify: true}); err != nil {
		t.Fatalf("first build: %v", err)
	}
	first := snapshotFS(t, firstFs)

	for i := 0; i < 5; i++ {
		fs := afero.NewMemMapFs()
		if err := ssg.BuildFS(src, fs, "/", ssg.Options{Minify: true}); err != nil {
			t.Fatalf("build %d: %v", i, err)
		}
		got := snapshotFS(t, fs)
		if len(got) != len(first) {
			t.Fatalf("build %d produced %d files, first build produced %d", i, len(got), len(first))
		}
		for path, wantContent := range first {
			gotContent, ok := got[path]
			if !ok {
				t.Fatalf("build %d is missing %s, which the first build produced", i, path)
			}
			if gotContent != wantContent {
				t.Fatalf("build %d: %s differs from the first build's output", i, path)
			}
		}
	}
}

func snapshotFS(t *testing.T, fs afero.Fs) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := afero.Walk(fs, "/", func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		data, err := afero.ReadFile(fs, path)
		if err != nil {
			return err
		}
		out[path] = string(data)
		return nil
	})
	if err != nil {
		t.Fatalf("walk: %v", err)
	}
	return out
}

// TestBuildFSUTF8Content confirms non-ASCII template content (accented
// characters, emoji, and non-Latin scripts, all realistic in a
// storefront's product names or translations) survives a build
// unmangled.
func TestBuildFSUTF8Content(t *testing.T) {
	src := t.TempDir()
	if err := os.MkdirAll(filepath.Join(src, "templates"), 0o755); err != nil {
		t.Fatal(err)
	}
	content := "Café Münchën 日本語 emoji test 🎮🛒 — em dash"
	if err := os.WriteFile(filepath.Join(src, "templates", "index.twig"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	fs := afero.NewMemMapFs()
	if err := ssg.BuildFS(src, fs, "/", ssg.Options{Minify: false}); err != nil {
		t.Fatalf("BuildFS: %v", err)
	}
	got, err := afero.ReadFile(fs, "/index.html")
	if err != nil {
		t.Fatalf("read /index.html: %v", err)
	}
	if string(got) != content {
		t.Errorf("UTF-8 content round-trip = %q, want %q", got, content)
	}
}

// TestBuildFSDoesNotCleanStaleOutput documents current, tested behavior
// rather than leaving it as an untested assumption: BuildFS never
// removes files already present in destRoot. Rebuilding into the same
// destination after a source template is deleted leaves that template's
// previously-rendered output behind. This is a real, confirmed finding
// from this review — flagged in the review report as a product decision
// (should build clean stale output first, matching Hugo/Jekyll/Eleventy
// convention?) rather than fixed here, since cleaning a destination
// directory is a destructive-capability change (arbitrary directory
// deletion), a materially different risk than the pure correctness
// fixes made elsewhere in this pass. This test exists so that whichever
// way it's decided, the decision is deliberate and tested, not silent.
func TestBuildFSDoesNotCleanStaleOutput(t *testing.T) {
	src := t.TempDir()
	if err := os.MkdirAll(filepath.Join(src, "templates"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "templates", "one.twig"), []byte("one"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "templates", "two.twig"), []byte("two"), 0o644); err != nil {
		t.Fatal(err)
	}

	fs := afero.NewMemMapFs()
	if err := ssg.BuildFS(src, fs, "/", ssg.Options{}); err != nil {
		t.Fatalf("first build: %v", err)
	}
	if exists, _ := afero.Exists(fs, "/two/index.html"); !exists {
		t.Fatal("expected /two/index.html after the first build")
	}

	if err := os.Remove(filepath.Join(src, "templates", "two.twig")); err != nil {
		t.Fatal(err)
	}
	if err := ssg.BuildFS(src, fs, "/", ssg.Options{}); err != nil {
		t.Fatalf("second build: %v", err)
	}

	exists, _ := afero.Exists(fs, "/two/index.html")
	if !exists {
		t.Fatal("BuildFS's stale-output behavior changed: /two/index.html was removed. " +
			"If this was an intentional fix, update this test's name/comment to match, " +
			"don't just let it fail.")
	}
}
