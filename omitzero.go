// Copyright (c) 2026, Peter Ohler, All rights reserved.

package ojg

import (
	"reflect"
	"unsafe"
)

type isZeroer interface {
	IsZero() bool
}

var isZeroerType = reflect.TypeOf((*isZeroer)(nil)).Elem()

// ZeroFuncs returns the checks for the omitzero option of a json tag on a
// field of type rt, one for the address of the field and one for a value that
// has no address. As with encoding/json an IsZero method of the type decides
// if there is one. All that depends on the type is worked out here so that
// the check of an address does not need reflection.
func ZeroFuncs(rt reflect.Type) (at func(p unsafe.Pointer) bool, of func(v reflect.Value) bool) {
	switch {
	case rt.Kind() == reflect.Interface && rt.Implements(isZeroerType):
		of = func(v reflect.Value) bool {
			// An interface that is nil or holds a nil pointer is zero.
			return v.IsNil() || (v.Elem().Kind() == reflect.Pointer && v.Elem().IsNil()) ||
				v.Interface().(isZeroer).IsZero()
		}
		return func(p unsafe.Pointer) bool { return of(reflect.NewAt(rt, p).Elem()) }, of
	case rt.Kind() == reflect.Pointer && rt.Implements(isZeroerType):
		proto := reflect.New(rt.Elem()).Interface().(isZeroer)
		at = func(p unsafe.Pointer) bool {
			p = *(*unsafe.Pointer)(p)
			return p == nil || isZeroAt(proto, p)
		}
		return at, func(v reflect.Value) bool { return v.IsNil() || isZeroAt(proto, v.UnsafePointer()) }
	case reflect.PointerTo(rt).Implements(isZeroerType):
		proto := reflect.New(rt).Interface().(isZeroer)
		at = func(p unsafe.Pointer) bool { return isZeroAt(proto, p) }
		if rt.Implements(isZeroerType) {
			return at, func(v reflect.Value) bool { return v.Interface().(isZeroer).IsZero() }
		}
		return at, func(v reflect.Value) bool {
			vp := reflect.New(rt)
			vp.Elem().Set(v)
			return isZeroAt(proto, vp.UnsafePointer())
		}
	}
	return zeroAt(rt), reflect.Value.IsZero
}

// isZeroAt calls the IsZero method for the value at p. The proto is a pointer
// to any value of the same type.
func isZeroAt(proto isZeroer, p unsafe.Pointer) bool {
	(*[2]unsafe.Pointer)(unsafe.Pointer(&proto))[1] = p
	return proto.IsZero()
}

// zeroAt returns a function that reports whether the value of type rt at an
// address is the zero value.
func zeroAt(rt reflect.Type) func(p unsafe.Pointer) bool {
	size := rt.Size()
	switch rt.Kind() {
	case reflect.String:
		return func(p unsafe.Pointer) bool { return len(*(*string)(p)) == 0 }
	case reflect.Float32: // a negative zero is zero but has a bit set
		return func(p unsafe.Pointer) bool { return *(*float32)(p) == 0 }
	case reflect.Float64:
		return func(p unsafe.Pointer) bool { return *(*float64)(p) == 0 }
	case reflect.Complex64:
		return func(p unsafe.Pointer) bool { return *(*complex64)(p) == 0 }
	case reflect.Complex128:
		return func(p unsafe.Pointer) bool { return *(*complex128)(p) == 0 }
	case reflect.Slice, reflect.Interface:
		return func(p unsafe.Pointer) bool { return *(*unsafe.Pointer)(p) == nil }
	case reflect.Struct:
		var checks []func(p unsafe.Pointer) bool
		var offsets []uintptr
		for i := 0; i < rt.NumField(); i++ {
			checks = append(checks, zeroAt(rt.Field(i).Type))
			offsets = append(offsets, rt.Field(i).Offset)
		}
		return func(p unsafe.Pointer) bool {
			for i, zero := range checks {
				if !zero(unsafe.Add(p, offsets[i])) {
					return false
				}
			}
			return true
		}
	case reflect.Array:
		if et := rt.Elem(); reflect.Uintptr < et.Kind() {
			zero := zeroAt(et)
			return func(p unsafe.Pointer) bool {
				for off := uintptr(0); off < size; off += et.Size() {
					if !zero(unsafe.Add(p, off)) {
						return false
					}
				}
				return true
			}
		}
	}
	return func(p unsafe.Pointer) bool {
		for _, b := range unsafe.Slice((*byte)(p), size) {
			if b != 0 {
				return false
			}
		}
		return true
	}
}
