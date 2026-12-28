// Copyright (c) 2020, Peter Ohler, All rights reserved.

package jp

import (
	"fmt"
	"reflect"
	"sort"
	"strings"

	"github.com/ohler55/ojg"
	"github.com/ohler55/ojg/gen"
)

// Filter is a script used as a filter.
type Filter struct {
	Script
}

// NewFilter creates a new Filter.
func NewFilter(str string) (f *Filter, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = ojg.NewError(r)
		}
	}()
	f = MustNewFilter(str)
	return
}

// MustNewFilter creates a new Filter and panics on error.
func MustNewFilter(str string) (f *Filter) {
	p := &parser{buf: []byte(str)}
	if len(p.buf) <= 3 ||
		p.buf[0] != '[' || p.buf[1] != '?' || p.buf[len(p.buf)-1] != ']' {
		panic(fmt.Errorf("a filter must start with a '[?' and end with ']'"))
	}
	p.buf = p.buf[2 : len(p.buf)-1]
	eq := precedentCorrect(p.readEq())
	eq = reduceGroups(eq, nil)
	if p.pos < len(p.buf) {
		p.raise("not terminated")
	}
	p.checkTest(eq)

	return eq.Filter()
}

// String representation of the filter.
func (f *Filter) String() string {
	return string(f.Append([]byte{}, true, false))
}

// Append a fragment string representation of the fragment to the buffer
// then returning the expanded buffer.
func (f *Filter) Append(buf []byte, _, _ bool) []byte {
	buf = append(buf, "[?"...)
	buf = f.Script.Append(buf)
	buf = append(buf, ']')

	return buf
}

// findMatches checks size elements when $ is root and the filter refers to $,
// since modifying one of them can change root. It returns nil if that is not
// so or only one is to be modified. The elements can then be checked in turn.
func (f *Filter) findMatches(size int, at func(i int) any, root any, one bool) (matches []bool) {
	if !one && f.hasRoot() {
		matches = make([]bool, size)
		for i := range matches {
			matches[i] = f.matchWithRoot(at(i), root)
		}
	}
	return
}

// matched returns true if v, the element at i, is in the matches already found
// or, if matches is nil, matches when $ is root.
func (f *Filter) matched(matches []bool, i int, v, root any) bool {
	if matches != nil {
		return matches[i]
	}
	return f.matchWithRoot(v, root)
}

// remove the elements of value that match when $ is root. The matches are found
// before any are removed since value can be the root or a part of it.
func (f *Filter) remove(value, root any) (out any, changed bool) {
	out = value
	switch tv := value.(type) {
	case []any:
		ns := make([]any, 0, len(tv))
		for _, v := range tv {
			if f.matchWithRoot(v, root) {
				changed = true
			} else {
				ns = append(ns, v)
			}
		}
		if changed {
			out = ns
		}
	case map[string]any:
		var keys []string
		for k, v := range tv {
			if f.matchWithRoot(v, root) {
				keys = append(keys, k)
				changed = true
			}
		}
		for _, k := range keys {
			delete(tv, k)
		}
	case gen.Array:
		ns := make(gen.Array, 0, len(tv))
		for _, v := range tv {
			if f.matchWithRoot(v, root) {
				changed = true
			} else {
				ns = append(ns, v)
			}
		}
		if changed {
			out = ns
		}
	case gen.Object:
		var keys []string
		for k, v := range tv {
			if f.matchWithRoot(v, root) {
				keys = append(keys, k)
				changed = true
			}
		}
		for _, k := range keys {
			delete(tv, k)
		}
	case RemovableIndexed:
		var indices []int
		for i := tv.Size() - 1; i >= 0; i-- {
			if f.matchWithRoot(tv.ValueAtIndex(i), root) {
				indices = append(indices, i)
				changed = true
			}
		}
		for _, i := range indices {
			tv.RemoveValueAtIndex(i)
		}
	case Keyed:
		var keys []string
		for _, key := range tv.Keys() {
			v, _ := tv.ValueForKey(key)
			if f.matchWithRoot(v, root) {
				keys = append(keys, key)
				changed = true
			}
		}
		for _, key := range keys {
			tv.RemoveValueForKey(key)
		}
	default:
		rv := reflect.ValueOf(value)
		switch rv.Kind() {
		case reflect.Slice, reflect.Array:
			// You would think that ns.SetLen() would work in a case like
			// this but it panics as unaddressable so instead the length
			// is calculated and then a second pass is made to assign the
			// new slice values.
			cnt := rv.Len()
			nc := 0
			for i := 0; i < cnt; i++ {
				if f.matchWithRoot(rv.Index(i).Interface(), root) {
					changed = true
				} else {
					nc++
				}
			}
			if changed {
				changed = false
				ni := 0
				ns := reflect.MakeSlice(sliceTypeOf(rv.Type()), nc, nc)
				for i := 0; i < cnt; i++ {
					iv := rv.Index(i)
					if f.matchWithRoot(iv.Interface(), root) {
						changed = true
					} else {
						ns.Index(ni).Set(iv)
						ni++
					}
				}
				out = ns.Interface()
			}
		case reflect.Map:
			var keys []reflect.Value
			for _, k := range rv.MapKeys() {
				if f.matchWithRoot(rv.MapIndex(k).Interface(), root) {
					keys = append(keys, k)
					changed = true
				}
			}
			for _, k := range keys {
				rv.SetMapIndex(k, reflect.Value{})
			}
		}
	}
	return
}

