// Copyright (c) 2022, Peter Ohler, All rights reserved.

package jp

import (
	"fmt"
	"reflect"
	"sort"
	"strings"

	"github.com/ohler55/ojg"
	"github.com/ohler55/ojg/gen"
)

// MustModify modifies matching nodes and panics on an expression error. In
// go, maps can be modified in place as the map itself is modified. Slice
// elements can be replaced in place but elements can not be added or removed
// without potentially needing to replace the original slice with a new
// one. This function and the other jp.Modify functions allow a slice to be
// replaced by stopping at the parent of the target slice and applying a
// modifier function to the target which is then replaced in the
// parent. Without that functionality slice element can only be replaced.
//
// Modified elements replace the original element in the data. The modified
// data is returned. Unless the data is a slice and modified the returned data
// will be the same object as the original. The modifier function will be
// called with the elements that match the path and should return the original
// element or if altered the altered value along with setting the returned
// changed value to true.
func (x Expr) MustModify(data any, modifier func(element any) (altered any, changed bool)) any {
	return x.modify(data, modifier, false)
}

// MustModifyOne modifies matching nodes and panics on an expression error.
// Modified elements replace the original element in the data. The modified
// data is returned. Unless the data is a slice and modified the returned data
// will be the same object as the original. The modifier function will be
// called with the elements that match the path and should return the original
// element or if altered the altered value along with setting the returned
// changed value to true. The function returns after the first modification.
func (x Expr) MustModifyOne(data any, modifier func(element any) (altered any, changed bool)) any {
	return x.modify(data, modifier, true)
}

// Modify modifies matching nodes and panics on an expression error.  Modified
// elements replace the original element in the data. The modified data is
// returned. Unless the data is a slice and modified the returned data will be
// the same object as the original. The modifier function will be called with
// the elements that match the path and should return the original element or
// if altered the altered value along with setting the returned changed value
// to true.
func (x Expr) Modify(data any, modifier func(element any) (altered any, changed bool)) (result any, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = ojg.NewError(r)
		}
	}()
	result = x.modify(data, modifier, false)

	return
}

// ModifyOne modifies matching nodes and panics on an expression error.
// Modified elements replace the original element in the data. The modified
// data is returned. Unless the data is a slice and modified the returned data
// will be the same object as the original. The modifier function will be
// called with the elements that match the path and should return the original
// element or if altered the altered value along with setting the returned
// changed value to true. The function returns after the first modification.
func (x Expr) ModifyOne(data any, modifier func(element any) (altered any, changed bool)) (result any, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = ojg.NewError(r)
		}
	}()
	result = x.modify(data, modifier, true)

	return
}

