package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var localRef = regexp.MustCompile(`(?:href|src)="?(/[^"\s>]*)`)

// TestExampleHasNoBrokenLinks builds the bundled example theme and checks
// that every page and asset its pages refer to is part of the build.
func TestExampleHasNoBrokenLinks(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "public")
	source, buildDest = filepath.Join("..", "..", "example"), dest
	t.Cleanup(func() { source, buildDest = ".", "public" })
	if err := buildCmd.RunE(buildCmd, nil); err != nil {
		t.Fatalf("build: %v", err)
	}

	checked := 0
	err := filepath.WalkDir(dest, func(p string, d fs.DirEntry, err error) error {
		if err != nil || filepath.Ext(p) != ".html" {
			return err
		}
		html, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		for _, m := range localRef.FindAllStringSubmatch(string(html), -1) {
			target := m[1]
			if strings.HasSuffix(target, "/") {
				target += "index.html"
			}
			if _, err := os.Stat(filepath.Join(dest, filepath.FromSlash(target))); err != nil {
				t.Errorf("%s refers to %s, which the build doesn't contain", filepath.Base(filepath.Dir(p)), m[1])
			}
			checked++
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if checked == 0 {
		t.Error("found no local links to check")
	}
}
