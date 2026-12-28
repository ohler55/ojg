// Copyright (c) 2020, Peter Ohler, All rights reserved.

package alt

import (
	"encoding"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/ohler55/ojg"
	"github.com/ohler55/ojg/gen"
)

// DefaultRecomposer provides a shared Recomposer. It can be used by more than
// one go routine as long as the exported fields are not changed. Types do not
// have to be registered first.
var DefaultRecomposer = Recomposer{
	composers: &composerMap{},
}

// RecomposeFunc should build an object from data in a map returning the
// recomposed object or an error.
type RecomposeFunc func(map[string]any) (any, error)

// RecomposeAnyFunc should build an object from data in an any
// returning the recomposed object or an error.
type RecomposeAnyFunc func(any) (any, error)

// Recomposer is used to recompose simple data into structs.
type Recomposer struct {

	// CreateKey identifies the creation key in decomposed objects.
	CreateKey string

	composers *composerMap

	// NumConvMethod specifies the json.Number conversion method.
	NumConvMethod ojg.NumConvMethod

	// BytesAs indicates how a string is read into a []byte. The string is
	// decoded as base64 if ojg.BytesAsBase64. Any other value, including the
	// zero value, takes the bytes of the string as is, the reverse of the
	// Decompose default.
	BytesAs int

	// JSONNumbers applies oj.Unmarshal's rules to int64 values from the
	// JSON parser. They stay exact for integer targets and UnmarshalJSON,
	// become float64 for any, compose functions and AttrSetter, and are
	// rejected for string targets. NumConvMethod still handles json.Number.
	JSONNumbers bool
}

var (
	jsonUnmarshalerType = reflect.TypeOf((*json.Unmarshaler)(nil)).Elem()
	textUnmarshalerType = reflect.TypeOf((*encoding.TextUnmarshaler)(nil)).Elem()
)

// RegisterComposer regsiters a composer function for a value type. A nil
// function will still register the default composer which uses reflection.
func (r *Recomposer) RegisterComposer(val any, fun RecomposeFunc) error {
	_, err := r.registerComposer(reflect.TypeOf(val), fun, "")

	return err
}

// RegisterAnyComposer regsiters a composer function for a value type. A nil
// function will still register the default composer which uses reflection.
func (r *Recomposer) RegisterAnyComposer(val any, fun RecomposeAnyFunc) error {
	return r.registerAnyComposer(reflect.TypeOf(val), fun)
}

// RegisterUnmarshalerComposer regsiters a composer function for a named
// value. This is only used to register cross package json.Unmarshaler
// composer which returns []byte.
func (r *Recomposer) RegisterUnmarshalerComposer(fun RecomposeAnyFunc) {
	name := "json.Unmarshaler"
	r.composers.update(func(m composerTable) {
		m[name] = &composer{
			any:   fun,
			short: name,
			full:  name,
		}
	})
}

func (r *Recomposer) registerComposer(rt reflect.Type, fun RecomposeFunc, typeName string) (c *composer, err error) {
	r.composers.update(func(m composerTable) {
		c, err = addComposer(m, rt, fun, typeName)
	})
	return
}

func (r *Recomposer) registerAnyComposer(rt reflect.Type, fun RecomposeAnyFunc) (err error) {
	r.composers.update(func(m composerTable) {
		err = addAnyComposer(m, rt, fun)
	})
	return
}

