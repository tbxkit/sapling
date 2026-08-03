package ssg

import (
	"fmt"
	"path/filepath"

	"github.com/spf13/afero"
)

const starterConfigYAML = `name: My Theme
params: {}
`

const starterIndexTwig = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <title>{{ theme.name }}</title>
</head>
<body>
  <h1>{{ theme.name }}</h1>
  <p>Edit templates/index.twig to get started.</p>
</body>
</html>
`

// Init writes the minimal project layout Sapling expects — sapling.yaml
// and a starting templates/index.twig — into sourceDir on the real
// filesystem, creating sourceDir if it doesn't already exist.
func Init(sourceDir string) error {
	return InitFS(afero.NewOsFs(), sourceDir)
}

// InitFS is Init with the filesystem made explicit, for testing.
//
// It refuses to run against a directory that already looks like a
// Sapling project — an existing sapling.{yaml,yml,toml,json} or a
// templates/ directory — so it never overwrites a theme someone's
// already working on.
//
// It generates only what Sapling itself owns: a config file and a
// starting page, matching the exact layout LoadConfig and discoverTemplates
// already expect. It deliberately does not fabricate a Tebex theme export
// (schema.json, layout.html, module.*.html) — those come from a real
// Tebex theme download, not from Sapling.
func InitFS(fs afero.Fs, sourceDir string) error {
	for _, c := range configCandidates {
		exists, err := afero.Exists(fs, filepath.Join(sourceDir, c.file))
		if err != nil {
			return err
		}
		if exists {
			return fmt.Errorf("%s already has a %s — remove it first, or run init in an empty directory", sourceDir, c.file)
		}
	}
	if exists, err := afero.DirExists(fs, filepath.Join(sourceDir, "templates")); err != nil {
		return err
	} else if exists {
		return fmt.Errorf("%s already has a templates/ directory — remove it first, or run init in an empty directory", sourceDir)
	}

	if err := fs.MkdirAll(filepath.Join(sourceDir, "templates"), 0o755); err != nil {
		return err
	}
	if err := afero.WriteFile(fs, filepath.Join(sourceDir, "sapling.yaml"), []byte(starterConfigYAML), 0o644); err != nil {
		return err
	}
	return afero.WriteFile(fs, filepath.Join(sourceDir, "templates", "index.twig"), []byte(starterIndexTwig), 0o644)
}
