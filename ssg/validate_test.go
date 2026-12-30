package ssg_test

import (
	iofs "io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/spf13/afero"
	"github.com/tbxkit/sapling"
	"github.com/tbxkit/sapling/ssg"
)

// TestValidateOK confirms a healthy theme reports OK, with every page
// template discovered and no issues.
func TestValidateOK(t *testing.T) {
	report, err := ssg.Validate(filepath.Join("testdata", "site"), ssg.Options{})
	if err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if !report.OK() {
		t.Fatalf("expected OK, got issues: %v", report.Issues)
	}
	if report.ConfigFile != "sapling.yaml" {
		t.Errorf("ConfigFile = %q, want sapling.yaml", report.ConfigFile)
	}
	if len(report.Templates) != 2 {
		t.Errorf("Templates = %v, want 2 entries (index.twig, basket.twig)", report.Templates)
	}
}

// TestValidateReportsAllIssues confirms Validate doesn't stop at the
// first broken template — ssg/testdata/broken-site has both a missing
// include (index.twig) and a template that extends itself
// (basket.twig), and both must be reported in one run.
func TestValidateReportsAllIssues(t *testing.T) {
	report, err := ssg.Validate(filepath.Join("testdata", "broken-site"), ssg.Options{})
	if err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if report.OK() {
		t.Fatal("expected issues, got none")
	}
	if len(report.Issues) != 2 {
		t.Fatalf("Issues = %v, want 2 entries", report.Issues)
	}

	var sawMissingInclude, sawCircular bool
	for _, issue := range report.Issues {
		switch {
		case strings.Contains(issue.Template, "index.twig"):
			sawMissingInclude = true
			if !strings.Contains(issue.Error(), "not found") {
				t.Errorf("index.twig issue = %q, want a not-found error", issue.Error())
			}
		case strings.Contains(issue.Template, "basket.twig"):
			sawCircular = true
			if !strings.Contains(issue.Error(), "circular") {
				t.Errorf("basket.twig issue = %q, want a circular-extends error", issue.Error())
			}
		}
	}
	if !sawMissingInclude {
		t.Error("missing issue for index.twig's broken include")
	}
	if !sawCircular {
		t.Error("missing issue for basket.twig's circular extends")
	}
}

// TestValidateExtend confirms Validate applies the same Options.Extend
// hook BuildFS does, and that doing so keeps Validate's "safe
// to Build" guarantee true: a template using an extend-registered filter
// must not be reported as broken.
func TestValidateExtend(t *testing.T) {
	src := t.TempDir()
	if err := os.MkdirAll(filepath.Join(src, "templates"), 0o755); err != nil {
		t.Fatal(err)
	}
	tpl := "{{ \"hi\"|shout }}"
	if err := os.WriteFile(filepath.Join(src, "templates", "index.twig"), []byte(tpl), 0o644); err != nil {
		t.Fatal(err)
	}

	shout := func(eng *sapling.Sapling) {
		eng.AddFilter("shout", func(v any, _ []any) (any, error) {
			return strings.ToUpper(v.(string)) + "!", nil
		})
	}

	withoutExtend, err := ssg.Validate(src, ssg.Options{})
	if err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if withoutExtend.OK() {
		t.Fatal("expected the undefined shout filter to be reported without extend")
	}

	withExtend, err := ssg.Validate(src, ssg.Options{Extend: shout})
	if err != nil {
		t.Fatalf("Validate with extend: %v", err)
	}
	if !withExtend.OK() {
		t.Fatalf("expected no issues once extend registers shout, got: %v", withExtend.Issues)
	}
}

// TestValidateExtraVars confirms Validate renders with the same
// Options.ExtraVars BuildFS does: a template that only works once the vars
// are present must not be reported as broken, one that only breaks once
// they are must be, and "theme" stays the theme's own config either way.
func TestValidateExtraVars(t *testing.T) {
	src := t.TempDir()
	if err := os.MkdirAll(filepath.Join(src, "templates"), 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"needs-vars.twig":  "{{ price * 2 }}",
		"breaks-with.twig": "{% if price %}{{ price|nope }}{% endif %}",
		"theme.twig":       "{{ theme.name|upper }}{% if theme.name == 'fake' %}{{ 1|nope }}{% endif %}",
	}
	for name, tpl := range files {
		if err := os.WriteFile(filepath.Join(src, "templates", name), []byte(tpl), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	broken := func(opts ssg.Options) string {
		t.Helper()
		report, err := ssg.Validate(src, opts)
		if err != nil {
			t.Fatalf("Validate: %v", err)
		}
		var names []string
		for _, issue := range report.Issues {
			names = append(names, issue.Template)
		}
		return strings.Join(names, ",")
	}

	if got, want := broken(ssg.Options{}), "templates/needs-vars.twig"; got != want {
		t.Errorf("without ExtraVars: broken = %q, want %q", got, want)
	}
	vars := map[string]any{"price": 2, "theme": map[string]any{"name": "fake"}}
	if got, want := broken(ssg.Options{ExtraVars: vars}), "templates/breaks-with.twig"; got != want {
		t.Errorf("with ExtraVars: broken = %q, want %q", got, want)
	}
}

// TestValidateMissingSourceDir confirms a nonexistent theme directory
// produces a clear, actionable error instead of a raw OS error.
func TestValidateMissingSourceDir(t *testing.T) {
	_, err := ssg.Validate(filepath.Join("testdata", "does-not-exist"), ssg.Options{})
	if err == nil {
		t.Fatal("expected an error for a missing source directory")
	}
	if !strings.Contains(err.Error(), "does not exist") {
		t.Errorf("err = %q, want it to say the directory does not exist", err)
	}
}

// TestBuildMissingSourceDir confirms BuildFS surfaces the same clear
// error as Validate, rather than a raw os/filepath error, when sourceDir
// doesn't exist.
func TestBuildMissingSourceDir(t *testing.T) {
	dest := t.TempDir()
	err := ssg.Build(filepath.Join("testdata", "does-not-exist"), dest)
	if err == nil {
		t.Fatal("expected an error for a missing source directory")
	}
	if !strings.Contains(err.Error(), "does not exist") {
		t.Errorf("err = %q, want it to say the directory does not exist", err)
	}
}

// TestValidateMinifyAndExtraStatic confirms Validate honors the rest of
// Options too: script the minifier can't parse is only a problem when the
// build would minify it, wherever the file comes from.
func TestValidateMinifyAndExtraStatic(t *testing.T) {
	src := t.TempDir()
	if err := os.MkdirAll(filepath.Join(src, "templates"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "templates", "index.twig"), []byte("hi"), 0o644); err != nil {
		t.Fatal(err)
	}
	extra := map[string]iofs.FS{"vendor": fstest.MapFS{"bad.js": &fstest.MapFile{Data: []byte("var = ;")}}}

	for _, minify := range []bool{false, true} {
		opts := ssg.Options{Minify: minify, ExtraStatic: extra}
		buildErr := ssg.BuildFS(src, afero.NewMemMapFs(), "/", opts)
		report, err := ssg.Validate(src, opts)
		if err != nil {
			t.Fatalf("Validate: %v", err)
		}
		if report.OK() != (buildErr == nil) || report.OK() == minify {
			t.Errorf("Minify=%v: issues = %v, build error = %v", minify, report.Issues, buildErr)
		}
	}
}
