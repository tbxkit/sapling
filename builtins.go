package sapling

import (
	"encoding/json"
	"fmt"
	"html"
	"math"
	"math/big"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// FilterFunc implements a |filter. args are the already-evaluated
// positional arguments passed after the filter name.
type FilterFunc func(v any, args []any) (any, error)

// TestFunc implements an `is test`.
type TestFunc func(v any, args []any) (bool, error)

// FunctionFunc implements a bare function() call.
type FunctionFunc func(args []any) (any, error)

func defaultFilters() map[string]FilterFunc {
	return map[string]FilterFunc{
		"upper":      func(v any, a []any) (any, error) { return strings.ToUpper(toDisplayString(v)), nil },
		"lower":      func(v any, a []any) (any, error) { return strings.ToLower(toDisplayString(v)), nil },
		"trim":       filterTrim,
		"capitalize": filterCapitalize,
		"length":     filterLength,
		"join":       filterJoin,
		"default":    filterDefault,
		"first":      filterFirst,
		"last":       filterLast,
		"slice":      filterSlice,
		"date":       filterDate,
		"escape":     func(v any, a []any) (any, error) { return safeHTML(html.EscapeString(toDisplayString(v))), nil },
		"e":          func(v any, a []any) (any, error) { return safeHTML(html.EscapeString(toDisplayString(v))), nil },
		"raw":        func(v any, a []any) (any, error) { return safeHTML(toDisplayString(v)), nil },
		"json_encode": func(v any, a []any) (any, error) {
			b, err := json.Marshal(v)
			if err != nil {
				return nil, err
			}
			return string(b), nil
		},
		"keys":    filterKeys,
		"merge":   filterMerge,
		"split":   filterSplit,
		"replace": filterReplace,
		"sort":    filterSort,
		"reverse": filterReverse,
		"abs":     filterAbs,
		"round":   filterRound,

		"number_format": filterNumberFormat,
	}
}

func defaultTests() map[string]TestFunc {
	return map[string]TestFunc{
		// defined is exactly "not nil", the same test null/none run
		// inverted — a deliberate simplification, not an oversight.
		// eval()'s nameExpr case (see eval.go) discards scope.get's found
		// bool, so a variable that was never set and one explicitly set
		// to nil are indistinguishable here, unlike real Twig's `defined`
		// (checks context-key presence) vs `null` (checks value). Real
		// Tebex data is JSON-shaped, where an optional field is normally
		// omitted rather than present-and-null, so this rarely matters in
		// practice — and fixing it would mean threading a found/not-found
		// signal through every value in the eval pipeline, not just this
		// one test.
		"defined":  func(v any, a []any) (bool, error) { return v != nil, nil },
		"empty":    func(v any, a []any) (bool, error) { return isEmptyValue(v), nil },
		"null":     func(v any, a []any) (bool, error) { return v == nil, nil },
		"none":     func(v any, a []any) (bool, error) { return v == nil, nil },
		"even":     func(v any, a []any) (bool, error) { i, ok := toInt(v); return ok && i%2 == 0, nil },
		"odd":      func(v any, a []any) (bool, error) { i, ok := toInt(v); return ok && i%2 != 0, nil },
		"iterable": func(v any, a []any) (bool, error) { _, ok := iterateSeq(v); return ok, nil },
	}
}

func defaultFunctions() map[string]FunctionFunc {
	return map[string]FunctionFunc{
		"range":     funcRange,
		"date":      funcDate,
		"attribute": funcAttribute,
	}
}

func filterTrim(v any, a []any) (any, error) {
	s := toDisplayString(v)
	if len(a) > 0 {
		return strings.Trim(s, toDisplayString(a[0])), nil
	}
	return strings.TrimSpace(s), nil
}

func filterCapitalize(v any, a []any) (any, error) {
	s := toDisplayString(v)
	if s == "" {
		return s, nil
	}
	r := []rune(s)
	return strings.ToUpper(string(r[0])) + string(r[1:]), nil
}

func filterLength(v any, a []any) (any, error) {
	if v == nil {
		return int64(0), nil
	}
	if s, ok := v.(string); ok {
		return int64(utf8.RuneCountInString(s)), nil
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Slice, reflect.Array, reflect.Map:
		return int64(rv.Len()), nil
	}
	return int64(0), nil
}

func filterJoin(v any, a []any) (any, error) {
	sep := ""
	if len(a) > 0 {
		sep = toDisplayString(a[0])
	}
	items, ok := iterateSeq(v)
	if !ok {
		return toDisplayString(v), nil
	}
	parts := make([]string, len(items))
	for i, it := range items {
		parts[i] = toDisplayString(it.Val)
	}
	return strings.Join(parts, sep), nil
}

func filterDefault(v any, a []any) (any, error) {
	if isEmptyValue(v) && len(a) > 0 {
		return a[0], nil
	}
	return v, nil
}

func filterFirst(v any, a []any) (any, error) {
	if s, ok := v.(string); ok {
		r := []rune(s)
		if len(r) == 0 {
			return "", nil
		}
		return string(r[0]), nil
	}
	items, ok := iterateSeq(v)
	if !ok || len(items) == 0 {
		return nil, nil
	}
	return items[0].Val, nil
}

func filterLast(v any, a []any) (any, error) {
	if s, ok := v.(string); ok {
		r := []rune(s)
		if len(r) == 0 {
			return "", nil
		}
		return string(r[len(r)-1]), nil
	}
	items, ok := iterateSeq(v)
	if !ok || len(items) == 0 {
		return nil, nil
	}
	return items[len(items)-1].Val, nil
}

func filterSlice(v any, a []any) (any, error) {
	if len(a) == 0 {
		return v, nil
	}
	start, _ := toInt(a[0])
	if s, ok := v.(string); ok {
		r := []rune(s)
		end := len(r)
		if len(a) > 1 {
			n, _ := toInt(a[1])
			end = start + n
		}
		start, end = clampRange(start, end, len(r))
		return string(r[start:end]), nil
	}
	items, ok := iterateSeq(v)
	if !ok {
		return v, nil
	}
	end := len(items)
	if len(a) > 1 {
		n, _ := toInt(a[1])
		end = start + n
	}
	start, end = clampRange(start, end, len(items))
	out := make([]any, 0, end-start)
	for _, it := range items[start:end] {
		out = append(out, it.Val)
	}
	return out, nil
}

func clampRange(start, end, length int) (int, int) {
	if start < 0 {
		start = 0
	}
	if start > length {
		start = length
	}
	if end < start {
		end = start
	}
	if end > length {
		end = length
	}
	return start, end
}

func filterDate(v any, a []any) (any, error) {
	format := "Y-m-d"
	if len(a) > 0 {
		format = toDisplayString(a[0])
	}
	t, ok := toTime(v)
	if !ok {
		return "", fmt.Errorf("date filter: cannot interpret %T as a date", v)
	}
	return phpDateFormat(t, format), nil
}

// phpDateFormat renders t using PHP/Twig date() format tokens (e.g.
// "Y-m-d", "H:i:s", "d/m/Y") rather than Go's reference-time layout. This
// is the format dialect real Tebex themes are written against — Tebex's
// own docs give `{{ now|date('Y-m-d') }}` as the canonical example — so
// it's the only dialect the date filter and date() function accept. A
// backslash escapes the following character so it's emitted literally
// instead of being interpreted as a token, matching PHP's own date()
// escaping rule.
func phpDateFormat(t time.Time, format string) string {
	runes := []rune(format)
	var sb strings.Builder
	for i := 0; i < len(runes); i++ {
		c := runes[i]
		if c == '\\' && i+1 < len(runes) {
			sb.WriteRune(runes[i+1])
			i++
			continue
		}
		sb.WriteString(phpDateToken(t, c))
	}
	return sb.String()
}

// phpDateToken renders a single PHP date() format character. Unrecognized
// characters (including plain separators like "-" and "/") pass through
// literally, matching PHP's own behavior.
func phpDateToken(t time.Time, c rune) string {
	switch c {
	// Day
	case 'd':
		return fmt.Sprintf("%02d", t.Day())
	case 'j':
		return strconv.Itoa(t.Day())
	case 'D':
		return t.Format("Mon")
	case 'l':
		return t.Format("Monday")
	case 'N':
		wd := int(t.Weekday())
		if wd == 0 {
			wd = 7
		}
		return strconv.Itoa(wd)
	case 'w':
		return strconv.Itoa(int(t.Weekday()))
	case 'S':
		return ordinalSuffix(t.Day())
	case 'z':
		return strconv.Itoa(t.YearDay() - 1)

	// Week
	case 'W':
		_, wk := t.ISOWeek()
		return fmt.Sprintf("%02d", wk)

	// Month
	case 'F':
		return t.Format("January")
	case 'M':
		return t.Format("Jan")
	case 'm':
		return fmt.Sprintf("%02d", int(t.Month()))
	case 'n':
		return strconv.Itoa(int(t.Month()))
	case 't':
		return strconv.Itoa(daysInMonth(t))

	// Year
	case 'Y':
		return strconv.Itoa(t.Year())
	case 'y':
		return fmt.Sprintf("%02d", t.Year()%100)
	case 'L':
		if isLeapYear(t.Year()) {
			return "1"
		}
		return "0"

	// Time
	case 'a':
		return t.Format("pm")
	case 'A':
		return t.Format("PM")
	case 'g':
		h := t.Hour() % 12
		if h == 0 {
			h = 12
		}
		return strconv.Itoa(h)
	case 'G':
		return strconv.Itoa(t.Hour())
	case 'h':
		h := t.Hour() % 12
		if h == 0 {
			h = 12
		}
		return fmt.Sprintf("%02d", h)
	case 'H':
		return fmt.Sprintf("%02d", t.Hour())
	case 'i':
		return fmt.Sprintf("%02d", t.Minute())
	case 's':
		return fmt.Sprintf("%02d", t.Second())
	case 'u':
		return fmt.Sprintf("%06d", t.Nanosecond()/1000)
	case 'v':
		return fmt.Sprintf("%03d", t.Nanosecond()/1e6)

	// Timezone
	case 'e', 'T':
		name, _ := t.Zone()
		return name
	case 'O':
		return t.Format("-0700")
	case 'P':
		return t.Format("-07:00")
	case 'Z':
		_, offset := t.Zone()
		return strconv.Itoa(offset)

	// Full date/time
	case 'c':
		return t.Format("2006-01-02T15:04:05-07:00")
	case 'r':
		return t.Format("Mon, 02 Jan 2006 15:04:05 -0700")
	case 'U':
		return strconv.FormatInt(t.Unix(), 10)

	default:
		return string(c)
	}
}

func ordinalSuffix(day int) string {
	if day%100 >= 11 && day%100 <= 13 {
		return "th"
	}
	switch day % 10 {
	case 1:
		return "st"
	case 2:
		return "nd"
	case 3:
		return "rd"
	default:
		return "th"
	}
}

func daysInMonth(t time.Time) int {
	firstOfNextMonth := time.Date(t.Year(), t.Month()+1, 1, 0, 0, 0, 0, t.Location())
	return firstOfNextMonth.Add(-24 * time.Hour).Day()
}

func isLeapYear(y int) bool {
	return y%4 == 0 && (y%100 != 0 || y%400 == 0)
}

func toTime(v any) (time.Time, bool) {
	switch t := v.(type) {
	case time.Time:
		return t, true
	case string:
		for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05", "2006-01-02 15:04:05", "2006-01-02"} {
			if parsed, err := time.Parse(layout, t); err == nil {
				return parsed, true
			}
		}
	case int64:
		return time.Unix(t, 0), true
	case int:
		return time.Unix(int64(t), 0), true
	}
	return time.Time{}, false
}

