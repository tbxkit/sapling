package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestInitScaffoldsFixturesJSON proves "sapling init" writes a starter
// fixtures.json alongside sapling.yaml/templates/index.twig, and that the
// freshly initialized theme actually renders that fixture data through
// "sapling build" — a brand new theme should look like a real, populated
// store from the very first "sapling serve", not empty placeholders.
func TestInitScaffoldsFixturesJSON(t *testing.T) {
	dir := t.TempDir()

	initCmd.SetOut(io.Discard)
	source = dir
	t.Cleanup(func() {
		source = "."
		initCmd.SetOut(nil)
	})

	if err := initCmd.RunE(initCmd, nil); err != nil {
		t.Fatalf("sapling init: %v", err)
	}

	if _, err := os.Stat(filepath.Join(dir, "fixtures.json")); err != nil {
		t.Fatalf("expected fixtures.json to be created: %v", err)
	}

	tpl := `{{ store.name|default("no store") }} has {{ category.packages|length }} package(s)`
	if err := os.WriteFile(filepath.Join(dir, "templates", "index.twig"), []byte(tpl), 0o644); err != nil {
		t.Fatal(err)
	}

	dest := filepath.Join(t.TempDir(), "public")
	buildDest, buildMinify = dest, false
	t.Cleanup(func() { buildDest, buildMinify = "public", true })

	if err := buildCmd.RunE(buildCmd, nil); err != nil {
		t.Fatalf("sapling build on a freshly-initialized theme: %v", err)
	}

	out, err := os.ReadFile(filepath.Join(dest, "index.html"))
	if err != nil {
		t.Fatalf("read built index.html: %v", err)
	}
	got := string(out)
	if strings.Contains(got, "no store") {
		t.Errorf("output = %q, want the scaffolded fixtures.json's store.name to render, not the |default fallback", got)
	}
	if strings.Contains(got, "0 package(s)") {
		t.Errorf("output = %q, want the scaffolded fixtures.json's category.packages to be non-empty", got)
	}
}
