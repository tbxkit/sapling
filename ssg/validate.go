package ssg

import (
	"fmt"
	"io"

	"github.com/tbxkit/sapling"
)

// Issue is one problem found while validating a theme: the template (or
// config file) it belongs to, and the underlying error. Template is empty
// for a problem that isn't specific to any one file.
type Issue struct {
	Template string
	Err      error
}

func (i Issue) Error() string {
	if i.Template == "" {
		return i.Err.Error()
	}
	return fmt.Sprintf("%s: %s", i.Template, i.Err)
}

func (i Issue) Unwrap() error { return i.Err }

// Report is the result of validating a theme project: its config file (if
// any), every page template discovered, and every problem found while
// checking them.
type Report struct {
	// ConfigFile is the config file sourceDir uses (e.g. "sapling.yaml"),
	// or "" if the theme has none and relies on LoadConfig's defaults.
	ConfigFile string

	// Templates lists every page template Build would render, in
	// discovery order.
	Templates []string

	// Issues holds every problem found. An empty Issues means the theme
	// is ready to build.
	Issues []Issue
}

// OK reports whether the theme has no problems that would prevent it from
// building.
func (r *Report) OK() bool { return len(r.Issues) == 0 }

// Validate checks a theme project for problems that would prevent (or
// silently degrade) a build: an invalid config file, templates that fail
// to lex/parse, missing include/extends/use targets, circular
// inheritance, two templates that would render to the same output path,
// and any other render-time error. It exercises the exact
// same discovery and render pipeline as BuildFS, so anything Validate
// accepts is safe to Build — but unlike BuildFS, it doesn't stop at the
// first problem: it keeps checking every discovered template so a single
// run surfaces everything wrong with the theme. Nothing is written to
// disk, and templates are rendered with only the theme's own config as
// context, matching Build's own limitation (see renderTemplateFS).
//
// extend, if non-nil, is applied to the engine before any template is
// checked — the same hook BuildFS takes as Options.Extend. Passing the
// same extend a caller passes to BuildFS (e.g. a Tebex compatibility
// layer's filter/function registration) keeps Validate's "safe to Build"
// guarantee true: a template using a filter only extend provides isn't
// falsely reported as broken.
func Validate(sourceDir string, extend func(*sapling.Sapling)) (*Report, error) {
	if err := checkSourceDir(sourceDir); err != nil {
		return nil, err
	}

	report := &Report{}

	configFile, err := findConfigFile(sourceDir)
	if err != nil {
		return nil, fmt.Errorf("check config file: %w", err)
	}
	report.ConfigFile = configFile

	cfg, err := LoadConfig(sourceDir)
	if err != nil {
		report.Issues = append(report.Issues, Issue{Template: configFile, Err: err})
		cfg = &Config{Name: "My Theme", Params: map[string]any{}}
	}

	names, err := discoverTemplates(sourceDir)
	if err != nil {
		return nil, fmt.Errorf("discover templates: %w", err)
	}
	report.Templates = names

	if err := checkDuplicateOutputs("/", names); err != nil {
		report.Issues = append(report.Issues, Issue{Err: err})
	}

	eng := sapling.New(sapling.NewFilesystemLoader(sourceDir))
	if extend != nil {
		extend(eng)
	}
	for _, name := range names {
		if err := eng.Render(io.Discard, name, map[string]any{"theme": cfg}); err != nil {
			report.Issues = append(report.Issues, Issue{Template: name, Err: err})
		}
	}

	return report, nil
}
