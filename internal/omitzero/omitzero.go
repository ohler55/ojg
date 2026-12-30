// Copyright (c) 2026, Peter Ohler, All rights reserved.

// Package omitzero builds the zero checks used for the omitzero struct tag.
package omitzero

import "reflect"

type isZeroer interface {
	IsZero() bool
}

var isZeroerType = reflect.TypeOf((*isZeroer)(nil)).Elem()

// Checker returns the IsZero checker for a type. Types without an IsZero
// method use reflect.Value.IsZero.
func Checker(rt reflect.Type) func(reflect.Value) bool {
	switch {
	case rt.Kind() == reflect.Interface && rt.Implements(isZeroerType):
		return func(v reflect.Value) bool {
			// Avoid a panic on a nil interface or an interface holding a nil pointer.
			return v.IsNil() ||
				(v.Elem().Kind() == reflect.Pointer && v.Elem().IsNil()) ||
				v.Interface().(isZeroer).IsZero()
		}
	case rt.Kind() == reflect.Pointer && rt.Implements(isZeroerType):
		return func(v reflect.Value) bool {
			return v.IsNil() || v.Interface().(isZeroer).IsZero()
		}
	case rt.Implements(isZeroerType):
		return func(v reflect.Value) bool {
			return v.Interface().(isZeroer).IsZero()
		}
	case reflect.PointerTo(rt).Implements(isZeroerType):
		return func(v reflect.Value) bool {
			if !v.CanAddr() {
				v2 := reflect.New(v.Type()).Elem()
				v2.Set(v)
				v = v2
			}
			return v.Addr().Interface().(isZeroer).IsZero()
		}
	}
	return func(v reflect.Value) bool { return v.IsZero() }
}
