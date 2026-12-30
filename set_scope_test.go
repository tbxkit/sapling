package sapling_test

import (
	"strings"
	"testing"

	"github.com/tbxkit/sapling"
)

// scopeCase is a set of templates rendered from "t" with n = 1. The
// expected output of every one is what Twig 3 itself prints for it.
type scopeCase struct {
	name      string
	templates sapling.MapLoader
	want      string
}

func runScopeCases(t *testing.T, cases []scopeCase) {
	t.Helper()
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			eng := sapling.New(c.templates)
			for i := range 2 { // a cached template must not remember the first render
				if got := mustRender(t, eng, "t", map[string]any{"n": 1}); got != c.want {
					t.Errorf("render %d = %q, want %q", i+1, got, c.want)
				}
			}
		})
	}
}

// TestSetRunsOnce confirms every set takes effect exactly once per render,
// at the point where it stands.
func TestSetRunsOnce(t *testing.T) {
	runScopeCases(t, []scopeCase{
		{"counter", sapling.MapLoader{"t": "{% set n = n + 1 %}{{ n }}"}, "2"},
		{"in order", sapling.MapLoader{"t": "[{{ m }}]{% set m = 2 %}[{{ m }}]{% set m = m + 1 %}[{{ m }}]"}, "[][2][3]"},
		{"capture reusing its variable", sapling.MapLoader{"t": "{% set x %}{{ x }}b{% endset %}{{ x }}{% set x %}{{ x }}c{% endset %}{{ x }}"}, "bbc"},
		{"in if", sapling.MapLoader{"t": "{% set x = 1 %}{% if true %}{% set x = x + 1 %}{% set y = 5 %}{% endif %}{{ x }}{{ y }}"}, "25"},
		{"before and after a block", sapling.MapLoader{"t": "{% block a %}[{{ x }}]{% endblock %}{% set x = 1 %}{% block b %}[{{ x }}]{% endblock %}"}, "[][1]"},
		{"in a block stays there", sapling.MapLoader{"t": "{% set x = 1 %}{% block a %}{% set x = 2 %}{{ x }}{% endblock %}{{ x }}"}, "21"},
		{"in an include stays there", sapling.MapLoader{
			"t":   "{% set x = 1 %}{% include 'inc' %}{{ x }}{{ y }}",
			"inc": "{% set x = x + 1 %}{% set y = 7 %}{{ x }}",
		}, "21"},
		{"in a macro stays there", sapling.MapLoader{
			"t": "{% import 'm' as ui %}{% set x = 1 %}{{ ui.f() }}{{ x }}",
			"m": "{% macro f() %}{% set x = x|default(5) + 1 %}{{ x }}{% endmacro %}",
		}, "61"},
	})
}

// TestSetAcrossInheritance confirms one context runs through the whole
// extends chain, from the rendered template up to its root layout, and
// that a block sees it as it is where the block is printed.
func TestSetAcrossInheritance(t *testing.T) {
	runScopeCases(t, []scopeCase{
		{"counter over three levels", sapling.MapLoader{
			"t":    "{% extends 'mid' %}{% set n = n + 1 %}{% block a %}t{{ n }}{% endblock %}",
			"mid":  "{% extends 'root' %}{% set n = n + 10 %}{% block b %}m{{ n }}{% endblock %}",
			"root": "{% set n = n + 100 %}{{ n }}|{% block a %}{% endblock %}|{% block b %}{% endblock %}|{% block c %}r{{ n }}{% endblock %}",
		}, "112|t112|m112|r112"},
		{"layouts see the child's sets", sapling.MapLoader{
			"t":    "{% extends 'mid' %}{% set title = 'Child' %}",
			"mid":  "{% extends 'root' %}{% set nav = title ~ '!' %}",
			"root": "<{{ title }}><{{ nav }}>",
		}, "<Child><Child!>"},
		{"layout default", sapling.MapLoader{
			"t":    "{% extends 'root' %}{% set title = 'Child' %}",
			"root": "{% set title = title|default('Home') %}{{ title }}",
		}, "Child"},
		{"a layout's set runs last", sapling.MapLoader{
			"t":    "{% extends 'root' %}{% set title = 'Child' %}{% block a %}{{ title }}{% endblock %}{% block b %}{{ title }}{% endblock %}",
			"root": "{% block a %}{% endblock %}{% set title = 'Root' %}{% block b %}{% endblock %}",
		}, "ChildRoot"},
		{"block in a loop", sapling.MapLoader{
			"t":    "{% extends 'root' %}{% block a %}<{{ i }}>{% endblock %}",
			"root": "{% for i in 1..2 %}{% block a %}{% endblock %}{% endfor %}",
		}, "<1><2>"},
		{"parent() sees the block's sets", sapling.MapLoader{
			"t":    "{% extends 'mid' %}{% block a %}{% set y = 'T' %}{{ parent() }}{{ y }}{% endblock %}",
			"mid":  "{% extends 'root' %}{% block a %}{% set y = y ~ 'M' %}{{ parent() }}{{ y }}{% endblock %}",
			"root": "{% block a %}({{ y }}){% endblock %}",
		}, "(TM)TMT"},
		{"if at the child's top level", sapling.MapLoader{
			"t":    "{% extends 'root' %}{% if n == 1 %}{% set x = 'yes' %}{% else %}{% set x = 'no' %}{% endif %}{% block a %}{{ x }}{% endblock %}",
			"root": "{% block a %}{% endblock %}{{ x }}",
		}, "yesyes"},
		{"for at the child's top level", sapling.MapLoader{
			"t":    "{% extends 'root' %}{% set s = 0 %}{% for i in 1..3 %}{% set s = s + i %}{% endfor %}{% block a %}{{ s }}{% endblock %}",
			"root": "{% block a %}{% endblock %}",
		}, "6"},
		{"block in a captured set", sapling.MapLoader{
			"t":    "{% extends 'mid' %}{% block c %}T{{ parent() }}{% endblock %}",
			"mid":  "{% extends 'root' %}{% set box %}[{% block c %}M{% endblock %}]{% endset %}{% block a %}{{ box }}{% endblock %}",
			"root": "{% block a %}{% endblock %}",
		}, "[TM]"},
	})
}

