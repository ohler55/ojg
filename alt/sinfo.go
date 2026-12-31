// Copyright (c) 2021, Peter Ohler, All rights reserved.

package alt

import (
	"bytes"
	"reflect"
	"sort"
	"strings"
	"sync"
	"unsafe"

	"github.com/ohler55/ojg"
)

const (
	maskByTag  = byte(0x01)
	maskExact  = byte(0x02) // exact key vs lowwer case first letter
	maskNested = byte(0x04)
	maskSet    = byte(0x08)
)

// sinfo holds reflect information about a struct.
type sinfo struct {
	rt     reflect.Type
	fields [8][]*finfo
}

var (
	structMut sync.Mutex
	// Keyed by the pointer to the type.
	structMap      = map[uintptr]*sinfo{}
	structEmptyMap = map[uintptr]*sinfo{}
)

func (si *sinfo) getFields(o *ojg.Options) []*finfo {
	var index byte
	if o.NestEmbed {
		index |= maskNested
	}
	if o.UseTags {
		index |= maskByTag
	} else if o.KeyExact {
		index |= maskExact
	}
	return si.fields[index]
}

// getSinfo gets the struct information for the provided value. This is use
// internally and is not expected to be used externally.
func getSinfo(v any, omitEmpty bool) (st *sinfo) {
	x := (*[2]uintptr)(unsafe.Pointer(&v))[0]
	sm := structMap
	if omitEmpty {
		sm = structEmptyMap
	}
	structMut.Lock()
	defer structMut.Unlock()
	if st = sm[x]; st != nil {
		return
	}
	return buildStruct(reflect.TypeOf(v), x, omitEmpty)
}

func buildStruct(rt reflect.Type, x uintptr, omitEmpty bool) (st *sinfo) {
	st = &sinfo{rt: rt}
	if omitEmpty {
		structEmptyMap[x] = st
	} else {
		structMap[x] = st
	}
	for u := byte(0); u < maskSet; u++ {
		if (maskByTag&u) != 0 && (maskExact&u) != 0 { // reuse previously built
			st.fields[u] = st.fields[u & ^maskExact]
			continue
		}
		st.fields[u] = buildFields(st.rt, u, omitEmpty)
	}
	return
}

func buildFields(rt reflect.Type, u byte, omitEmpty bool) (fa []*finfo) {
	switch {
	case (maskByTag & u) != 0:
		fa = buildTagFields(rt, (maskNested&u) == 0, omitEmpty)
	case (maskExact & u) != 0:
		fa = buildExactFields(rt, (maskNested&u) == 0, omitEmpty)
	default:
		fa = buildLowFields(rt, (maskNested&u) == 0, omitEmpty)
	}
	fa = dominantFields(rt, fa, (maskByTag&u) != 0)
	sort.Slice(fa, func(i, j int) bool { return 0 > strings.Compare(fa[i].key, fa[j].key) })
	return
}

func buildTagFields(rt reflect.Type, nested, omitEmpty bool) (fa []*finfo) {
	for i := rt.NumField() - 1; 0 <= i; i-- {
		f := rt.Field(i)
		tag := f.Tag.Get("json")
		if tag == "-" {
			continue
		}
		flatten := nested && (!hasTagName(tag) || !f.IsExported())
		if skipField(&f, flatten) {
			continue
		}
		var fx byte
		if f.Anonymous && flatten && isEmbeddedStruct(f.Type) {
			if f.Type.Kind() == reflect.Pointer {
				for _, fi := range buildTagFields(f.Type.Elem(), nested, omitEmpty) {
					fi.index = append([]int{i}, fi.index...)
					fi.value = skipNilEmbed(fi.ivalue)
					fi.ivalue = fi.value
					fa = append(fa, fi)
				}
			} else {
				for _, fi := range buildTagFields(f.Type, nested, omitEmpty) {
					fi.index = append([]int{i}, fi.index...)
					fi.offset += f.Offset
					fa = append(fa, fi)
				}
			}
		} else {
			omitZero := false
			key := f.Name
			if tag, ok := f.Tag.Lookup("json"); ok && 0 < len(tag) {
				parts := strings.Split(tag, ",")
				switch parts[0] {
				case "":
					key = f.Name
				default:
					key = parts[0]
				}
				for _, p := range parts[1:] {
					switch p {
					case "omitempty":
						fx |= omitMask
					case "omitzero":
						omitZero = true
					case "string":
						fx |= strMask
					}
				}
			}
			fi := newFinfo(&f, key, fx)
			if omitZero {
				at, of := ojg.ZeroFuncs(f.Type)
				value, ivalue := fi.value, fi.ivalue
				fi.value = func(fi *finfo, rv reflect.Value, addr uintptr) (any, reflect.Value, bool) {
					if at(unsafe.Pointer(addr + fi.offset)) {
						return nil, nilValue, true
					}
					return value(fi, rv, addr)
				}
				fi.ivalue = func(fi *finfo, rv reflect.Value, addr uintptr) (any, reflect.Value, bool) {
					if of(rv.FieldByIndex(fi.index)) {
						return nil, nilValue, true
					}
					return ivalue(fi, rv, addr)
				}
			}
			fa = append(fa, fi)
		}
	}
	return
}