// addComposer adds a composer for rt and for the types of the fields of rt to
// m.
func addComposer(m composerTable, rt reflect.Type, fun RecomposeFunc, typeName string) (*composer, error) {
	if rt.Kind() == reflect.Pointer {
		rt = rt.Elem()
	}
	name := rt.Name()
	if len(name) == 0 {
		name = typeName
	}
	full := rt.PkgPath() + "/" + name

	// TBD could loosen this up and allow any type as long as a function is provided. id is path through field names
	if rt.Kind() != reflect.Struct {
		return nil, fmt.Errorf("only structs can be recomposed. %s is not a struct type", rt)
	}
	c := m[rt]
	// Identical anonymous structs can be registered under different field
	// paths. Keep each path available as a creation key.
	if c == nil || c.full != full {
		c = &composer{
			fun:   fun,
			short: name,
			full:  full,
			rtype: rt,
		}
		c.indexes = indexType(c.rtype)
		if m[rt] == nil || name == "" {
			m[rt] = c
		}
		m[c.short] = c
		m[c.full] = c
	} else {
		if fun != nil {
			rep := *c
			rep.fun = fun
			replaceComposer(m, c, &rep)
			c = &rep
		}
		// If already registered then there is no reason to walk the fields again.
		return c, nil
	}
	for i := rt.NumField() - 1; 0 <= i; i-- {
		f := rt.Field(i)
		// Private fields should be skipped.
		if len(f.Name) == 0 || ([]byte(f.Name)[0]&0x20) != 0 {
			continue
		}
		ft := f.Type
		switch ft.Kind() {
		case reflect.Array, reflect.Slice, reflect.Map, reflect.Pointer:
			ft = ft.Elem()
		}
		fname := ft.Name()
		if len(fname) == 0 {
			if len(typeName) == 0 {
				typeName = rt.Name()
			}
			fname = typeName + "." + f.Name
		}
		if _, has := m[fname]; has {
			continue
		}
		if 0 < len(ft.Name()) {
			_, _ = addComposer(m, ft, nil, "")
		} else {
			_, _ = addComposer(m, ft, nil, fname)
		}
	}
	return c, nil
}

// addAnyComposer adds a composer for rt to m.
func addAnyComposer(m composerTable, rt reflect.Type, fun RecomposeAnyFunc) error {
	if rt.Kind() == reflect.Pointer {
		rt = rt.Elem()
	}
	full := rt.PkgPath() + "/" + rt.Name()
	if rt.Kind() != reflect.Struct {
		return fmt.Errorf("only structs can be recomposed. %s is not a struct type", rt)
	}
	c := m[rt]
	if c == nil || c.full != full {
		c = &composer{
			any:   fun,
			short: rt.Name(),
			full:  full,
			rtype: rt,
		}
		c.indexes = indexType(c.rtype)
		m[rt] = c
		m[c.short] = c
		m[c.full] = c
	} else {
		rep := *c
		rep.any = fun
		replaceComposer(m, c, &rep)
	}
	return nil
}

// Recompose simple data into more complex go types.
func (r *Recomposer) Recompose(v any, tv ...any) (out any, err error) {
	defer func() {
		if rec := recover(); rec != nil {
			err = ojg.NewError(rec)
			out = nil
		}
	}()
	out = r.MustRecompose(v, tv...)
	return
}

// MustRecompose simple data into more complex go types.
func (r *Recomposer) MustRecompose(v any, tv ...any) (out any) {
	if 0 < len(tv) {
		if r.unmarshal(v, tv[0]) {
			return tv[0]
		}
		out = tv[0]
		rv := reflect.ValueOf(tv[0])
		switch rv.Kind() {
		case reflect.Array, reflect.Slice:
			rv = reflect.New(rv.Type())
			r.recomp(v, rv, "")
			out = rv.Elem().Interface()
		case reflect.Map:
			r.recomp(v, rv, "")
		case reflect.Pointer:
			r.recomp(v, rv, "")
			switch rv.Elem().Kind() {
			case reflect.Slice, reflect.Array, reflect.Map, reflect.Interface:
				out = rv.Elem().Interface()
			}
		default:
			panic(fmt.Errorf("only a slice, map, or pointer is allowed as an optional argument"))
		}
	} else {
		out = r.recompAny(v)
	}
	return
}

// funcArg returns v as it is given to a compose function or an AttrSetter.
// Lists and maps are copied before the integers in them are changed.
func (r *Recomposer) funcArg(v any) any {
	if !r.JSONNumbers {
		return v
	}
	switch tv := v.(type) {
	case int64:
		return float64(tv)
	case []any:
		a := make([]any, len(tv))
		for i, m := range tv {
			a[i] = r.funcArg(m)
		}
		return a
	case map[string]any:
		return r.funcMapArg(tv)
	}
	return v
}

func (r *Recomposer) funcMapArg(m map[string]any) map[string]any {
	if !r.JSONNumbers {
		return m
	}
	o := make(map[string]any, len(m))
	for k, v := range m {
		o[k] = r.funcArg(v)
	}
	return o
}

