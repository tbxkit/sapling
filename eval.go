package sapling

import (
	"fmt"
	"math"
	"reflect"
	"sort"
	"strconv"
	"strings"
)

// eval evaluates an expression against the current scope/block frame.
func (st *execState) eval(e Expr) (any, error) {
	switch t := e.(type) {
	case *literalExpr:
		return t.Value, nil
	case *nameExpr:
		v, _ := st.scope.get(t.Name)
		return v, nil
	case *getAttrExpr:
		return st.evalGetAttr(t)
	case *arrayExpr:
		items := make([]any, len(t.Items))
		for i, it := range t.Items {
			v, err := st.eval(it)
			if err != nil {
				return nil, err
			}
			items[i] = v
		}
		return items, nil
	case *hashExpr:
		m := map[string]any{}
		for i, k := range t.Keys {
			kv, err := st.eval(k)
			if err != nil {
				return nil, err
			}
			key, ok := kv.(string)
			if !ok {
				key = toDisplayString(kv)
			}
			v, err := st.eval(t.Values[i])
			if err != nil {
				return nil, err
			}
			m[key] = v
		}
		return m, nil
	case *binaryExpr:
		return st.evalBinary(t)
	case *unaryExpr:
		return st.evalUnary(t)
	case *conditionalExpr:
		cond, err := st.eval(t.Cond)
		if err != nil {
			return nil, err
		}
		if isTruthy(cond) {
			if t.Yes != nil {
				return st.eval(t.Yes)
			}
			return cond, nil
		}
		return st.eval(t.No)
	case *filterExpr:
		return st.evalFilter(t)
	case *testExpr:
		return st.evalTest(t)
	case *funcCallExpr:
		return st.evalFuncCall(t)
	case *parentCallExpr:
		return st.evalParentCall()
	default:
		return nil, &TemplateError{Line: e.exprLine(), Msg: fmt.Sprintf("unsupported expression %T", e)}
	}
}

func (st *execState) evalGetAttr(t *getAttrExpr) (any, error) {
	obj, err := st.eval(t.Node)
	if err != nil {
		return nil, err
	}
	if t.IsCall {
		name := ""
		if lit, ok := t.Attr.(*literalExpr); ok {
			name, _ = lit.Value.(string)
		}
		args := make([]any, len(t.Args))
		for i, a := range t.Args {
			v, err := st.eval(a)
			if err != nil {
				return nil, err
			}
			args[i] = v
		}
		var named map[string]any
		if t.NamedArgs != nil {
			named = map[string]any{}
			for k, ex := range t.NamedArgs {
				v, err := st.eval(ex)
				if err != nil {
					return nil, err
				}
				named[k] = v
			}
		}
		return callAttr(obj, name, args, named, t.Line)
	}
	attr, err := st.eval(t.Attr)
	if err != nil {
		return nil, err
	}
	v, _ := resolveAttr(obj, unwrapSafe(attr))
	return v, nil
}

// callAttr performs obj.name(args): a macro call if obj is an imported
// macro namespace, a method call otherwise.
func callAttr(obj any, name string, args []any, named map[string]any, line int) (any, error) {
	if ns, ok := obj.(macroNamespace); ok {
		mv, ok := ns[name]
		if !ok {
			return nil, &TemplateError{Line: line, Msg: fmt.Sprintf("macro %q not found", name)}
		}
		return mv.call(args, named)
	}
	if _, ok := obj.(AttrGetter); ok {
		// A type that opts into controlling its own attribute
		// exposure can't be reached around via reflection: it
		// exposes attributes, not arbitrary callable methods.
		return nil, &TemplateError{Line: line, Msg: fmt.Sprintf("cannot call method %q: %T only exposes attributes, not methods", name, obj)}
	}
	return callMethod(obj, name, args, line)
}

// funcAttribute implements Twig's attribute(object, name, arguments): the
// same lookup as `.`/`[]`, for a name only known at render time. A missing
// attribute is null, as it is there. Only when name isn't an attribute and
// arguments isn't empty does it become a method call, going through
// callAttr so an AttrGetter's own rules can't be bypassed. A macro
// namespace holds nothing but callables, so it is always called.
func funcAttribute(args []any) (any, error) {
	if len(args) < 2 || len(args) > 3 {
		return nil, fmt.Errorf("attribute(): expects 2 or 3 arguments, got %d", len(args))
	}
	obj, attr := args[0], args[1]
	var callArgs []any
	if len(args) == 3 && args[2] != nil {
		list, ok := args[2].([]any)
		if !ok {
			return nil, fmt.Errorf("attribute(): expected a list of arguments, got %T", args[2])
		}
		callArgs = list
	}
	if _, ok := obj.(macroNamespace); !ok {
		if v, ok := resolveAttr(obj, attr); ok || len(callArgs) == 0 {
			return v, nil
		}
	}
	name, _ := attr.(string)
	return callAttr(obj, name, callArgs, nil, 0)
}

