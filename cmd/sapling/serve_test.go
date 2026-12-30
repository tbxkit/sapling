package main

import (
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/afero"

	"github.com/tbxkit/sapling/ssg"
)

// TestServeListensLocallyByDefault confirms an unfinished theme and its
// preview data aren't offered to the whole network unless asked for.
func TestServeListensLocallyByDefault(t *testing.T) {
	addr, err := net.ResolveTCPAddr("tcp", serveAddr())
	if err != nil {
		t.Fatal(err)
	}
	if !addr.IP.IsLoopback() || addr.Port != 8080 {
		t.Errorf("default address = %v, want a loopback address on port 8080", addr)
	}

	for host, want := range map[string]string{"0.0.0.0": "0.0.0.0:8080", "::1": "[::1]:8080"} {
		if err := serveCmd.Flags().Set("host", host); err != nil {
			t.Fatal(err)
		}
		if got := serveAddr(); got != want {
			t.Errorf("--host %s = %q, want %q", host, got, want)
		}
	}
	t.Cleanup(func() { _ = serveCmd.Flags().Set("host", "localhost") })
}

// TestServeOptionsFollowThemeFiles confirms serveOptions, which ssg.Serve
// calls before every rebuild, reads fixtures.json and schema.json anew
// each time and reports one that's broken.
func TestServeOptionsFollowThemeFiles(t *testing.T) {
	src := writeTheme(t, map[string]string{"templates/index.twig": `{{ store.name }}/{{ config('color') }}`})
	source = src
	t.Cleanup(func() { source = "." })

	write := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(src, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	render := func() string {
		t.Helper()
		opts, err := serveOptions()
		if err != nil {
			t.Fatalf("serveOptions: %v", err)
		}
		fs := afero.NewMemMapFs()
		if err := ssg.BuildFS(src, fs, "/", opts); err != nil {
			t.Fatalf("BuildFS: %v", err)
		}
		data, _ := afero.ReadFile(fs, "/index.html")
		return string(data)
	}

	if got := render(); got != "/" {
		t.Errorf("without files = %q, want %q", got, "/")
	}
	write("fixtures.json", `{"store": {"name": "Acme"}}`)
	write("schema.json", `{"config": [{"options": [{"id": "color", "default": "red"}]}]}`)
	if got := render(); got != "Acme/red" {
		t.Errorf("after adding files = %q, want %q", got, "Acme/red")
	}
	write("fixtures.json", `{"store": {`)
	if _, err := serveOptions(); err == nil || !strings.Contains(err.Error(), "fixtures.json") {
		t.Errorf("err = %v, want it to name the broken fixtures.json", err)
	}
}