func (r *Recomposer) recompAny(v any) any {
	switch tv := v.(type) {
	case nil, bool, float64, string, time.Time:
	case int64:
		if r.JSONNumbers {
			v = float64(tv)
		}
	case int:
		v = int64(tv)
	case int8:
		v = int64(tv)
	case int16:
		v = int64(tv)
	case int32:
		v = int64(tv)
	case uint:
		v = int64(tv)
	case uint8:
		v = int64(tv)
	case uint16:
		v = int64(tv)
	case uint32:
		v = int64(tv)
	case uint64:
		v = int64(tv)
	case float32:
		// This small rounding makes the conversion from 32 bit to 64 bit
		// display nicer.
		f, i := math.Frexp(float64(tv))
		f = float64(int64(f*fracMax)) / fracMax
		v = math.Ldexp(f, i)
	case []any:
		a := make([]any, len(tv))
		for i, m := range tv {
			a[i] = r.recompAny(m)
		}
		v = a
	case map[string]any:
		if cv := tv[r.CreateKey]; cv != nil {
			tn, _ := cv.(string)
			if c := r.composers.get(tn); c != nil {
				if c.fun != nil {
					val, err := c.fun(r.funcMapArg(tv))
					if err != nil {
						panic(err)
					}
					return val
				}
				rv := reflect.New(c.rtype)
				r.recomp(v, rv, "")
				return rv.Interface()
			}
		}
		o := map[string]any{}
		for k, m := range tv {
			o[k] = r.recompAny(m)
		}
		v = o

	case gen.Bool:
		v = bool(tv)
	case gen.Int:
		v = int64(tv)
	case gen.Float:
		v = float64(tv)
	case gen.String:
		v = string(tv)
	case gen.Time:
		v = time.Time(tv)
	case gen.Big:
		v = string(tv)
	case gen.Array:
		a := make([]any, len(tv))
		for i, m := range tv {
			a[i] = r.recompAny(m)
		}
		v = a
	case gen.Object:
		if cv := tv[r.CreateKey]; cv != nil {
			gn, _ := cv.(gen.String)
			tn := string(gn)
			if c := r.composers.get(tn); c != nil {
				simple, _ := tv.Simplify().(map[string]any)
				if c.fun != nil {
					val, err := c.fun(r.funcMapArg(simple))
					if err != nil {
						panic(err)
					}
					return val
				}
				rv := reflect.New(c.rtype)
				r.recomp(simple, rv, "")
				return rv.Interface()
			}
		}
		o := map[string]any{}
		for k, m := range tv {
			o[k] = r.recompAny(m)
		}
		v = o

	case json.Number:
		switch r.NumConvMethod {
		case ojg.NumConvFloat64:
			var err error
			if v, err = tv.Float64(); err != nil {
				panic(err)
			}
		case ojg.NumConvString:
			v = tv.String()
		}
	default:
		panic(fmt.Errorf("can not recompose a %T", v))
	}
	return v
}

// recompInterface recomposes v for a target of the interface type t. A nil
// becomes a nil of that type since reflect.ValueOf(nil) can not be set and
// removes the key when used as a map value.
func (r *Recomposer) recompInterface(v any, t reflect.Type) reflect.Value {
	if v = r.recompAny(v); v == nil {
		return reflect.Zero(t)
	}
	return reflect.ValueOf(v)
}

// unmarshal sets the value target points to with its UnmarshalJSON() function
// or, if v is a string, with its UnmarshalText() function. It returns false if
// neither can be used.
func (r *Recomposer) unmarshal(v, target any) bool {
	if um, ok := target.(json.Unmarshaler); ok {
		if comp := r.composers.get("json.Unmarshaler"); comp != nil {
			b, _ := comp.any(v) // Special case. Must return []byte.
			if err := um.UnmarshalJSON(b.([]byte)); err != nil {
				panic(err)
			}
			return true
		}
	}
	if s, ok := v.(string); ok {
		if um, ok := target.(encoding.TextUnmarshaler); ok && !r.hasComposer(reflect.TypeOf(target)) {
			if err := um.UnmarshalText([]byte(s)); err != nil {
				panic(err)
			}
			return true
		}
	}
	return false
}

// hasComposer returns true if a function was registered to compose the type
// or the type a pointer points to.
func (r *Recomposer) hasComposer(rt reflect.Type) bool {
	if rt.Kind() == reflect.Pointer {
		rt = rt.Elem()
	}
	c := r.composers.get(rt)
	return c != nil && (c.fun != nil || c.any != nil)
}

