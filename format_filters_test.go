package sapling_test

import (
	"testing"

	"github.com/tbxkit/sapling"
)

// TestNumberFormat checks the number_format filter. The expected numbers
// are the output of PHP's own number_format, which Twig's filter wraps
// with the defaults (0, '.', ',').
func TestNumberFormat(t *testing.T) {
	cases := []struct {
		expr string
		want string
	}{
		{"200.35|number_format", "200"},
		{"9800.333|number_format(2, '.', ',')", "9,800.33"},
		{"9800.333|number_format(2)", "9,800.33"},
		{"(-9800.333)|number_format(2)", "-9,800.33"},
		{"1234567.5|number_format(2, ',', '.')", "1.234.567,50"},
		{"1234.5|number_format(2, '', '')", "123450"},
		{"1234.5|number_format(1, '::', '--')", "1--234::5"},
		{"1234.5|number_format(null, null, ' ')", "1 235"},
		// Halves round away from zero, judged on the number as written.
		{"1.005|number_format(2)", "1.01"},
		{"1.45|number_format(1)", "1.5"},
		{"0.5|number_format", "1"},
		{"2.5|number_format", "3"},
		{"(0.1 + 0.2)|number_format(2)", "0.30"},
		{"999.999|number_format(2)", "1,000.00"},
		{"999999|number_format", "999,999"},
		{"1000000|number_format", "1,000,000"},
		{"123|number_format(-1)", "120"},
		{"0|number_format(2)", "0.00"},
		// No minus sign on what rounds to zero.
		{"(-0.4)|number_format", "0"},
		{"(-0.004)|number_format(2)", "0.00"},
		// Twig casts its input to a float.
		{"'9800.333'|number_format(2)", "9,800.33"},
		{"missing|number_format(2)", "0.00"},
	}
	for _, c := range cases {
		if got := mustRenderExpr(t, c.expr, nil); got != c.want {
			t.Errorf("%s = %q, want %q", c.expr, got, c.want)
		}
	}
	for _, expr := range []string{
		"'abc'|number_format", "[]|number_format", "'nan'|number_format", "'inf'|number_format", "1|number_format('x')",
	} {
		if got, err := renderExpr(t, expr, nil); err == nil {
			t.Errorf("%s = %q, want an error", expr, got)
		}
	}
}

// TestNl2br checks that nl2br adds breaks as real markup while escaping
// its input, so user text can't smuggle markup through it.
func TestNl2br(t *testing.T) {
	cases := []struct {
		expr string
		want string
	}{
		{`"I like Twig.\nYou will like it too."|nl2br`, "I like Twig.<br />\nYou will like it too."},
		{"s|nl2br", "a<br />\nb<br />\r\nc<br />\rd<br />\n\re<br />\n<br />\nf"}, // PHP's nl2br output
		{"evil|nl2br", "&lt;b&gt;x&lt;/b&gt;<br />\n&amp;"},
		{"evil|nl2br|raw", "&lt;b&gt;x&lt;/b&gt;<br />\n&amp;"},
		{"evil|raw|nl2br", "<b>x</b><br />\n&"},               // already trusted
		{"evil|e|nl2br", "&lt;b&gt;x&lt;/b&gt;<br />\n&amp;"}, // already escaped
		{"missing|nl2br", ""},
	}
	vars := map[string]any{"s": "a\nb\r\nc\rd\n\re\n\nf", "evil": "<b>x</b>\n&"}
	for _, c := range cases {
		if got := mustRenderExpr(t, c.expr, vars); got != c.want {
			t.Errorf("%s = %q, want %q", c.expr, got, c.want)
		}
	}

	eng := sapling.New(sapling.MapLoader{"t.twig": "{{ evil|nl2br }}"}, sapling.WithAutoescape(false))
	if got, want := mustRender(t, eng, "t.twig", vars), "<b>x</b><br />\n&"; got != want {
		t.Errorf("without autoescape: %q, want %q", got, want)
	}
}