func (x Expr) modify(data any, modifier func(element any) (altered any, changed bool), one bool) any {
	if len(x) == 0 {
		panic("can not modify with an empty expression")
	}
	switch x[len(x)-1].(type) {
	case Descent, MixedUnion:
		ta := strings.Split(fmt.Sprintf("%T", x[len(x)-1]), ".")
		panic(fmt.Sprintf("can not modify with an expression where the last fragment is a %s",
			ta[len(ta)-1]))
	}
	wx := make(Expr, len(x)+1)
	copy(wx[1:], x)
	wx[0] = Nth(0)
	wrap := []any{data}
	var (
		v    any
		prev any
	)
	stack := make([]any, 0, 64)
	stack = append(stack, wrap)

	f := wx[0]
	fi := fragIndex(0) // frag index
	stack = append(stack, fi)

done:
	for 1 < len(stack) {
		prev = stack[len(stack)-2]
		if ii, up := prev.(fragIndex); up {
			stack[len(stack)-1] = nil
			stack = stack[:len(stack)-1]
			fi = ii & fragIndexMask
			f = wx[fi]
			continue
		}
		stack[len(stack)-2] = stack[len(stack)-1]
		stack[len(stack)-1] = nil
		stack = stack[:len(stack)-1]
		base := len(stack)

		switch tf := f.(type) {
		case Child:
			var has bool
			key := string(tf)
			switch tv := prev.(type) {
			case map[string]any:
				if v, has = tv[key]; has {
					if int(fi) == len(wx)-1 { // last one
						if nv, changed := modifier(v); changed {
							tv[key] = nv
							if one && changed {
								break done
							}
						}
					} else {
						stack = stackAddValue(stack, v)
					}
				}
			case Keyed:
				if v, has = tv.ValueForKey(key); has {
					if int(fi) == len(wx)-1 { // last one
						if nv, changed := modifier(v); changed {
							tv.SetValueForKey(key, nv)
							if one && changed {
								break done
							}
						}

					} else {
						stack = stackAddValue(stack, v)
					}
				}
			case gen.Object:
				if v, has = tv[key]; has {
					if int(fi) == len(wx)-1 { // last one
						if nv, changed := modifier(v); changed {
							tv[key] = nv.(gen.Node)
							if one && changed {
								break done
							}
						}
					} else {
						switch v.(type) {
						case gen.Object, gen.Array:
							stack = append(stack, v)
						}
					}
				}
			default:
				if v, has = reflectGetChild(tv, key); has {
					if int(fi) == len(wx)-1 { // last one
						if nv, changed := modifier(v); changed {
							reflectSetChild(tv, key, nv)
							if one && changed {
								break done
							}
						}
					} else {
						stack = stackAddValue(stack, v)
					}
				}
			}
		case Nth:
			i := int(tf)
			switch tv := prev.(type) {
			case []any:
				if i < 0 {
					i = len(tv) + i
				}
				if 0 <= i && i < len(tv) {
					if int(fi) == len(wx)-1 { // last one
						if nv, changed := modifier(tv[i]); changed {
							tv[i] = nv
							if one && changed {
								break done
							}
						}
					} else {
						stack = stackAddValue(stack, tv[i])
					}
				}
			case Indexed:
				size := tv.Size()
				if i < 0 {
					i = size + i
				}
				if 0 <= i && i < size {
					v = tv.ValueAtIndex(i)
					if int(fi) == len(wx)-1 { // last one
						if nv, changed := modifier(v); changed {
							tv.SetValueAtIndex(i, nv)
							if one && changed {
								break done
							}
						}
					} else {
						stack = stackAddValue(stack, v)
					}
				}
			case gen.Array:
				if i < 0 {
					i = len(tv) + i
				}
				if 0 <= i && i < len(tv) {
					if int(fi) == len(wx)-1 { // last one
						if nv, changed := modifier(tv[i]); changed {
							tv[i] = nv.(gen.Node)
							if one && changed {
								break done
							}
						}
					} else {
						v = tv[i]
						switch v.(type) {
						case gen.Object, gen.Array:
							stack = append(stack, v)
						}
					}
				}
			default:
				var has bool
				if v, has = reflectGetNth(tv, i); has {
					if int(fi) == len(wx)-1 { // last one
						if nv, changed := modifier(v); changed {
							reflectSetNth(tv, i, nv)
							if one && changed {
								break done
							}
						}
					} else {
						stack = stackAddValue(stack, v)
					}
				}
			}
		case Wildcard:
			switch tv := prev.(type) {
			case map[string]any:
				var k string
				if int(fi) == len(wx)-1 { // last one
					for k = range tv {
						if nv, changed := modifier(tv[k]); changed {
							tv[k] = nv
							if one && changed {
								break done
							}
						}
					}
				} else {
					for _, v = range tv {
						stack = stackAddValue(stack, v)
					}
				}
			case []any:
				if int(fi) == len(wx)-1 { // last one
					for i := range tv {
						if nv, changed := modifier(tv[i]); changed {
							tv[i] = nv
							if one && changed {
								break done
							}
						}
					}
				} else {
					for _, v = range tv {
						stack = stackAddValue(stack, v)
					}
				}
			case Keyed:
				if int(fi) == len(wx)-1 { // last one
					for _, k := range tv.Keys() {
						v, _ = tv.ValueForKey(k)
						if nv, changed := modifier(v); changed {
							tv.SetValueForKey(k, nv)
							if one && changed {
								break done
							}
						}
					}
				} else {
					for _, k := range tv.Keys() {
						v, _ = tv.ValueForKey(k)
						stack = stackAddValue(stack, v)
					}
				}
			case Indexed:
				size := tv.Size()
				if int(fi) == len(wx)-1 { // last one
					for i := 0; i < size; i++ {
						if nv, changed := modifier(tv.ValueAtIndex(i)); changed {
							tv.SetValueAtIndex(i, nv)
							if one && changed {
								break done
							}
						}
					}
				} else {
					for i := 0; i < size; i++ {
						stack = stackAddValue(stack, tv.ValueAtIndex(i))
					}
				}
			case gen.Object:
				var k string
				if int(fi) == len(wx)-1 { // last one
					for k = range tv {
						if nv, changed := modifier(tv[k]); changed {
							tv[k] = nv.(gen.Node)
							if one && changed {
								break done
							}
						}
					}
				} else {
					for _, v = range tv {
						switch v.(type) {
						case gen.Object, gen.Array:
							stack = append(stack, v)
						}
					}
				}
			case gen.Array:
				if int(fi) == len(wx)-1 { // last one
					for i := range tv {
						if nv, changed := modifier(tv[i]); changed {
							tv[i] = nv.(gen.Node)
							if one && changed {
								break done
							}
						}
					}
				} else {
					for _, v = range tv {
						switch v.(type) {
						case gen.Object, gen.Array:
							stack = append(stack, v)
						}
					}
				}
			default:
				if int(fi) == len(wx)-1 { // last one
					rv := reflect.ValueOf(tv)
					switch rv.Kind() {
					case reflect.Slice:
						cnt := rv.Len()
						for i := 0; i < cnt; i++ {
							iv := rv.Index(i)
							if nv, changed := modifier(iv.Interface()); changed {
								iv.Set(reflect.ValueOf(nv))
								if one && changed {
									break done
								}
							}
						}
					case reflect.Map:
						keys := rv.MapKeys()
						sort.Slice(keys, func(i, j int) bool {
							return strings.Compare(keys[i].String(), keys[j].String()) < 0
						})
						for _, k := range keys {
							ev := rv.MapIndex(k)
							if nv, changed := modifier(ev.Interface()); changed {
								reflectSetKey(rv, k, nv)
								if one && changed {
									break done
								}
							}
						}
					}
				} else {
					// The values are in reverse order already.
					got := reflectGetWild(tv)
					for i := len(got) - 1; 0 <= i; i-- {
						stack = stackAddValue(stack, got[i])
					}
				}
			}
		case Union:
			for _, u := range tf {
				switch tu := u.(type) {
				case string:
					var has bool
					switch tv := prev.(type) {
					case map[string]any:
						if v, has = tv[tu]; has {
							if int(fi) == len(wx)-1 { // last one
								if nv, changed := modifier(v); changed {
									tv[tu] = nv
									if one && changed {
										break done
									}
								}
							} else {
								stack = stackAddValue(stack, v)
							}
						}
					case Keyed:
						if v, has = tv.ValueForKey(tu); has {
							if int(fi) == len(wx)-1 { // last one
								if nv, changed := modifier(v); changed {
									tv.SetValueForKey(tu, nv)
									if one && changed {
										break done
									}
								}
							} else {
								stack = stackAddValue(stack, v)
							}
						}
					case gen.Object:
						if v, has = tv[tu]; has {
							if int(fi) == len(wx)-1 { // last one
								if nv, changed := modifier(v); changed {
									tv[tu] = nv.(gen.Node)
									if one && changed {
										break done
									}
								}
							} else {
								switch v.(type) {
								case gen.Object, gen.Array:
									stack = append(stack, v)
								}
							}
						}
					default:
						var has bool
						if v, has = reflectGetChild(tv, tu); has {
							if int(fi) == len(wx)-1 { // last one
								if nv, changed := modifier(v); changed {
									reflectSetChild(tv, tu, nv)
									if one && changed {
										break done
									}
								}
							} else {
								stack = stackAddValue(stack, v)
							}
						}
					}
				case int64:
					i := int(tu)
					switch tv := prev.(type) {
					case []any:
						if i < 0 {
							i = len(tv) + i
						}
						if 0 <= i && i < len(tv) {
							v = tv[i]
							if int(fi) == len(wx)-1 { // last one
								if nv, changed := modifier(v); changed {
									tv[i] = nv
									if one && changed {
										break done
									}
								}
							} else {
								stack = stackAddValue(stack, v)
							}
						}
					case Indexed:
						size := tv.Size()
						if i < 0 {
							i = size + i
						}
						if 0 <= i && i < size {
							v = tv.ValueAtIndex(i)
							if int(fi) == len(wx)-1 { // last one
								if nv, changed := modifier(v); changed {
									tv.SetValueAtIndex(i, nv)
									if one && changed {
										break done
									}
								}
							} else {
								stack = stackAddValue(stack, v)
							}
						}
					case gen.Array:
						if i < 0 {
							i = len(tv) + i
						}
						if 0 <= i && i < len(tv) {
							if int(fi) == len(wx)-1 { // last one
								if nv, changed := modifier(tv[i]); changed {
									tv[i] = nv.(gen.Node)
									if one && changed {
										break done
									}
								}
							} else {
								v = tv[i]
								switch v.(type) {
								case gen.Object, gen.Array:
									stack = append(stack, v)
								}
							}
						}
					default:
						if int(fi) == len(wx)-1 { // last one
							rv := reflect.ValueOf(tv)
							if rv.Kind() == reflect.Slice {
								cnt := rv.Len()
								if i < 0 {
									i = cnt + i
								}
								if 0 <= i && i < cnt {
									iv := rv.Index(i)
									if nv, changed := modifier(iv.Interface()); changed {
										iv.Set(reflect.ValueOf(nv))
										if one && changed {
											break done
										}
									}
								}
							}
						} else {
							var has bool
							if v, has = reflectGetNth(tv, i); has {
								stack = stackAddValue(stack, v)
							}
						}
					}
				}
			}
		case Slice:
			switch tv := prev.(type) {
			case []any:
				if start, end, step := tf.startEndStep(len(tv)); step != 0 {
					if 0 < step {
						for i := start; i <= end; i += step {
							v = tv[i]
							if int(fi) == len(wx)-1 { // last one
								if nv, changed := modifier(v); changed {
									tv[i] = nv
									if one && changed {
										break done
									}
								}
							} else {
								switch v.(type) {
								case map[string]any, []any, gen.Object, gen.Array, Keyed, Indexed:
									stack = append(stack, v)
								}
							}
						}
					} else {
						for i := start; end <= i; i += step {
							v = tv[i]
							if int(fi) == len(wx)-1 { // last one
								if nv, changed := modifier(v); changed {
									tv[i] = nv
									if one && changed {
										break done
									}
								}
							} else {
								switch v.(type) {
								case map[string]any, []any, gen.Object, gen.Array, Keyed, Indexed:
									stack = append(stack, v)
								}
							}
						}
					}
				}
			case Indexed:
				if start, end, step := tf.startEndStep(tv.Size()); step != 0 {
					if 0 < step {
						for i := start; i <= end; i += step {
							v = tv.ValueAtIndex(i)
							if int(fi) == len(wx)-1 { // last one
								if nv, changed := modifier(v); changed {
									tv.SetValueAtIndex(i, nv)
									if one && changed {
										break done
									}
								}
							} else {
								switch v.(type) {
								case map[string]any, []any, gen.Object, gen.Array, Keyed, Indexed:
									stack = append(stack, v)
								}
							}
						}
					} else {
						for i := start; end <= i; i += step {
							v = tv.ValueAtIndex(i)
							if int(fi) == len(wx)-1 { // last one
								if nv, changed := modifier(v); changed {
									tv.SetValueAtIndex(i, nv)
									if one && changed {
										break done
									}
								}
							} else {
								switch v.(type) {
								case map[string]any, []any, gen.Object, gen.Array, Keyed, Indexed:
									stack = append(stack, v)
								}
							}
						}
					}
				}
			case gen.Array:
				if start, end, step := tf.startEndStep(len(tv)); step != 0 {
					if 0 < step {
						for i := start; i <= end; i += step {
							if int(fi) == len(wx)-1 { // last one
								if nv, changed := modifier(tv[i]); changed {
									tv[i] = nv.(gen.Node)
									if one && changed {
										break done
									}
								}
							} else {
								v = tv[i]
								switch v.(type) {
								case gen.Object, gen.Array:
									stack = append(stack, v)
								}
							}
						}
					} else {
						for i := start; end <= i; i += step {
							if int(fi) == len(wx)-1 { // last one
								if nv, changed := modifier(tv[i]); changed {
									tv[i] = nv.(gen.Node)
									if one && changed {
										break done
									}
								}
							} else {
								v = tv[i]
								switch v.(type) {
								case gen.Object, gen.Array:
									stack = append(stack, v)
								}
							}
						}
					}
				}
			default:
				if int(fi) == len(wx)-1 {
					rv := reflect.ValueOf(tv)
					if rv.Kind() == reflect.Slice {
						if start, end, step := tf.startEndStep(rv.Len()); step != 0 {
							if 0 < step {
								for i := start; i <= end; i += step {
									iv := rv.Index(i)
									if nv, changed := modifier(iv.Interface()); changed {
										iv.Set(reflect.ValueOf(nv))
										if one && changed {
											break done
										}
									}
								}
							} else {
								for i := start; end <= i; i += step {
									iv := rv.Index(i)
									if nv, changed := modifier(iv.Interface()); changed {
										iv.Set(reflect.ValueOf(nv))
										if one && changed {
											break done
										}
									}
								}
							}
						}
					}
				} else {
					// The values are in reverse order already.
					got := reflectGetSlice(tv, tf)
					for i := len(got) - 1; 0 <= i; i-- {
						stack = stackAddValue(stack, got[i])
					}
				}
			}
		case MixedUnion:
			// A MixedUnion can not be the last fragment so only follow on.
			got := tf.get(prev, data)
			for i := len(got) - 1; 0 <= i; i-- {
				stack = stackAddValue(stack, got[i])
			}
		case *Filter:
			if int(fi) == len(wx)-1 { // last one
				switch tv := prev.(type) {
				case []any:
					matches := tf.findMatches(len(tv), func(i int) any { return tv[i] }, data, one)
					for i, vv := range tv {
						if tf.matched(matches, i, vv, data) {
							if nv, changed := modifier(vv); changed {
								tv[i] = nv
								if one && changed {
									break done
								}
							}
						}
					}
				case Indexed:
					size := tv.Size()
					matches := tf.findMatches(size, tv.ValueAtIndex, data, one)
					for i := 0; i < size; i++ {
						v = tv.ValueAtIndex(i)
						if tf.matched(matches, i, v, data) {
							if nv, changed := modifier(v); changed {
								tv.SetValueAtIndex(i, nv)
								if one && changed {
									break done
								}
							}
						}
					}
				case Keyed:
					var keys []string
					if !isNil(tv) {
						keys = tv.Keys()
					}
					if reflect.TypeOf(tv).Kind() == reflect.Map {
						// A map has no order of its own, so use the same one as for other maps.
						sort.Strings(keys)
					}
					matches := tf.findMatches(len(keys), func(i int) any {
						kv, _ := tv.ValueForKey(keys[i])
						return kv
					}, data, one)
					for i, k := range keys {
						v, _ = tv.ValueForKey(k)
						if tf.matched(matches, i, v, data) {
							if nv, changed := modifier(v); changed {
								tv.SetValueForKey(k, nv)
								if one && changed {
									break done
								}
							}
						}
					}
				case gen.Array:
					matches := tf.findMatches(len(tv), func(i int) any { return tv[i] }, data, one)
					for i, vv := range tv {
						if tf.matched(matches, i, vv, data) {
							if nv, changed := modifier(vv); changed {
								tv[i] = nv.(gen.Node)
								if one && changed {
									break done
								}
							}
						}
					}
				default:
					rv := reflect.ValueOf(tv)
					switch rv.Kind() {
					case reflect.Slice:
						cnt := rv.Len()
						matches := tf.findMatches(cnt, func(i int) any { return rv.Index(i).Interface() }, data, one)
						for i := 0; i < cnt; i++ {
							iv := rv.Index(i)
							vv := iv.Interface()
							if tf.matched(matches, i, vv, data) {
								if nv, changed := modifier(vv); changed {
									iv.Set(reflect.ValueOf(nv))
									if one && changed {
										break done
									}
								}
							}
						}
					case reflect.Map:
						keys := rv.MapKeys()
						sort.Slice(keys, func(i, j int) bool {
							return strings.Compare(keys[i].String(), keys[j].String()) < 0
						})
						matches := tf.findMatches(len(keys), func(i int) any { return rv.MapIndex(keys[i]).Interface() }, data, one)
						for i, k := range keys {
							ev := rv.MapIndex(k)
							vv := ev.Interface()
							if tf.matched(matches, i, vv, data) {
								if nv, changed := modifier(vv); changed {
									reflectSetKey(rv, k, nv)
									if one && changed {
										break done
									}
								}
							}
						}
					}
				}
			} else {
				ns, _ := tf.evalWithRoot(stack, prev, data)
				stack, _ = ns.([]any)
			}
		case Descent:
			di, _ := stack[len(stack)-1].(fragIndex)
			// first pass expands, second continues evaluation
			if (di & descentFlag) == 0 {
				if (di & descentChildFlag) == 0 {
					// Every value matched by the fragment before the descent shares
					// this index. Leave a copy for the values still on the stack so
					// they get a first pass too.
					stack = append(stack, di)
				}
				switch tv := prev.(type) {
				case map[string]any:
					// Put prev back and slide fi.
					stack[len(stack)-1] = prev
					stack = append(stack, di|descentFlag)
					for _, v = range tv {
						stack = descentAddValue(stack, v, fi)
					}
				case []any:
					// Put prev back and slide fi.
					stack[len(stack)-1] = prev
					stack = append(stack, di|descentFlag)
					for i := len(tv) - 1; 0 <= i; i-- {
						stack = descentAddValue(stack, tv[i], fi)
					}
				case Keyed:
					// Put prev back and slide fi.
					stack[len(stack)-1] = prev
					stack = append(stack, di|descentFlag)
					for _, k := range tv.Keys() {
						v, _ = tv.ValueForKey(k)
						stack = descentAddValue(stack, v, fi)
					}
				case Indexed:
					// Put prev back and slide fi.
					stack[len(stack)-1] = prev
					stack = append(stack, di|descentFlag)
					size := tv.Size()
					for i := size - 1; 0 <= i; i-- {
						stack = descentAddValue(stack, tv.ValueAtIndex(i), fi)
					}
				case gen.Object:
					// Put prev back and slide fi.
					stack[len(stack)-1] = prev
					stack = append(stack, di|descentFlag)
					for _, v = range tv {
						switch v.(type) {
						case map[string]any, []any, gen.Object, gen.Array, Keyed, Indexed:
							stack = append(stack, v)
							stack = append(stack, fi|descentChildFlag)
						}
					}
				case gen.Array:
					// Put prev back and slide fi.
					stack[len(stack)-1] = prev
					stack = append(stack, di|descentFlag)
					for i := len(tv) - 1; 0 <= i; i-- {
						v = tv[i]
						switch v.(type) {
						case map[string]any, []any, gen.Object, gen.Array, Keyed, Indexed:
							stack = append(stack, v)
							stack = append(stack, fi|descentChildFlag)
						}
					}
				}
			} else {
				stack = append(stack, prev)
			}
		case Root:
			if int(fi) == len(wx)-1 { // last one
				if nv, changed := modifier(data); changed {
					wrap[0] = nv
					if one && changed {
						break done
					}
				}
			} else {
				stack = append(stack, data)
			}
		case At, Bracket:
			if int(fi) == len(wx)-1 { // last one
				if nv, changed := modifier(data); changed {
					wrap[0] = nv
					if one && changed {
						break done
					}
				}
			}
			stack = append(stack, prev)
		}
		if int(fi) < len(wx)-1 {
			switch f.(type) {
			case Wildcard, Union, Slice:
				// Reverse the added values so the first match is on top of the stack.
				for i, j := base, len(stack)-1; i < j; i, j = i+1, j-1 {
					stack[i], stack[j] = stack[j], stack[i]
				}
			}
			if _, ok := stack[len(stack)-1].(fragIndex); !ok {
				fi++
				f = wx[fi]
				stack = append(stack, fi)
			}
		}
	}
	return wrap[0]
}