func filterKeys(v any, a []any) (any, error) {
	items, ok := iterateSeq(v)
	if !ok {
		return []any{}, nil
	}
	out := make([]any, len(items))
	for i, it := range items {
		out[i] = it.Key
	}
	return out, nil
}

func filterMerge(v any, a []any) (any, error) {
	if len(a) == 0 {
		return v, nil
	}
	if m1, ok := v.(map[string]any); ok {
		if m2, ok := a[0].(map[string]any); ok {
			out := map[string]any{}
			for k, val := range m1 {
				out[k] = val
			}
			for k, val := range m2 {
				out[k] = val
			}
			return out, nil
		}
	}
	items1, ok1 := iterateSeq(v)
	items2, ok2 := iterateSeq(a[0])
	if ok1 && ok2 {
		out := make([]any, 0, len(items1)+len(items2))
		for _, it := range items1 {
			out = append(out, it.Val)
		}
		for _, it := range items2 {
			out = append(out, it.Val)
		}
		return out, nil
	}
	return v, nil
}

func filterSplit(v any, a []any) (any, error) {
	if len(a) == 0 {
		return []any{toDisplayString(v)}, nil
	}
	parts := strings.Split(toDisplayString(v), toDisplayString(a[0]))
	out := make([]any, len(parts))
	for i, p := range parts {
		out[i] = p
	}
	return out, nil
}

