// Copyright (c) 2021, Peter Ohler, All rights reserved.

package sen

import (
	"fmt"
	"reflect"
	"sort"
	"strings"
	"unsafe"

	"github.com/ohler55/ojg"
	"github.com/ohler55/ojg/alt"
)

func tightDefault(wr *Writer, data any, _ int) {
	if !wr.NoReflect {
		rv := reflect.ValueOf(data)
		kind := rv.Kind()
		if kind == reflect.Pointer {
			rv = rv.Elem()
			kind = rv.Kind()
		}
		switch kind {
		case reflect.Struct:
			wr.tightStruct(rv, nil)
		case reflect.Slice, reflect.Array:
			wr.tightSlice(rv, nil)
		case reflect.Map:
			wr.tightMap(rv, nil)
		default:
			// Not much should get here except Map, Complex and un-decomposable
			// values.
			dec := alt.Decompose(data, &wr.Options)
			wr.appendSEN(dec, 0)
			return
		}
	} else {
		wr.buf = ojg.AppendSENString(wr.buf, fmt.Sprintf("%v", data), !wr.HTMLUnsafe)
	}
}

func tightArray(wr *Writer, n []any, _ int) {
	if 0 < len(n) {
		space := false
		wr.buf = append(wr.buf, '[')
		for _, m := range n {
			wr.appendSEN(m, 0)
			if wr.needSep {
				wr.buf = append(wr.buf, ' ')
				space = true
			} else {
				space = false
			}
		}
		if space {
			wr.buf[len(wr.buf)-1] = ']'
		} else {
			wr.buf = append(wr.buf, ']')
		}
	} else {
		wr.buf = append(wr.buf, "[]"...)
	}
}

func tightObject(wr *Writer, n map[string]any, _ int) {
	comma := false
	wr.buf = append(wr.buf, '{')
	for k, m := range n {
		switch tm := m.(type) {
		case nil:
			if wr.OmitNil {
				continue
			}
		case string:
			if wr.OmitEmpty && len(tm) == 0 {
				continue
			}
		case map[string]any:
			if wr.OmitEmpty && len(tm) == 0 {
				continue
			}
		case []any:
			if wr.OmitEmpty && len(tm) == 0 {
				continue
			}
		}
		wr.buf = ojg.AppendSENKey(wr.buf, k, !wr.HTMLUnsafe)
		wr.buf = append(wr.buf, ':')
		wr.appendSEN(m, 0)
		wr.buf = append(wr.buf, ' ')
		comma = true
	}
	if comma {
		wr.buf[len(wr.buf)-1] = '}'
	} else {
		wr.buf = append(wr.buf, '}')
	}
}

func tightSortObject(wr *Writer, n map[string]any, _ int) {
	comma := false
	wr.buf = append(wr.buf, '{')
	keys := make([]string, 0, len(n))
	for k := range n {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		m := n[k]
		switch tm := m.(type) {
		case nil:
			if wr.OmitNil {
				continue
			}
		case string:
			if wr.OmitEmpty && len(tm) == 0 {
				continue
			}
		case map[string]any:
			if wr.OmitEmpty && len(tm) == 0 {
				continue
			}
		case []any:
			if wr.OmitEmpty && len(tm) == 0 {
				continue
			}
		}
		wr.buf = ojg.AppendSENKey(wr.buf, k, !wr.HTMLUnsafe)
		wr.buf = append(wr.buf, ':')
		wr.appendSEN(m, 0)
		wr.buf = append(wr.buf, ' ')
		comma = true
	}
	if comma {
		wr.buf[len(wr.buf)-1] = '}'
	} else {
		wr.buf = append(wr.buf, '}')
	}
}

