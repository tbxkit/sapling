package ssg

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/spf13/afero"
)

// TestServeFileDirectoryIndex is a regression test: afero's MemMapFs
// reads a directory path (e.g. "/") as a successful, empty file rather
// than erroring, so resolving "/" -> "/index.html" must be decided from
// the URL shape up front, not by falling back only when ReadFile errors.
// That bug shipped a 200 response with an empty body (just the injected
// live-reload script) for every directory-style URL.
func TestServeFileDirectoryIndex(t *testing.T) {
	gin.SetMode(gin.TestMode)

	fs := afero.NewMemMapFs()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(afero.WriteFile(fs, "/index.html", []byte("<html><body>home</body></html>"), 0o644))
	must(afero.WriteFile(fs, "/about/index.html", []byte("<html><body>about</body></html>"), 0o644))
	must(afero.WriteFile(fs, "/css/style.css", []byte("body{color:red}"), 0o644))

	s := &devServer{bcast: newBroadcaster()}
	s.fsVal.Store(fs)

	cases := []struct {
		path        string
		wantContain string
	}{
		{"/", "home"},
		{"/about", "about"},
		{"/about/", "about"},
		{"/css/style.css", "color:red"},
	}
	for _, tc := range cases {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, tc.path, nil)
		s.serveFile(c)

		if w.Code != http.StatusOK {
			t.Errorf("%s: status = %d, want 200; body=%q", tc.path, w.Code, w.Body.String())
			continue
		}
		body := w.Body.String()
		if body == "" {
			t.Errorf("%s: body was empty", tc.path)
			continue
		}
		if !strings.Contains(body, tc.wantContain) {
			t.Errorf("%s: body = %q, want it to contain %q", tc.path, body, tc.wantContain)
		}
	}
}

func TestServeFile404(t *testing.T) {
	gin.SetMode(gin.TestMode)

	fs := afero.NewMemMapFs()
	s := &devServer{bcast: newBroadcaster()}
	s.fsVal.Store(fs)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/nope", nil)
	s.serveFile(c)

	if w.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", w.Code)
	}
}

// TestRebuildReloadsOptions confirms every rebuild asks for its Options
// again, so preview data read from a file follows that file, and that a
// failed load leaves the last good build in place.
func TestRebuildReloadsOptions(t *testing.T) {
	src := t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "index.html"), []byte("{{ greeting }}"), 0o644); err != nil {
		t.Fatal(err)
	}
	greeting, loadErr := "one", error(nil)
	s := &devServer{sourceDir: src, bcast: newBroadcaster(), load: func() (Options, error) {
		return Options{Minify: true, ExtraVars: map[string]any{"greeting": greeting}}, loadErr
	}}
	home := func() string {
		t.Helper()
		data, err := afero.ReadFile(s.currentFs(), "/index.html")
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}

	for _, greeting = range []string{"one", "two"} {
		if err := s.rebuild(); err != nil {
			t.Fatalf("rebuild: %v", err)
		}
		if got := home(); got != greeting {
			t.Errorf("home = %q, want %q", got, greeting)
		}
	}

	greeting, loadErr = "three", errors.New("bad fixtures")
	if err := s.rebuild(); !errors.Is(err, loadErr) {
		t.Errorf("rebuild = %v, want %v", err, loadErr)
	}
	if got := home(); got != "two" {
		t.Errorf("home after a failed load = %q, want the last good build", got)
	}
}

func TestServeURL(t *testing.T) {
	for addr, want := range map[string]string{
		"127.0.0.1:8080":   "http://localhost:8080",
		"[::1]:8080":       "http://localhost:8080",
		"0.0.0.0:3000":     "http://localhost:3000",
		"[::]:3000":        "http://localhost:3000",
		"192.168.1.5:3000": "http://192.168.1.5:3000",
	} {
		if got := serveURL(addr); got != want {
			t.Errorf("serveURL(%q) = %q, want %q", addr, got, want)
		}
	}
}
