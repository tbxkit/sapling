package sapling

import (
	"os"
	"path/filepath"
	"strings"
)

// FilesystemLoader loads templates from files under Root, addressed by a
// slash-separated name relative to it (e.g. "partials/header.twig").
// Names that would resolve outside Root are rejected.
type FilesystemLoader struct {
	Root string
}

// NewFilesystemLoader creates a FilesystemLoader rooted at root.
func NewFilesystemLoader(root string) *FilesystemLoader {
	return &FilesystemLoader{Root: root}
}

// Load implements Loader.
func (l *FilesystemLoader) Load(name string) (*Template, error) {
	root, err := filepath.Abs(l.Root)
	if err != nil {
		return nil, err
	}
	full := filepath.Join(root, filepath.FromSlash(name))
	full, err = filepath.Abs(full)
	if err != nil {
		return nil, err
	}
	if full != root && !strings.HasPrefix(full, root+string(filepath.Separator)) {
		return nil, &NotFoundError{Name: name}
	}
	data, err := os.ReadFile(full)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, &NotFoundError{Name: name}
		}
		return nil, err
	}
	return &Template{Name: name, Content: strings.NewReader(string(data))}, nil
}

// MapLoader loads templates from an in-memory name -> source map. It's
// primarily useful for tests.
type MapLoader map[string]string

// Load implements Loader.
func (l MapLoader) Load(name string) (*Template, error) {
	src, ok := l[name]
	if !ok {
		return nil, &NotFoundError{Name: name}
	}
	return &Template{Name: name, Content: strings.NewReader(src)}, nil
}
