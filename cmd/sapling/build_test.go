package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tbxkit/sapling/ssg"
)

// TestBuildRegistersTebexFunctions proves that a real Tebex theme using
// the documented money/asset/config/__/_p vocabulary compiles cleanly
// through the actual `sapling build` command — the normal CLI path, not a
// direct call into tebextheme or ssg. Before Phase 2, this failed:
// ssg.BuildFS constructed a bare engine with none of these registered, so
// any real theme using them errored out.
func TestBuildRegistersTebexFunctions(t *testing.T) {
	src := t.TempDir()
	if err := os.MkdirAll(filepath.Join(src, "templates"), 0o755); err != nil {
		t.Fatal(err)
	}
	tpl := strings.Join([]string{
		`{{ 9.5|money }}`,
		`{{ asset('style.css') }}`,
		`{{ config('greeting') }}`,
		`{{ __('Redeem coupons / gift cards') }}`,
		`{{ _p(':count items', 3) }}`,
	}, " ")
	if err := os.WriteFile(filepath.Join(src, "templates", "index.twig"), []byte(tpl), 0o644); err != nil {
		t.Fatal(err)
	}

	dest := filepath.Join(t.TempDir(), "public")

	buildSource, buildDest, buildMinify = src, dest, false
	t.Cleanup(func() { buildSource, buildDest, buildMinify = ".", "public", true })

	if err := buildCmd.RunE(buildCmd, nil); err != nil {
		t.Fatalf("sapling build failed on a theme using money/asset/config/__/_p: %v", err)
	}

	out, err := os.ReadFile(filepath.Join(dest, "index.html"))
	if err != nil {
		t.Fatalf("read built index.html: %v", err)
	}
	got := string(out)

	// money: plain 2-decimal formatting, no currency symbol.
	if !strings.Contains(got, "9.50") {
		t.Errorf("output missing money filter result 9.50, got:\n%s", got)
	}
	// asset(): joined against "/" since no base URL is configured yet.
	if !strings.Contains(got, "/style.css") {
		t.Errorf("output missing asset() result /style.css, got:\n%s", got)
	}
	// __(): falls back to the key itself with no translation data.
	if !strings.Contains(got, "Redeem coupons") {
		t.Errorf("output missing __() fallback text, got:\n%s", got)
	}
	// _p(): :count substituted regardless of translation data.
	if !strings.Contains(got, "3 items") {
		t.Errorf("output missing _p() substitution, got:\n%s", got)
	}
	// config() intentionally has no backing data until Phase 3 wires
	// schema.json; it must not error, and renders as empty here.
}

// TestValidatePassesTebexFunctions proves ssg.Validate, called the same
// way validateCmd's RunE calls it (source dir, then tebexExtend's
// resulting closure), doesn't falsely flag a template using
// money/asset/config/__/_p as broken. validateCmd.RunE itself isn't
// invoked directly here because a failing report makes it os.Exit(1),
// which would kill the test process — this exercises the same
// tebexExtend + ssg.Validate sequence RunE makes, just without that
// CLI-only exit wrapper.
func TestValidatePassesTebexFunctions(t *testing.T) {
	src := t.TempDir()
	if err := os.MkdirAll(filepath.Join(src, "templates"), 0o755); err != nil {
		t.Fatal(err)
	}
	tpl := `{{ 1|money }} {{ asset('a.js') }} {{ config('x') }} {{ __('hi') }} {{ _p(':count', 1) }}`
	if err := os.WriteFile(filepath.Join(src, "templates", "index.twig"), []byte(tpl), 0o644); err != nil {
		t.Fatal(err)
	}

	extend, err := tebexExtend(src)
	if err != nil {
		t.Fatalf("tebexExtend: %v", err)
	}
	report, err := ssg.Validate(src, extend)
	if err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if !report.OK() {
		t.Fatalf("expected no issues for a theme using money/asset/config/__/_p, got: %v", report.Issues)
	}
}

// TestBuildResolvesSchemaJSONDefaults proves that config() resolves a
// real, unmodified Tebex theme export's own schema.json defaults through
// the normal `sapling build` command — not an empty caller-supplied map.
// Before Phase 3, config('nav-style') here would have rendered empty
// regardless of what schema.json declared.
func TestBuildResolvesSchemaJSONDefaults(t *testing.T) {
	src := t.TempDir()
	if err := os.MkdirAll(filepath.Join(src, "templates"), 0o755); err != nil {
		t.Fatal(err)
	}
	// Tebex's own documented example schema.json
	// (https://docs.tebex.io/developers/templates/schema), verbatim.
	schemaJSON := `{
  "author": "Tebex",
  "support_email": "support@tebex.io",
  "config": [
    {
      "header": "Customize Template",
      "options": [
        {
          "id": "nav-style",
          "name": "Navigation Style",
          "description": "Set the location for your navigation.",
          "type": "select",
          "default": "Vertical Nav in Sidebar",
          "values": ["Horizontal Nav in Header", "Vertical Nav in Sidebar"]
        }
      ]
    }
  ]
}`
	if err := os.WriteFile(filepath.Join(src, "schema.json"), []byte(schemaJSON), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "templates", "index.twig"), []byte(`{{ config('nav-style') }}`), 0o644); err != nil {
		t.Fatal(err)
	}

	dest := filepath.Join(t.TempDir(), "public")
	buildSource, buildDest, buildMinify = src, dest, false
	t.Cleanup(func() { buildSource, buildDest, buildMinify = ".", "public", true })

	if err := buildCmd.RunE(buildCmd, nil); err != nil {
		t.Fatalf("sapling build failed on a theme with a real schema.json: %v", err)
	}

	out, err := os.ReadFile(filepath.Join(dest, "index.html"))
	if err != nil {
		t.Fatalf("read built index.html: %v", err)
	}
	if !strings.Contains(string(out), "Vertical Nav in Sidebar") {
		t.Errorf("output = %q, want config('nav-style') resolved to schema.json's declared default", out)
	}
}
