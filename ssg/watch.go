package ssg

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/fsnotify/fsnotify"
)

// Watcher watches a theme's templates/partials/static trees (plus its
// config file) and debounces bursts of filesystem events into a single
// onChange call, for use by `sapling serve`.
type Watcher struct {
	fsw  *fsnotify.Watcher
	done chan struct{}
}

const watchDebounce = 150 * time.Millisecond

// Watch starts watching sourceDir's templates/, partials/, and static/
// subtrees (recursively) plus sourceDir itself (for the config file).
// onChange is called, from a background goroutine, at most once per
// debounce window of filesystem activity.
func Watch(sourceDir string, onChange func()) (*Watcher, error) {
	fsw, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	if err := fsw.Add(sourceDir); err != nil {
		fsw.Close()
		return nil, err
	}
	for _, sub := range []string{"templates", "partials", "static"} {
		if err := addRecursive(fsw, filepath.Join(sourceDir, sub)); err != nil {
			fsw.Close()
			return nil, err
		}
	}

	w := &Watcher{fsw: fsw, done: make(chan struct{})}
	go w.loop(onChange)
	return w, nil
}

// Close stops the watcher.
func (w *Watcher) Close() error {
	close(w.done)
	return w.fsw.Close()
}

func (w *Watcher) loop(onChange func()) {
	var timer *time.Timer
	for {
		select {
		case ev, ok := <-w.fsw.Events:
			if !ok {
				return
			}
			if ev.Has(fsnotify.Create) {
				if info, err := os.Stat(ev.Name); err == nil && info.IsDir() {
					_ = addRecursive(w.fsw, ev.Name)
				}
			}
			if shouldIgnoreWatchEvent(ev.Name) {
				continue
			}
			if timer != nil {
				timer.Stop()
			}
			timer = time.AfterFunc(watchDebounce, onChange)
		case _, ok := <-w.fsw.Errors:
			if !ok {
				return
			}
		case <-w.done:
			if timer != nil {
				timer.Stop()
			}
			return
		}
	}
}

// addRecursive adds root and every directory beneath it to fsw. Missing
// directories (e.g. a project with no static/ folder) are skipped, not
// an error.
func addRecursive(fsw *fsnotify.Watcher, root string) error {
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if d.IsDir() {
			return fsw.Add(p)
		}
		return nil
	})
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

func shouldIgnoreWatchEvent(name string) bool {
	base := filepath.Base(name)
	if strings.HasPrefix(base, ".") {
		return true
	}
	return strings.HasSuffix(base, "~") || strings.HasSuffix(base, ".swp")
}
