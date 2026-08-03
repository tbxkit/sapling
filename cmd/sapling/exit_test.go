package main

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

// TestValidateRunEExitCodes proves validateCmd.RunE itself — not a
// roundabout call into ssg.Validate — returns a distinct exit code for
// each of the three outcomes ESLint-style tools distinguish: clean (no
// error), found problems (1), couldn't run at all (2). Before this fix,
// the "found problems" case called os.Exit(1) directly inside RunE,
// which would have killed this test process outright — the fact that
// RunE can be called and its return value inspected here is itself part
// of what the fix proves.
func TestValidateRunEExitCodes(t *testing.T) {
	clean := t.TempDir()
	if err := os.MkdirAll(filepath.Join(clean, "templates"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(clean, "templates", "index.twig"), []byte("hi"), 0o644); err != nil {
		t.Fatal(err)
	}

	broken := t.TempDir()
	if err := os.MkdirAll(filepath.Join(broken, "templates"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(broken, "templates", "index.twig"), []byte(`{% include "nope.twig" %}`), 0o644); err != nil {
		t.Fatal(err)
	}

	validateCmd.SetOut(io.Discard)
	t.Cleanup(func() { source = "."; validateCmd.SetOut(nil) })

	source = clean
	if err := validateCmd.RunE(validateCmd, nil); err != nil {
		t.Errorf("clean theme: RunE = %v, want nil", err)
	}

	source = broken
	err := validateCmd.RunE(validateCmd, nil)
	var ce *cliError
	if !errors.As(err, &ce) {
		t.Fatalf("broken theme: RunE = %v, want a *cliError", err)
	}
	if ce.code != 1 {
		t.Errorf("broken theme: exit code = %d, want 1 (problems found)", ce.code)
	}
	if ce.err != nil {
		t.Errorf("broken theme: err = %v, want nil (report already explains it on stdout)", ce.err)
	}

	source = filepath.Join(t.TempDir(), "does-not-exist")
	err = validateCmd.RunE(validateCmd, nil)
	if !errors.As(err, &ce) {
		t.Fatalf("missing source dir: RunE = %v, want a *cliError", err)
	}
	if ce.code != 2 {
		t.Errorf("missing source dir: exit code = %d, want 2 (validate itself couldn't run)", ce.code)
	}
	if ce.err == nil {
		t.Error("missing source dir: err = nil, want an explanatory message")
	}
}