// removeOne removes the first element of value that matches when $ is root.
func (f *Filter) removeOne(value, root any) (out any, changed bool) {
	out = value
	switch tv := value.(type) {
	case []any:
		ns := make([]any, 0, len(tv))
		for _, v := range tv {
			if !changed && f.matchWithRoot(v, root) {
				changed = true
			} else {
				ns = append(ns, v)
			}
		}
		if changed {
			out = ns
		}
	case map[string]any:
		if 0 < len(tv) {
			keys := make([]string, 0, len(tv))
			for k := range tv {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				if f.matchWithRoot(tv[k], root) {
					delete(tv, k)
					changed = true
					break
				}
			}
		}
	case gen.Array:
		ns := make(gen.Array, 0, len(tv))
		for _, v := range tv {
			if !changed && f.matchWithRoot(v, root) {
				changed = true
			} else {
				ns = append(ns, v)
			}
		}
		if changed {
			out = ns
		}
	case gen.Object:
		if 0 < len(tv) {
			keys := make([]string, 0, len(tv))
			for k := range tv {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				if f.matchWithRoot(tv[k], root) {
					delete(tv, k)
					changed = true
					break
				}
			}
		}
	case RemovableIndexed:
		size := tv.Size()
		for i := 0; i < size; i++ {
			v := tv.ValueAtIndex(i)
			if f.matchWithRoot(v, root) {
				tv.RemoveValueAtIndex(i)
				changed = true
				break
			}
		}
	case Keyed:
		keys := tv.Keys()
		sort.Strings(keys)
		for _, key := range keys {
			v, _ := tv.ValueForKey(key)
			if f.matchWithRoot(v, root) {
				tv.RemoveValueForKey(key)
				changed = true
				break
			}
		}
	default:
		rv := reflect.ValueOf(value)
		switch rv.Kind() {
		case reflect.Slice, reflect.Array:
			// You would think that ns.SetLen() would work in a case like
			// this but it panics as unaddressable so instead the length
			// is calculated and then a second pass is made to assign the
			// new slice values.
			cnt := rv.Len()
			nc := 0
			for i := 0; i < cnt; i++ {
				if !changed && f.matchWithRoot(rv.Index(i).Interface(), root) {
					changed = true
				} else {
					nc++
				}
			}
			if changed {
				changed = false
				ni := 0
				ns := reflect.MakeSlice(sliceTypeOf(rv.Type()), nc, nc)
				for i := 0; i < cnt; i++ {
					iv := rv.Index(i)
					if !changed && f.matchWithRoot(iv.Interface(), root) {
						changed = true
					} else {
						ns.Index(ni).Set(iv)
						ni++
					}
				}
				out = ns.Interface()
			}
		case reflect.Map:
			keys := rv.MapKeys()
			sort.Slice(keys, func(i, j int) bool {
				return strings.Compare(keys[i].String(), keys[j].String()) < 0
			})
			for _, k := range keys {
				mv := rv.MapIndex(k)
				if f.matchWithRoot(mv.Interface(), root) {
					rv.SetMapIndex(k, reflect.Value{})
					changed = true
					break
				}
			}
		}
	}
	return
}