// TestImportAcrossInheritance confirms an import belongs to the template
// that wrote it: every level can use the same alias for its own macros.
func TestImportAcrossInheritance(t *testing.T) {
	runScopeCases(t, []scopeCase{
		{"same alias on three levels", sapling.MapLoader{
			"t":    "{% extends 'mid' %}{% import 'm1' as ui %}{% block a %}{{ ui.f() }}{{ parent() }}{% endblock %}",
			"mid":  "{% extends 'root' %}{% import 'm2' as ui %}{% block a %}{{ ui.f() }}{{ parent() }}{% endblock %}",
			"root": "{% import 'm3' as ui %}{{ ui.f() }}{% block a %}{{ ui.f() }}{% endblock %}",
			"m1":   "{% macro f() %}1{% endmacro %}",
			"m2":   "{% macro f() %}2{% endmacro %}",
			"m3":   "{% macro f() %}3{% endmacro %}",
		}, "3123"},
		{"from, used by a set and a block", sapling.MapLoader{
			"t":    "{% extends 'root' %}{% from 'm1' import f as g %}{% set v = g() %}{% block a %}{{ g() }}{{ v }}{% endblock %}",
			"root": "{% block a %}{% endblock %}",
			"m1":   "{% macro f() %}1{% endmacro %}",
		}, "11"},
	})
}

// TestSetInLoop confirms a loop changes variables that existed before it,
// and takes the ones it introduced, its own included, with it.
func TestSetInLoop(t *testing.T) {
	runScopeCases(t, []scopeCase{
		{"updates an outer variable", sapling.MapLoader{"t": "{% set sum = 0 %}{% for i in 1..3 %}{% set sum = sum + i %}{% endfor %}{{ sum }}"}, "6"},
		{"updates a render variable", sapling.MapLoader{"t": "{% for i in 1..2 %}{% set n = n + 1 %}{% endfor %}{{ n }}"}, "3"},
		{"nested", sapling.MapLoader{"t": "{% set c = 0 %}{% for i in 1..2 %}{% for j in 1..3 %}{% set c = c + 1 %}{% endfor %}{% endfor %}{{ c }}"}, "6"},
		{"new variables end with it", sapling.MapLoader{"t": "{% for i in 1..3 %}{% set v = i %}{% endfor %}[{{ v }}][{{ i }}]"}, "[][]"},
		{"new variables last between rounds", sapling.MapLoader{"t": "{% for i in 1..3 %}{{ prev }}{% set prev = i %}{% endfor %}[{{ prev }}]"}, "12[]"},
		{"its own variables are restored", sapling.MapLoader{"t": "{% set i = 'o' %}{% set loop = 'l' %}{% for i in 1..2 %}{% set i = 9 %}{% endfor %}{{ i }}{{ loop }}"}, "ol"},
		{"in a block stays in the block", sapling.MapLoader{"t": "{% set s = 0 %}{% block a %}{% for i in 1..2 %}{% set s = s + i %}{% endfor %}{{ s }}{% endblock %}{{ s }}"}, "30"},
	})
}

// TestSetMultiple covers {% set a, b = 1, 2 %}. Every value is evaluated
// before any variable changes.
func TestSetMultiple(t *testing.T) {
	runScopeCases(t, []scopeCase{
		{"two", sapling.MapLoader{"t": "{% set a, b = 1, 'x' %}{{ a }}{{ b }}"}, "1x"},
		{"three with expressions", sapling.MapLoader{"t": "{% set a, b, c = [1, 2]|join(','), n ? 'y', {k: 3}.k %}{{ a }}{{ b }}{{ c }}"}, "1,2y3"},
		{"swap", sapling.MapLoader{"t": "{% set a, b = 1, 2 %}{% set a, b = b, a %}{{ a }}{{ b }}"}, "21"},
		{"in a loop", sapling.MapLoader{"t": "{% set a, b = 0, 1 %}{% for i in 1..5 %}{% set a, b = b, a + b %}{% endfor %}{{ a }},{{ b }}"}, "5,8"},
		{"over three levels", sapling.MapLoader{
			"t":    "{% extends 'mid' %}{% set a, b = 1, 2 %}",
			"mid":  "{% extends 'root' %}{% set a, b = b, a + b %}",
			"root": "{% set a, b = a * 10, b * 10 %}{{ a }},{{ b }}",
		}, "20,30"},
	})
}

func TestSetMultipleErrors(t *testing.T) {
	for tpl, want := range map[string]string{
		"{% set a, b = 1 %}":          "set has 2 variable(s) but 1 value(s)",
		"{% set a, b = 1, 2, 3 %}":    "set has 2 variable(s) but 3 value(s)",
		"{% set a = 1, 2 %}":          "set has 1 variable(s) but 2 value(s)",
		"{% set a, b %}x{% endset %}": "a set block can only assign one variable",
		"{% set a, = 1, 2 %}":         "expected identifier",
		"{% set a, b = 1, %}":         "unexpected token",
	} {
		eng := sapling.New(sapling.MapLoader{"t": "\n" + tpl})
		_, err := eng.RenderString("t", nil)
		if err == nil || !strings.Contains(err.Error(), "t:2: ") || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: err = %v, want line 2 and %q", tpl, err, want)
		}
	}
}
