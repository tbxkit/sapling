package ssg_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tbxkit/sapling/ssg"
)

// This file exercises ssg/config.go's sapling.{yaml,yml,toml,json}
// loading directly — no other test in the suite exercised the .toml/
// .json formats, malformed-config errors, or multi-file precedence
// before this file existed; only .yaml was covered, indirectly, via
// ssg/testdata/site's build fixture.

func TestLoadConfigNoFile(t *testing.T) {
	dir := t.TempDir()
	cfg, err := ssg.LoadConfig(dir)
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	if cfg.Name != "My Theme" {
		t.Errorf("Name = %q, want the default My Theme", cfg.Name)
	}
	if cfg.Params == nil || len(cfg.Params) != 0 {
		t.Errorf("Params = %v, want an empty (non-nil) map", cfg.Params)
	}
}

func TestLoadConfigYAML(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "sapling.yaml", "name: Acme Theme\nparams:\n  tagline: Best store ever\n")
	cfg, err := ssg.LoadConfig(dir)
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	if cfg.Name != "Acme Theme" {
		t.Errorf("Name = %q, want Acme Theme", cfg.Name)
	}
	if cfg.Params["tagline"] != "Best store ever" {
		t.Errorf("Params[tagline] = %v, want %q", cfg.Params["tagline"], "Best store ever")
	}
}

func TestLoadConfigYML(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "sapling.yml", "name: Acme Theme\n")
	cfg, err := ssg.LoadConfig(dir)
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	if cfg.Name != "Acme Theme" {
		t.Errorf("Name = %q, want Acme Theme (from sapling.yml)", cfg.Name)
	}
}

func TestLoadConfigTOML(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "sapling.toml", "name = \"Acme Theme\"\n\n[params]\ntagline = \"Best store ever\"\n")
	cfg, err := ssg.LoadConfig(dir)
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	if cfg.Name != "Acme Theme" {
		t.Errorf("Name = %q, want Acme Theme (from sapling.toml)", cfg.Name)
	}
	if cfg.Params["tagline"] != "Best store ever" {
		t.Errorf("Params[tagline] = %v, want Best store ever (from sapling.toml)", cfg.Params["tagline"])
	}
}

func TestLoadConfigJSON(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "sapling.json", `{"name": "Acme Theme", "params": {"tagline": "Best store ever"}}`)
	cfg, err := ssg.LoadConfig(dir)
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	if cfg.Name != "Acme Theme" {
		t.Errorf("Name = %q, want Acme Theme (from sapling.json)", cfg.Name)
	}
	if cfg.Params["tagline"] != "Best store ever" {
		t.Errorf("Params[tagline] = %v, want Best store ever (from sapling.json)", cfg.Params["tagline"])
	}
}

func TestLoadConfigEmptyFile(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "sapling.yaml", "")
	cfg, err := ssg.LoadConfig(dir)
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	if cfg.Name != "My Theme" {
		t.Errorf("Name = %q, want the default for an empty config file", cfg.Name)
	}
}

func TestLoadConfigMalformedYAML(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "sapling.yaml", "name: [unterminated\n  - broken\nyaml here: :::")
	if _, err := ssg.LoadConfig(dir); err == nil {
		t.Fatal("expected an error for malformed YAML")
	}
}

func TestLoadConfigMalformedTOML(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "sapling.toml", "this is not = valid [[[ toml")
	if _, err := ssg.LoadConfig(dir); err == nil {
		t.Fatal("expected an error for malformed TOML")
	}
}

func TestLoadConfigMalformedJSON(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "sapling.json", "{not valid json")
	if _, err := ssg.LoadConfig(dir); err == nil {
		t.Fatal("expected an error for malformed JSON")
	}
}

// TestLoadConfigParamsWrongType confirms a non-map `params` value (a
// theme author's config mistake) degrades to an empty map rather than
// panicking or erroring — matching LoadConfig's own doc comment that a
// bad/missing config shouldn't block a build.
func TestLoadConfigParamsWrongType(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "sapling.yaml", "name: Acme Theme\nparams: \"not a map\"\n")
	cfg, err := ssg.LoadConfig(dir)
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	if cfg.Params == nil || len(cfg.Params) != 0 {
		t.Errorf("Params = %v, want an empty map when params isn't a map in the source file", cfg.Params)
	}
}

// TestLoadConfigNestedParams confirms normalizeMap correctly converts
// YAML's map[any]any nested maps (yaml.v3's decoding type for nested
// mappings) into the map[string]any templates can actually index.
func TestLoadConfigNestedParams(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "sapling.yaml", "name: Acme Theme\nparams:\n  social:\n    twitter: acme\n    discord: acme\n")
	cfg, err := ssg.LoadConfig(dir)
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	social, ok := cfg.Params["social"].(map[string]any)
	if !ok {
		t.Fatalf("Params[social] = %T, want map[string]any", cfg.Params["social"])
	}
	if social["twitter"] != "acme" {
		t.Errorf("Params[social][twitter] = %v, want acme", social["twitter"])
	}
}

// TestLoadConfigPrecedence confirms that when multiple sapling.* config
// files coexist, the documented candidate order (yaml, yml, toml, json)
// determines which one wins — not filesystem iteration order, which
// would be nondeterministic across platforms.
func TestLoadConfigPrecedence(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "sapling.yaml", "name: YAML Wins\n")
	write(t, dir, "sapling.toml", "name = \"TOML Loses\"\n")
	write(t, dir, "sapling.json", `{"name": "JSON Loses"}`)

	cfg, err := ssg.LoadConfig(dir)
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	if cfg.Name != "YAML Wins" {
		t.Errorf("Name = %q, want YAML Wins (yaml takes precedence per configCandidates order)", cfg.Name)
	}
}

func TestConfigGetAttr(t *testing.T) {
	cfg := &ssg.Config{Name: "Acme", Params: map[string]any{"x": 1}}
	if v, ok := cfg.GetAttr("name"); !ok || v != "Acme" {
		t.Errorf("GetAttr(name) = (%v, %v), want (Acme, true)", v, ok)
	}
	if v, ok := cfg.GetAttr("params"); !ok {
		t.Errorf("GetAttr(params) ok = %v, want true, got %v", ok, v)
	}
	if _, ok := cfg.GetAttr("nonexistent"); ok {
		t.Error("GetAttr(nonexistent) ok = true, want false")
	}
}

func write(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
