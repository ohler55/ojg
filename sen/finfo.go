// Copyright (c) 2021, Peter Ohler, All rights reserved.

package sen

import (
	"encoding"
	"encoding/json"
	"reflect"
	"unsafe"

	"github.com/ohler55/ojg"
	"github.com/ohler55/ojg/alt"
)

const (
	strMask   = byte(0x01)
	omitMask  = byte(0x02)
	embedMask = byte(0x04)

	aJustKey appendStatus = iota
	aWrote
	aSkip
	aChanged
)

var numberType = reflect.TypeOf(json.Number(""))

type appendStatus byte

type appendFunc func(fi *finfo, buf []byte, rv reflect.Value, addr uintptr, safe bool) ([]byte, any, appendStatus)

// Field hold information about a struct field.
type finfo struct {
	rt      reflect.Type
	key     string
	kind    reflect.Kind
	elem    *sinfo
	Append  appendFunc
	iAppend appendFunc
	jkey    []byte
	index   []int
	offset  uintptr
}

func (f *finfo) keyLen() int {
	return len(f.jkey)
}

func appendNumber(fi *finfo, buf []byte, rv reflect.Value, addr uintptr, safe bool) ([]byte, any, appendStatus) {
	v := rv.FieldByIndex(fi.index).String()
	if len(v) == 0 {
		v = "0" // the same as encoding/json
	}
	buf = append(buf, fi.jkey...)
	buf = append(buf, v...)

	return buf, nil, aWrote
}

func appendNumberNotEmpty(fi *finfo, buf []byte, rv reflect.Value, addr uintptr, safe bool) ([]byte, any, appendStatus) {
	if rv.FieldByIndex(fi.index).Len() == 0 {
		return buf, nil, aSkip
	}
	return appendNumber(fi, buf, rv, addr, safe)
}

func appendJustKey(fi *finfo, buf []byte, rv reflect.Value, addr uintptr, safe bool) ([]byte, any, appendStatus) {
	v := rv.FieldByIndex(fi.index).Interface()
	buf = append(buf, fi.jkey...)
	return buf, v, aJustKey
}

func appendPtrNotEmpty(fi *finfo, buf []byte, rv reflect.Value, addr uintptr, safe bool) ([]byte, any, appendStatus) {
	v := rv.FieldByIndex(fi.index).Interface()
	if (*[2]uintptr)(unsafe.Pointer(&v))[1] == 0 { // real nil check
		return buf, nil, aSkip
	}
	buf = append(buf, fi.jkey...)
	return buf, v, aJustKey
}

// quotedAppend returns the function that writes a value of type rt in quotes
// or nil if the string option of a json tag does not apply to the type.
func quotedAppend(rt reflect.Type) appendFunc {
	if f, af := whichAppend(rt, false); f != nil || af != nil {
		return nil
	}
	switch rt.Kind() {
	case reflect.Bool:
		return boolAppendFuncs[strMask]
	case reflect.Int:
		return intAppendFuncs[strMask]
	case reflect.Int8:
		return int8AppendFuncs[strMask]
	case reflect.Int16:
		return int16AppendFuncs[strMask]
	case reflect.Int32:
		return int32AppendFuncs[strMask]
	case reflect.Int64:
		return int64AppendFuncs[strMask]
	case reflect.Uint:
		return uintAppendFuncs[strMask]
	case reflect.Uint8:
		return uint8AppendFuncs[strMask]
	case reflect.Uint16:
		return uint16AppendFuncs[strMask]
	case reflect.Uint32:
		return uint32AppendFuncs[strMask]
	case reflect.Uint64:
		return uint64AppendFuncs[strMask]
	case reflect.Float32:
		return float32AppendFuncs[strMask]
	case reflect.Float64:
		return float64AppendFuncs[strMask]
	}
	return nil
}

// appendPtrAsString writes the value a pointer refers to in quotes. A nil
// pointer is left to the nilAppend function.
func appendPtrAsString(nilAppend, quoted appendFunc) appendFunc {
	return func(fi *finfo, buf []byte, rv reflect.Value, addr uintptr, safe bool) ([]byte, any, appendStatus) {
		v := rv.FieldByIndex(fi.index)
		if v.IsNil() {
			return nilAppend(fi, buf, rv, addr, safe)
		}
		return quoted(&finfo{jkey: fi.jkey}, buf, v.Elem(), v.Pointer(), safe)
	}
}