// canUnmarshal returns true if the elements of a slice, array, or map with
// the element type et, or what they point to, have an unmarshal function. A
// function registered to compose the type is used instead of that function.
func (r *Recomposer) canUnmarshal(et reflect.Type) bool {
	if et.Kind() == reflect.Pointer {
		et = et.Elem()
	}
	pt := reflect.PointerTo(et)
	return (pt.Implements(jsonUnmarshalerType) || pt.Implements(textUnmarshalerType)) && !r.hasComposer(et)
}

// setElem sets the element rv of a slice or array. The um argument is the
// canUnmarshal() of the element type.
func (r *Recomposer) setElem(v any, rv reflect.Value, um bool) {
	if um && v != nil {
		ev := rv.Addr()
		if rv.Kind() == reflect.Pointer {
			ev = reflect.New(rv.Type().Elem())
			rv.Set(ev)
		}
		if r.unmarshal(v, ev.Interface()) {
			return
		}
	}
	r.setValue(v, rv, nil, "")
}

// recompElem recomposes v into the new map value ev points to. The um
// argument is the canUnmarshal() of the type of the map values.
func (r *Recomposer) recompElem(v any, ev reflect.Value, um bool) {
	if um && v != nil && r.unmarshal(v, ev.Interface()) {
		return
	}
	r.recomp(v, ev, "")
}

// unmarshalField sets the field, or the new value for a pointer field, that fp
// points to with an unmarshal function. It returns false if there is none. A
// string is always set as it is, and a number or bool type only uses the
// function to read a string. That way the values from Decompose() still work.
func (r *Recomposer) unmarshalField(v any, fp reflect.Value) bool {
	switch fp.Type().Elem().Kind() {
	case reflect.String:
		return false
	case reflect.Struct, reflect.Slice, reflect.Array, reflect.Map:
	default:
		if _, ok := v.(string); !ok {
			return false
		}
	}
	return r.canUnmarshal(fp.Type()) && r.unmarshal(v, fp.Interface())
}

// recompKey converts k to a map key of the type kt. An UnmarshalText() function
// is used if there is one, the same as encoding/json does. A number or bool type
// with a String() function is not read from what that function returns.
func recompKey(k string, kt reflect.Type) reflect.Value {
	if kt == reflect.TypeOf(k) {
		return reflect.ValueOf(k)
	}
	kp := reflect.New(kt)
	if um, ok := kp.Interface().(encoding.TextUnmarshaler); ok {
		if err := um.UnmarshalText([]byte(k)); err != nil {
			panic(err)
		}
		return kp.Elem()
	}
	kv := kp.Elem()
	var err error
	switch kt.Kind() {
	case reflect.String:
		kv.SetString(k)
	case reflect.Bool:
		var b bool
		b, err = strconv.ParseBool(k)
		kv.SetBool(b)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		var i int64
		i, err = strconv.ParseInt(k, 10, kt.Bits())
		kv.SetInt(i)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		var u uint64
		u, err = strconv.ParseUint(k, 10, kt.Bits())
		kv.SetUint(u)
	case reflect.Float32, reflect.Float64:
		var f float64
		f, err = strconv.ParseFloat(k, kt.Bits())
		kv.SetFloat(f)
	default:
		return reflect.ValueOf(k)
	}
	if err != nil {
		panic(fmt.Errorf("can not convert the map key %q to a %s: %w", k, kt, err))
	}
	return kv
}