func (st *execState) evalParentCall() (any, error) {
	if st.frame == nil {
		return nil, &TemplateError{Msg: "parent() called outside of a block"}
	}
	idx := st.frame.index + 1
	if idx >= len(st.frame.defs) {
		return nil, &TemplateError{Msg: fmt.Sprintf("block %q has no parent definition", st.frame.name)}
	}
	next := st.frame.defs[idx]
	var buf strings.Builder
	childScope := next.level.blockScope(st.scope)
	newFrame := &blockFrame{name: st.frame.name, index: idx, defs: st.frame.defs}
	childSt := st.withOut(&buf).withScope(childScope).withFrame(newFrame)
	if err := childSt.execNodes(next.node.Body); err != nil {
		return nil, err
	}
	// The parent block's own {{ }} expressions already went through this
	// same autoescaping pass, so this must not be escaped a second time
	// when the call site prints it (see execState.display).
	return safeHTML(buf.String()), nil
}

func (st *execState) evalFuncCall(t *funcCallExpr) (any, error) {
	if v, ok := st.scope.get(t.Name); ok {
		if mv, ok := v.(*macroValue); ok {
			args := make([]any, len(t.Args))
			for i, a := range t.Args {
				av, err := st.eval(a)
				if err != nil {
					return nil, err
				}
				args[i] = av
			}
			return mv.call(args, nil)
		}
	}
	fn, ok := st.eng.functions[t.Name]
	if !ok {
		return nil, &TemplateError{Line: t.Line, Msg: fmt.Sprintf("unknown function %q", t.Name)}
	}
	args := make([]any, len(t.Args))
	for i, a := range t.Args {
		av, err := st.eval(a)
		if err != nil {
			return nil, err
		}
		args[i] = unwrapSafe(av)
	}
	return fn(args)
}

func (st *execState) evalFilter(t *filterExpr) (any, error) {
	v, err := st.eval(t.Node)
	if err != nil {
		return nil, err
	}
	args := make([]any, len(t.Args))
	for i, a := range t.Args {
		av, err := st.eval(a)
		if err != nil {
			return nil, err
		}
		args[i] = av
	}
	fn, ok := st.eng.filters[t.Name]
	if !ok {
		return nil, &TemplateError{Line: t.Line, Msg: fmt.Sprintf("unknown filter %q", t.Name)}
	}
	if !keepsSafe[t.Name] {
		v = unwrapSafe(v)
		for i := range args {
			args[i] = unwrapSafe(args[i])
		}
	}
	return fn(v, args)
}

func (st *execState) evalTest(t *testExpr) (any, error) {
	v, err := st.eval(t.Node)
	if err != nil {
		return nil, err
	}
	args := make([]any, len(t.Args))
	for i, a := range t.Args {
		av, err := st.eval(a)
		if err != nil {
			return nil, err
		}
		args[i] = unwrapSafe(av)
	}
	fn, ok := st.eng.tests[t.Name]
	if !ok {
		return nil, &TemplateError{Line: t.Line, Msg: fmt.Sprintf("unknown test %q", t.Name)}
	}
	result, err := fn(unwrapSafe(v), args)
	if err != nil {
		return nil, err
	}
	if t.Negated {
		return !result, nil
	}
	return result, nil
}

func (st *execState) evalUnary(t *unaryExpr) (any, error) {
	v, err := st.eval(t.Expr)
	if err != nil {
		return nil, err
	}
	switch t.Op {
	case "not":
		return !isTruthy(v), nil
	case "-":
		f, isInt, i, ok := asNumber(v)
		if !ok {
			return nil, &TemplateError{Line: t.Line, Msg: "cannot negate a non-numeric value"}
		}
		if isInt {
			return -i, nil
		}
		return -f, nil
	case "+":
		return v, nil
	}
	return nil, &TemplateError{Line: t.Line, Msg: fmt.Sprintf("unknown unary operator %q", t.Op)}
}

