package tebexruntime_test

import (
	"io/fs"
	"testing"

	"github.com/tbxkit/sapling/tebexruntime"
)

// TestAssets confirms the embedded browser JS runtime is wired up: all
// three files are present, non-empty, and nothing unexpected snuck in.
func TestAssets(t *testing.T) {
	want := []string{"tebex-checkout.js", "headless-client.js", "basket.js"}

	assetFS := tebexruntime.Assets()

	entries, err := fs.ReadDir(assetFS, ".")
	if err != nil {
		t.Fatalf("ReadDir(.): %v", err)
	}
	if len(entries) != len(want) {
		names := make([]string, len(entries))
		for i, e := range entries {
			names[i] = e.Name()
		}
		t.Fatalf("got %d embedded files %v, want %d %v", len(entries), names, len(want), want)
	}

	for _, name := range want {
		data, err := fs.ReadFile(assetFS, name)
		if err != nil {
			t.Fatalf("ReadFile(%q): %v", name, err)
		}
		if len(data) == 0 {
			t.Errorf("%q is empty", name)
		}
	}
}
