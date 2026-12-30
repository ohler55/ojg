// Copyright (c) 2020, Peter Ohler, All rights reserved.

package jp_test

import (
	"fmt"
	"sort"
	"testing"

	"github.com/ohler55/ojg/gen"
	"github.com/ohler55/ojg/jp"
	"github.com/ohler55/ojg/pretty"
	"github.com/ohler55/ojg/tt"
)

func TestExprModify(t *testing.T) {
	x := jp.MustParseString("[*]")

	data := []any{[]any{1, 3, 2, 4}, []any{4, 3, 2, 1}}
	result, err := x.Modify(data, func(element any) (any, bool) {
		if a, ok := element.([]any); ok {
			sort.Slice(a, func(i, j int) bool { return a[i].(int) < a[j].(int) })
			element = a
		}
		return element, true
	})
	tt.Nil(t, err)
	tt.Equal(t, "[[1 2 3 4] [1 2 3 4]]", string(pw.Encode(result)))
}

func TestExprModifyDescentAfterWildcard(t *testing.T) {
	x := jp.MustParseString("[*]..a")

	data := []any{map[string]any{"b": map[string]any{"a": 1}}, map[string]any{"b": map[string]any{"a": 2}}}
	result, err := x.Modify(data, func(element any) (any, bool) {
		return element.(int) * 10, true
	})
	tt.Nil(t, err)
	tt.Equal(t, `[{b: {a: 10}} {b: {a: 20}}]`, string(pw.Encode(result)))
}

func TestExprMustModify(t *testing.T) {
	x := jp.MustParseString("[*]")

	data := []any{[]any{1, 3, 2, 4}, []any{4, 3, 2, 1}}
	result := x.MustModify(data, func(element any) (any, bool) {
		if a, ok := element.([]any); ok {
			sort.Slice(a, func(i, j int) bool { return a[i].(int) < a[j].(int) })
			element = a
		}
		return element, true
	})
	tt.Equal(t, "[[1 2 3 4] [1 2 3 4]]", string(pw.Encode(result)))
}

func TestExprModifyOne(t *testing.T) {
	x := jp.MustParseString("[*]")

	data := []any{[]any{1, 3, 2, 4}, []any{4, 3, 2, 1}}
	result, err := x.ModifyOne(data, func(element any) (any, bool) {
		if a, ok := element.([]any); ok {
			sort.Slice(a, func(i, j int) bool { return a[i].(int) < a[j].(int) })
			element = a
		}
		return element, true
	})
	tt.Nil(t, err)
	tt.Equal(t, "[[1 2 3 4] [4 3 2 1]]", string(pw.Encode(result)))
}

func TestExprMustModifyOne(t *testing.T) {
	x := jp.MustParseString("[*]")

	data := []any{[]any{1, 3, 2, 4}, []any{4, 3, 2, 1}}
	result := x.MustModifyOne(data, func(element any) (any, bool) {
		if a, ok := element.([]any); ok {
			sort.Slice(a, func(i, j int) bool { return a[i].(int) < a[j].(int) })
			element = a
		}
		return element, true
	})
	tt.Equal(t, "[[1 2 3 4] [4 3 2 1]]", string(pw.Encode(result)))
}

func TestExprModifyOneEmpty(t *testing.T) {
	x := jp.MustParseString("")

	data := []any{}
	_, err := x.ModifyOne(data, func(element any) (any, bool) {
		return element, false
	})
	tt.NotNil(t, err)
}

func TestExprModifyEmpty(t *testing.T) {
	x := jp.MustParseString("")

	data := []any{}
	_, err := x.Modify(data, func(element any) (any, bool) {
		return element, false
	})
	tt.NotNil(t, err)
}