func appendSliceNotEmpty(fi *finfo, buf []byte, rv reflect.Value, addr uintptr, safe bool) ([]byte, any, appendStatus) {
	fv := rv.FieldByIndex(fi.index)
	if fv.Len() == 0 {
		return buf, nil, aSkip
	}
	buf = append(buf, fi.jkey...)
	return buf, fv.Interface(), aJustKey
}

func appendSENString(fi *finfo, buf []byte, rv reflect.Value, addr uintptr, safe bool) ([]byte, any, appendStatus) {
	v := rv.FieldByIndex(fi.index).String()
	buf = append(buf, fi.jkey...)
	buf = ojg.AppendSENString(buf, v, safe)

	return buf, nil, aWrote
}

func appendSENStringNotEmpty(fi *finfo, buf []byte, rv reflect.Value, addr uintptr, safe bool) ([]byte, any, appendStatus) {
	s := rv.FieldByIndex(fi.index).String()
	if len(s) == 0 {
		return buf, nil, aSkip
	}
	buf = append(buf, fi.jkey...)
	buf = ojg.AppendSENString(buf, s, safe)

	return buf, nil, aWrote
}

func whichAppend(rt reflect.Type, omitEmpty bool) (f appendFunc, af appendFunc) {
	v := reflect.New(rt).Elem().Interface()
	switch v.(type) {
	case json.Marshaler:
		if omitEmpty {
			f = appendJSONMarshalerNotEmpty
		} else {
			f = appendJSONMarshaler
		}
	case encoding.TextMarshaler:
		if omitEmpty {
			f = appendTextMarshalerNotEmpty
		} else {
			f = appendTextMarshaler
		}
	case alt.Simplifier:
		if omitEmpty {
			f = appendSimplifierNotEmpty
		} else {
			f = appendSimplifier
		}
	case alt.Genericer:
		if omitEmpty {
			f = appendGenericerNotEmpty
		} else {
			f = appendGenericer
		}
	}
	vp := reflect.New(rt).Interface()
	switch vp.(type) {
	case json.Marshaler:
		af = appendJSONMarshalerAddr
	case encoding.TextMarshaler:
		af = appendTextMarshalerAddr
	case alt.Simplifier:
		af = appendSimplifierAddr
	case alt.Genericer:
		af = appendGenericerAddr
	}
	return
}

