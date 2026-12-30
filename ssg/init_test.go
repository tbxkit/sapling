package ssg_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/afero"

	"github.com/tbxkit/sapling/ssg"
)

// TestInitFSCreatesMinimalLayout confirms InitFS writes exactly
// sapling.yaml and templates/index.twig — nothing Tebex-shaped — into a
// fresh directory.
func TestInitFSCreatesMinimalLayout(t *testing.T) {
	fs := afero.NewMemMapFs()
	dir := "new-theme"

	if err := ssg.InitFS(fs, dir); err != nil {
		t.Fatalf("InitFS: %v", err)
	}

	if exists, _ := afero.Exists(fs, filepath.Join(dir, "sapling.yaml")); !exists {
		t.Error("expected sapling.yaml to be created")
	}
	if exists, _ := afero.Exists(fs, filepath.Join(dir, "templates", "index.twig")); !exists {
		t.Error("expected templates/index.twig to be created")
	}
	// Nothing that would imitate a real Tebex export.
	for _, forbidden := range []string{"schema.json", "layout.html", "layout.twig"} {
		if exists, _ := afero.Exists(fs, filepath.Join(dir, forbidden)); exists {
			t.Errorf("InitFS must not generate %s — that's Tebex's, not Sapling's, to create", forbidden)
		}
	}
}

// TestInitThenBuildAndValidate confirms a freshly-initialized project is
// immediately valid input to BuildFS and Validate — the actual
// init -> validate -> build workflow, not just isolated file writes.
// BuildFS/Validate always read their source from the real OS filesystem
// (see BuildFS's own doc comment), so this needs a real temp dir rather
// than the in-memory fs the other InitFS tests use.
func TestInitThenBuildAndValidate(t *testing.T) {
	dir := t.TempDir()

	if err := ssg.Init(dir); err != nil {
		t.Fatalf("Init: %v", err)
	}

	report, err := ssg.Validate(dir, ssg.Options{})
	if err != nil {
		t.Fatalf("Validate on a freshly-initialized theme: %v", err)
	}
	if !report.OK() {
		t.Fatalf("expected a freshly-initialized theme to validate clean, got: %v", report.Issues)
	}

	out := afero.NewMemMapFs()
	if err := ssg.BuildFS(dir, out, "/", ssg.Options{}); err != nil {
		t.Fatalf("BuildFS on a freshly-initialized theme: %v", err)
	}
	home, err := afero.ReadFile(out, "/index.html")
	if err != nil {
		t.Fatalf("read built /index.html: %v", err)
	}
	if !strings.Contains(string(home), "My Theme") {
		t.Errorf("built output = %q, want it to contain the starter theme.name", home)
	}
}

// TestInitFSRefusesExistingConfig confirms InitFS won't overwrite a
// directory that already has a Sapling config file.
func TestInitFSRefusesExistingConfig(t *testing.T) {
	fs := afero.NewMemMapFs()
	dir := "existing-theme"
	if err := afero.WriteFile(fs, filepath.Join(dir, "sapling.yaml"), []byte("name: Already Here\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	err := ssg.InitFS(fs, dir)
	if err == nil {
		t.Fatal("expected InitFS to refuse a directory that already has sapling.yaml")
	}
	if !strings.Contains(err.Error(), "sapling.yaml") {
		t.Errorf("err = %q, want it to name the conflicting file", err)
	}

	// Confirm nothing was touched.
	data, readErr := afero.ReadFile(fs, filepath.Join(dir, "sapling.yaml"))
	if readErr != nil || string(data) != "name: Already Here\n" {
		t.Errorf("existing sapling.yaml was modified: %q (err %v)", data, readErr)
	}
	if exists, _ := afero.Exists(fs, filepath.Join(dir, "templates", "index.twig")); exists {
		t.Error("InitFS must not have written templates/index.twig after refusing")
	}
}

// TestInitFSRefusesExistingTemplatesDir confirms InitFS also refuses when
// a templates/ directory already exists, even with no config file yet.
func TestInitFSRefusesExistingTemplatesDir(t *testing.T) {
	fs := afero.NewMemMapFs()
	dir := "existing-theme"
	if err := afero.WriteFile(fs, filepath.Join(dir, "templates", "about.twig"), []byte("hi"), 0o644); err != nil {
		t.Fatal(err)
	}

	err := ssg.InitFS(fs, dir)
	if err == nil {
		t.Fatal("expected InitFS to refuse a directory that already has templates/")
	}
	if !strings.Contains(err.Error(), "templates/") {
		t.Errorf("err = %q, want it to mention templates/", err)
	}
}

