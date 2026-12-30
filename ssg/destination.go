package ssg

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"

	"github.com/spf13/afero"
)

// checkDestination refuses a build whose output would land among the
// theme's own sources, where it could overwrite them or be read back as
// pages by the next build. names are the theme's page templates.
//
// What counts as a source depends on the layout (see discoverTemplates): a
// flat theme's whole directory does, since every folder in it is searched
// for pages. With a templates/ directory only templates/, partials/,
// static/ and the config file do, so the usual my-theme/public is fine.
//
// Only a real destination can collide with sourceDir, so any other destFs
// (e.g. Serve's in-memory one) is not checked.
func checkDestination(sourceDir string, destFs afero.Fs, destRoot string, names []string, opts Options) error {
	if _, ok := destFs.(*afero.OsFs); !ok {
		return nil
	}

	source, err := resolvePath(sourceDir)
	if err != nil {
		return err
	}
	dest, err := resolvePath(destRoot)
	if err != nil {
		return err
	}
	sources := []string{source}
	if info, err := os.Stat(filepath.Join(sourceDir, "templates")); err == nil && info.IsDir() {
		sources = nil
		for _, dir := range []string{"templates", "partials", "static"} {
			sources = append(sources, filepath.Join(source, dir))
		}
		for _, c := range configCandidates {
			sources = append(sources, filepath.Join(source, c.file))
		}
	}

	outputs := []string{dest}
	for _, name := range names {
		outputs = append(outputs, filepath.FromSlash(outputPathForTemplate(filepath.ToSlash(dest), name)))
	}
	static := map[string]fs.FS{"": os.DirFS(filepath.Join(sourceDir, "static"))}
	for prefix, srcFS := range opts.ExtraStatic {
		static[path.Join("/", prefix)] = srcFS
	}
	for prefix, srcFS := range static {
		err := fs.WalkDir(srcFS, ".", func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				if p == "." && errors.Is(err, fs.ErrNotExist) {
					return nil // copyFS allows a missing source too
				}
				return err
			}
			if !d.IsDir() {
				outputs = append(outputs, filepath.Join(dest, filepath.FromSlash(prefix), filepath.FromSlash(p)))
			}
			return nil
		})
		if err != nil {
			return err
		}
	}

	for _, out := range outputs {
		for _, src := range sources {
			if rel, err := filepath.Rel(src, out); err == nil && filepath.IsLocal(rel) {
				return fmt.Errorf("refusing to build into %s: %s is one of the theme's own files or folders, which output could overwrite or be read back from as pages — choose a destination outside the theme", destRoot, src)
			}
		}
	}
	return nil
}

// resolvePath returns p as an absolute path with symlinks resolved. The
// last part of p may not exist yet; whatever does exist is resolved.
func resolvePath(p string) (string, error) {
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", err
	}
	rest := ""
	for dir := abs; ; dir = filepath.Dir(dir) {
		real, err := filepath.EvalSymlinks(dir)
		if err == nil {
			return filepath.Join(real, rest), nil
		}
		if !errors.Is(err, fs.ErrNotExist) || dir == filepath.Dir(dir) {
			return "", err
		}
		rest = filepath.Join(filepath.Base(dir), rest)
	}
}