func buildExactFields(rt reflect.Type, nested, omitEmpty bool) (fa []*finfo) {
	for i := rt.NumField() - 1; 0 <= i; i-- {
		f := rt.Field(i)
		if skipField(&f, nested) {
			continue
		}
		switch {
		case f.Anonymous && nested && isEmbeddedStruct(f.Type):
			if f.Type.Kind() == reflect.Pointer {
				for _, fi := range buildExactFields(f.Type.Elem(), nested, omitEmpty) {
					fi.index = append([]int{i}, fi.index...)
					fi.value = skipNilEmbed(fi.ivalue)
					fi.ivalue = fi.value
					fa = append(fa, fi)
				}
			} else {
				for _, fi := range buildExactFields(f.Type, nested, omitEmpty) {
					fi.index = append([]int{i}, fi.index...)
					fi.offset += f.Offset
					fa = append(fa, fi)
				}
			}
		case omitEmpty:
			fa = append(fa, newFinfo(&f, f.Name, omitMask))
		default:
			fa = append(fa, newFinfo(&f, f.Name, 0x00))
		}
	}
	return
}

func buildLowFields(rt reflect.Type, nested, omitEmpty bool) (fa []*finfo) {
	for i := rt.NumField() - 1; 0 <= i; i-- {
		f := rt.Field(i)
		if skipField(&f, nested) {
			continue
		}
		name := []byte(f.Name)
		if f.Anonymous && nested && isEmbeddedStruct(f.Type) {
			if f.Type.Kind() == reflect.Pointer {
				for _, fi := range buildLowFields(f.Type.Elem(), nested, omitEmpty) {
					fi.index = append([]int{i}, fi.index...)
					fi.value = skipNilEmbed(fi.ivalue)
					fi.ivalue = fi.value
					fa = append(fa, fi)
				}
			} else {
				for _, fi := range buildLowFields(f.Type, nested, omitEmpty) {
					fi.index = append([]int{i}, fi.index...)
					fi.offset += f.Offset
					fa = append(fa, fi)
				}
			}
		} else {
			if 3 < len(name) {
				if name[0] < 0x80 {
					name[0] |= 0x20
				}
			} else {
				name = bytes.ToLower(name)
			}
			if omitEmpty {
				fa = append(fa, newFinfo(&f, string(name), omitMask))
			} else {
				fa = append(fa, newFinfo(&f, string(name), 0x00))
			}
		}
	}
	return
}

// isEmbeddedStruct returns true if the fields of an embedded field of type rt
// are decomposed in place of the field itself. That is only the case for a
// struct or a pointer to a struct. Any other embedded type, such as
// `type Count int`, is decomposed as a field named after the type, the same
// as encoding/json does.
// skipField reports whether a struct field is left out, the same as for
// encoding/json. An unexported field is left out unless it is an embedded
// struct, or a pointer to one, that is flattened. The exported fields of
// that struct are then used in its place.
func skipField(f *reflect.StructField, flatten bool) bool {
	return !f.IsExported() && !(flatten && f.Anonymous && isEmbeddedStruct(f.Type))
}

// hasTagName returns true if a json tag gives a field name. As with
// encoding/json, an exported embedded struct with a name in its json tag is
// not flattened but used as a field with that name. An unexported one can
// not be read or set as a value so its fields are still flattened.
func hasTagName(tag string) bool {
	name, _, _ := strings.Cut(tag, ",")
	return 0 < len(name)
}

func isEmbeddedStruct(rt reflect.Type) bool {
	if rt.Kind() == reflect.Pointer {
		rt = rt.Elem()
	}
	return rt.Kind() == reflect.Struct
}

// skipNilEmbed wraps the value function of a field reached through an
// embedded pointer so that the field is omitted when that pointer is nil
// instead of panicking, the same as encoding/json does.
func skipNilEmbed(vf valFunc) valFunc {
	return func(fi *finfo, rv reflect.Value, addr uintptr) (any, reflect.Value, bool) {
		if _, err := rv.FieldByIndexErr(fi.index); err != nil {
			return nil, nilValue, true
		}
		return vf(fi, rv, addr)
	}
}

// dominantFields removes the fields that are hidden by another field with the
// same key. That happens when a field of an embedded struct has the same key
// as a field of the outer struct or of another embedded struct. The rules are
// the same as for encoding/json. The field with the shortest index (the least
// nested) wins. If more than one field has that depth then a field with a
// json tag name wins when byTag is true and it is the only one. Otherwise all
// the fields with that key are dropped.
func dominantFields(rt reflect.Type, fa []*finfo, byTag bool) []*finfo {
	groups := make(map[string][]*finfo, len(fa))
	for _, fi := range fa {
		groups[fi.key] = append(groups[fi.key], fi)
	}
	if len(groups) == len(fa) {
		return fa
	}
	keep := fa[:0]
	for _, fi := range fa {
		if dominantField(rt, groups[fi.key], byTag) == fi {
			keep = append(keep, fi)
		}
	}
	return keep
}

func dominantField(rt reflect.Type, group []*finfo, byTag bool) (dom *finfo) {
	if len(group) == 1 {
		return group[0]
	}
	depth := len(group[0].index)
	for _, fi := range group[1:] {
		if len(fi.index) < depth {
			depth = len(fi.index)
		}
	}
	var top []*finfo
	for _, fi := range group {
		if len(fi.index) == depth {
			top = append(top, fi)
		}
	}
	if len(top) == 1 {
		return top[0]
	}
	if byTag {
		for _, fi := range top {
			if tag, _, _ := strings.Cut(rt.FieldByIndex(fi.index).Tag.Get("json"), ","); 0 < len(tag) {
				if dom != nil {
					return nil
				}
				dom = fi
			}
		}
	}
	return dom
}
