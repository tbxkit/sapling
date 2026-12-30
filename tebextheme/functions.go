package tebextheme

import (
	"fmt"
	"path"
	"strconv"
	"strings"

	"github.com/tbxkit/sapling"
)

// MoneyFilter implements the `money` filter Tebex's own docs document:
// {{ 1|money }} -> "1.00". It accepts any of the engine's numeric value
// types (float64, int, int64), formatting to 2 decimal places — plain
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
	default:
		return nil, fmt.Errorf("money filter: %T is not a numeric amount", v)
	}
}

// AssetFunc returns the asset() function Tebex's own docs document:
// "Returns the full url path of an asset from within your template",
// e.g. {{ asset('style.css') }}. It's a plain URL join against baseURL —
// where a theme's built assets actually live is entirely up to the
// caller, this package has no opinion on hosting.
func AssetFunc(baseURL string) sapling.FunctionFunc {
	return func(args []any) (any, error) {
		if len(args) == 0 {
			return nil, fmt.Errorf("asset(): expects 1 argument, got 0")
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
// error.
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
			return v, nil
		}
		return key, nil
	}
}

// PluralFunc returns the _p() function Tebex's own docs document:
// "Returns the plural translation from within your translation
// settings", e.g. {{ _p(":count items", count) }}. Real per-language
// plural word forms (e.g. "item" vs "items", or languages with more than
// two forms) are Tebex's own translation data, which this package
// doesn't have — PluralFunc only does the one part it can do generically:
// substituting ":count" in the given string with the count. A caller
// that needs real plural word forms should register its own function
// instead of this one.
func PluralFunc() sapling.FunctionFunc {
	return func(args []any) (any, error) {
		if len(args) < 2 {
			return nil, fmt.Errorf("_p(): expects 2 arguments, got %d", len(args))
		}
		s, ok := args[0].(string)
		if !ok {
			return nil, fmt.Errorf("_p(): expected a string as the first argument, got %T", args[0])
		}
		return strings.ReplaceAll(s, ":count", fmt.Sprint(args[1])), nil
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
// one call: money, asset(), config(), __(), _p(). It's a convenience
// only — each piece (MoneyFilter, AssetFunc, ConfigFunc, TranslateFunc,
// PluralFunc) can be registered individually instead via eng.AddFilter/
// AddFunction if a caller only wants some of them.
func Register(eng *sapling.Sapling, opts Options) {
	eng.AddFilter("money", MoneyFilter)
	eng.AddFunction("asset", AssetFunc(opts.AssetBaseURL))
	eng.AddFunction("config", ConfigFunc(opts.Config))
	eng.AddFunction("__", TranslateFunc(opts.Translations))
	eng.AddFunction("_p", PluralFunc())
}
