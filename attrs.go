package sapling

import "reflect"

// AttrGetter lets a Go value fully own `.name` attribute resolution
// (bare `obj.name` access) instead of falling back to reflection. This
// is the intended integration point for external structured data — e.g.
// a Tebex API model such as Store or Basket: implement it once, and the
// engine never reflects into the type at all.
//
// A type implementing AttrGetter also can't be reached around via
// explicit obj.method(args) call syntax or attribute(); see callAttr.
type AttrGetter interface {
	// GetAttr returns the value for attribute name and whether name is a
	// known attribute at all.
	GetAttr(name string) (any, bool)
}

// resolveAttr resolves obj.attr / obj[attr] / attribute(obj, attr)
// (non-call attribute access).
// Resolution order:
//  1. obj.(AttrGetter), if implemented — exclusive, no reflection.
//  2. Map index, if obj is a map.
//  3. After dereferencing pointers: struct field by name, then (only if
//     no such field) a zero-argument method by the same name — this is
//     what lets `page.Permalink` or `date.IsZero` work without parens.
//  4. Slice/array/string index.
func resolveAttr(obj any, attr any) (any, bool) {
	if obj == nil || attr == nil {
		return nil, false
	}
	if ag, ok := obj.(AttrGetter); ok {
		name, ok := attr.(string)
		if !ok {
			return nil, false
		}
		return ag.GetAttr(name)
	}

	rv := reflect.ValueOf(obj)
	if rv.Kind() == reflect.Map {
		return mapIndex(rv, attr)
	}

	name, isName := attr.(string)

	deref := rv
	for deref.Kind() == reflect.Ptr {
		if deref.IsNil() {
			return nil, false
		}
		deref = deref.Elem()
	}

	if deref.Kind() == reflect.Struct && isName {
		if f := deref.FieldByName(name); f.IsValid() && f.CanInterface() {
			return f.Interface(), true
		}
	}
	if isName {
		// Checked against the original (possibly-pointer) rv, not deref,
		// so pointer-receiver methods are still found.
		if v, ok := callZeroArgAttrMethod(rv, name); ok {
			return v, true
		}
	}

	switch deref.Kind() {
	case reflect.Map:
		return mapIndex(deref, attr)
	case reflect.Slice, reflect.Array:
		idx, ok := toInt(attr)
		if !ok || idx < 0 || idx >= deref.Len() {
			return nil, false
		}
		return deref.Index(idx).Interface(), true
	case reflect.String:
		idx, ok := toInt(attr)
		if !ok || idx < 0 || idx >= deref.Len() {
			return nil, false
		}
		return string(deref.String()[idx]), true
	}
	return nil, false
}

// callZeroArgAttrMethod calls name on rv if it's a valid, zero-argument,
// at-least-one-return-value method — the bounded fallback that lets bare
// attribute syntax (no parens) reach a getter-shaped method.
func callZeroArgAttrMethod(rv reflect.Value, name string) (any, bool) {
	m := rv.MethodByName(name)
	if !m.IsValid() || m.Type().NumIn() != 0 || m.Type().NumOut() == 0 {
		return nil, false
	}
	out := m.Call(nil)
	return out[0].Interface(), true
}

func mapIndex(rv reflect.Value, attr any) (any, bool) {
	keyType := rv.Type().Key()
	av := reflect.ValueOf(attr)
	var attrVal reflect.Value
	switch {
	case av.Type().AssignableTo(keyType):
		attrVal = av
	case av.Type().ConvertibleTo(keyType) && isNumericKind(av.Kind()) == isNumericKind(keyType.Kind()):
		attrVal = av.Convert(keyType)
	case keyType.Kind() == reflect.String:
		attrVal = reflect.ValueOf(toDisplayString(attr))
	default:
		return nil, false
	}
	v := rv.MapIndex(attrVal)
	if !v.IsValid() {
		return nil, false
	}
	return v.Interface(), true
}

func isNumericKind(k reflect.Kind) bool {
	switch k {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return true
	}
	return false
}
