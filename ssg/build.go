package ssg

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/tbxkit/sapling"
)

// Build turns a sourceDir (content/, layouts/, static/, sapling.yaml) into
// a static site written to destDir.
func Build(sourceDir, destDir string) error {
	cfg, err := LoadConfig(sourceDir)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	contentDir := filepath.Join(sourceDir, "content")
	layoutsDir := filepath.Join(sourceDir, "layouts")
	staticDir := filepath.Join(sourceDir, "static")

	pages, err := loadPages(contentDir)
	if err != nil {
		return fmt.Errorf("load content: %w", err)
	}
	site := buildSite(cfg, pages)

	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return err
	}

	eng := sapling.New(sapling.NewFilesystemLoader(layoutsDir))
	for _, p := range site.AllPages {
		layoutName, ok := resolveLayout(layoutsDir, p)
		if !ok {
			return fmt.Errorf("no layout found for %q (kind=%s, section=%s)", p.File, p.Kind, p.Section)
		}
		if err := renderPage(eng, layoutName, p, site, destDir); err != nil {
			return fmt.Errorf("render %q: %w", p.File, err)
		}
	}

	if err := copyDir(staticDir, destDir); err != nil {
		return fmt.Errorf("copy static: %w", err)
	}
	return nil
}

func loadPages(contentDir string) ([]*Page, error) {
	info, err := os.Stat(contentDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s is not a directory", contentDir)
	}

	var pages []*Page
	err = filepath.WalkDir(contentDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if strings.HasPrefix(d.Name(), ".") && path != contentDir {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(d.Name(), ".") || filepath.Ext(d.Name()) != ".md" {
			return nil
		}
		rel, err := filepath.Rel(contentDir, path)
		if err != nil {
			return err
		}
		p, err := parsePage(contentDir, rel)
		if err != nil {
			return fmt.Errorf("%s: %w", rel, err)
		}
		if p.Draft {
			return nil
		}
		pages = append(pages, p)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return pages, nil
}

func renderPage(eng *sapling.Sapling, layoutName string, p *Page, site *Site, destDir string) error {
	outPath := filepath.Join(destDir, filepath.FromSlash(strings.Trim(p.URLPath, "/")), "index.html")
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return err
	}
	f, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer f.Close()
	return eng.Render(f, layoutName, map[string]any{"page": p, "site": site})
}

func copyDir(srcDir, dstDir string) error {
	info, err := os.Stat(srcDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if !info.IsDir() {
		return nil
	}
	return filepath.WalkDir(srcDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(srcDir, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dstDir, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		src, err := os.Open(path)
		if err != nil {
			return err
		}
		defer src.Close()
		dst, err := os.Create(target)
		if err != nil {
			return err
		}
		defer dst.Close()
		_, err = io.Copy(dst, src)
		return err
	})
}
