package sapling_test

import (
	"testing"
)

// This file exercises builtins.go's utility filter/function library —
// trim, capitalize, first, last, keys, merge, split, replace, sort,
// reverse, abs, round, range() — none of which any other test in the
// suite exercised before this file existed.

func TestFilterTrim(t *testing.T) {
	if got := mustRenderExpr(t, `"  hi  "|trim`, nil); got != "hi" {
		t.Errorf(`trim("  hi  ") = %q, want "hi"`, got)
	}
	if got := mustRenderExpr(t, `"xxhixx"|trim('x')`, nil); got != "hi" {
		t.Errorf(`trim("xxhixx", "x") = %q, want "hi"`, got)
	}
}

func TestFilterCapitalize(t *testing.T) {
	if got := mustRenderExpr(t, `"hello world"|capitalize`, nil); got != "Hello world" {
		t.Errorf(`capitalize("hello world") = %q, want "Hello world"`, got)
	}
	if got := mustRenderExpr(t, `""|capitalize`, nil); got != "" {
		t.Errorf(`capitalize("") = %q, want ""`, got)
	}
}

func TestFilterFirstLast(t *testing.T) {
	if got := mustRenderExpr(t, `[1, 2, 3]|first`, nil); got != "1" {
		t.Errorf(`[1,2,3]|first = %q, want 1`, got)
	}
	if got := mustRenderExpr(t, `[1, 2, 3]|last`, nil); got != "3" {
		t.Errorf(`[1,2,3]|last = %q, want 3`, got)
	}
	if got := mustRenderExpr(t, `"hello"|first`, nil); got != "h" {
		t.Errorf(`"hello"|first = %q, want h`, got)
	}
	if got := mustRenderExpr(t, `"hello"|last`, nil); got != "o" {
		t.Errorf(`"hello"|last = %q, want o`, got)
	}
	if got := mustRenderExpr(t, `[]|first`, nil); got != "" {
		t.Errorf(`[]|first = %q, want "" (nil, not an error)`, got)
	}
}

func TestFilterKeys(t *testing.T) {
	// iterateSeq sorts map keys, so this is deterministic.
	got := mustRenderExpr(t, `{b: 1, a: 2}|keys|join(',')`, nil)
	if got != "a,b" {
		t.Errorf("keys of {b:1,a:2} = %q, want sorted a,b", got)
	}
}

func TestFilterMergeMaps(t *testing.T) {
	got := mustRenderExpr(t, `({a: 1, b: 2}|merge({b: 3, c: 4}))|keys|join(',')`, nil)
	if got != "a,b,c" {
		t.Errorf("merged keys = %q, want a,b,c", got)
	}
}

func TestFilterMergeMapsOverride(t *testing.T) {
	// The second map's values win on key collision — the documented
	// Twig merge() semantics.
	if got := mustRenderExpr(t, `({a: 1}|merge({a: 2})).a`, nil); got != "2" {
		t.Errorf("merge override = %q, want 2 (second map wins)", got)
	}
}

func TestFilterMergeArrays(t *testing.T) {
	if got := mustRenderExpr(t, `([1, 2]|merge([3, 4]))|join(',')`, nil); got != "1,2,3,4" {
		t.Errorf("array merge = %q, want 1,2,3,4", got)
	}
}

func TestFilterSplit(t *testing.T) {
	if got := mustRenderExpr(t, `"a,b,c"|split(',')|join('-')`, nil); got != "a-b-c" {
		t.Errorf(`split(",") = %q, want a-b-c`, got)
	}
	if got := mustRenderExpr(t, `"abc"|split|length`, nil); got != "1" {
		t.Errorf(`split with no arguments at all = %q, want the whole string wrapped as one element`, got)
	}
	if got := mustRenderExpr(t, `"abc"|split('')|join('-')`, nil); got != "a-b-c" {
		t.Errorf(`split("") = %q, want individual characters a-b-c`, got)
	}
}

func TestFilterReplace(t *testing.T) {
	got := mustRenderExpr(t, `"I like %this% and %that%."|replace({'%this%': 'apples', '%that%': 'oranges'})`, nil)
	want := "I like apples and oranges."
	if got != want {
		t.Errorf("replace = %q, want %q", got, want)
	}
}

