package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeTheme writes files (slash-separated path -> content) into a new
// theme directory.
func writeTheme(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// validateAndBuild runs the real validate and build commands on src with
// build's default flags, returning both errors and validate's report.
func validateAndBuild(t *testing.T, src string) (validateErr, buildErr error, report string) {
	t.Helper()
	var out bytes.Buffer
	validateCmd.SetOut(&out)
	source, buildDest = src, filepath.Join(t.TempDir(), "public")
	t.Cleanup(func() { source, buildDest = ".", "public"; validateCmd.SetOut(nil) })

	validateErr = validateCmd.RunE(validateCmd, nil)
	buildErr = buildCmd.RunE(buildCmd, nil)
	return validateErr, buildErr, out.String()
}

// TestValidateUsesFixturesJSON proves "sapling validate" renders with the
// theme's fixtures.json, as "sapling build" does. It used to discard those
// vars, reporting a theme that builds fine as broken.
func TestValidateUsesFixturesJSON(t *testing.T) {
	src := writeTheme(t, map[string]string{
		"templates/index.twig": `{{ basket.price * 2 }}`,
		"fixtures.json":        `{"basket": {"price": 2.5}}`,
	})
	validateErr, buildErr, report := validateAndBuild(t, src)
	if buildErr != nil {
		t.Fatalf("build: %v", buildErr)
	}
	if validateErr != nil {
		t.Errorf("validate rejected a theme that builds:\n%s", report)
	}
}

// TestValidateReportsFixtureOnlyProblems is the other direction: a problem
// only reachable with fixture data present fails the build, so validate
// must report it too.
func TestValidateReportsFixtureOnlyProblems(t *testing.T) {
	src := writeTheme(t, map[string]string{
		"templates/index.twig": `{% for p in basket.packages %}{{ p.name|nope }}{% endfor %}`,
		"fixtures.json":        `{"basket": {"packages": [{"name": "VIP"}]}}`,
	})
	validateErr, buildErr, report := validateAndBuild(t, src)
	if buildErr == nil {
		t.Fatal("expected build to fail")
	}
	if validateErr == nil || !strings.Contains(report, `unknown filter "nope"`) {
		t.Errorf("validate accepted a theme that doesn't build:\n%s", report)
	}
}

// TestValidateReportsMinifyProblems covers the part of a default build
// that comes after rendering: minifying pages and static files. A script
// the minifier can't parse fails the build, so validate must not call that
// theme ready to build.
func TestValidateReportsMinifyProblems(t *testing.T) {
	for name, files := range map[string]map[string]string{
		"inline script": {"templates/index.twig": `<script>var = ;</script>`},
		"static file":   {"templates/index.twig": `hi`, "static/js/app.js": `var = ;`},
	} {
		t.Run(name, func(t *testing.T) {
			validateErr, buildErr, report := validateAndBuild(t, writeTheme(t, files))
			if buildErr == nil {
				t.Fatal("expected build to fail")
			}
			if validateErr == nil || !strings.Contains(report, "minify") {
				t.Errorf("validate accepted a theme that doesn't build:\n%s", report)
			}
		})
	}
}