// filterReplace implements Twig's replace filter: {{ s|replace({'%a%':
// x, '%b%': y}) }}. Twig documents this filter as PHP's strtr() applied
// to a hash of pairs — a single simultaneous, non-cascading pass that
// tries the longest key first at each position, not one ReplaceAll per
// pair. That distinction is observable whenever keys overlap as
// substrings of each other (e.g. "a" and "aa"), and matters here for a
// second reason beyond matching PHP: Go randomizes map iteration order,
// so applying replacements one at a time in map order would make a
// theme's build output nondeterministic between runs whenever its
// replace() keys overlap.
func filterReplace(v any, a []any) (any, error) {
	s := toDisplayString(v)
	if len(a) == 0 {
		return s, nil
	}
	if m, ok := a[0].(map[string]any); ok {
		return strtr(s, m), nil
	}
	return s, nil
}

// strtr replaces every occurrence of each key in pairs with its value in
// a single left-to-right pass over s, trying the longest remaining key
// first at each position — PHP strtr()'s documented algorithm. Once a
// match consumes part of s, that part isn't reconsidered, so replacements
// never cascade into each other, and the result never depends on Go's
// randomized map iteration order.
func strtr(s string, pairs map[string]any) string {
	if len(pairs) == 0 {
		return s
	}
	keys := make([]string, 0, len(pairs))
	for k := range pairs {
		if k != "" {
			keys = append(keys, k)
		}
	}
	sort.Slice(keys, func(i, j int) bool {
		if len(keys[i]) != len(keys[j]) {
			return len(keys[i]) > len(keys[j])
		}
		return keys[i] < keys[j] // deterministic tie-break for equal-length keys
	})

	var sb strings.Builder
	for i := 0; i < len(s); {
		matched := false
		for _, k := range keys {
			if strings.HasPrefix(s[i:], k) {
				sb.WriteString(toDisplayString(pairs[k]))
				i += len(k)
				matched = true
				break
			}
		}
		if !matched {
			r, size := utf8.DecodeRuneInString(s[i:])
			sb.WriteRune(r)
			i += size
		}
	}
	return sb.String()
}