func (f *Filter) locate(pp Expr, data, root any, rest Expr, max int) (locs []Expr) {
	ns, lcs := f.evalWithRoot([]any{}, data, root)
	stack, _ := ns.([]any)
	// The matches are in reverse order so walk them from the end.
	if len(rest) == 0 { // last one
		for i := len(lcs) - 1; 0 <= i; i-- {
			locs = locateAppendFrag(locs, pp, lcs[i])
			if 0 < max && max <= len(locs) {
				break
			}
		}
	} else {
		cp := append(pp, nil) // place holder
		for i := len(lcs) - 1; 0 <= i; i-- {
			cp[len(pp)] = lcs[i]
			locs = locateContinueFrag(locs, cp, stack[i], root, rest, max)
			if 0 < max && max <= len(locs) {
				break
			}
		}
	}
	return
}

// Walk each element that matches the filter.
func (f *Filter) Walk(rest, path Expr, nodes []any, cb func(path Expr, nodes []any)) {
	path = append(path, nil)
	root := nodes[0]
	data := nodes[len(nodes)-1]
	nodes = append(nodes, nil)
	switch tv := data.(type) {
	case []any:
		for i, v := range tv {
			if f.matchWithRoot(v, root) {
				path[len(path)-1] = Nth(i)
				nodes[len(nodes)-1] = v
				if 0 < len(rest) {
					rest[0].Walk(rest[1:], path, nodes, cb)
				} else {
					cb(path, nodes)
				}
			}
		}
	case Indexed:
		size := tv.Size()
		for i := 0; i < size; i++ {
			v := tv.ValueAtIndex(i)
			if f.matchWithRoot(v, root) {
				path[len(path)-1] = Nth(i)
				nodes[len(nodes)-1] = v
				if 0 < len(rest) {
					rest[0].Walk(rest[1:], path, nodes, cb)
				} else {
					cb(path, nodes)
				}
			}
		}
	case gen.Array:
		for i, v := range tv {
			if f.matchWithRoot(v, root) {
				path[len(path)-1] = Nth(i)
				nodes[len(nodes)-1] = v
				if 0 < len(rest) {
					rest[0].Walk(rest[1:], path, nodes, cb)
				} else {
					cb(path, nodes)
				}
			}
		}
	case map[string]any:
		if 0 < len(tv) {
			keys := make([]string, 0, len(tv))
			for k := range tv {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				if f.matchWithRoot(tv[k], root) {
					path[len(path)-1] = Child(k)
					nodes[len(nodes)-1] = tv[k]
					if 0 < len(rest) {
						rest[0].Walk(rest[1:], path, nodes, cb)
					} else {
						cb(path, nodes)
					}
				}
			}
		}
	case gen.Object:
		if 0 < len(tv) {
			keys := make([]string, 0, len(tv))
			for k := range tv {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				if f.matchWithRoot(tv[k], root) {
					path[len(path)-1] = Child(k)
					nodes[len(nodes)-1] = tv[k]
					if 0 < len(rest) {
						rest[0].Walk(rest[1:], path, nodes, cb)
					} else {
						cb(path, nodes)
					}
				}
			}
		}
	case Keyed:
		keys := tv.Keys()
		sort.Strings(keys)
		for _, key := range keys {
			v, _ := tv.ValueForKey(key)
			if f.matchWithRoot(v, root) {
				path[len(path)-1] = Child(key)
				nodes[len(nodes)-1] = v
				if 0 < len(rest) {
					rest[0].Walk(rest[1:], path, nodes, cb)
				} else {
					cb(path, nodes)
				}
			}
		}
	default:
		rv := reflect.ValueOf(tv)
		switch rv.Kind() {
		case reflect.Slice, reflect.Array:
			cnt := rv.Len()
			for i := 0; i < cnt; i++ {
				v := rv.Index(i).Interface()
				if f.matchWithRoot(v, root) {
					path[len(path)-1] = Nth(i)
					nodes[len(nodes)-1] = v
					if 0 < len(rest) {
						rest[0].Walk(rest[1:], path, nodes, cb)
					} else {
						cb(path, nodes)
					}
				}
			}
		case reflect.Map:
			keys := rv.MapKeys()
			sort.Slice(keys, func(i, j int) bool {
				return strings.Compare(keys[i].String(), keys[j].String()) < 0
			})
			for _, k := range keys {
				mv := rv.MapIndex(k)
				v := mv.Interface()
				if f.matchWithRoot(v, root) {
					path[len(path)-1] = Child(k.String())
					nodes[len(nodes)-1] = v
					if 0 < len(rest) {
						rest[0].Walk(rest[1:], path, nodes, cb)
					} else {
						cb(path, nodes)
					}
				}
			}
		}
	}
}