func TestExprModifyDescent(t *testing.T) {
	x := jp.MustParseString("$..key")
	var data any
	data = map[string]any{"a": []any{map[string]any{"key": 1}}}
	result, err := x.Modify(data, func(_ any) (any, bool) {
		return 4, true
	})
	tt.Nil(t, err)
	tt.Equal(t, "{a: [{key: 4}]}", string(pw.Encode(result)))
	tt.Equal(t, "{a: [{key: 4}]}", string(pw.Encode(data)))

	data = gen.Object{"a": gen.Array{gen.Object{"key": gen.Int(1)}}}
	result, err = x.Modify(data, func(_ any) (any, bool) {
		return gen.Int(4), true
	})
	tt.Nil(t, err)
	tt.Equal(t, "{a: [{key: 4}]}", string(pw.Encode(result)))
	tt.Equal(t, "{a: [{key: 4}]}", string(pw.Encode(data)))

	data = map[string]any{"a": []any{map[string]int{"key": 1}}}
	result, err = x.Modify(data, func(_ any) (any, bool) {
		return 4, true
	})
	tt.Nil(t, err)
	tt.Equal(t, "{a: [{key: 4}]}", string(pw.Encode(result)))
	tt.Equal(t, "{a: [{key: 4}]}", string(pw.Encode(data)))

	data = map[string]any{"a": map[string]int{"key": 1}}
	result, err = x.Modify(data, func(_ any) (any, bool) {
		return 4, true
	})
	tt.Nil(t, err)
	tt.Equal(t, "{a: {key: 4}}", string(pw.Encode(result)))
	tt.Equal(t, "{a: {key: 4}}", string(pw.Encode(data)))
}

func TestExprModifyFilterRoot(t *testing.T) {
	x := jp.MustParseString("$.a[?(@ == $.x)]")
	add := func(element any) (any, bool) {
		if num, ok := element.(int); ok {
			return num + 10, true
		}
		return element, false
	}
	data := map[string]any{"x": 2, "a": []any{1, 2, 3}}
	result, err := x.Modify(data, add)
	tt.Nil(t, err)
	tt.Equal(t, "{a: [1 12 3] x: 2}", string(pw.Encode(result)))

	data = map[string]any{"x": 2, "a": []int{1, 2, 3}}
	result = x.MustModifyOne(data, add)
	tt.Equal(t, "{a: [1 12 3] x: 2}", string(pw.Encode(result)))

	data = map[string]any{"x": 2, "a": map[string]int{"b": 1, "c": 2}}
	result = x.MustModify(data, add)
	tt.Equal(t, "{a: {b: 1 c: 12} x: 2}", string(pw.Encode(result)))

	data = map[string]any{"x": 2, "a": indexedData()}
	result = x.MustModify(data, add)
	tt.Equal(t, 12, jp.C("a").N(1).First(result))

	gdata := gen.Object{"x": gen.Int(2), "a": gen.Array{gen.Int(1), gen.Int(2), gen.Int(3)}}
	result = x.MustModify(gdata, func(element any) (any, bool) {
		return element.(gen.Int) + 10, true
	})
	tt.Equal(t, "{a: [1 12 3] x: 2}", string(pw.Encode(result)))
}

func TestExprModifyFilterRootChanged(t *testing.T) {
	// The filter refers to an element that is a match itself. Changing it must
	// not alter which of the others match.
	add := func(element any) (any, bool) {
		if n, ok := element.(gen.Int); ok {
			return n + 10, true
		}
		return element.(int) + 10, true
	}
	for _, d := range []struct {
		path string
		a    func() any
		one  string
		all  string
	}{
		{path: "$.a[?(@ == $.a[0])]", a: func() any { return []any{2, 3, 2} }, one: "[12 3 2]", all: "[12 3 12]"},
		{path: "$.a[?(@ <= $.a[0])]", a: func() any { return []any{3, 5, 2} }, one: "[13 5 2]", all: "[13 5 12]"},
		{path: "$.a[?(@ == $.a[0])]", a: func() any { return []int{2, 3, 2} }, one: "[12 3 2]", all: "[12 3 12]"},
		{path: "$.a[?(@ == $.a[0])]", a: func() any {
			return &indexed{ordered: ordered{entries: []*entry{{value: 2}, {value: 3}, {value: 2}}}}
		}, one: "[12 3 2]", all: "[12 3 12]"},
		{path: "$.a[?(@ == $.a[0])]", a: func() any {
			return gen.Array{gen.Int(2), gen.Int(3), gen.Int(2)}
		}, one: "[12 3 2]", all: "[12 3 12]"},
		{path: "$.a[?(@ == $.a.p)]", a: func() any {
			return map[string]any{"p": 2, "q": 3, "r": 2}
		}, one: "[12 3 2]", all: "[12 3 12]"},
	} {
		x := jp.MustParseString(d.path)
		values := func(data any) string {
			a := jp.C("a").First(data)
			if m, ok := a.(map[string]any); ok {
				a = []any{m["p"], m["q"], m["r"]}
			}
			return string(pw.Encode(jp.W().Get(a)))
		}
		data := map[string]any{"a": d.a()}
		tt.Equal(t, d.one, values(x.MustModifyOne(data, add)), "%T", data["a"])

		data = map[string]any{"a": d.a()}
		tt.Equal(t, d.all, values(x.MustModify(data, add)), "%T", data["a"])
	}
}