// newFinfo creates the info for a field. The omitEmpty argument is for the
// field itself and is also true for one with an omitempty tag. The
// elemOmitEmpty argument is the OmitEmpty option and is used for the fields of
// a struct type that the field refers to.
func newFinfo(f *reflect.StructField, key string, omitEmpty, asString, pretty, embedded, elemOmitEmpty bool) *finfo {
	fi := finfo{
		rt:     f.Type,
		key:    key,
		kind:   f.Type.Kind(),
		index:  f.Index,
		offset: f.Offset,
	}
	var fx byte
	// Check for interfaces first since almost any type can implement one of
	// the supported interfaces.
	ff, af := whichAppend(fi.rt, omitEmpty)
	if ff != nil && af != nil {
		fi.Append = ff
		fi.iAppend = ff
		goto Key
	}
	if omitEmpty {
		fx |= omitMask
	}
	if asString {
		fx |= strMask
	}
	if embedded {
		fx |= embedMask
	}
	switch fi.kind {
	case reflect.Bool:
		fi.Append = boolAppendFuncs[fx]
		fi.iAppend = boolAppendFuncs[fx|embedMask]

	case reflect.Int:
		fi.Append = intAppendFuncs[fx]
		fi.iAppend = intAppendFuncs[fx|embedMask]
	case reflect.Int8:
		fi.Append = int8AppendFuncs[fx]
		fi.iAppend = int8AppendFuncs[fx|embedMask]
	case reflect.Int16:
		fi.Append = int16AppendFuncs[fx]
		fi.iAppend = int16AppendFuncs[fx|embedMask]
	case reflect.Int32:
		fi.Append = int32AppendFuncs[fx]
		fi.iAppend = int32AppendFuncs[fx|embedMask]
	case reflect.Int64:
		fi.Append = int64AppendFuncs[fx]
		fi.iAppend = int64AppendFuncs[fx|embedMask]

	case reflect.Uint:
		fi.Append = uintAppendFuncs[fx]
		fi.iAppend = uintAppendFuncs[fx|embedMask]
	case reflect.Uint8:
		fi.Append = uint8AppendFuncs[fx]
		fi.iAppend = uint8AppendFuncs[fx|embedMask]
	case reflect.Uint16:
		fi.Append = uint16AppendFuncs[fx]
		fi.iAppend = uint16AppendFuncs[fx|embedMask]
	case reflect.Uint32:
		fi.Append = uint32AppendFuncs[fx]
		fi.iAppend = uint32AppendFuncs[fx|embedMask]
	case reflect.Uint64:
		fi.Append = uint64AppendFuncs[fx]
		fi.iAppend = uint64AppendFuncs[fx|embedMask]

	case reflect.Float32:
		fi.Append = float32AppendFuncs[fx]
		fi.iAppend = float32AppendFuncs[fx|embedMask]
	case reflect.Float64:
		fi.Append = float64AppendFuncs[fx]
		fi.iAppend = float64AppendFuncs[fx|embedMask]

	case reflect.String:
		switch {
		case fi.rt == numberType && !asString && omitEmpty:
			fi.Append = appendNumberNotEmpty
		case fi.rt == numberType && !asString:
			fi.Append = appendNumber
		case omitEmpty:
			fi.Append = appendSENStringNotEmpty
		default:
			fi.Append = appendSENString
		}
		fi.iAppend = fi.Append
	case reflect.Struct:
		fi.elem = getTypeStruct(fi.rt, true, elemOmitEmpty)
		fi.Append = appendJustKey
		fi.iAppend = appendJustKey
	case reflect.Pointer:
		et := fi.rt.Elem()
		if et.Kind() == reflect.Pointer {
			et = et.Elem()
		}
		if et.Kind() == reflect.Struct {
			fi.elem = getTypeStruct(et, false, elemOmitEmpty)
		}
		if omitEmpty {
			fi.Append = appendPtrNotEmpty
			fi.iAppend = appendPtrNotEmpty
		} else {
			fi.Append = appendJustKey
			fi.iAppend = appendJustKey
		}
		if asString {
			if qf := quotedAppend(fi.rt.Elem()); qf != nil {
				fi.Append = appendPtrAsString(fi.Append, qf)
				fi.iAppend = fi.Append
			}
		}
	case reflect.Interface:
		if omitEmpty {
			fi.Append = appendPtrNotEmpty
			fi.iAppend = appendPtrNotEmpty
		} else {
			fi.Append = appendJustKey
			fi.iAppend = appendJustKey
		}
	case reflect.Slice, reflect.Array, reflect.Map:
		et := fi.rt.Elem()
		embedded := true
		if et.Kind() == reflect.Pointer {
			embedded = false
			et = et.Elem()
		}
		if et.Kind() == reflect.Struct {
			fi.elem = getTypeStruct(et, embedded, elemOmitEmpty)
		}
		if omitEmpty {
			fi.Append = appendSliceNotEmpty
			fi.iAppend = appendSliceNotEmpty
		} else {
			fi.Append = appendJustKey
			fi.iAppend = appendJustKey
		}
	default: // complex numbers and kinds JSON has no form for, such as func and chan
		fi.Append = appendJustKey
		fi.iAppend = appendJustKey
	}
	if ff != nil { // override
		fi.iAppend = ff
		fi.Append = ff
	}
	if af != nil { // override
		fi.Append = af
	}
Key:
	fi.jkey = ojg.AppendSENKey(fi.jkey, fi.key, false)
	fi.jkey = append(fi.jkey, ':')
	if pretty {
		fi.jkey = append(fi.jkey, ' ')
	}
	return &fi
}
