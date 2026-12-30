package sapling_test

import (
	"fmt"
	"testing"

	"github.com/tbxkit/sapling"
)

// TestSafeStringsActAsStrings confirms markup-safe values (the result of
// raw, escape, a macro or a captured set) are ordinary strings to
// everything except printing: they compare, measure, test and pass to
// functions the way the same text would.
func TestSafeStringsActAsStrings(t *testing.T) {
	cases := []struct {
		expr string
		want string
	}{
		{"('a'|raw) == 'a'", "true"},
		{"'a' == ('a'|raw)", "true"},
		{"('a'|raw) != 'a'", "false"},
		{"('5'|raw) + 1", "6"},
		{"('a'|raw) < 'b'", "true"},
		{"'b' in ('abc'|raw)", "true"},
		{"('b'|raw) in 'abc'", "true"},
		{"('b'|raw) in ['a', 'b']", "true"},
		{"('abc'|raw)|length", "3"},
		{"('abc'|raw)|first", "a"},
		{"('abc'|raw)[:2]", "ab"},
		{"(''|raw) ? 'y' : 'n'", "n"},
		{"(''|raw) is empty", "true"},
		{"(''|raw)|default('d')", "d"},
		{"m[('k'|raw)]", "v"},
		{"typeof('a'|raw)", "string"},
		{"'x'|typed('a'|raw)", "string string"},
		{"('x'|raw)|typed('a')", "string string"},
		// Printing is where the difference must survive.
		{"('<b>'|raw)|default('d')", "<b>"},
		{"missing|default('<b>'|raw)", "<b>"},
		{"true ? ('<b>'|raw) : ''", "<b>"},
		{"('<b>'|raw)|upper", "&lt;B&gt;"},
	}
	for _, c := range cases {
		eng := sapling.New(sapling.MapLoader{"t.twig": "{{ " + c.expr + " }}"})
		eng.AddFunction("typeof", func(a []any) (any, error) { return fmt.Sprintf("%T", a[0]), nil })
		eng.AddFilter("typed", func(v any, a []any) (any, error) { return fmt.Sprintf("%T %T", v, a[0]), nil })
		got, err := eng.RenderString("t.twig", map[string]any{"m": map[string]any{"k": "v"}})
		if err != nil || got != c.want {
			t.Errorf("%s = %q, %v, want %q", c.expr, got, err, c.want)
		}
	}
}