func TestExprModifyNestedFilterRootChanged(t *testing.T) {
	zero := func(element any) (any, bool) { return 0, true }
	for _, path := range []string{
		"$[?(@[?(@ == $[0][0])])]",
		"$[?(@[?(@ == $[0][0]), 5])]",
	} {
		data := []any{[]any{2}, []any{3}, []any{2}}
		tt.Equal(t, "[0 [3] 0]", string(pw.Encode(jp.MustParseString(path).MustModify(data, zero))), path)
	}
}

func TestExprModifyFilterShared(t *testing.T) {
	// The same map is in the array twice and no longer matches once modified.
	double := func(element any) (any, bool) {
		m := element.(map[string]any)
		m["x"] = m["x"].(int) * 2
		return m, true
	}
	shared := map[string]any{"x": 2}
	jp.MustParseString("$[?(@.x == 2)]").MustModify([]any{shared, shared}, double)
	tt.Equal(t, 4, shared["x"])
}

func TestExprRemoveAfterFilterRootChanged(t *testing.T) {
	x := jp.MustParseString("$[?(@.x == $[0].x)].x")
	data := []any{map[string]any{"x": 1}, map[string]any{"x": 2}, map[string]any{"x": 1}}
	tt.Equal(t, "[{} {x: 2} {x: 1}]", string(pw.Encode(x.MustRemoveOne(data))))

	data = []any{map[string]any{"x": 1}, map[string]any{"x": 2}, map[string]any{"x": 1}}
	tt.Equal(t, "[{} {x: 2} {}]", string(pw.Encode(x.MustRemove(data))))
}

func keyedData() any {
	return &keyed{
		ordered: ordered{
			entries: []*entry{
				{key: "a", value: 1},
				{key: "b", value: 2},
				{
					key: "c",
					value: &keyed{
						ordered: ordered{
							entries: []*entry{
								{key: "c1", value: 11},
								{key: "c2", value: 12},
								{key: "c3", value: 13},
							},
						},
					},
				},
			},
		},
	}
}

func TestExprModifyKeyedChild(t *testing.T) {
	data := keyedData()
	x := jp.MustParseString("b")
	result, err := x.Modify(data, func(element any) (any, bool) {
		if num, ok := element.(int); ok {
			element = num + 1
		}
		return element, true
	})
	tt.Nil(t, err)
	tt.Equal(t, 3, jp.C("b").First(result))

	x = jp.C("c").C("c2")
	result = x.MustModifyOne(data, func(element any) (any, bool) {
		if num, ok := element.(int); ok {
			element = num + 5
		}
		return element, true
	})
	tt.Equal(t, 17, x.First(result))
}

func TestExprModifyKeyedWild(t *testing.T) {
	data := keyedData()
	x := jp.W().W()
	result := x.MustModifyOne(data, func(element any) (any, bool) {
		if num, ok := element.(int); ok {
			element = num + 5
		}
		return element, true
	})
	tt.Equal(t, 16, jp.C("c").C("c1").First(result))
}

