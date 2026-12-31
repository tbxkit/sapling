package tebextheme

import (
	"cmp"
	"fmt"
	"maps"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/tbxkit/sapling"
)

// MoneyFilter implements the `money` filter Tebex's own docs document:
// {{ 1|money }} -> "1.00". It accepts any of the engine's numeric value
// types (float64, int, int64) and a string holding just a number ("9.99",
// the engine's numeric strings), formatting to 2 decimal places — plain
// formatting only, no currency symbol and no live conversion, since
// Tebex itself owns that logic.
//
// nil (a price the page's data doesn't have) renders as an empty string.
// Tebex doesn't document what it does here; this is a deliberate choice
// not to show a price, such as 0.00, that nobody set. Any other
// non-numeric value is an error.
func MoneyFilter(v any, _ []any) (any, error) {
	switch t := v.(type) {
	case nil:
		return "", nil
	case float64:
		return strconv.FormatFloat(t, 'f', 2, 64), nil
	case int64:
		return strconv.FormatFloat(float64(t), 'f', 2, 64), nil
	case int:
		return strconv.FormatFloat(float64(t), 'f', 2, 64), nil
	case string:
		if s := strings.TrimSpace(t); numericString.MatchString(s) {
			if f, err := strconv.ParseFloat(s, 64); err == nil {
				return strconv.FormatFloat(f, 'f', 2, 64), nil
			}
		}
		return nil, fmt.Errorf("money filter: %q is not a numeric amount", t)
	default:
		return nil, fmt.Errorf("money filter: %T is not a numeric amount", v)
	}
}

// numericString is what PHP accepts as a numeric string. It is stricter
// than strconv.ParseFloat, which also takes "inf", "nan" and hexadecimal.
var numericString = regexp.MustCompile(`^[+-]?(\d+(\.\d*)?|\.\d+)([eE][+-]?\d+)?$`)

// AssetFunc returns the asset() function Tebex's own docs document:
// "Returns the full url path of an asset from within your template",
// e.g. {{ asset('style.css') }}. It's a plain URL join against baseURL —
// where a theme's built assets actually live is entirely up to the
// caller, this package has no opinion on hosting. A nil name renders as an
// empty string for the same reason as in MoneyFilter: the bare base URL
// isn't an asset.
func AssetFunc(baseURL string) sapling.FunctionFunc {
	return func(args []any) (any, error) {
		if len(args) == 0 {
			return nil, fmt.Errorf("asset(): expects 1 argument, got 0")
		}
		if args[0] == nil {
			return "", nil
		}
		name, ok := args[0].(string)
		if !ok {
			return nil, fmt.Errorf("asset(): expected a string, got %T", args[0])
		}
		return strings.TrimSuffix(baseURL, "/") + path.Join("/", name), nil
	}
}

// ConfigFunc returns the config() function Tebex's own docs document: "A
// config() function for dynamically accessing config options from within
// your template", e.g. {{ config("header-colour") }}. params is a plain
// key -> value lookup the caller supplies (e.g. a theme's own
// ssg.Config.Params) — this package doesn't parse or validate a
// schema.json to produce it.
func ConfigFunc(params map[string]any) sapling.FunctionFunc {
	return func(args []any) (any, error) {
		if len(args) == 0 {
			return nil, fmt.Errorf("config(): expects 1 argument, got 0")
		}
		key, ok := args[0].(string)
		if !ok {
			return nil, fmt.Errorf("config(): expected a string, got %T", args[0])
		}
		return params[key], nil
	}
}

// TranslateFunc returns the __() function Tebex's own docs document:
// "Returns the equivalent translation from within your translations
// settings", e.g. {{ __('Redeem coupons / gift cards') }}. dict is a
// plain key -> translated-string lookup the caller supplies; a key with
// no entry falls back to itself, so an untranslated template still
// renders sensibly instead of erroring. A nil key renders as an empty
// string for the same reason as in MoneyFilter; any other non-string is an
// error. An optional second argument fills in placeholders, as real themes
// do: {{ __("Hi :name", {"name": basket.username}) }}.
func TranslateFunc(dict map[string]string) sapling.FunctionFunc {
	return func(args []any) (any, error) {
		if len(args) == 0 {
			return nil, fmt.Errorf("__(): expects 1 argument, got 0")
		}
		if args[0] == nil {
			return "", nil
		}
		key, ok := args[0].(string)
		if !ok {
			return nil, fmt.Errorf("__(): expected a string, got %T", args[0])
		}
		if v, ok := dict[key]; ok {
			key = v
		}
		var params map[string]any
		if len(args) > 1 {
			params, _ = args[1].(map[string]any)
		}
		return fillPlaceholders(key, params), nil
	}
}