func (st *execState) evalBinary(t *binaryExpr) (any, error) {
	switch t.Op {
	case "and":
		l, err := st.eval(t.Left)
		if err != nil {
			return nil, err
		}
		if !isTruthy(l) {
			return false, nil
		}
		r, err := st.eval(t.Right)
		if err != nil {
			return nil, err
		}
		return isTruthy(r), nil
	case "or":
		l, err := st.eval(t.Left)
		if err != nil {
			return nil, err
		}
		if isTruthy(l) {
			return true, nil
		}
		r, err := st.eval(t.Right)
		if err != nil {
			return nil, err
		}
		return isTruthy(r), nil
	}

	left, err := st.eval(t.Left)
	if err != nil {
		return nil, err
	}
	if t.Op == "??" {
		if left != nil {
			return left, nil
		}
		return st.eval(t.Right)
	}
	right, err := st.eval(t.Right)
	if err != nil {
		return nil, err
	}
	left, right = unwrapSafe(left), unwrapSafe(right)
	switch t.Op {
	case "+":
		return numOp(left, right, '+', t.Line)
	case "-":
		return numOp(left, right, '-', t.Line)
	case "*":
		return numOp(left, right, '*', t.Line)
	case "/":
		return divOp(left, right, false, t.Line)
	case "//":
		return divOp(left, right, true, t.Line)
	case "%":
		return modOp(left, right, t.Line)
	case "**":
		return powOp(left, right, t.Line)
	case "~":
		return toDisplayString(left) + toDisplayString(right), nil
	case "..":
		return rangeOp(left, right, t.Line)
	case "==":
		return deepEqual(left, right), nil
	case "!=":
		return !deepEqual(left, right), nil
	case "<", "<=", ">", ">=":
		return compareOp(t.Op, left, right, t.Line)
	case "in":
		return inOp(left, right), nil
	case "not in":
		return !inOp(left, right), nil
	}
	return nil, &TemplateError{Line: t.Line, Msg: fmt.Sprintf("unknown operator %q", t.Op)}
}

// --- macros ---

type macroNamespace map[string]*macroValue

type macroValue struct {
	eng  *Sapling
	node *macroNode
}

// call renders the macro's body and returns it as safeHTML: the body's
// own {{ }} expressions already went through this same autoescaping pass
// (see execState.display), so the result must not be escaped a second
// time when the call site prints it — the same reasoning Twig applies to
// macro output.
func (mv *macroValue) call(args []any, named map[string]any) (any, error) {
	sc := newScope(nil)
	paramSt := &execState{eng: mv.eng, out: discardWriter{}, scope: sc, autoescape: mv.eng.autoescape}
	for i, p := range mv.node.Params {
		if named != nil {
			if nv, ok := named[p.Name]; ok {
				sc.set(p.Name, nv)
				continue
			}
		}
		var v any
		if i < len(args) {
			v = args[i]
		} else if p.Default != nil {
			dv, err := paramSt.eval(p.Default)
			if err != nil {
				return "", err
			}
			v = dv
		}
		sc.set(p.Name, v)
	}
	var buf strings.Builder
	bodySt := &execState{eng: mv.eng, out: &buf, scope: sc, autoescape: mv.eng.autoescape}
	if err := bodySt.execNodes(mv.node.Body); err != nil {
		return "", err
	}
	return safeHTML(buf.String()), nil
}

// --- method calls (explicit obj.method(args) call syntax) ---

func callMethod(obj any, name string, args []any, line int) (any, error) {
	if obj == nil {
		return nil, &TemplateError{Line: line, Msg: fmt.Sprintf("cannot call method %q on null", name)}
	}
	rv := reflect.ValueOf(obj)
	m := rv.MethodByName(name)
	if !m.IsValid() {
		return nil, &TemplateError{Line: line, Msg: fmt.Sprintf("unknown method or macro %q", name)}
	}
	// reflect panics on arguments a method can't accept, so every
	// mismatch has to be caught here first.
	mt := m.Type()
	fixed := mt.NumIn()
	if mt.IsVariadic() {
		fixed--
		if len(args) < fixed {
			return nil, &TemplateError{Line: line, Msg: fmt.Sprintf("method %q expects at least %d argument(s), got %d", name, fixed, len(args))}
		}
	} else if len(args) != fixed {
		return nil, &TemplateError{Line: line, Msg: fmt.Sprintf("method %q expects %d argument(s), got %d", name, fixed, len(args))}
	}
	in := make([]reflect.Value, len(args))
	for i, a := range args {
		var want reflect.Type
		if i < fixed {
			want = mt.In(i)
		} else {
			want = mt.In(fixed).Elem()
		}
		if a == nil {
			in[i] = reflect.Zero(want)
			continue
		}
		av := reflect.ValueOf(unwrapSafe(a))
		if av.Type().AssignableTo(want) {
			in[i] = av
		} else if av.CanConvert(want) {
			in[i] = av.Convert(want)
		} else {
			return nil, &TemplateError{Line: line, Msg: fmt.Sprintf("method %q: argument %d: cannot use %T as %s", name, i+1, a, want)}
		}
	}
	out := m.Call(in)
	if len(out) == 0 {
		return nil, nil
	}
	return out[0].Interface(), nil
}