func (r *Recomposer) recomp(v any, rv reflect.Value, typeName string) {
	as, _ := rv.Interface().(AttrSetter)
	if rv.Kind() == reflect.Pointer {
		if v == nil {
			return
		}
		rv = rv.Elem()
	}
	switch rv.Kind() {
	case reflect.Slice:
		if s, ok := v.(string); ok && rv.Type().Elem().Kind() == reflect.Uint8 && !r.canUnmarshal(rv.Type()) {
			b := []byte(s)
			if r.BytesAs == ojg.BytesAsBase64 {
				var err error
				if b, err = base64.StdEncoding.DecodeString(s); err != nil {
					panic(err)
				}
			}
			rv.SetBytes(b)
			return
		}
		va, ok := (v).([]any)
		if !ok {
			vv := reflect.ValueOf(v)
			if vv.Kind() != reflect.Slice {
				panic(fmt.Errorf("can only recompose a %s from a []any, not a %T", rv.Type(), v))
			}
			va = make([]any, vv.Len())
			for i := len(va) - 1; 0 <= i; i-- {
				va[i] = vv.Index(i).Interface()
			}
		}
		size := len(va)
		av := reflect.MakeSlice(rv.Type(), size, size)
		um := r.canUnmarshal(av.Type().Elem())
		for i := 0; i < size; i++ {
			r.setElem(va[i], av.Index(i), um)
		}
		rv.Set(av)
	case reflect.Array:
		vv := reflect.ValueOf(v)
		if vv.Kind() != reflect.Slice {
			panic(fmt.Errorf("can only recompose a %s from a []any, not a %T", rv.Type(), v))
		}
		inSize := vv.Len()
		size := rv.Len()
		um := r.canUnmarshal(rv.Type().Elem())
		for i := 0; i < inSize; i++ {
			if size <= i {
				break
			}
			// Kind of awkward but the double reflect is needed to get the
			// actual type of the element value if the slice input is []any.
			ev := vv.Index(i).Interface()
			ri := rv.Index(i)
			r.setElem(ev, ri, um)
		}
	case reflect.Map:
		if v == nil {
			return
		}
		et := rv.Type().Elem()
		kt := rv.Type().Key()
		vm, ok := (v).(map[string]any)
		if !ok {
			vv := reflect.ValueOf(v)
			if vv.Kind() != reflect.Map {
				panic(fmt.Errorf("can only recompose a map from a map[string]any, not a %T", v))
			}
			vm = map[string]any{}
			iter := vv.MapRange()
			for iter.Next() {
				k := ojg.KeyString(iter.Key())
				vm[k] = iter.Value().Interface()
			}
		}
		if rv.IsNil() {
			rv.Set(reflect.MakeMapWithSize(rv.Type(), len(vm)))
		}
		um := r.canUnmarshal(et)
		switch {
		case et.Kind() == reflect.Interface:
			for k, m := range vm {
				rv.SetMapIndex(recompKey(k, kt), r.recompInterface(m, et))
			}
		case et.Kind() == reflect.Pointer:
			et = et.Elem()
			for k, m := range vm {
				if m == nil {
					rv.SetMapIndex(recompKey(k, kt), reflect.Zero(rv.Type().Elem()))
					continue
				}
				ev := reflect.New(et)
				r.recompElem(m, ev, um)
				rv.SetMapIndex(recompKey(k, kt), ev)
			}
		default:
			for k, m := range vm {
				ev := reflect.New(et)
				r.recompElem(m, ev, um)
				rv.SetMapIndex(recompKey(k, kt), ev.Elem())
			}
		}
	case reflect.Struct:
		vm, ok := (v).(map[string]any)
		rt := rv.Type()
		c := r.composers.get(rt)
		if !ok {
			if c != nil && c.any != nil {
				if val, err := c.any(r.funcArg(v)); err == nil {
					if val == nil {
						break
					}
					vv := reflect.ValueOf(val)
					if vv.Type().Kind() == reflect.Pointer {
						vv = vv.Elem()
					}
					rv.Set(vv)
				} else {
					panic(err)
				}
				break
			}
			vv := reflect.ValueOf(v)
			if vv.Kind() != reflect.Map {
				panic(fmt.Errorf("can only recompose a %s from a map[string]any, not a %T", rv.Type(), v))
			}
			vm = map[string]any{}
			iter := vv.MapRange()
			for iter.Next() {
				k := ojg.KeyString(iter.Key())
				vm[k] = iter.Value().Interface()
			}
		}
		if as != nil {
			for k, m := range vm {
				if r.CreateKey == k {
					continue
				}
				if err := as.SetAttr(k, r.funcArg(m)); err != nil {
					panic(err)
				}
			}
			return
		}
		if c == nil {
			if name := rt.Name(); name != "" {
				typeName = name
			}
			if r.composers.get(typeName) == nil {
				c, _ = r.registerComposer(rt, nil, typeName)
			}
		} else if c.short != "" {
			typeName = c.short
		}
		if c != nil && c.fun != nil {
			if val, err := c.fun(r.funcMapArg(vm)); err == nil {
				vv := reflect.ValueOf(val)
				if vv.Type().Kind() == reflect.Pointer {
					vv = vv.Elem()
				}
				rv.Set(vv)
			} else {
				panic(err)
			}
			break
		}
		var im map[string]reflect.StructField
		if c == nil {
			// Don't replace a different type registered under the same name.
			im = typeIndexes(rt)
		} else {
			im = c.indexes
		}
		for k := range im {
			sf := im[k]
			var m any
			var has bool
			if m, has = vm[k]; !has {
				if m, has = vm[sf.Name]; !has {
					name := []byte(sf.Name)
					name[0] |= 0x20
					if m, has = vm[string(name)]; !has {
						m, has = vm[strings.ToLower(string(name))]
					}
				}
			}
			if has && m != nil {
				if fv := fieldByIndexAlloc(rv, sf.Index); fv.IsValid() {
					r.setValue(m, fv, &sf, typeName)
				}
			}
		}
	case reflect.Interface:
		v = r.recompAny(v)
		rv.Set(reflect.ValueOf(v))

	case reflect.Bool:
		setBool(v, rv)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		convertNumeric(v, rv)
	case reflect.String:
		r.setString(v, rv)

	default:
		panic(fmt.Errorf("can not convert (%T)%v to a %s", v, v, rv.Type()))
	}
}