func TestExprModifyKeyedUnion(t *testing.T) {
	data := keyedData()
	x := jp.U(1, "c").U(2, "c1")
	result := x.MustModifyOne(data, func(element any) (any, bool) {
		if num, ok := element.(int); ok {
			element = num + 5
		}
		return element, true
	})
	tt.Equal(t, 16, jp.C("c").C("c1").First(result))
}

func TestExprModifyKeyedDescent(t *testing.T) {
	data := keyedData()
	x := jp.D().C("c1")
	result := x.MustModifyOne(data, func(element any) (any, bool) {
		if num, ok := element.(int); ok {
			element = num + 5
		}
		return element, true
	})
	tt.Equal(t, 16, jp.C("c").C("c1").First(result))
}

func TestExprModifyKeyedFilter(t *testing.T) {
	values := jp.MustParseString("c.*")
	for _, d := range []struct {
		path string
		all  []any
		one  []any
	}{
		{path: "c[?(@ > 11)]", all: []any{11, 22, 23}, one: []any{11, 22, 13}},
		{path: "c[?(@ >= $.c.c1)]", all: []any{21, 22, 23}, one: []any{21, 12, 13}},
		{path: "c[?(@ > 13)]", all: []any{11, 12, 13}, one: []any{11, 12, 13}},
	} {
		add := func(element any) (any, bool) {
			return element.(int) + 10, true
		}
		x := jp.MustParseString(d.path)
		tt.Equal(t, d.all, values.Get(x.MustModify(keyedData(), add)), d.path)
		tt.Equal(t, d.one, values.Get(x.MustModifyOne(keyedData(), add)), d.path)
	}
	// ModifyOne goes on until the modifier changes an element.
	result := jp.MustParseString("c[?(@ > 11)]").MustModifyOne(keyedData(), func(element any) (any, bool) {
		return 0, element == 13
	})
	tt.Equal(t, []any{11, 12, 0}, values.Get(result))
	// A nil pointer has no elements.
	var none *keyed
	_, err := jp.MustParseString("c[?(@ > 11)]").Modify(map[string]any{"c": none}, func(element any) (any, bool) {
		return 0, true
	})
	tt.Nil(t, err)
}

// keyedMap is a map that implements jp.Keyed with the keys in no useful order.
type keyedMap map[string]any

func (m keyedMap) ValueForKey(key string) (value any, has bool) {
	value, has = m[key]
	return
}

func (m keyedMap) SetValueForKey(key string, value any) {
	m[key] = value
}

func (m keyedMap) RemoveValueForKey(key string) {
	delete(m, key)
}

func (m keyedMap) Keys() []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Sort(sort.Reverse(sort.StringSlice(keys)))
	return keys
}

func TestExprModifyKeyedMapFilter(t *testing.T) {
	data := keyedMap{"a": 1, "b": 2, "c": 3}
	x := jp.MustParseString("$[?(@ > 1)]")
	x.MustModifyOne(data, func(element any) (any, bool) {
		return 0, true
	})
	tt.Equal(t, map[string]any{"a": 1, "b": 0, "c": 3}, map[string]any(data))
	x.MustModify(data, func(element any) (any, bool) {
		return nil, true
	})
	tt.Equal(t, map[string]any{"a": 1, "b": 0, "c": nil}, map[string]any(data))
	data = keyedMap{"a": 1, "b": 2, "c": 3}
	jp.MustParseString("$[?(@ > $.a)]").MustModify(data, func(element any) (any, bool) {
		return element.(int) + 10, true
	})
	tt.Equal(t, map[string]any{"a": 1, "b": 12, "c": 13}, map[string]any(data))
}

func TestExprRemoveAfterKeyedFilter(t *testing.T) {
	x := jp.MustParseString("$[?(@.x == 1)].y")
	data := func() any {
		return &keyed{ordered: ordered{entries: []*entry{
			{key: "b", value: map[string]any{"x": 1, "y": 2}},
			{key: "a", value: map[string]any{"x": 1, "y": 3}},
			{key: "c", value: map[string]any{"x": 2, "y": 4}},
		}}}
	}
	tt.Equal(t, []any{4}, jp.MustParseString("*.y").Get(x.MustRemove(data())))
	tt.Equal(t, []any{3, 4}, jp.MustParseString("*.y").Get(x.MustRemoveOne(data())))
}