// --- sequences, truthiness, display ---

type kvPair struct {
	Key any
	Val any
}

func iterateSeq(v any) ([]kvPair, bool) {
	if v == nil {
		return nil, false
	}
	rv := reflect.ValueOf(v)
	for rv.Kind() == reflect.Ptr {
		if rv.IsNil() {
			return nil, false
		}
		rv = rv.Elem()
	}
	switch rv.Kind() {
	case reflect.Slice, reflect.Array:
		out := make([]kvPair, rv.Len())
		for i := range out {
			out[i] = kvPair{Key: i, Val: rv.Index(i).Interface()}
		}
		return out, true
	case reflect.Map:
		keys := rv.MapKeys()
		sort.Slice(keys, func(i, j int) bool {
			return toDisplayString(keys[i].Interface()) < toDisplayString(keys[j].Interface())
		})
		out := make([]kvPair, len(keys))
		for i, k := range keys {
			out[i] = kvPair{Key: k.Interface(), Val: rv.MapIndex(k).Interface()}
		}
		return out, true
	}
	return nil, false
}

func isTruthy(v any) bool {
	if v == nil {
		return false
	}
	switch t := v.(type) {
	case bool:
		return t
	case string:
		return t != ""
	case safeHTML:
		return t != ""
	case int:
		return t != 0
	case int64:
		return t != 0
	case float64:
		return t != 0
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Slice, reflect.Array, reflect.Map:
		return rv.Len() > 0
	case reflect.Ptr:
		return !rv.IsNil()
	}
	return true
}

// safeHTML marks a string as already safe to write into HTML output
// without further escaping — the result of the `raw` or `escape`/`e`
// filters, a macro, parent(), or a captured {% set %}. printNode's
// autoescaping (see exec.go) checks for this type directly; operators,
// tests, functions and other filters get a plain string via unwrapSafe or
// toDisplayString, so e.g. `x|raw|upper` still works (the safety marker
// just doesn't survive past that point, matching the simple,
// non-context-aware autoescaping model this engine implements).
type safeHTML string

// unwrapSafe turns safeHTML into the plain string it holds and returns any
// other value unchanged.
func unwrapSafe(v any) any {
	if s, ok := v.(safeHTML); ok {
		return string(s)
	}
	return v
}

// keepsSafe names the filters that must see whether a value is safeHTML:
// default returns its input or argument as is, nl2br must not escape
// markup-safe input a second time.
var keepsSafe = map[string]bool{"default": true, "nl2br": true}

func toDisplayString(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case safeHTML:
		return string(t)
	case string:
		return t
	case bool:
		if t {
			return "true"
		}
		return "false"
	case int:
		return strconv.Itoa(t)
	case int64:
		return strconv.FormatInt(t, 10)
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	default:
		return fmt.Sprintf("%v", t)
	}
}

func toInt(v any) (int, bool) {
	switch t := v.(type) {
	case int:
		return t, true
	case int64:
		return int(t), true
	case float64:
		return int(t), true
	}
	return 0, false
}

func asNumber(v any) (f float64, isInt bool, i int64, ok bool) {
	switch t := v.(type) {
	case int:
		return float64(t), true, int64(t), true
	case int64:
		return float64(t), true, t, true
	case float64:
		return t, false, 0, true
	case string:
		// PHP/Twig arithmetic and comparison operators loosely coerce
		// numeric strings into numbers (PHP's "numeric string"
		// semantics); real Tebex theme code relies on this directly —
		// checkout.html multiplies an int by exactly the output of a
		// formatting filter: {{ package.quantity * package.price|money }}.
		// Only strings that parse in full are coerced (matching PHP 8's
		// "well-formed numeric string" rule); anything else falls
		// through and is treated as non-numeric, same as before.
		s := strings.TrimSpace(t)
		if iv, err := strconv.ParseInt(s, 10, 64); err == nil {
			return float64(iv), true, iv, true
		}
		if fv, err := strconv.ParseFloat(s, 64); err == nil {
			return fv, false, 0, true
		}
	}
	return 0, false, 0, false
}

// --- arithmetic / comparison helpers ---