// TestFilterReplaceLongestKeyFirst confirms replace matches PHP's
// strtr() semantics (which Twig's replace filter is documented to use):
// the longest matching key wins at each position, and a match is never
// re-processed by a shorter, now-stale key — not a sequential, cascading
// ReplaceAll per pair.
func TestFilterReplaceLongestKeyFirst(t *testing.T) {
	// Regression test: before this fix, replace() ran one
	// strings.ReplaceAll per map entry in Go's randomized map iteration
	// order, so this exact case could non-deterministically produce
	// "Xb", "aY", or other combinations depending on which pair ran
	// first and whether the "a"->"X" pass altered a substring "aa"
	// consumed by the "aa"->"Y" pass.
	got := mustRenderExpr(t, `"aab"|replace({'a': 'X', 'aa': 'Y'})`, nil)
	want := "Yb" // "aa" (the longer key) matches first at position 0, then "b" passes through
	if got != want {
		t.Errorf(`"aab"|replace({a:X, aa:Y}) = %q, want %q (longest key wins)`, got, want)
	}
}

// TestFilterReplaceDeterministic runs the same overlapping-key
// replacement many times to confirm the result never varies — the
// concrete "deterministic output" guarantee, not just a single sample.
func TestFilterReplaceDeterministic(t *testing.T) {
	const want = "Yb"
	for i := 0; i < 50; i++ {
		if got := mustRenderExpr(t, `"aab"|replace({'a': 'X', 'aa': 'Y'})`, nil); got != want {
			t.Fatalf("iteration %d: got %q, want %q — replace() output is not deterministic", i, got, want)
		}
	}
}

func TestFilterReplaceNoCascade(t *testing.T) {
	// If replace cascaded (applied results of one substitution to the
	// next), replacing "a"->"b" then "b"->"c" would turn "a" into "c".
	// strtr-style simultaneous replacement must not do that.
	got := mustRenderExpr(t, `"a"|replace({'a': 'b', 'b': 'c'})`, nil)
	if got != "b" {
		t.Errorf(`"a"|replace({a:b, b:c}) = %q, want "b" (no cascade into the b->c rule)`, got)
	}
}

func TestFilterSort(t *testing.T) {
	if got := mustRenderExpr(t, `[3, 1, 2]|sort|join(',')`, nil); got != "1,2,3" {
		t.Errorf("sort numeric = %q, want 1,2,3", got)
	}
	if got := mustRenderExpr(t, `["banana", "apple", "cherry"]|sort|join(',')`, nil); got != "apple,banana,cherry" {
		t.Errorf("sort strings = %q, want apple,banana,cherry", got)
	}
}

func TestFilterReverse(t *testing.T) {
	if got := mustRenderExpr(t, `[1, 2, 3]|reverse|join(',')`, nil); got != "3,2,1" {
		t.Errorf("reverse = %q, want 3,2,1", got)
	}
}

func TestFilterAbs(t *testing.T) {
	if got := mustRenderExpr(t, `(-5)|abs`, nil); got != "5" {
		t.Errorf("abs(-5) = %q, want 5", got)
	}
	if got := mustRenderExpr(t, `(-5.5)|abs`, nil); got != "5.5" {
		t.Errorf("abs(-5.5) = %q, want 5.5", got)
	}
}

func TestFilterRound(t *testing.T) {
	if got := mustRenderExpr(t, `4.5|round`, nil); got != "5" {
		t.Errorf("round(4.5) = %q, want 5", got)
	}
	if got := mustRenderExpr(t, `4.456|round(2)`, nil); got != "4.46" {
		t.Errorf("round(4.456, 2) = %q, want 4.46", got)
	}
}

func TestFuncRange(t *testing.T) {
	if got := mustRenderExpr(t, `range(1, 5)|join(',')`, nil); got != "1,2,3,4,5" {
		t.Errorf("range(1,5) = %q, want 1,2,3,4,5", got)
	}
	if got := mustRenderExpr(t, `range(5, 1)|join(',')`, nil); got != "5,4,3,2,1" {
		t.Errorf("range(5,1) = %q, want 5,4,3,2,1 (descending)", got)
	}
	if got := mustRenderExpr(t, `range(0, 10, 5)|join(',')`, nil); got != "0,5,10" {
		t.Errorf("range(0,10,5) = %q, want 0,5,10", got)
	}
}

func TestFuncRangeInForLoop(t *testing.T) {
	// The canonical pagination-loop shape.
	got := mustRenderExpr(t, `range(1, 3)|length`, nil)
	if got != "3" {
		t.Errorf("range(1,3)|length = %q, want 3", got)
	}
}