func indexedData() any {
	return &indexed{
		ordered: ordered{
			entries: []*entry{
				{value: 1},
				{value: 2},
				{value: &indexed{
					ordered: ordered{
						entries: []*entry{
							{value: 11},
							{value: 12},
							{value: 13},
						},
					},
				},
				},
			},
		},
	}
}

func TestExprModifyIndexedNth(t *testing.T) {
	data := indexedData()
	x := jp.N(1)
	result, err := x.Modify(data, func(element any) (any, bool) {
		if num, ok := element.(int); ok {
			element = num + 1
		}
		return element, true
	})
	tt.Nil(t, err)
	tt.Equal(t, 3, x.First(result))

	x = jp.N(-1).N(0)
	result = x.MustModifyOne(data, func(element any) (any, bool) {
		if num, ok := element.(int); ok {
			element = num + 5
		}
		return element, true
	})
	tt.Equal(t, 16, x.First(result))
}

func TestExprModifyIndexedWild(t *testing.T) {
	data := indexedData()
	x := jp.W().W()
	result := x.MustModifyOne(data, func(element any) (any, bool) {
		if num, ok := element.(int); ok {
			element = num + 5
		}
		return element, true
	})
	tt.Equal(t, 16, jp.N(2).N(0).First(result))
}

func TestExprModifyIndexedUnion(t *testing.T) {
	data := indexedData()
	x := jp.U("a", -1).U("b", 0)
	result := x.MustModifyOne(data, func(element any) (any, bool) {
		if num, ok := element.(int); ok {
			element = num + 5
		}
		return element, true
	})
	tt.Equal(t, 16, jp.N(2).N(0).First(result))
}

func TestExprModifyIndexedSlice(t *testing.T) {
	data := indexedData()
	x := jp.S(-2, jp.SliceNotSet).S(0, 4)
	result := x.MustModifyOne(data, func(element any) (any, bool) {
		if num, ok := element.(int); ok {
			element = num + 5
		}
		return element, true
	})
	tt.Equal(t, 16, jp.N(2).N(0).First(result))

	x = jp.S(2, 0, -1).S(2, 0, -1)
	result = x.MustModifyOne(data, func(element any) (any, bool) {
		if num, ok := element.(int); ok {
			element = num + 5
		}
		return element, true
	})
	tt.Equal(t, 18, jp.N(2).N(2).First(result))

	x = jp.S(-5, 2).S(2, 0)
	var changed bool
	_ = x.MustModifyOne(data, func(element any) (any, bool) {
		changed = true
		return element, true
	})
	tt.Equal(t, false, changed)
}

func TestExprModifyIndexedFilter(t *testing.T) {
	data := indexedData()
	x := jp.MustParseString("*[?@ == 11]")
	result := x.MustModifyOne(data, func(element any) (any, bool) {
		if num, ok := element.(int); ok {
			element = num + 5
		}
		return element, true
	})
	tt.Equal(t, 16, jp.N(2).N(0).First(result))
}

func TestExprModifyIndexedDescent(t *testing.T) {
	data := indexedData()
	x := jp.D().N(0)
	result := x.MustModifyOne(data, func(element any) (any, bool) {
		if num, ok := element.(int); ok {
			element = num + 5
		}
		return element, true
	})
	tt.Equal(t, 16, jp.N(2).N(0).First(result))
}

