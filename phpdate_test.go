package sapling_test

import (
	"strconv"
	"testing"
	"time"

	"github.com/tbxkit/sapling"
)

// This file locks in the PHP date() token dialect (builtins.go's
// phpDateFormat/phpDateToken) against hand-verified reference values —
// previously only a handful of tokens (Y, m, d) were exercised anywhere
// in the suite, and daysInMonth/isLeapYear were never called at all.
//
// Reference date: 2024-02-29 15:04:05 UTC — a Thursday, and a leap day,
// chosen specifically to exercise leap-year and days-in-month logic.
var phpDateRef = time.Date(2024, time.February, 29, 15, 4, 5, 0, time.UTC)

func renderDate(t *testing.T, when time.Time, format string) string {
	t.Helper()
	loader := sapling.MapLoader{"t.twig": "{{ d|date('" + format + "') }}"}
	eng := sapling.New(loader)
	out, err := eng.RenderString("t.twig", map[string]any{"d": when})
	if err != nil {
		t.Fatalf("render date(%q): %v", format, err)
	}
	return out
}

func TestPHPDateDayTokens(t *testing.T) {
	cases := map[string]string{
		"d": "29",       // day, 2 digits
		"j": "29",       // day, no leading zero
		"D": "Thu",      // short weekday name
		"l": "Thursday", // full weekday name
		"N": "4",        // ISO day of week, Monday=1..Sunday=7
		"w": "4",        // day of week, Sunday=0..Saturday=6
		"S": "th",       // ordinal suffix
		"z": "59",       // day of year, 0-indexed (31 Jan days + 29 - 1)
	}
	for format, want := range cases {
		if got := renderDate(t, phpDateRef, format); got != want {
			t.Errorf("date(%q) on 2024-02-29 = %q, want %q", format, got, want)
		}
	}
}

func TestPHPDateSundayIsISODaySeven(t *testing.T) {
	// 2023-01-01 was a Sunday: N and w diverge on Sunday specifically
	// (N=7, w=0), which the Thursday reference date can't distinguish
	// since 4 happens to be its value under both schemes.
	sunday := time.Date(2023, time.January, 1, 0, 0, 0, 0, time.UTC)
	if got := renderDate(t, sunday, "N"); got != "7" {
		t.Errorf("N on a Sunday = %q, want 7 (ISO: Monday=1..Sunday=7)", got)
	}
	if got := renderDate(t, sunday, "w"); got != "0" {
		t.Errorf("w on a Sunday = %q, want 0", got)
	}
}

func TestPHPDateOrdinalSuffixes(t *testing.T) {
	cases := map[int]string{
		1: "st", 2: "nd", 3: "rd", 4: "th",
		11: "th", 12: "th", 13: "th", // the 11th/12th/13th exception, not just "ends in 1/2/3"
		21: "st", 22: "nd", 23: "rd", 24: "th",
		31: "st",
	}
	for day, want := range cases {
		d := time.Date(2024, time.January, day, 0, 0, 0, 0, time.UTC)
		if got := renderDate(t, d, "S"); got != want {
			t.Errorf("ordinal suffix for day %d = %q, want %q", day, got, want)
		}
	}
}

func TestPHPDateMonthTokens(t *testing.T) {
	cases := map[string]string{
		"F": "February",
		"M": "Feb",
		"m": "02",
		"n": "2",
		"t": "29", // days in month: 2024 is a leap year, so February has 29
	}
	for format, want := range cases {
		if got := renderDate(t, phpDateRef, format); got != want {
			t.Errorf("date(%q) on 2024-02-29 = %q, want %q", format, got, want)
		}
	}
}

func TestPHPDateDaysInMonthNonLeapFebruary(t *testing.T) {
	feb2023 := time.Date(2023, time.February, 1, 0, 0, 0, 0, time.UTC)
	if got := renderDate(t, feb2023, "t"); got != "28" {
		t.Errorf("days in Feb 2023 (non-leap) = %q, want 28", got)
	}
}

func TestPHPDateDaysInMonthThirtyDayMonth(t *testing.T) {
	apr := time.Date(2024, time.April, 1, 0, 0, 0, 0, time.UTC)
	if got := renderDate(t, apr, "t"); got != "30" {
		t.Errorf("days in April = %q, want 30", got)
	}
}

func TestPHPDateYearTokens(t *testing.T) {
	if got := renderDate(t, phpDateRef, "Y"); got != "2024" {
		t.Errorf("Y = %q, want 2024", got)
	}
	if got := renderDate(t, phpDateRef, "y"); got != "24" {
		t.Errorf("y = %q, want 24", got)
	}
	if got := renderDate(t, phpDateRef, "L"); got != "1" {
		t.Errorf("L (leap year flag) for 2024 = %q, want 1", got)
	}
}