// fillPlaceholders replaces each ":name" in s with its value in params, and
// nil with nothing. Longer names go first, so ":count" doesn't match inside
// ":countdown". Replaced text isn't searched again.
func fillPlaceholders(s string, params map[string]any) string {
	names := slices.Collect(maps.Keys(params))
	slices.SortFunc(names, func(a, b string) int {
		return cmp.Or(cmp.Compare(len(b), len(a)), cmp.Compare(a, b))
	})
	var pairs []string
	for _, name := range names {
		value := ""
		if params[name] != nil {
			value = fmt.Sprint(params[name])
		}
		pairs = append(pairs, ":"+name, value)
	}
	return strings.NewReplacer(pairs...).Replace(s)
}

// PluralFunc returns the _p() function Tebex's own docs document:
// "Returns the plural translation from within your translation
// settings", e.g. {{ _p(":count items", count) }}. Real per-language
// plural word forms (e.g. "item" vs "items", or languages with more than
// two forms) are Tebex's own translation data, which this package
// doesn't have — PluralFunc only does the one part it can do generically:
// substituting ":count" in the given string with the count, and the
// placeholders of an optional third argument as in TranslateFunc. A caller
// that needs real plural word forms should register its own function
// instead of this one. A nil string renders as an empty string, and a nil
// count as nothing in place of ":count", for the same reason as in
// MoneyFilter.
func PluralFunc() sapling.FunctionFunc {
	return func(args []any) (any, error) {
		if len(args) < 2 {
			return nil, fmt.Errorf("_p(): expects 2 arguments, got %d", len(args))
		}
		if args[0] == nil {
			return "", nil
		}
		s, ok := args[0].(string)
		if !ok {
			return nil, fmt.Errorf("_p(): expected a string as the first argument, got %T", args[0])
		}
		params := map[string]any{"count": args[1]}
		if len(args) > 2 {
			extra, _ := args[2].(map[string]any)
			maps.Copy(params, extra)
		}
		return fillPlaceholders(s, params), nil
	}
}

// unsupportedFunc is a function Tebex's docs list without saying enough to
// implement it: path() ("Returns the full url path of the current page")
// and query() ("Returns a GET parameter from the current url") document no
// arguments, result format, or behavior for a missing value, and a static
// build has no current request to take them from. Failing with the reason
// beats guessing; a caller that knows better can register its own.
func unsupportedFunc(name string) sapling.FunctionFunc {
	return func([]any) (any, error) {
		return nil, fmt.Errorf("%s(): not supported: it depends on the visitor's request, which a static build doesn't have", name)
	}
}

// Options configures Register.
type Options struct {
	// AssetBaseURL is passed to AssetFunc for the asset() function. If
	// empty, asset() joins directly against "/".
	AssetBaseURL string
	// Config backs the config() function; see ConfigFunc.
	Config map[string]any
	// Translations backs the __() function; see TranslateFunc.
	Translations map[string]string
}

// Register wires every function/filter this package provides into eng in
// one call: money, asset(), config(), __(), _p(), plus path() and query()
// as functions that only report they aren't supported. It's a convenience
// only — each piece (MoneyFilter, AssetFunc, ConfigFunc, TranslateFunc,
// PluralFunc) can be registered individually instead via eng.AddFilter/
// AddFunction if a caller only wants some of them.
func Register(eng *sapling.Sapling, opts Options) {
	eng.AddFilter("money", MoneyFilter)
	eng.AddFunction("asset", AssetFunc(opts.AssetBaseURL))
	eng.AddFunction("config", ConfigFunc(opts.Config))
	eng.AddFunction("__", TranslateFunc(opts.Translations))
	eng.AddFunction("_p", PluralFunc())
	eng.AddFunction("path", unsupportedFunc("path"))
	eng.AddFunction("query", unsupportedFunc("query"))
}