func numOp(a, b any, op byte, line int) (any, error) {
	af, aInt, ai, aok := asNumber(a)
	bf, bInt, bi, bok := asNumber(b)
	if !aok || !bok {
		return nil, &TemplateError{Line: line, Msg: fmt.Sprintf("cannot apply %q to non-numeric values", string(op))}
	}
	if aInt && bInt {
		switch op {
		case '+':
			return ai + bi, nil
		case '-':
			return ai - bi, nil
		case '*':
			return ai * bi, nil
		}
	}
	switch op {
	case '+':
		return af + bf, nil
	case '-':
		return af - bf, nil
	case '*':
		return af * bf, nil
	}
	return nil, &TemplateError{Line: line, Msg: "unreachable numOp"}
}

func divOp(a, b any, floor bool, line int) (any, error) {
	af, _, _, aok := asNumber(a)
	bf, _, _, bok := asNumber(b)
	if !aok || !bok {
		return nil, &TemplateError{Line: line, Msg: "cannot divide non-numeric values"}
	}
	if bf == 0 {
		return nil, &TemplateError{Line: line, Msg: "division by zero"}
	}
	if floor {
		return int64(math.Floor(af / bf)), nil
	}
	return af / bf, nil
}

func modOp(a, b any, line int) (any, error) {
	_, aInt, ai, aok := asNumber(a)
	bf, bInt, bi, bok := asNumber(b)
	if !aok || !bok {
		return nil, &TemplateError{Line: line, Msg: "cannot compute modulo of non-numeric values"}
	}
	if aInt && bInt {
		if bi == 0 {
			return nil, &TemplateError{Line: line, Msg: "modulo by zero"}
		}
		return ai % bi, nil
	}
	if bf == 0 {
		return nil, &TemplateError{Line: line, Msg: "modulo by zero"}
	}
	af, _, _, _ := asNumber(a)
	return math.Mod(af, bf), nil
}

func powOp(a, b any, line int) (any, error) {
	af, aInt, _, aok := asNumber(a)
	bf, bInt, _, bok := asNumber(b)
	if !aok || !bok {
		return nil, &TemplateError{Line: line, Msg: "cannot raise a non-numeric value to a power"}
	}
	result := math.Pow(af, bf)
	if aInt && bInt && result == math.Trunc(result) {
		return int64(result), nil
	}
	return result, nil
}

func rangeOp(a, b any, line int) (any, error) {
	ai, aok := toInt(a)
	bi, bok := toInt(b)
	if !aok || !bok {
		return nil, &TemplateError{Line: line, Msg: "range bounds must be numeric"}
	}
	var out []any
	if ai <= bi {
		for i := ai; i <= bi; i++ {
			out = append(out, int64(i))
		}
	} else {
		for i := ai; i >= bi; i-- {
			out = append(out, int64(i))
		}
	}
	return out, nil
}

// compareOp orders two values. As in PHP, whose rules Twig follows, null
// counts as "" next to a string, and null or a bool next to anything else
// compares both sides as bools. That makes `missing > 0` false, not an error.
func compareOp(op string, a, b any, line int) (any, error) {
	_, aIsText := a.(string)
	_, bIsText := b.(string)
	_, aIsBool := a.(bool)
	_, bIsBool := b.(bool)
	switch {
	case a == nil && bIsText:
		a = ""
	case b == nil && aIsText:
		b = ""
	case a == nil || b == nil || aIsBool || bIsBool:
		a, b = boolToInt(isTruthy(a)), boolToInt(isTruthy(b))
	}
	af, _, _, aok := asNumber(a)
	bf, _, _, bok := asNumber(b)
	if aok && bok {
		switch op {
		case "<":
			return af < bf, nil
		case "<=":
			return af <= bf, nil
		case ">":
			return af > bf, nil
		case ">=":
			return af >= bf, nil
		}
	}
	as, aIsStr := a.(string)
	bs, bIsStr := b.(string)
	if aIsStr && bIsStr {
		switch op {
		case "<":
			return as < bs, nil
		case "<=":
			return as <= bs, nil
		case ">":
			return as > bs, nil
		case ">=":
			return as >= bs, nil
		}
	}
	return nil, &TemplateError{Line: line, Msg: fmt.Sprintf("cannot compare values of type %T and %T", a, b)}
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func deepEqual(a, b any) bool {
	a, b = unwrapSafe(a), unwrapSafe(b)
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	af, _, _, aok := asNumber(a)
	bf, _, _, bok := asNumber(b)
	if aok && bok {
		return af == bf
	}
	return reflect.DeepEqual(a, b)
}

func inOp(a, b any) bool {
	if bs, ok := b.(string); ok {
		if as, ok2 := a.(string); ok2 {
			return strings.Contains(bs, as)
		}
		return false
	}
	items, ok := iterateSeq(b)
	if !ok {
		return false
	}
	for _, it := range items {
		if deepEqual(it.Val, a) {
			return true
		}
	}
	return false
}