func TestExprModifyMapNil(t *testing.T) {
	type object map[string]any
	for _, d := range []struct {
		path string
		data func() any
		all  string
		one  string
	}{
		{path: "$[?(@ > 1)]", data: func() any { return map[string]any{"a": 1, "b": 2, "c": 3} },
			all: "{a: 1 b: null c: null}", one: "{a: 1 b: null c: 3}"},
		{path: "$[?(@ > $.a)]", data: func() any { return map[string]any{"a": 1, "b": 2, "c": 3} },
			all: "{a: 1 b: null c: null}", one: "{a: 1 b: null c: 3}"},
		{path: "$[?(@ > 1)]", data: func() any { return object{"a": 1, "b": 2, "c": 3} },
			all: "{a: 1 b: null c: null}", one: "{a: 1 b: null c: 3}"},
		{path: "$[?(@ > 1)]", data: func() any { return gen.Object{"a": gen.Int(1), "b": gen.Int(2), "c": gen.Int(3)} },
			all: "{a: 1 b: null c: null}", one: "{a: 1 b: null c: 3}"},
		{path: "$[?(@ > 1)]", data: func() any { return map[string]int{"a": 1, "b": 2, "c": 3} },
			all: "{a: 1 b: 0 c: 0}", one: "{a: 1 b: 0 c: 3}"},
		{path: "$[*]", data: func() any { return object{"a": 1, "b": 2} },
			all: "{a: null b: null}", one: "{a: null b: 2}"},
		{path: "$[*]", data: func() any { return map[string][]any{"a": {1}, "b": {2}} },
			all: "{a: null b: null}", one: "{a: null b: [2]}"},
	} {
		setNil := func(any) (any, bool) { return nil, true }
		x := jp.MustParseString(d.path)
		tt.Equal(t, d.all, pretty.SEN(x.MustModify(d.data(), setNil)), "%s on a %T", d.path, d.data())
		tt.Equal(t, d.one, pretty.SEN(x.MustModifyOne(d.data(), setNil)), "%s on a %T, one", d.path, d.data())
	}
}

func TestExprModifyOrder(t *testing.T) {
	type object struct {
		A []any
		B []any
	}
	nested := []func() any{
		func() any { return []any{[]any{[]any{1}}, []any{[]any{2}}, []any{[]any{3}}} },
		func() any {
			return gen.Array{
				gen.Array{gen.Array{gen.Int(1)}},
				gen.Array{gen.Array{gen.Int(2)}},
				gen.Array{gen.Array{gen.Int(3)}},
			}
		},
		func() any { return orderedFromSimple([]any{[]any{[]any{1}}, []any{[]any{2}}, []any{[]any{3}}}) },
		func() any { return [][][]int{{{1}}, {{2}}, {{3}}} },
	}
	for _, d := range []struct {
		path string
		data []func() any
		all  string
		one  string
	}{
		{path: "$[*][0][0]", data: nested, all: "[1 2 3]", one: "[1]"},
		{path: "$[*][*][0]", data: nested, all: "[1 2 3]", one: "[1]"},
		{path: "$[1:][0][0]", data: nested, all: "[2 3]", one: "[2]"},
		{path: "$[::-1][0][0]", data: nested, all: "[3 2 1]", one: "[3]"},
		{path: "$[0,1,2][0][0]", data: nested, all: "[1 2 3]", one: "[1]"},
		{path: "$[*][0]", all: "[1 2]", one: "[1]", data: []func() any{
			func() any { return &object{A: []any{1}, B: []any{2}} },
			func() any { return map[string][]any{"a": {1}, "b": {2}} },
			func() any {
				return &keyed{ordered: ordered{entries: []*entry{{key: "a", value: []any{1}}, {key: "b", value: []any{2}}}}}
			},
		}},
		{path: "$['a','b'][0]", all: "[1 2]", one: "[1]", data: []func() any{
			func() any { return map[string]any{"a": []any{1}, "b": []any{2}} },
		}},
	} {
		x := jp.MustParseString(d.path)
		for _, build := range d.data {
			var called []any
			modifier := func(element any) (any, bool) {
				called = append(called, element)
				return element, true
			}
			x.MustModify(build(), modifier)
			tt.Equal(t, d.all, fmt.Sprint(called), "%s on a %T", d.path, build())
			called = nil
			x.MustModifyOne(build(), modifier)
			tt.Equal(t, d.one, fmt.Sprint(called), "%s on a %T, one", d.path, build())
		}
	}
}
