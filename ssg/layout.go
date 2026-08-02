package ssg

import (
	"os"
	"path/filepath"
)

// resolveLayout picks the first matching layout template name (relative
// to layouts/, suitable for passing straight to the sapling engine) for
// p, following Hugo's per-section-then-default lookup order.
func resolveLayout(layoutsDir string, p *Page) (string, bool) {
	var candidates []string
	switch p.Kind {
	case "home":
		candidates = []string{"index.twig", "_default/list.twig"}
	case "section":
		if p.Section != "" {
			candidates = append(candidates, p.Section+"/list.twig")
		}
		candidates = append(candidates, "_default/list.twig")
	default: // "page"
		if p.Section != "" {
			candidates = append(candidates, p.Section+"/single.twig")
		}
		candidates = append(candidates, "_default/single.twig")
	}
	for _, c := range candidates {
		if fileExists(filepath.Join(layoutsDir, filepath.FromSlash(c))) {
			return c, true
		}
	}
	return "", false
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