func stackAddValue(stack []any, v any) []any {
	switch v.(type) {
	case map[string]any, []any, gen.Object, gen.Array, Keyed, Indexed:
		stack = append(stack, v)
	default:
		kind := reflect.Invalid
		if rt := reflect.TypeOf(v); rt != nil {
			kind = rt.Kind()
		}
		switch kind {
		case reflect.Pointer, reflect.Slice, reflect.Struct, reflect.Array, reflect.Map:
			stack = append(stack, v)
		}
	}
	return stack
}

func descentAddValue(stack []any, v any, fi fragIndex) []any {
	switch v.(type) {
	case nil, gen.Bool, gen.Int, gen.Float, gen.String,
		bool, string, float64, float32,
		int, uint, int8, int16, int32, int64, uint8, uint16, uint32, uint64:
	case map[string]any, []any, gen.Object, gen.Array, Keyed, Indexed:
		stack = append(stack, v)
		stack = append(stack, fi|descentChildFlag)
	default:
		kind := reflect.Invalid
		if rt := reflect.TypeOf(v); rt != nil {
			kind = rt.Kind()
		}
		switch kind {
		case reflect.Pointer, reflect.Slice, reflect.Struct, reflect.Array, reflect.Map:
			stack = append(stack, v)
		}
	}
	return stack
}

// reflectSetKey sets the value of a key in a map. A nil becomes the zero value
// of the element type since SetMapIndex deletes the key otherwise.
func reflectSetKey(rm, key reflect.Value, value any) {
	rv := reflect.ValueOf(value)
	if value == nil {
		rv = reflect.Zero(rm.Type().Elem())
	}
	rm.SetMapIndex(key, rv)
}