func filterSort(v any, a []any) (any, error) {
	items, ok := iterateSeq(v)
	if !ok {
		return v, nil
	}
	out := make([]any, len(items))
	for i, it := range items {
		out[i] = it.Val
	}
	sort.SliceStable(out, func(i, j int) bool {
		af, _, _, aok := asNumber(out[i])
		bf, _, _, bok := asNumber(out[j])
		if aok && bok {
			return af < bf
		}
		return toDisplayString(out[i]) < toDisplayString(out[j])
	})
	return out, nil
}

func filterReverse(v any, a []any) (any, error) {
	items, ok := iterateSeq(v)
	if !ok {
		return v, nil
	}
	out := make([]any, len(items))
	for i, it := range items {
		out[len(items)-1-i] = it.Val
	}
	return out, nil
}

func filterAbs(v any, a []any) (any, error) {
	f, isInt, i, ok := asNumber(v)
	if !ok {
		return nil, fmt.Errorf("abs filter: %T is not numeric", v)
	}
	if isInt {
		if i < 0 {
			i = -i
		}
		return i, nil
	}
	return math.Abs(f), nil
}

func filterRound(v any, a []any) (any, error) {
	f, _, _, ok := asNumber(v)
	if !ok {
		return nil, fmt.Errorf("round filter: %T is not numeric", v)
	}
	precision := 0
	if len(a) > 0 {
		precision, _ = toInt(a[0])
	}
	mult := math.Pow(10, float64(precision))
	return math.Round(f*mult) / mult, nil
}