// setBool sets the bool rv from v. A plain bool is not assignable to a named
// bool type so it can not just be set with reflect.
func setBool(v any, rv reflect.Value) {
	if b, ok := v.(bool); ok {
		rv.SetBool(b)
		return
	}
	rv.Set(reflect.ValueOf(v))
}

// setString preserves the usual Go conversion of integers to characters
// except for JSON numbers, which must not turn 65 into "A".
func (r *Recomposer) setString(v any, rv reflect.Value) {
	if rv.Type() == reflect.TypeOf(json.Number("")) {
		switch tv := v.(type) {
		case int64:
			v = json.Number(strconv.FormatInt(tv, 10))
		case float64:
			v = json.Number(strconv.FormatFloat(tv, 'g', -1, 64))
		}
	}
	if _, ok := v.(int64); ok && r.JSONNumbers {
		panic(fmt.Errorf("can not convert (%T)%v to a %s", v, v, rv.Type()))
	}
	rv.Set(reflect.ValueOf(v).Convert(rv.Type()))
}

// convertNumeric sets rv from a numeric value, panicking (recovered by the
// caller as an error) when the value does not fit the target type instead
// of silently wrapping, the same as encoding/json.
func convertNumeric(v any, rv reflect.Value) {
	overflow := func() {
		panic(fmt.Errorf("number %v overflows %s", v, rv.Type()))
	}
	checkInt := func(i int64) {
		switch rv.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			if rv.OverflowInt(i) {
				overflow()
			}
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			if i < 0 || rv.OverflowUint(uint64(i)) {
				overflow()
			}
		}
		// Float targets need no check: every int64 is within
		// float32 range.
	}
	checkUint := func(u uint64) {
		switch rv.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			if math.MaxInt64 < u || rv.OverflowInt(int64(u)) {
				overflow()
			}
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			if rv.OverflowUint(u) {
				overflow()
			}
		}
		// Float targets need no check: every uint64 is within
		// float32 range.
	}
	checkFloat := func(f float64) {
		bits := rv.Type().Bits()
		switch rv.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			if f < -math.Ldexp(1, bits-1) || math.Ldexp(1, bits-1) <= f {
				overflow()
			}
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			if f < 0 || math.Ldexp(1, bits) <= f {
				overflow()
			}
		case reflect.Float32:
			// Round first: a value slightly above MaxFloat32 that
			// rounds back to it (as json.Marshal of MaxFloat32
			// writes) fits. A real Inf also fits, as it did
			// before the overflow check.
			if math.IsInf(float64(float32(f)), 0) && !math.IsInf(f, 0) {
				overflow()
			}
		}
		// A float64 target needs no check: every float64 fits.
	}
	if jn, ok := v.(json.Number); ok {
		// Numbers too large for int64 arrive as json.Number.
		if i, err := jn.Int64(); err == nil {
			checkInt(i)
			rv.Set(reflect.ValueOf(i).Convert(rv.Type()))
		} else if u, uerr := strconv.ParseUint(jn.String(), 10, 64); uerr == nil {
			checkUint(u)
			rv.Set(reflect.ValueOf(u).Convert(rv.Type()))
		} else if rv.Kind() == reflect.Float32 || rv.Kind() == reflect.Float64 {
			if f, ferr := jn.Float64(); ferr == nil {
				checkFloat(f)
				rv.Set(reflect.ValueOf(f).Convert(rv.Type()))
			} else {
				panic(ferr)
			}
		} else {
			panic(err)
		}
		return
	}
	vv := reflect.ValueOf(v)
	if rv.CanInt() && rv.Type().Bits() == 64 && vv.CanFloat() && vv.Float() == 1<<63 {
		// MaxInt64 (and the top values below it) are rounded to
		// exactly 1<<63 when an integer was read as a float64, as
		// encoding/json does for an any. Take it as MaxInt64.
		rv.SetInt(math.MaxInt64)
		return
	}
	switch vv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		checkInt(vv.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		checkUint(vv.Uint())
	case reflect.Float32, reflect.Float64:
		checkFloat(vv.Float())
	}
	rv.Set(vv.Convert(rv.Type()))
}