func (wr *Writer) tightStruct(rv reflect.Value, si *sinfo) {
	if si == nil {
		si = getSinfo(rv.Interface(), wr.OmitEmpty)
	}
	fields := si.fields[wr.findex]
	wr.buf = append(wr.buf, '{')
	var v any
	comma := false
	if 0 < len(wr.CreateKey) {
		wr.buf = ojg.AppendSENKey(wr.buf, wr.CreateKey, !wr.HTMLUnsafe)
		wr.buf = append(wr.buf, ':')
		if wr.FullTypePath {
			wr.buf = append(wr.buf, '"')
			wr.buf = append(wr.buf, si.rt.PkgPath()...)
			wr.buf = append(wr.buf, '/')
			wr.buf = append(wr.buf, si.rt.Name()...)
			wr.buf = append(wr.buf, '"')
		} else {
			wr.buf = ojg.AppendSENKey(wr.buf, si.rt.Name(), !wr.HTMLUnsafe)
		}
		wr.buf = append(wr.buf, ' ')
		comma = true
	}
	var addr uintptr
	if rv.CanAddr() {
		addr = rv.UnsafeAddr()
	}
	var stat appendStatus
	for _, fi := range fields {
		if 0 < addr {
			wr.buf, v, stat = fi.Append(fi, wr.buf, rv, addr, !wr.HTMLUnsafe)
		} else {
			wr.buf, v, stat = fi.iAppend(fi, wr.buf, rv, addr, !wr.HTMLUnsafe)
		}
		switch stat {
		case aWrote:
			wr.buf = append(wr.buf, ' ')
			comma = true
			continue
		case aSkip:
			continue
		case aChanged:
			if wr.OmitNil && (*[2]uintptr)(unsafe.Pointer(&v))[1] == 0 {
				wr.buf = wr.buf[:len(wr.buf)-fi.keyLen()]
				continue
			}
			wr.appendSEN(v, 0)
			wr.buf = append(wr.buf, ' ')
			comma = true
			continue
		}
		var fv reflect.Value
		kind := fi.kind
	Retry:
		switch kind {
		case reflect.Pointer:
			if (*[2]uintptr)(unsafe.Pointer(&v))[1] != 0 { // Check for nil of any type
				fv = reflect.ValueOf(v).Elem()
				kind = fv.Kind()
				v = fv.Interface()
				goto Retry
			}
			if wr.OmitNil {
				wr.buf = wr.buf[:len(wr.buf)-fi.keyLen()]
				continue
			}
			wr.buf = append(wr.buf, "null"...)
		case reflect.Interface:
			if wr.OmitNil && (*[2]uintptr)(unsafe.Pointer(&v))[1] == 0 {
				wr.buf = wr.buf[:len(wr.buf)-fi.keyLen()]
				continue
			}
			wr.appendSEN(v, 0)
		case reflect.Struct:
			if !fv.IsValid() {
				fv = reflect.ValueOf(v)
			}
			wr.tightStruct(fv, fi.elem)
		case reflect.Slice, reflect.Array:
			if !fv.IsValid() {
				// Not ValueOf(v), the elements of a copied array have no
				// address which a function with a pointer receiver needs.
				fv = rv.FieldByIndex(fi.index)
			}
			wr.tightSlice(fv, fi.elem)
		case reflect.Map:
			if !fv.IsValid() {
				fv = reflect.ValueOf(v)
			}
			wr.tightMap(fv, fi.elem)
		default:
			wr.appendSEN(v, 0)
		}
		wr.buf = append(wr.buf, ' ')
		comma = true
	}
	if comma {
		wr.buf[len(wr.buf)-1] = '}'
	} else {
		wr.buf = append(wr.buf, '}')
	}
}

func (wr *Writer) tightSlice(rv reflect.Value, si *sinfo) {
	if wr.BytesAs == ojg.BytesAsBase64 && rv.Kind() == reflect.Slice && rv.Type().Elem() == reflect.TypeOf(byte(0)) {
		wr.appendSEN(rv.Bytes(), 0)
		return
	}
	end := rv.Len()
	comma := false
	wr.buf = append(wr.buf, '[')
	own := ownEncoding(rv)
	for j := 0; j < end; j++ {
		rm := rv.Index(j)
		if own {
			wr.appendOwn(rm, 0)
			wr.buf = append(wr.buf, ' ')
			comma = true
			continue
		}
		switch rm.Kind() {
		case reflect.Struct:
			wr.tightStruct(rm, si)
		case reflect.Slice, reflect.Array:
			wr.tightSlice(rm, si)
		case reflect.Map:
			wr.tightMap(rm, si)
		default:
			wr.appendSEN(rm.Interface(), 0)
		}
		wr.buf = append(wr.buf, ' ')
		comma = true
	}
	if comma {
		wr.buf[len(wr.buf)-1] = ']'
	} else {
		wr.buf = append(wr.buf, ']')
	}
}

func (wr *Writer) tightMap(rv reflect.Value, si *sinfo) {
	wr.buf = append(wr.buf, '{')
	keys := rv.MapKeys()
	if wr.Sort {
		sort.Slice(keys, func(i, j int) bool { return 0 > strings.Compare(ojg.KeyString(keys[i]), ojg.KeyString(keys[j])) })
	}
	comma := false
	own := ownEncoding(rv)
	for _, kv := range keys {
		em := rv.MapIndex(kv)
		rm := em
		if rm.Kind() == reflect.Pointer {
			if rm.IsNil() {
				if wr.OmitNil {
					continue
				}
			} else {
				rm = rm.Elem()
			}
		}
		switch rm.Kind() {
		case reflect.Slice, reflect.Array, reflect.Map:
			if (wr.OmitNil || wr.OmitEmpty) && rm.Len() == 0 {
				continue
			}
		case reflect.String:
			if wr.OmitEmpty && rm.Len() == 0 {
				continue
			}
		}
		wr.buf = ojg.AppendSENKey(wr.buf, ojg.KeyString(kv), !wr.HTMLUnsafe)
		wr.buf = append(wr.buf, ':')
		if own {
			wr.appendOwn(em, 0)
			wr.buf = append(wr.buf, ' ')
			comma = true
			continue
		}
		switch rm.Kind() {
		case reflect.Struct:
			wr.tightStruct(rm, si)
		case reflect.Slice, reflect.Array:
			wr.tightSlice(rm, si)
		case reflect.Map:
			wr.tightMap(rm, si)
		default:
			wr.appendSEN(rm.Interface(), 0)
		}
		wr.buf = append(wr.buf, ' ')
		comma = true
	}
	if comma {
		wr.buf[len(wr.buf)-1] = '}'
	} else {
		wr.buf = append(wr.buf, '}')
	}
}
