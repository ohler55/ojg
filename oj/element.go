// Copyright (c) 2026, Peter Ohler, All rights reserved.

package oj

import (
	"encoding"
	"encoding/json"
	"reflect"
	"sync"
	"time"

	"github.com/ohler55/ojg/alt"
)

var (
	encoderTypes = []reflect.Type{
		reflect.TypeOf((*json.Marshaler)(nil)).Elem(),
		reflect.TypeOf((*encoding.TextMarshaler)(nil)).Elem(),
		reflect.TypeOf((*alt.Simplifier)(nil)).Elem(),
		reflect.TypeOf((*alt.Genericer)(nil)).Elem(),
	}
	// Keyed by reflect.Type, true if the type is one of the encoderTypes.
	ownMap sync.Map
)

// ownEncoding returns true if the elements of a slice, array, or map have an
// encoding of their own, such as a MarshalJSON() function, and must not be
// written according to their kind. It depends only on the element type so one
// call covers all the elements.
func ownEncoding(rv reflect.Value) bool {
	if rv.Len() == 0 {
		return false
	}
	et := rv.Type().Elem()
	switch et.Kind() {
	case reflect.Interface:
		return false // appendJSON looks at the value
	case reflect.Pointer, reflect.Struct:
	default:
		if len(et.PkgPath()) == 0 {
			return false // int, []string, and such have no functions
		}
	}
	if et.Kind() != reflect.Pointer && (rv.Kind() == reflect.Slice || (rv.Kind() == reflect.Array && rv.CanAddr())) {
		et = reflect.PointerTo(et) // also has the functions of the type itself
	}
	if et.NumMethod() == 0 {
		return false
	}
	own, has := ownMap.Load(et)
	if !has {
		own = false
		for _, t := range encoderTypes {
			if et.Implements(t) {
				own = true
				break
			}
		}
		ownMap.Store(et, own)
	}
	return own.(bool)
}

// appendOwn appends an element of a slice, array, or map with its own
// encoding. The encoding is picked in the same order as for a struct field so
// a time.Time is written with MarshalJSON() unless one of the time options is
// set.
func (wr *Writer) appendOwn(rv reflect.Value, depth int) {
	if rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			wr.buf = append(wr.buf, "null"...)
			return
		}
	} else if rv.CanAddr() {
		rv = rv.Addr()
	}
	v := rv.Interface()
	if 0 < len(wr.TimeFormat) || 0 < len(wr.TimeWrap) || wr.TimeMap {
		switch tv := v.(type) {
		case time.Time:
			wr.appendJSON(tv, depth)
			return
		case *time.Time:
			wr.appendJSON(*tv, depth)
			return
		}
	}
	switch v.(type) {
	case json.Marshaler:
		wr.buf, _, _ = appendJSONMarshalerVal(wr.buf, v)
	case encoding.TextMarshaler:
		wr.buf, _, _ = appendTextMarshalerVal(wr.buf, v, !wr.HTMLUnsafe)
	default:
		wr.appendJSON(v, depth)
	}
}