func (r *Recomposer) setValue(v any, rv reflect.Value, sf *reflect.StructField, parent string) {
	if v == nil && rv.Kind() != reflect.Pointer && rv.Kind() != reflect.Interface {
		// A null leaves the zero value in place, the same as encoding/json.
		return
	}
	switch rv.Kind() {
	case reflect.Bool:
		if s, ok := v.(string); ok && sf != nil && strings.Contains(sf.Tag.Get("json"), ",string") {
			if b, err := strconv.ParseBool(s); err == nil {
				rv.SetBool(b)
			} else {
				panic(err)
			}
		} else if !r.unmarshalField(v, rv.Addr()) {
			setBool(v, rv)
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		if s, ok := v.(string); ok && sf != nil && strings.Contains(sf.Tag.Get("json"), ",string") {
			if i, err := strconv.ParseInt(s, 10, 64); err == nil {
				convertNumeric(i, rv)
			} else if u, uerr := strconv.ParseUint(s, 10, 64); uerr == nil {
				// Larger than an int64 but still a valid uint64.
				convertNumeric(u, rv)
			} else {
				panic(err)
			}
		} else if !r.unmarshalField(v, rv.Addr()) {
			convertNumeric(v, rv)
		}
	case reflect.Float32, reflect.Float64:
		if s, ok := v.(string); ok && sf != nil && strings.Contains(sf.Tag.Get("json"), ",string") {
			if f, err := strconv.ParseFloat(s, 64); err == nil {
				convertNumeric(f, rv)
			} else {
				panic(err)
			}
		} else if !r.unmarshalField(v, rv.Addr()) {
			convertNumeric(v, rv)
		}
	case reflect.String:
		r.setString(v, rv)
	case reflect.Interface:
		rv.Set(r.recompInterface(v, rv.Type()))
	case reflect.Pointer:
		if v == nil {
			rv.Set(reflect.Zero(rv.Type()))
			break
		}
		ev := reflect.New(rv.Type().Elem())
		if !r.unmarshalField(v, ev) {
			if _, ok := v.(string); ok && sf != nil && isBoolOrNumber(ev.Elem().Kind()) {
				// The string option of a json tag also applies to a pointer.
				r.setValue(v, ev.Elem(), sf, parent)
			} else {
				r.recomp(v, ev, "")
			}
		}
		rv.Set(ev)
	default:
		if r.unmarshal(v, rv.Addr().Interface()) {
			return
		}
		if 0 < len(parent) {
			parent += "." + sf.Name
		}
		r.recomp(v, rv, parent)
	}
}

func isBoolOrNumber(k reflect.Kind) bool {
	return reflect.Bool <= k && k <= reflect.Float64 && k != reflect.Uintptr
}

// fieldByIndexAlloc is the same as reflect.Value.FieldByIndex except that a
// nil pointer to an embedded struct along the way is set to a new struct
// instead of panicking, the same as encoding/json does. If that pointer can
// not be set because the embedded struct type is unexported then the zero
// Value is returned and the field is skipped.
func fieldByIndexAlloc(rv reflect.Value, index []int) reflect.Value {
	for i, x := range index {
		if 0 < i && rv.Kind() == reflect.Pointer {
			if rv.IsNil() {
				if !rv.CanSet() {
					return reflect.Value{}
				}
				rv.Set(reflect.New(rv.Type().Elem()))
			}
			rv = rv.Elem()
		}
		rv = rv.Field(x)
	}
	return rv
}
