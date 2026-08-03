package ssg

import (
	"net/http"
	"net/http/httptest"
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
