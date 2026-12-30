package sapling_test

import (
	"testing"

	"github.com/tbxkit/sapling"
)

// Twig compares with PHP's rules, where null sorts before anything but an
// empty value. A theme may compare a variable that isn't there.
func TestCompareNullAndBool(t *testing.T) {
	for src, want := range map[string]string{
		"missing > 0":      "no",
		"missing >= 0":     "yes",
		"missing < 5":      "yes",
		"5 > missing":      "yes",
		"missing < 'a'":    "yes",
		"missing >= ''":    "yes",
		"missing > null":   "no",
		"missing <= null":  "yes",
		"true > false":     "yes",
		"true > 5":         "no",
		"-1 > missing":     "yes",
		"missing.deep > 1": "no",
	} {
		loader := sapling.MapLoader{"t": "{{ " + src + " ? 'yes' : 'no' }}"}
		got, err := sapling.New(loader).RenderString("t", nil)
		if err != nil || got != want {
			t.Errorf("%s = %q, %v, want %q", src, got, err, want)
		}
	}
}