// filterNumberFormat implements Twig's number_format(decimals,
// decimal_point, thousand_sep), a wrapper around PHP's number_format with
// 0, "." and "," as defaults; a null argument means its default too. Like
// Twig, it reads null as 0. Text that isn't a number is an error, as in the
// other numeric filters, where PHP would silently print 0.
func filterNumberFormat(v any, a []any) (any, error) {
	f, _, _, ok := asNumber(v)
	if v != nil && !ok || math.IsNaN(f) || math.IsInf(f, 0) {
		return nil, fmt.Errorf("number_format filter: %#v is not a number", v)
	}
	decimals, point, sep := 0, ".", ","
	if len(a) > 0 && a[0] != nil {
		if decimals, ok = toInt(a[0]); !ok {
			return nil, fmt.Errorf("number_format filter: expected a number of decimals, got %T", a[0])
		}
	}
	if len(a) > 1 && a[1] != nil {
		point = toDisplayString(a[1])
	}
	if len(a) > 2 && a[2] != nil {
		sep = toDisplayString(a[2])
	}

	digits, negative := roundDecimal(f, decimals)
	whole, frac := digits, ""
	if decimals > 0 {
		whole, frac = digits[:len(digits)-decimals], point+digits[len(digits)-decimals:]
	}
	var sb strings.Builder
	if negative {
		sb.WriteByte('-')
	}
	for i, d := range whole {
		if i > 0 && (len(whole)-i)%3 == 0 {
			sb.WriteString(sep)
		}
		sb.WriteRune(d)
	}
	return sb.String() + frac, nil
}

// roundDecimal rounds a finite f to places decimals and returns the result's
// digits without a decimal point, with at least one digit before it. Halves
// round away from zero, judged on f's shortest decimal form as PHP does:
// 1.005 becomes 1.01, although its binary value is just below that half.
// Negative places round to tens, hundreds, and so on. negative is false
// for a result of zero.
func roundDecimal(f float64, places int) (digits string, negative bool) {
	r, _ := new(big.Rat).SetString(strconv.FormatFloat(math.Abs(f), 'f', -1, 64))
	shift := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(max(places, -places))), nil)
	if places >= 0 {
		r.Mul(r, new(big.Rat).SetInt(shift))
	} else {
		r.Quo(r, new(big.Rat).SetInt(shift))
	}
	r.Add(r, big.NewRat(1, 2))
	n := new(big.Int).Quo(r.Num(), r.Denom())
	if places < 0 {
		n.Mul(n, shift)
	}
	digits = n.String()
	if pad := places + 1 - len(digits); pad > 0 {
		digits = strings.Repeat("0", pad) + digits
	}
	return digits, f < 0 && n.Sign() != 0
}

// nl2brReplacer inserts a break before each newline, in every form PHP's
// nl2br recognizes; the two-character forms come first so they get one.
var nl2brReplacer = strings.NewReplacer(
	"\r\n", "<br />\r\n",
	"\n\r", "<br />\n\r",
	"\n", "<br />\n",
	"\r", "<br />\r",
)

// filterNl2br implements Twig's nl2br. The breaks have to reach the page as
// markup, so the result is safe, which is only true because the input is
// escaped first (unless it's already safe, or the engine doesn't autoescape).
func filterNl2br(autoescape bool) FilterFunc {
	return func(v any, a []any) (any, error) {
		s := toDisplayString(v)
		if _, safe := v.(safeHTML); !safe && autoescape {
			s = html.EscapeString(s)
		}
		return safeHTML(nl2brReplacer.Replace(s)), nil
	}
}

func isEmptyValue(v any) bool {
	if v == nil {
		return true
	}
	switch t := unwrapSafe(v).(type) {
	case string:
		return t == ""
	case bool:
		return !t
	case int:
		return t == 0
	case int64:
		return t == 0
	case float64:
		return t == 0
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Slice, reflect.Array, reflect.Map:
		return rv.Len() == 0
	}
	return false
}

func funcRange(args []any) (any, error) {
	if len(args) < 2 {
		return nil, fmt.Errorf("range() expects at least 2 arguments")
	}
	lo, ok1 := toInt(args[0])
	hi, ok2 := toInt(args[1])
	if !ok1 || !ok2 {
		return nil, fmt.Errorf("range() bounds must be numeric")
	}
	step := 1
	if len(args) > 2 {
		if s, ok := toInt(args[2]); ok && s != 0 {
			step = s
			if step < 0 {
				step = -step
			}
		}
	}
	var out []any
	if lo <= hi {
		for i := lo; i <= hi; i += step {
			out = append(out, int64(i))
		}
	} else {
		for i := lo; i >= hi; i -= step {
			out = append(out, int64(i))
		}
	}
	return out, nil
}

func funcDate(args []any) (any, error) {
	if len(args) == 0 {
		return time.Now(), nil
	}
	t, ok := toTime(args[0])
	if !ok {
		return nil, fmt.Errorf("date(): cannot interpret %T as a date", args[0])
	}
	return t, nil
}
