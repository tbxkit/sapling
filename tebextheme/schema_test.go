package tebextheme_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tbxkit/sapling/tebextheme"
)

// realSchemaJSON is Tebex's own documented example schema.json, verbatim,
// from https://docs.tebex.io/developers/templates/schema.
const realSchemaJSON = `{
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

// TestLoadSchema confirms LoadSchema parses a real, unmodified Tebex
// schema.json (metadata plus header-grouped config options) correctly.
func TestLoadSchema(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "schema.json"), []byte(realSchemaJSON), 0o644); err != nil {
		t.Fatal(err)
	}

	s, err := tebextheme.LoadSchema(dir)
	if err != nil {
		t.Fatalf("LoadSchema: %v", err)
	}
	if s == nil {
		t.Fatal("LoadSchema returned a nil Schema for a theme that has one")
	}
	if s.Author != "Tebex" {
		t.Errorf("Author = %q, want Tebex", s.Author)
	}
	if s.SupportEmail != "support@tebex.io" {
		t.Errorf("SupportEmail = %q, want support@tebex.io", s.SupportEmail)
	}
	if len(s.Config) != 1 || s.Config[0].Header != "Customize Template" {
		t.Fatalf("Config = %+v, want one section headed Customize Template", s.Config)
	}
	opts := s.Config[0].Options
	if len(opts) != 1 || opts[0].ID != "nav-style" || opts[0].Type != "select" {
		t.Fatalf("Options = %+v, want one nav-style select option", opts)
	}
	if len(opts[0].Values) != 2 {
		t.Errorf("Values = %v, want 2 entries", opts[0].Values)
	}
}

// TestLoadSchemaMissing confirms a theme with no schema.json — including
// Sapling's own starter-theme layout — is not an error.
func TestLoadSchemaMissing(t *testing.T) {
	s, err := tebextheme.LoadSchema(t.TempDir())
	if err != nil {
		t.Fatalf("LoadSchema: %v", err)
	}
	if s != nil {
		t.Errorf("expected a nil Schema for a theme with no schema.json, got %+v", s)
	}
}

// TestLoadSchemaMalformed confirms invalid JSON is reported as a real
// error rather than silently treated as "no schema.json".
func TestLoadSchemaMalformed(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "schema.json"), []byte("{not valid json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := tebextheme.LoadSchema(dir); err == nil {
		t.Fatal("expected an error for malformed schema.json")
	}
}

// TestSchemaDefaults confirms Defaults flattens schema.json's
// header-grouped options into the flat id -> default map ConfigFunc
// expects, and that it's safe to call on a nil Schema.
func TestSchemaDefaults(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "schema.json"), []byte(realSchemaJSON), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := tebextheme.LoadSchema(dir)
	if err != nil {
		t.Fatalf("LoadSchema: %v", err)
	}

	defaults := s.Defaults()
	if defaults["nav-style"] != "Vertical Nav in Sidebar" {
		t.Errorf(`Defaults()["nav-style"] = %v, want "Vertical Nav in Sidebar"`, defaults["nav-style"])
	}

	var nilSchema *tebextheme.Schema
	if got := nilSchema.Defaults(); len(got) != 0 {
		t.Errorf("nil Schema Defaults() = %v, want empty map", got)
	}
}