func TestPHPDateLeapYearRules(t *testing.T) {
	// The full Gregorian leap-year rule: divisible by 4, except centuries,
	// except-except every 400th year.
	cases := map[int]string{
		2024: "1", // divisible by 4, not a century -> leap
		2023: "0", // not divisible by 4 -> not leap
		1900: "0", // divisible by 4 and 100, not by 400 -> not leap
		2000: "1", // divisible by 400 -> leap
	}
	for year, want := range cases {
		d := time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC)
		if got := renderDate(t, d, "L"); got != want {
			t.Errorf("L for year %d = %q, want %q", year, got, want)
		}
	}
}

func TestPHPDateTimeTokens(t *testing.T) {
	cases := map[string]string{
		"H": "15", // 24-hour, 2 digits
		"G": "15", // 24-hour, no leading zero
		"h": "03", // 12-hour, 2 digits
		"g": "3",  // 12-hour, no leading zero
		"i": "04", // minutes
		"s": "05", // seconds
		"a": "pm",
		"A": "PM",
	}
	for format, want := range cases {
		if got := renderDate(t, phpDateRef, format); got != want {
			t.Errorf("date(%q) on 15:04:05 = %q, want %q", format, got, want)
		}
	}
}

func TestPHPDateNoonAndMidnightAreTwelveNotZero(t *testing.T) {
	midnight := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	if got := renderDate(t, midnight, "g"); got != "12" {
		t.Errorf("g at midnight = %q, want 12 (not 0)", got)
	}
	if got := renderDate(t, midnight, "a"); got != "am" {
		t.Errorf("a at midnight = %q, want am", got)
	}
	noon := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	if got := renderDate(t, noon, "g"); got != "12" {
		t.Errorf("g at noon = %q, want 12 (not 0)", got)
	}
	if got := renderDate(t, noon, "a"); got != "pm" {
		t.Errorf("a at noon = %q, want pm", got)
	}
}

func TestPHPDateFullFormats(t *testing.T) {
	if got := renderDate(t, phpDateRef, "c"); got != "2024-02-29T15:04:05+00:00" {
		t.Errorf("c (ISO 8601) = %q, want 2024-02-29T15:04:05+00:00", got)
	}
	if got := renderDate(t, phpDateRef, "r"); got != "Thu, 29 Feb 2024 15:04:05 +0000" {
		t.Errorf("r (RFC 2822) = %q, want Thu, 29 Feb 2024 15:04:05 +0000", got)
	}
}

func TestPHPDateUnixTimestamp(t *testing.T) {
	want := strconv.FormatInt(phpDateRef.Unix(), 10)
	if got := renderDate(t, phpDateRef, "U"); got != want {
		t.Errorf("U = %q, want %q", got, want)
	}
}

func TestPHPDateEscapedLiteral(t *testing.T) {
	// A backslash escapes the following character so it's emitted
	// literally instead of interpreted as a token — real Tebex/Twig
	// format strings use this for things like {{ now|date('\\Y') }}
	// meaning a literal "Y", though the far more common need is escaping
	// a letter that would otherwise be a token, e.g. \a for a literal "a".
	if got := renderDate(t, phpDateRef, `Y\Y`); got != "2024Y" {
		t.Errorf(`date('Y\\Y') = %q, want "2024Y"`, got)
	}
}

func TestPHPDateUnrecognizedCharsPassThroughLiterally(t *testing.T) {
	if got := renderDate(t, phpDateRef, "Y-m-d"); got != "2024-02-29" {
		t.Errorf("Y-m-d = %q, want 2024-02-29", got)
	}
	if got := renderDate(t, phpDateRef, "d/m/Y"); got != "29/02/2024" {
		t.Errorf("d/m/Y = %q, want 29/02/2024", got)
	}
}

// TestPHPDateFunctionAndFilterAgree confirms date() (the bare function,
// defaulting to now) and |date (the filter, on an explicit value) use the
// same token dialect — funcDate was previously untested at all.
func TestPHPDateFunctionParsesAValue(t *testing.T) {
	loader := sapling.MapLoader{"t.twig": `{{ date("2024-02-29")|date('Y-m-d') }}`}
	eng := sapling.New(loader)
	out, err := eng.RenderString("t.twig", nil)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if out != "2024-02-29" {
		t.Errorf("date(\"2024-02-29\")|date('Y-m-d') = %q, want 2024-02-29", out)
	}
}
