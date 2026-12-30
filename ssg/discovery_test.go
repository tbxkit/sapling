package ssg_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/afero"

	"github.com/tbxkit/sapling/ssg"
)

// TestBuildFSRejectsDuplicateOutputPaths is the regression test for a
// real bug found during review: templates/index.twig and
// templates/index.html both strip to the same output path
// (destRoot/index.html). Before checkDuplicateOutputs existed, BuildFS
// silently let whichever template sorted last in filepath.WalkDir's
// lexical order overwrite the other's rendered output with no error or
// warning at all.
func TestBuildFSRejectsDuplicateOutputPaths(t *testing.T) {
	src := t.TempDir()
	if err := os.MkdirAll(filepath.Join(src, "templates"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "templates", "index.twig"), []byte("twig version"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "templates", "index.html"), []byte("html version"), 0o644); err != nil {
		t.Fatal(err)
	}

	err := ssg.BuildFS(src, afero.NewMemMapFs(), "/", ssg.Options{})
	if err == nil {
		t.Fatal("expected BuildFS to reject colliding output paths, got nil error")
	}
	if !strings.Contains(err.Error(), "index.html") || !strings.Contains(err.Error(), "index.twig") {
		t.Errorf("err = %q, want it to name both colliding source templates", err)
	}
}

// TestValidateReportsDuplicateOutputPaths confirms sapling validate
// catches the same collision as an Issue, before a full build — matching
// Validate's own documented purpose of catching build-preventing
// problems early.
func TestValidateReportsDuplicateOutputPaths(t *testing.T) {
	src := t.TempDir()
	if err := os.MkdirAll(filepath.Join(src, "templates"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "templates", "index.twig"), []byte("twig version"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "templates", "index.html"), []byte("html version"), 0o644); err != nil {
		t.Fatal(err)
	}

	report, err := ssg.Validate(src, ssg.Options{})
	if err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if report.OK() {
		t.Fatal("expected Validate to report the output-path collision as an Issue")
	}
	found := false
	for _, issue := range report.Issues {
		if strings.Contains(issue.Error(), "index.html") && strings.Contains(issue.Error(), "index.twig") {
			found = true
		}
	}
	if !found {
		t.Errorf("Issues = %v, want one naming both index.html and index.twig", report.Issues)
	}
}

// TestBuildFSNoFalsePositiveOnDistinctOutputPaths confirms the collision
// check doesn't misfire on templates that legitimately render to
// different paths, including nested ones.
func TestBuildFSNoFalsePositiveOnDistinctOutputPaths(t *testing.T) {
	src := t.TempDir()
	if err := os.MkdirAll(filepath.Join(src, "templates", "legal"), 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		filepath.Join(src, "templates", "index.twig"):          "home",
		filepath.Join(src, "templates", "about.twig"):          "about",
		filepath.Join(src, "templates", "legal", "terms.twig"): "terms",
	}
	for path, body := range files {
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	if err := ssg.BuildFS(src, afero.NewMemMapFs(), "/", ssg.Options{}); err != nil {
		t.Fatalf("BuildFS on distinct-output-path templates: %v", err)
	}
}
