package sapling_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/tbxkit/sapling"
)

// TestCustomTag (extension_test.go) already exercises AddTag,
// TagContext.Line/ParseExpression/ExpectBlockEnd/ParseBody and
// RenderContext.Eval/ExecBody. labelTag below is a deliberately
// synthetic {% label name as expr [loudly] %} tag whose only purpose is
// to exercise the remaining methods on both types: TagContext's
// ExpectName, ExpectKeyword, IsName, IsPunct, and Errorf, and
// RenderContext's Write/Get/Set used directly instead of only via
// Eval/ExecBody.
type labelTag struct{}

func (labelTag) Tag() string { return "label" }

func (labelTag) Parse(tc *sapling.TagContext) (sapling.Node, error) {
	line := tc.Line()
	name, err := tc.ExpectName()
	if err != nil {
		return nil, err
	}
	// IsPunct is a lookahead-only check (see its own doc comment); using
	// it to catch a plausible typo and raise a friendlier error via
	// Errorf, rather than to consume anything, is the pattern the
	// exposed API actually supports — there's no ExpectPunct.
	if tc.IsPunct(",") {
		return nil, tc.Errorf("label: write \"label %s as ...\", not \"label %s, ...\"", name, name)
	}
	if err := tc.ExpectKeyword("as"); err != nil {
		return nil, err
	}
	text, err := tc.ParseExpression()
	if err != nil {
		return nil, err
	}
	loud := false
	if tc.IsName("loudly") {
		loud = true
		if _, err := tc.ExpectName(); err != nil { // consume "loudly"
			return nil, err
		}
	}
	if err := tc.ExpectBlockEnd(); err != nil {
		return nil, err
	}
	return &labelNode{TagNode: sapling.NewTagNode(line), Name: name, Text: text, Loud: loud}, nil
}

type labelNode struct {
	sapling.TagNode
	Name string
	Text sapling.Expr
	Loud bool
}

func (n *labelNode) Exec(rc *sapling.RenderContext) error {
	v, err := rc.Eval(n.Text)
	if err != nil {
		return err
	}
	rc.Set(n.Name, v)
	stored, ok := rc.Get(n.Name)
	if !ok {
		return &sapling.TemplateError{Msg: "label: Set/Get round-trip failed"}
	}
	out := fmt.Sprint(stored)
	if n.Loud {
		out = strings.ToUpper(out) + "!"
	}
	return rc.Write(out)
}

func TestTagContextSetIsVisibleToSubsequentExpressions(t *testing.T) {
	loader := sapling.MapLoader{"t.twig": `{% label greeting as "hi" %} - {{ greeting }}`}
	eng := sapling.New(loader)
	eng.AddTag(labelTag{})

	// The tag's own rc.Write("hi") prints once, then the later {{
	// greeting }} prints again from the scope rc.Set wrote into —
	// proving Set's write is visible outside the tag, not just to itself.
	if out := mustRender(t, eng, "t.twig", nil); out != "hi - hi" {
		t.Errorf("t.twig = %q, want %q", out, "hi - hi")
	}
}

func TestTagContextOptionalNameModifier(t *testing.T) {
	loader := sapling.MapLoader{"t.twig": `{% label greeting as "hi" loudly %}`}
	eng := sapling.New(loader)
	eng.AddTag(labelTag{})

	if out := mustRender(t, eng, "t.twig", nil); out != "HI!" {
		t.Errorf("t.twig (loudly) = %q, want %q", out, "HI!")
	}
}

func TestTagContextErrorfProducesAFriendlyParseError(t *testing.T) {
	loader := sapling.MapLoader{"t.twig": `{% label greeting, as "hi" %}`}
	eng := sapling.New(loader)
	eng.AddTag(labelTag{})

	_, err := eng.RenderString("t.twig", nil)
	if err == nil {
		t.Fatal("expected a parse error for the comma typo")
	}
	if !strings.Contains(err.Error(), "write \"label greeting as ...\"") {
		t.Errorf("err = %q, want it to contain the Errorf-produced hint", err)
	}
}
