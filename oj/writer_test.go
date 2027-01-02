// Copyright (c) 2020, Peter Ohler, All rights reserved.

package oj_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/ohler55/ojg"
	"github.com/ohler55/ojg/gen"
	"github.com/ohler55/ojg/oj"
	"github.com/ohler55/ojg/tt"
)

// Used to test Simplifier objects in simple data.
type simon struct {
	x int
}

func (s *simon) Simplify() any {
	return map[string]any{
		"type": "simon",
		"x":    s.x,
	}
}

type genny struct {
	val int
}

func (g *genny) Generic() gen.Node {
	return gen.Object{"type": gen.String("genny"), "val": gen.Int(g.val)}
}

type Mix struct {
	Val   int     `json:"v,omitempty"`
	Str   int     `json:"str,omitempty,string"`
	Title string  `json:",omitempty"`
	Skip  int     `json:"-"`
	Dash  float64 `json:"-,omitempty"`
	Boo   bool    `json:"boo"`
}

type Nest struct {
	List []*Dummy
}

type Dummy struct {
	Val int
}

type Stew []int

func (s Stew) String() string {
	return fmt.Sprintf("%v", []int(s))
}

type Panik struct {
}

func (p *Panik) Simplify() any {
	panic("force panic")
}

type shortWriter struct {
	max int
}

func (w *shortWriter) Write(p []byte) (n int, err error) {
	w.max -= len(p)
	if w.max < 0 {
		return 0, fmt.Errorf("fail now")
	}
	return len(p), nil
}

func TestString(t *testing.T) {
	opt := &oj.Options{}
	tm := time.Date(2020, time.May, 7, 19, 29, 19, 123456789, time.UTC)
	tm2 := time.Unix(-10, -100000000)
	for i, d := range []data{
		{value: nil, expect: "null"},
		{value: true, expect: "true"},
		{value: false, expect: "false"},
		{value: "string", expect: `"string"`},
		{value: "\\\t\n\r\b\f\"&<>\u2028\u2029\x07\U0001D122",
			expect:  `"\\\t\n\r\b\f\"\u0026\u003c\u003e\u2028\u2029\u0007𝄢"`,
			options: &oj.Options{HTMLUnsafe: false},
		},
		{value: []byte{'a', 'b', 'c'}, expect: `"abc"`, options: &oj.Options{BytesAs: ojg.BytesAsString}},
		{value: []byte{'a', 'b', 'c'}, expect: `"YWJj"`, options: &oj.Options{BytesAs: ojg.BytesAsBase64}},
		{value: []byte{'a', 'b', 'c'}, expect: "[97,98,99]", options: &oj.Options{BytesAs: ojg.BytesAsArray}},
		{value: "&<>", expect: `"&<>"`},
		{value: gen.String("string"), expect: `"string"`},
		{value: []any{true, false}, expect: "[true,false]"},
		{value: gen.Array{gen.Bool(true), nil}, expect: "[true,null]"},
		{value: []any{true, false}, indent: 2, expect: "[\n  true,\n  false\n]"},
		{value: []any{true, false}, expect: "[\n\ttrue,\n\tfalse\n]", options: &oj.Options{Tab: true}},
		{value: []any{[]any{}, []any{}}, expect: "[[],[]]"},
		{value: []any{map[string]any{}, map[string]any{}}, expect: "[{},{}]"},
		{value: []any{[]any{}, []any{}}, expect: "[\n  [],\n  []\n]", options: &ojg.Options{Indent: 2}},
		{value: []any{map[string]any{}, map[string]any{}}, expect: "[{},{}]", options: &ojg.Options{Sort: true}},
		{value: gen.Array{gen.True, gen.False}, indent: 2, expect: "[\n  true,\n  false\n]"},
		{value: gen.Object{"t": gen.True, "f": gen.False}, expect: `{"f":false,"t":true}`, options: &oj.Options{Sort: true}},
		{value: map[string]any{"t": true, "f": false}, expect: `{"f":false,"t":true}`, options: &oj.Options{Sort: true}},
		{value: gen.Array{gen.True, gen.False}, expect: "[true,false]", options: opt},
		{value: gen.Array{gen.False, gen.True}, expect: "[false,true]", options: opt},
		{value: []any{-1, int8(2), int16(-3), int32(4), int64(-5)}, expect: "[-1,2,-3,4,-5]"},
		{value: []any{uint(1), 'A', uint8(2), uint16(3), uint32(4), uint64(5)}, expect: "[1,65,2,3,4,5]"},
		{value: gen.Array{gen.Int(1), gen.Float(1.2)}, expect: "[1,1.2]"},
		{value: []any{float32(1.2), float64(2.1)}, expect: "[1.2,2.1]"},
		{value: []any{math.NaN()}, expect: `["NaN"]`, options: &oj.Options{Strict: false}},
		{value: []any{math.Inf(1)}, expect: `["+Inf"]`, options: &oj.Options{Strict: false}},
		{value: []any{math.Inf(-1)}, expect: `["-Inf"]`, options: &oj.Options{Strict: false}},
		{value: []any{float32(math.NaN())}, expect: `["NaN"]`, options: &oj.Options{Strict: false}},
		{value: []any{float32(math.Inf(1))}, expect: `["+Inf"]`, options: &oj.Options{Strict: false}},
		{value: []any{float32(math.Inf(-1))}, expect: `["-Inf"]`, options: &oj.Options{Strict: false}},
		{value: []any{tm}, expect: "[1588879759123456789]"},
		{value: []any{tm}, expect: `[{"^":"Time","value":"2020-05-07T19:29:19.123456789Z"}]`,
			options: &oj.Options{TimeMap: true, CreateKey: "^", TimeFormat: time.RFC3339Nano}},
		{value: []any{tm}, expect: `[{"^":"time/Time","value":"2020-05-07T19:29:19.123456789Z"}]`,
			options: &oj.Options{TimeMap: true, CreateKey: "^", TimeFormat: time.RFC3339Nano, FullTypePath: true}},
		{value: tm2, expect: "-10.100000000", options: &oj.Options{TimeFormat: "second"}},
		{value: gen.Array{gen.Time(tm)}, expect: "[1588879759123456789]"},
		{value: gen.Array{gen.Time(tm)}, expect: `["2020-05-07T19:29:19.123456789Z"]`,
			options: &oj.Options{TimeFormat: time.RFC3339Nano}},
		{value: gen.Array{gen.Time(tm)}, expect: "[1588879759.123456789]", options: &oj.Options{TimeFormat: "second"}},
		{value: gen.Array{gen.Time(tm)}, expect: `[{"@":1588879759123456789}]`, options: &oj.Options{TimeWrap: "@"}},
		{value: map[string]any{"t": true, "x": nil}, expect: "{\"t\":true}", options: &oj.Options{OmitNil: true}},
		{value: map[string]any{"t": true, "f": false}, expect: "{\n  \"f\": false,\n  \"t\": true\n}",
			options: &oj.Options{Sort: true, Indent: 2}},

		{value: map[string]any{"t": true}, expect: "{\n  \"t\": true\n}", options: &oj.Options{Indent: 2}},
		{value: map[string]any{"t": true, "n": nil, "f": false}, expect: "{\"f\":false,\"t\":true}",
			options: &oj.Options{OmitNil: true, Sort: true}},
		{value: map[string]any{"t": true, "n": nil, "f": false}, expect: "{\n  \"f\": false,\n  \"t\": true\n}",
			options: &oj.Options{OmitNil: true, Sort: true, Indent: 2}},
		{value: map[string]any{"t": true, "n": nil, "f": false}, expect: "{\n  \"f\": false,\n  \"n\": null,\n  \"t\": true\n}",
			options: &oj.Options{OmitNil: false, Sort: true, Indent: 2}},
		{value: map[string]any{"t": true, "n": nil, "f": false}, expect: "{\"f\":false,\"t\":true}",
			options: &oj.Options{OmitNil: true, Sort: true}},
		{value: map[string]any{"t": true, "n": nil, "f": false}, expect: "{\"f\":false,\"n\":null,\"t\":true}",
			options: &oj.Options{OmitNil: false, Sort: true}},
		{value: map[string]any{"t": true, "n": nil, "f": false}, expect: "{\n\t\"f\": false,\n\t\"n\": null,\n\t\"t\": true\n}",
			options: &oj.Options{OmitNil: false, Sort: true, Tab: true}},
		{value: map[string]any{"n": nil}, expect: "{\"n\":null}"},
		{value: map[string]any{"n": nil}, expect: "{}", options: &oj.Options{OmitNil: true, Sort: false, Indent: 2}},
		{value: map[string]any{"x": "", "y": []any{}, "z": map[string]any{}}, expect: "{}", options: &oj.Options{OmitEmpty: true}},
		{value: map[string]any{"x": "", "y": []any{}, "z": map[string]any{}}, expect: "{}",
			options: &oj.Options{OmitEmpty: true, Sort: true}},
		{value: map[string]any{"x": "", "y": []any{}, "z": map[string]any{}}, expect: "{}",
			options: &oj.Options{OmitEmpty: true, Indent: 2}},
		{value: map[string]any{"x": "", "y": []any{}, "z": map[string]any{}}, expect: "{}",
			options: &oj.Options{OmitEmpty: true, Sort: true, Indent: 2}},

		{value: gen.Object{"t": gen.True, "x": nil}, expect: "{\"t\":true}", options: &oj.Options{OmitNil: true}},
		{value: gen.Object{"t": gen.True}, expect: "{\n  \"t\": true\n}", options: &oj.Options{Indent: 2}},
		{value: gen.Object{"t": gen.True}, expect: "{\n  \"t\": true\n}", options: &oj.Options{Indent: 2, Sort: true}},
		{value: gen.Object{"t": gen.True, "n": nil, "f": gen.False}, expect: "{\"f\":false,\"t\":true}",
			options: &oj.Options{OmitNil: true, Sort: true}},
		{value: gen.Object{"t": gen.True, "n": nil, "f": gen.False}, expect: "{\n  \"f\": false,\n  \"t\": true\n}",
			options: &oj.Options{OmitNil: true, Sort: true, Indent: 2}},
		{value: gen.Object{"t": gen.True, "n": nil, "f": gen.False}, expect: "{\n  \"f\": false,\n  \"n\": null,\n  \"t\": true\n}",
			options: &oj.Options{OmitNil: false, Sort: true, Indent: 2}},
		{value: gen.Object{"t": gen.True, "n": nil, "f": gen.False}, expect: "{\"f\":false,\"t\":true}",
			options: &oj.Options{OmitNil: true, Sort: true}},
		{value: gen.Object{"t": gen.True, "n": nil, "f": gen.False}, expect: "{\"f\":false,\"n\":null,\"t\":true}",
			options: &oj.Options{OmitNil: false, Sort: true}},
		{value: gen.Object{"n": nil}, expect: "{\"n\":null}"},
		{value: gen.Object{"n": nil}, expect: "{}", options: &oj.Options{OmitNil: true, Sort: false, Indent: 2}},

		{value: &simon{x: 3}, expect: `{"type":"simon","x":3}`, options: &oj.Options{Sort: true}},
		{value: &genny{val: 3}, expect: `{"type":"genny","val":3}`, options: &oj.Options{Sort: true}},
		{value: &genny{val: 3}, expect: `{
  "type": "genny",
  "val": 3
}`, options: &oj.Options{Sort: true, Indent: 2}},
		{value: &Dummy{Val: 3}, expect: `{"val":3}`},
		{value: Stew{3}, expect: `"[3]"`, options: &oj.Options{NoReflect: true}},
		{value: &Dummy{Val: 3}, expect: `{"^":"Dummy","val":3}`, options: &oj.Options{Sort: true, CreateKey: "^"}},
		{value: &Dummy{Val: 3}, expect: `{"Val":3}`, options: &oj.Options{KeyExact: true}},
		{value: complex(1, 7), expect: `{
  "imag": 7,
  "real": 1
}`, options: &ojg.Options{Indent: 2, Sort: true}},
		{value: complex(1, 7), expect: `{"imag":7,"real":1}`, options: &ojg.Options{Sort: true}},
		{value: complex(1, 7), expect: `"(1+7i)"`, options: &ojg.Options{Indent: 2, NoReflect: true}},
		{value: complex(1, 7), expect: `"(1+7i)"`, options: &ojg.Options{Indent: 0, NoReflect: true}},
		{value: []int{1, 2}, expect: "[1,2]", options: &ojg.Options{Indent: 0}},
		{value: []int{1, 2}, expect: `[
  1,
  2
]`, options: &ojg.Options{Indent: 2}},
	} {
		var s string
		if d.options == nil {
			if 0 < d.indent {
				s = oj.JSON(d.value, d.indent)
			} else {
				s = oj.JSON(d.value)
			}
		} else {
			s = oj.JSON(d.value, d.options)
		}
		tt.Equal(t, d.expect, s, fmt.Sprintf("%d: %v", i, d.value))
	}
}

func TestWrite(t *testing.T) {
	var b strings.Builder

	err := oj.Write(&b, []any{true, false})
	tt.Nil(t, err)
	tt.Equal(t, "[true,false]", b.String())

	opt := oj.Options{WriteLimit: 8}
	b.Reset()
	err = oj.Write(&b, []any{true, false}, &opt)
	tt.Nil(t, err)
	tt.Equal(t, "[true,false]", b.String())

	// A second time.
	b.Reset()
	err = oj.Write(&b, []any{true, false}, &opt)
	tt.Nil(t, err)
	tt.Equal(t, "[true,false]", b.String())

	b.Reset()
	err = oj.Write(&b, []any{false, true}, 2)
	tt.Nil(t, err)
	tt.Equal(t, "[\n  false,\n  true\n]", b.String())

	b.Reset()
	// Force a realloc of string buffer.
	err = oj.Write(&b, strings.Repeat("Xyz ", 63)+"\U0001D122", 2)
	tt.Nil(t, err)
	tt.Equal(t, 258, len(b.String()))

	// Make sure a comma separator is added in unsorted-unindent mode.
	b.Reset()
	err = oj.Write(&b, map[string]any{"t": true, "f": false})
	tt.Nil(t, err)
	tt.Equal(t, 20, len(b.String()))
	b.Reset()
	err = oj.Write(&b, gen.Object{"t": gen.True, "f": gen.False})
	tt.Nil(t, err)
	tt.Equal(t, 20, len(b.String()))

	b.Reset()
	opt.Sort = true
	err = oj.Write(&b, map[string]any{"t": true, "f": false}, &opt)
	tt.Nil(t, err)
	tt.Equal(t, 20, len(b.String()))
	b.Reset()
	err = oj.Write(&b, gen.Object{"t": gen.True, "f": gen.False}, &opt)
	tt.Nil(t, err)
	tt.Equal(t, 20, len(b.String()))
}

func TestWriteWide(t *testing.T) {
	var b strings.Builder
	opt := oj.Options{Indent: 300}
	err := oj.Write(&b, []any{[]any{true, nil}}, &opt)
	tt.Nil(t, err)
	tt.Equal(t, 530, len(b.String()))

	b.Reset()
	err = oj.Write(&b, gen.Array{gen.Array{gen.True, nil}}, &opt)
	tt.Nil(t, err)
	tt.Equal(t, 530, len(b.String()))

	b.Reset()
	err = oj.Write(&b, map[string]any{"x": map[string]any{"y": true, "z": nil}}, &opt)
	tt.Nil(t, err)
	tt.Equal(t, 545, len(b.String()))

	b.Reset()
	err = oj.Write(&b, gen.Object{"x": gen.Object{"y": gen.True, "z": nil}}, &opt)
	tt.Nil(t, err)
	tt.Equal(t, 545, len(b.String()))
}

func TestWriteDeep(t *testing.T) {
	var b strings.Builder
	opt := oj.Options{Tab: true}
	a := []any{map[string]any{"x": true}}
	for i := 40; 0 < i; i-- {
		a = []any{a}
	}
	err := oj.Write(&b, a, &opt)
	tt.Nil(t, err)
	tt.Equal(t, 1797, len(b.String()))

	b.Reset()
	g := gen.Array{gen.Object{"x": gen.True}}
	for i := 40; 0 < i; i-- {
		g = gen.Array{g}
	}
	err = oj.Write(&b, g, &opt)
	tt.Nil(t, err)
	tt.Equal(t, 1797, len(b.String()))

	opt.Sort = true
	b.Reset()
	err = oj.Write(&b, g, &opt)
	tt.Nil(t, err)
	tt.Equal(t, 1797, len(b.String()))

	opt.Tab = false
	opt.Indent = 4
	b.Reset()
	err = oj.Write(&b, g, &opt)
	tt.Nil(t, err)
	tt.Equal(t, 6833, len(b.String()))
}

func TestWriteShort(t *testing.T) {
	opt := oj.Options{Indent: 2, WriteLimit: 2}
	err := oj.Write(&shortWriter{max: 3}, []any{true, nil}, &opt)
	tt.NotNil(t, err)
	err = oj.Write(&shortWriter{max: 3}, gen.Array{gen.True, nil}, &opt)
	tt.NotNil(t, err)

	opt.Indent = 0
	err = oj.Write(&shortWriter{max: 3}, []any{true, nil}, &opt)
	tt.NotNil(t, err)
	err = oj.Write(&shortWriter{max: 3}, gen.Array{gen.True, nil}, &opt)
	tt.NotNil(t, err)

	obj := map[string]any{"t": true, "n": nil}
	sobj := gen.Object{"t": gen.True, "n": nil}
	opt.Indent = 0
	for i := 2; i < 19; i += 2 {
		err = oj.Write(&shortWriter{max: i}, obj, &opt)
		tt.NotNil(t, err)
		err = oj.Write(&shortWriter{max: i}, sobj, &opt)
		tt.NotNil(t, err)

		opt.Sort = true
		err = oj.Write(&shortWriter{max: i}, obj, &opt)
		tt.NotNil(t, err)
		err = oj.Write(&shortWriter{max: i}, sobj, &opt)
		tt.NotNil(t, err)
	}
	opt.Indent = 2
	for i := 2; i < 19; i += 2 {
		err = oj.Write(&shortWriter{max: i}, obj, &opt)
		tt.NotNil(t, err)
		err = oj.Write(&shortWriter{max: i}, sobj, &opt)
		tt.NotNil(t, err)

		opt.Sort = false
		err = oj.Write(&shortWriter{max: i}, obj, &opt)
		tt.NotNil(t, err)
		err = oj.Write(&shortWriter{max: i}, sobj, &opt)
		tt.NotNil(t, err)
	}
}

func TestMarshal(t *testing.T) {
	b, err := oj.Marshal([]gen.Node{gen.True, gen.False}, 0)
	tt.Nil(t, err)
	tt.Equal(t, "[true,false]", string(b))

	b, err = oj.Marshal([]any{true, false}, &ojg.Options{})
	tt.Nil(t, err)
	tt.Equal(t, "[true,false]", string(b))

	_, err = oj.Marshal([]any{true, TestMarshal})
	tt.NotNil(t, err)

	_, err = oj.Marshal([]any{true, &Panik{}})
	tt.NotNil(t, err)

	b, err = oj.Marshal([]any{true, &Dummy{Val: 3}})
	tt.Nil(t, err)
	tt.Equal(t, `[true,{"Val":3}]`, string(b))
	save := b
	b, err = oj.Marshal([]any{true, &Dummy{Val: 5}})
	tt.Nil(t, err)
	tt.Equal(t, `[true,{"Val":5}]`, string(b))
	tt.Equal(t, `[true,{"Val":3}]`, string(save))

	b, err = oj.Marshal([]any{true, &Dummy{Val: 3}}, &oj.Options{UseTags: false})
	tt.Nil(t, err)
	tt.Equal(t, `[true,{"val":3}]`, string(b))

	_, err = oj.Marshal([]any{true, &Dummy{Val: 3}}, &oj.Options{NoReflect: true})
	tt.NotNil(t, err)

	_, err = oj.Marshal([]any{true, &Dummy{Val: 3}}, &oj.Options{NoReflect: true, Indent: 2})
	tt.NotNil(t, err)

	wr := oj.Writer{}
	s := wr.JSON([]any{true, TestMarshal})
	tt.Equal(t, `[true,null]`, s)

	wr.Indent = 2
	s = wr.JSON([]any{true, TestMarshal})
	tt.Equal(t, `[
  true,
  null
]`, s)
}

func TestWriteBad(t *testing.T) {
	var b strings.Builder

	err := oj.Write(&b, []any{true, TestWriteBad})
	tt.Nil(t, err)
	tt.Equal(t, `[true,null]`, b.String())

	b.Reset()
	err = oj.Write(&b, []any{true, &Panik{}})
	tt.NotNil(t, err)
}

func TestJSONBad(t *testing.T) {
	out := oj.JSON([]any{true, &Panik{}})
	tt.Equal(t, 0, len(out))
}

func TestMarshalStruct(t *testing.T) {
	n := Nest{
		List: []*Dummy{
			{Val: 1},
			{Val: 2},
		},
	}
	j, err := oj.Marshal(&n)
	tt.Nil(t, err)
	tt.Equal(t, `{"List":[{"Val":1},{"Val":2}]}`, string(j))

	j, err = oj.Marshal(&n, 2)
	tt.Nil(t, err)
	expect := `{
  "List": [
    {
      "Val": 1
    },
    {
      "Val": 2
    }
  ]
}`
	tt.Equal(t, expect, string(j))

	type empty struct {
		X int `json:"x,omitempty"`
		Y int `json:"y,omitempty"`
	}
	j, err = oj.Marshal(&empty{X: 0, Y: 0}, 2)
	tt.Nil(t, err)
	tt.Equal(t, `{}`, string(j))

	j, err = oj.Marshal(&empty{X: 1, Y: 0}, 2)
	tt.Nil(t, err)
	tt.Equal(t, `{
  "x": 1
}`, string(j))
}

type One struct {
	X int
}

type Two struct {
	Y int
	One
}

type Three struct {
	Two
	Z int
}

func TestMarshalNestedStruct(t *testing.T) {
	obj := &Three{Two: Two{One: One{X: 1}, Y: 2}, Z: 3}
	j, err := oj.Marshal(obj)
	tt.Nil(t, err)
	tt.Equal(t, `{"X":1,"Y":2,"Z":3}`, string(j))
}

func TestMarshalNestedPtr(t *testing.T) {
	type Inner struct {
		X int
	}
	type Wrap struct {
		*Inner
	}
	obj := &Wrap{Inner: &Inner{X: 3}}
	j, err := oj.Marshal(obj)
	tt.Nil(t, err)
	tt.Equal(t, `{"X":3}`, string(j))
}

func TestMarshalMap(t *testing.T) {
	type Dap struct {
		M map[string]*Dummy
	}
	d := Dap{M: map[string]*Dummy{
		"a": {Val: 1},
	}}
	j, err := oj.Marshal(&d)
	tt.Nil(t, err)
	tt.Equal(t, `{"M":{"a":{"Val":1}}}`, string(j))
}

func TestMarshalTypeAlias(t *testing.T) {
	type Stringy string
	d := Stringy("s")
	j, err := oj.Marshal(&d)
	tt.Nil(t, err)
	tt.Equal(t, `"s"`, string(j))
}

func TestMarshalWithWriter(t *testing.T) {
	j, err := oj.Marshal([]any{true}, &oj.Writer{})
	tt.Nil(t, err)
	tt.Equal(t, "[true]", string(j))
}

func TestWriteStructWide(t *testing.T) {
	type Nest struct {
		Dig   *Nest
		Level int
	}
	var b strings.Builder
	opt := oj.Options{Tab: true, OmitNil: true}
	var n *Nest
	for i := 40; 0 < i; i-- {
		n = &Nest{Dig: n, Level: i}
	}
	err := oj.Write(&b, n, &opt)
	tt.Nil(t, err)
	tt.Equal(t, 3098, len(b.String()))

	b.Reset()
	opt.Tab = false
	opt.Indent = 8
	err = oj.Write(&b, n, &opt)
	tt.Nil(t, err)
	tt.Equal(t, 13166, len(b.String()))

	b.Reset()
	opt.Indent = 0
	err = oj.Write(&b, n, &opt)
	tt.Nil(t, err)
	tt.Equal(t, 744, len(b.String()))
}

func TestWriteStructCreateKey(t *testing.T) {
	type Sample struct {
		X int
		Y int
		z int
	}
	sample := Sample{X: 1, Y: 2, z: 3}
	opt := oj.Options{Indent: 2, CreateKey: "^"}
	s := oj.JSON(&sample, &opt)
	tt.Equal(t, `{
  "^": "Sample",
  "x": 1,
  "y": 2
}`, s)

	opt.FullTypePath = true
	s = oj.JSON(&sample, &opt)
	tt.Equal(t, `{
  "^": "github.com/ohler55/ojg/oj_test/Sample",
  "x": 1,
  "y": 2
}`, s)

	opt.Indent = 0
	s = oj.JSON(&sample, &opt)
	tt.Equal(t, `{"^":"github.com/ohler55/ojg/oj_test/Sample","x":1,"y":2}`, s)

	opt.FullTypePath = false
	s = oj.JSON(&sample, &opt)
	tt.Equal(t, `{"^":"Sample","x":1,"y":2}`, s)
}

func TestWriteStruct(t *testing.T) {
	type Sample struct {
		X []int
		Y map[string]int
		Z *int
	}
	sample := Sample{X: []int{1}, Y: map[string]int{"y": 2}}
	opt := oj.Options{Indent: 2, OmitNil: true}
	s := oj.JSON(&sample, &opt)
	tt.Equal(t, `{
  "x": [
    1
  ],
  "y": {
    "y": 2
  }
}`, s)
}

func TestWriteStructSkip(t *testing.T) {
	type Skippy struct {
		X int `json:"a,omitempty"`
		Y int `json:"b,omitempty"`
		z int
	}
	opt := oj.Options{Indent: 2, OmitNil: true, UseTags: true}
	skippy := Skippy{X: 0, Y: 1, z: 2}
	s := oj.JSON(&skippy, &opt)
	tt.Equal(t, `{
  "b": 1
}`, s)
	opt.Indent = 0
	s = oj.JSON(&skippy, &opt)
	tt.Equal(t, `{"b":1}`, s)

	opt.Indent = 2
	skippy.X = 1
	skippy.Y = 0
	s = oj.JSON(&skippy, &opt)
	tt.Equal(t, `{
  "a": 1
}`, s)

	opt.Indent = 0
	s = oj.JSON(&skippy, &opt)
	tt.Equal(t, `{"a":1}`, s)
}

func TestWriteStructSkipEmpty(t *testing.T) {
	opt := oj.Options{Indent: 2, OmitNil: true, OmitEmpty: true}
	type empty struct {
		X string
		Y []any
		Z map[string]any
	}
	s := oj.JSON(&empty{X: "", Y: []any{}, Z: map[string]any{}}, &opt)
	tt.Equal(t, `{}`, s)
}

func TestWriteStructSkipReflectEmpty(t *testing.T) {
	opt := oj.Options{Indent: 2, OmitNil: true, OmitEmpty: true}
	type empty struct {
		X string
		Y []int
		Z map[string]int
	}
	s := oj.JSON(&empty{X: "", Y: []int{}, Z: map[string]int{}}, &opt)
	tt.Equal(t, `{}`, s)

	opt.Indent = 0
	s = oj.JSON(&empty{X: "", Y: []int{}, Z: map[string]int{}}, &opt)
	tt.Equal(t, `{}`, s)
}

func TestWriteReflectMapEmpty(t *testing.T) {
	opt := oj.Options{Indent: 2, OmitNil: true, OmitEmpty: true}

	type str string
	s := oj.JSON(map[string]str{"x": str("abc")}, &opt)
	tt.Equal(t, `{
  "x": "abc"
}`, s)
	s = oj.JSON(map[string]str{"x": str("")}, &opt)
	tt.Equal(t, `{}`, s)

	s = oj.JSON(map[string][]int{"x": {}}, &opt)
	tt.Equal(t, `{}`, s)

	s = oj.JSON(map[string]map[string]int{"x": {}}, &opt)
	tt.Equal(t, `{}`, s)

	opt.Indent = 0
	s = oj.JSON(map[string]str{"x": str("abc")}, &opt)
	tt.Equal(t, `{"x":"abc"}`, s)

	s = oj.JSON(map[string]str{"x": str("")}, &opt)
	tt.Equal(t, `{}`, s)

	s = oj.JSON(map[string][]int{"x": {}}, &opt)
	tt.Equal(t, `{}`, s)

	s = oj.JSON(map[string]map[string]int{"x": {}}, &opt)
	tt.Equal(t, `{}`, s)
}

func TestWriteSliceWide(t *testing.T) {
	type Nest struct {
		Dig []Nest
	}
	opt := oj.Options{Tab: true}
	n := &Nest{}
	for i := 20; 0 < i; i-- {
		n = &Nest{Dig: []Nest{*n}}
	}
	s := oj.JSON(n, &opt)
	tt.Equal(t, 1852, len(s))

	opt.Tab = false
	opt.Indent = 4
	s = oj.JSON(n, &opt)
	tt.Equal(t, 6713, len(s))

	opt.Indent = 0
	s = oj.JSON(n, &opt)
	tt.Equal(t, 210, len(s))
}

func TestWriteSliceArray(t *testing.T) {
	type Matrix struct {
		Rows [][4]int
	}
	opt := oj.Options{Indent: 2}
	m := &Matrix{Rows: [][4]int{{1, 2, 3, 4}}}
	s := oj.JSON(m, &opt)
	tt.Equal(t, `{
  "rows": [
    [
      1,
      2,
      3,
      4
    ]
  ]
}`, s)

	opt.Indent = 0
	s = oj.JSON(m, &opt)
	tt.Equal(t, `{"rows":[[1,2,3,4]]}`, s)

	opt.OmitNil = false
	s = oj.JSON(&Matrix{}, &opt)
	tt.Equal(t, `{"rows":[]}`, s)
}

func TestWriteSliceMap(t *testing.T) {
	type SMS struct {
		Maps []map[string]int
	}
	opt := oj.Options{Indent: 2, Sort: true}
	m := &SMS{Maps: []map[string]int{{"x": 1, "y": 2}}}
	s := oj.JSON(m, &opt)
	tt.Equal(t, `{
  "maps": [
    {
      "x": 1,
      "y": 2
    }
  ]
}`, s)

	opt.Indent = 0
	s = oj.JSON(m, &opt)
	tt.Equal(t, `{"maps":[{"x":1,"y":2}]}`, s)

	opt.OmitEmpty = true
	s = oj.JSON(&SMS{}, &opt)
	tt.Equal(t, `{}`, s)
}

func TestWriteMapWide(t *testing.T) {
	type Nest struct {
		Dig map[string]*Nest
	}
	opt := oj.Options{Tab: true, OmitNil: true}
	n := &Nest{map[string]*Nest{"x": nil}}
	for i := 16; 0 < i; i-- {
		n = &Nest{Dig: map[string]*Nest{"x": n}}
	}
	s := oj.JSON(n, &opt)
	tt.Equal(t, 1396, len(s))

	opt.Tab = false
	opt.Indent = 4
	s = oj.JSON(n, &opt)
	tt.Equal(t, 4685, len(s))

	opt.Indent = 0
	s = oj.JSON(n, &opt)
	tt.Equal(t, 234, len(s))

	opt.OmitEmpty = true
	s = oj.JSON(&Nest{}, &opt)
	tt.Equal(t, "{}", s)
}

func TestWriteMapSlice(t *testing.T) {
	m := map[string][]int{"x": {1, 2, 3}, "y": {}}
	opt := oj.Options{Indent: 2, OmitNil: true, Sort: true}
	s := oj.JSON(m, &opt)
	tt.Equal(t, `{
  "x": [
    1,
    2,
    3
  ]
}`, s)

	opt.OmitNil = false
	s = oj.JSON(m, &opt)
	tt.Equal(t, `{
  "x": [
    1,
    2,
    3
  ],
  "y": []
}`, s)

	opt.Indent = 0
	s = oj.JSON(m, &opt)
	tt.Equal(t, `{"x":[1,2,3],"y":[]}`, s)

	opt.OmitNil = true
	s = oj.JSON(m, &opt)
	tt.Equal(t, `{"x":[1,2,3]}`, s)
}

func TestWriteMapMap(t *testing.T) {
	m := map[string]map[string]int{"x": {"y": 3}, "z": {}}
	opt := oj.Options{Indent: 2, OmitNil: true, Sort: true}
	s := oj.JSON(m, &opt)
	tt.Equal(t, `{
  "x": {
    "y": 3
  }
}`, s)

	opt.Indent = 0
	s = oj.JSON(m, &opt)
	tt.Equal(t, `{"x":{"y":3}}`, s)
}

func TestWriteStructOther(t *testing.T) {
	type Sample struct {
		X *int
		Y int
	}
	x := 1
	sample := Sample{X: &x, Y: 2}
	opt := oj.Options{Indent: 2}
	b, err := oj.Marshal(&sample, &opt)
	tt.Nil(t, err)
	tt.Equal(t, `{
  "x": 1,
  "y": 2
}`, string(b))

	opt.Indent = 0
	b, err = oj.Marshal(&sample, &opt)
	tt.Nil(t, err)
	tt.Equal(t, `{"x":1,"y":2}`, string(b))
}

func TestWriteStructOmit(t *testing.T) {
	type Sample struct {
		X *int
	}
	sample := Sample{X: nil}
	opt := oj.Options{Indent: 2, OmitNil: true}
	b, err := oj.Marshal(&sample, &opt)
	tt.Nil(t, err)
	tt.Equal(t, `{}`, string(b))

	opt.Indent = 0
	b, err = oj.Marshal(&sample, &opt)
	tt.Nil(t, err)
	tt.Equal(t, `{}`, string(b))
}

func TestWriteStructEmbed(t *testing.T) {
	type In struct {
		X int
	}
	type Out struct {
		In In
		Y  int
	}
	o := Out{In: In{X: 1}, Y: 2}
	opt := oj.Options{Indent: 2}
	b, err := oj.Marshal(&o, &opt)
	tt.Nil(t, err)
	tt.Equal(t, `{
  "in": {
    "x": 1
  },
  "y": 2
}`, string(b))

	opt.Indent = 0
	b, err = oj.Marshal(&o, &opt)
	tt.Nil(t, err)
	tt.Equal(t, `{"in":{"x":1},"y":2}`, string(b))
}

func TestWriteStructAnonymous(t *testing.T) {
	type In struct {
		X int
	}
	type Out struct {
		In
		Y int
	}
	o := Out{In: In{X: 1}, Y: 2}
	opt := oj.Options{Indent: 2, NestEmbed: true}
	b, err := oj.Marshal(&o, &opt)
	tt.Nil(t, err)
	tt.Equal(t, `{
  "in": {
    "x": 1
  },
  "y": 2
}`, string(b))

	opt.Indent = 0
	b, err = oj.Marshal(&o, &opt)
	tt.Nil(t, err)
	tt.Equal(t, `{"in":{"x":1},"y":2}`, string(b))
}

func TestWriteSliceNil(t *testing.T) {
	var a []any
	b, err := oj.Marshal(a)
	tt.Nil(t, err)
	tt.Equal(t, "null", string(b))

	a = []any{}
	b, err = oj.Marshal(a)
	tt.Nil(t, err)
	tt.Equal(t, "[]", string(b))
}

func TestWriteNilPointerElement(t *testing.T) {
	type inner struct{ X int }
	for _, d := range []struct {
		value  any
		expect string
	}{
		{value: []*inner{nil, {X: 1}}, expect: `[null,{"X":1}]`},
		{value: [2]*int{}, expect: `[null,null]`},
		{value: []**int{nil}, expect: `[null]`},
		{value: map[string]*inner{"a": nil}, expect: `{"a":null}`},
		{value: map[int]*string{1: nil}, expect: `{"1":null}`},
		{value: struct{ L []*inner }{L: []*inner{nil}}, expect: `{"L":[null]}`},
		{value: struct{ M map[string]*inner }{M: map[string]*inner{"a": nil}}, expect: `{"M":{"a":null}}`},
	} {
		b, err := oj.Marshal(d.value)
		tt.Nil(t, err, "%T", d.value)
		tt.Equal(t, d.expect, string(b), "%T", d.value)
		tt.Equal(t, d.expect, oj.JSON(d.value, &ojg.Options{KeyExact: true}), "%T", d.value)

		b, err = json.Marshal(d.value)
		tt.Nil(t, err, "%T", d.value)
		tt.Equal(t, d.expect, string(b), "encoding/json %T", d.value)
	}
	tt.Equal(t, `{}`, oj.JSON(map[string]*inner{"a": nil}, &ojg.Options{OmitNil: true}))
}

func TestWriteStrictPanic(t *testing.T) {
	_, err := oj.Marshal(func() {}, 2)
	tt.NotNil(t, err)

	_, err = oj.Marshal(func() {})
	tt.NotNil(t, err)
}

type Marsha struct {
	val int
}

func (m *Marsha) MarshalJSON() ([]byte, error) {
	if m.val == 5 {
		return nil, fmt.Errorf("oops")
	}
	return []byte(fmt.Sprintf(`{"v":%d}`, m.val)), nil
}

func TestMarshalMarshaler(t *testing.T) {
	j, err := oj.Marshal(&Marsha{val: 3})
	tt.Nil(t, err)
	tt.Equal(t, `{"v":3}`, string(j))

	_, err = oj.Marshal(&Marsha{val: 5})
	tt.NotNil(t, err)
}

type TM struct {
	val int
}

func (tm *TM) MarshalText() ([]byte, error) {
	if tm.val == 5 {
		return nil, fmt.Errorf("oops")
	}
	return []byte(fmt.Sprintf("-- %d --", tm.val)), nil
}

func TestMarshalTextMarshaler(t *testing.T) {
	j, err := oj.Marshal(&TM{val: 3})
	tt.Nil(t, err)
	tt.Equal(t, `"-- 3 --"`, string(j))

	_, err = oj.Marshal(&TM{val: 5})
	tt.NotNil(t, err)
}

func TestMarshalNilMarshaler(t *testing.T) {
	var m *Marsha
	var tm *TM
	var nt *time.Time
	var nf *big.Float
	for _, v := range []any{
		m,
		tm,
		nt,
		[]any{m},
		[]any{tm},
		[]any{nt},
		map[string]any{"m": m},
		map[string]any{"m": tm},
		map[string]any{"at": nt},
		map[string]any{"f": nf},
		struct{ V any }{V: nt},
	} {
		expect, err := json.Marshal(v)
		tt.Nil(t, err, "%T", v)
		b, err := oj.Marshal(v)
		tt.Nil(t, err, "%T", v)
		tt.Equal(t, string(expect), string(b), "%T", v)
	}
}

// Both has two encodings, a struct field is written with MarshalJSON().
type Both struct{ val int }

func (b Both) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf(`"json %d"`, b.val)), nil
}

func (b Both) Simplify() any {
	return "simplify"
}

type BothText struct{ val int }

func (b *BothText) MarshalText() ([]byte, error) {
	return []byte(fmt.Sprintf("text %d", b.val)), nil
}

func (b *BothText) Generic() gen.Node {
	return gen.String("generic")
}

func TestMarshalElement(t *testing.T) {
	when := time.Date(2026, 1, 2, 3, 4, 5, 6000, time.UTC)
	raw := json.RawMessage(`{"x":[1,true]}`)
	ip := net.IPv4(10, 0, 0, 1)
	opt := ojg.GoOptions
	opt.Sort = true
	for _, v := range []any{
		[]time.Time{when},
		[]*time.Time{&when, nil},
		[1]time.Time{when},
		map[string]time.Time{"a": when},
		map[string]*time.Time{"a": &when, "b": nil},
		[][]time.Time{{when}, {}},
		map[string][]time.Time{"a": {when}},
		struct{ F []time.Time }{F: []time.Time{when}},
		&struct{ F map[string]time.Time }{F: map[string]time.Time{"a": when}},
		// Not a struct.
		[]json.RawMessage{raw, nil},
		[]*json.RawMessage{&raw, nil},
		map[string]json.RawMessage{"a": raw, "b": nil},
		[]net.IP{ip, nil},
		map[string]net.IP{"a": ip, "b": {}},
		// Pointer receiver, only used if there is a pointer to the element.
		[]Marsha{{val: 3}},
		[]*Marsha{{val: 3}, nil},
		[1]Marsha{{val: 3}},
		&[1]Marsha{{val: 3}},
		struct{ F [1]Marsha }{F: [1]Marsha{{val: 3}}},
		&struct{ F [1]Marsha }{F: [1]Marsha{{val: 3}}},
		[]struct{ F [1]TM }{{F: [1]TM{{val: 3}}}},
		&struct{ F [1]big.Int }{F: [1]big.Int{*big.NewInt(12)}},
		map[string]Marsha{"a": {val: 3}},
		map[string]*Marsha{"a": {val: 3}, "b": nil},
		[]TM{{val: 3}},
		[]*TM{{val: 3}, nil},
		map[string]TM{"a": {val: 3}},
		map[string]*TM{"a": {val: 3}, "b": nil},
		[]big.Int{*big.NewInt(12)},
		[]*big.Int{big.NewInt(12), nil},
		// More than one encoding, the same one as for a field is used.
		&struct {
			F Both
			G BothText
		}{},
		[]Both{{val: 3}},
		[]*Both{{val: 3}, nil},
		[1]Both{{val: 3}},
		map[string]Both{"a": {val: 3}},
		map[string]*Both{"a": {val: 3}},
		[]BothText{{val: 3}},
		[]*BothText{{val: 3}, nil},
		map[string]*BothText{"a": {val: 3}},
		// Depends on the value.
		[]json.Marshaler{&Marsha{val: 3}, nil},
		// No encoding of their own.
		[]Dummy{{Val: 3}},
		map[string]Stew{"a": {1, 2}},
		[]time.Duration{time.Second},
	} {
		expect, err := json.Marshal(v)
		tt.Nil(t, err, "%T", v)

		opt.Indent = 0
		b, err := oj.Marshal(v, &opt)
		tt.Nil(t, err, "%T", v)
		tt.Equal(t, string(expect), string(b), "%T", v)

		opt.Indent = 2
		b, err = oj.Marshal(v, &opt)
		tt.Nil(t, err, "%T indented", v)
		var bb bytes.Buffer
		tt.Nil(t, json.Compact(&bb, b), "%T indented", v)
		tt.Equal(t, string(expect), bb.String(), "%T indented", v)
	}
	for _, v := range []any{
		[]Marsha{{val: 3}, {val: 5}},
		[]*Marsha{{val: 5}},
		map[string]*TM{"a": {val: 5}},
	} {
		_, err := oj.Marshal(v)
		tt.NotNil(t, err, "%T", v)
		_, err = oj.Marshal(v, 2)
		tt.NotNil(t, err, "%T indented", v)
	}
}

func TestWriteElementSimplify(t *testing.T) {
	opt := ojg.Options{Sort: true}
	for _, d := range []struct {
		value  any
		expect string
	}{
		{value: []simon{{x: 3}}, expect: `[{"type":"simon","x":3}]`},
		{value: []*simon{{x: 3}, nil}, expect: `[{"type":"simon","x":3},null]`},
		{value: map[string]*simon{"a": {x: 3}}, expect: `{"a":{"type":"simon","x":3}}`},
		{value: []genny{{val: 3}}, expect: `[{"type":"genny","val":3}]`},
		{value: []*genny{{val: 3}, nil}, expect: `[{"type":"genny","val":3},null]`},
		{value: map[string]*genny{"a": {val: 3}}, expect: `{"a":{"type":"genny","val":3}}`},
	} {
		tt.Equal(t, d.expect, oj.JSON(d.value, &opt), "%T", d.value)
	}
	opt.Indent = 2
	tt.Equal(t, `{
  "a": [
    {
      "type": "simon",
      "x": 3
    },
    null
  ]
}`, oj.JSON(map[string][]*simon{"a": {{x: 3}, nil}}, &opt))
}

func TestWriteElementTime(t *testing.T) {
	when := time.Date(2026, 1, 2, 3, 4, 5, 6000, time.UTC)
	for _, d := range []struct {
		opt    ojg.Options
		expect string
	}{
		{expect: `"2026-01-02T03:04:05.000006Z"`}, // same as a struct field
		{opt: ojg.Options{TimeFormat: "nano"}, expect: `1767323045000006000`},
		{opt: ojg.Options{TimeFormat: "second"}, expect: `1767323045.000006000`},
		{opt: ojg.Options{TimeFormat: "2006-01-02"}, expect: `"2026-01-02"`},
		{opt: ojg.Options{TimeWrap: "@"}, expect: `{"@":1767323045000006000}`},
		{opt: ojg.Options{TimeMap: true, CreateKey: "^"}, expect: `{"^":"Time","value":1767323045000006000}`},
	} {
		opt := d.opt
		tt.Equal(t, `[`+d.expect+`]`, oj.JSON([]time.Time{when}, &opt))
		tt.Equal(t, `[`+d.expect+`]`, oj.JSON([]*time.Time{&when}, &opt))
		tt.Equal(t, `{"a":`+d.expect+`}`, oj.JSON(map[string]time.Time{"a": when}, &opt))
		tt.Equal(t, `{"a":`+d.expect+`}`, oj.JSON(map[string]*time.Time{"a": &when}, &opt))
		opt.Indent = 2
		tt.Equal(t, "[\n  "+d.expect+"\n]", oj.JSON([]time.Time{when}, &opt))
		tt.Equal(t, "{\n  \"a\": "+d.expect+"\n}", oj.JSON(map[string]time.Time{"a": when}, &opt))
	}
}

func TestWriteElementOmit(t *testing.T) {
	type sample map[string]json.RawMessage
	for _, indent := range []int{0, 2} {
		for _, opt := range []*ojg.Options{
			{Indent: indent, OmitNil: true},
			{Indent: indent, OmitEmpty: true},
		} {
			tt.Equal(t, `{}`, oj.JSON(sample{"a": nil, "b": {}}, opt))
			tt.Equal(t, `{}`, oj.JSON(map[string]net.IP{"a": {}}, opt))
		}
		opt := ojg.Options{Indent: indent, OmitNil: true}
		tt.Equal(t, `{}`, oj.JSON(map[string]*Marsha{"a": nil}, &opt))
		tt.Equal(t, `{}`, oj.JSON(map[string]*time.Time{"a": nil}, &opt))
	}
}

func TestMarshalNoAddr(t *testing.T) {
	type Sample struct {
		When time.Time
		Mars Marsha
	}
	testCase := Sample{
		When: time.Unix(0, 0),
		Mars: Marsha{val: 3},
	}
	ojg.ErrorWithStack = true
	_, err := oj.Marshal(testCase)
	tt.Nil(t, err)
}

func TestWriteFloatFormat(t *testing.T) {
	var wr oj.Writer
	wr.FloatFormat = "%05.2f"
	j := wr.MustJSON(1.234)
	tt.Equal(t, `01.23`, string(j))

	j = wr.MustJSON(float32(1.234))
	tt.Equal(t, `01.23`, string(j))
}

func TestWriteNaN(t *testing.T) {
	var (
		wr oj.Writer
		bb bytes.Buffer
	)
	wr.Strict = true
	err := wr.Write(&bb, math.NaN())
	tt.NotNil(t, err)

	err = wr.Write(&bb, float32(math.NaN()))
	tt.NotNil(t, err)
}

func TestBase64Bytes(t *testing.T) {
	wr := oj.Writer{}
	wr.BytesAs = ojg.BytesAsBase64
	for _, data := range [][]byte{nil, {}, {0}, {0xff, 0xef}, bytes.Repeat([]byte{0xfb, 0xff, 0}, 512)} {
		want, err := json.Marshal([]any{"prefix", data})
		if err != nil {
			t.Fatal(err)
		}
		if data == nil {
			// The writer treats a nil byte slice as an empty string.
			want = []byte(`["prefix",""]`)
		}
		tt.Equal(t, string(want), string(wr.MustJSON([]any{"prefix", data})))
	}
}

func BenchmarkBase64Bytes(b *testing.B) {
	wr := oj.Writer{}
	wr.BytesAs = ojg.BytesAsBase64
	var data any = make([]byte, 32*1024)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		wr.MustJSON(data)
	}
}

func BenchmarkMarshalFlat(b *testing.B) {
	m := Mix{
		Val:   1,
		Str:   2,
		Title: "Mix",
		Skip:  4,
		Dash:  5.5,
		Boo:   true,
	}
	for i := 0; i < b.N; i++ {
		if _, err := oj.Marshal(&m); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkMarshalNestList(b *testing.B) {
	n := Nest{
		List: []*Dummy{
			{Val: 1},
			{Val: 2},
			{Val: 3},
		},
	}
	for i := 0; i < b.N; i++ {
		if _, err := oj.Marshal(&n); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkWriteNestIndentList(b *testing.B) {
	n := Nest{
		List: []*Dummy{
			{Val: 1},
			{Val: 2},
			{Val: 3},
		},
	}
	wr := oj.Writer{Options: oj.Options{Indent: 2}}
	for i := 0; i < b.N; i++ {
		_ = wr.JSON(&n)
	}
}

func BenchmarkMarshalMap(b *testing.B) {
	type Dap struct {
		M map[string]*Dummy
	}
	d := Dap{M: map[string]*Dummy{
		"a": {Val: 1},
		"b": {Val: 2},
		"c": {Val: 3},
	}}
	for i := 0; i < b.N; i++ {
		if _, err := oj.Marshal(&d); err != nil {
			b.Fatal(err)
		}
	}
}

type WithDec struct {
	A any `json:"a"`
	B any `json:"b,omitempty"`
	C any `json:"c"`
}

func TestWriteOmitemptyDecoration(t *testing.T) {
	var wd WithDec

	j, err := oj.Marshal(wd, ojg.GoOptions)
	tt.Nil(t, err)
	tt.Equal(t, `{"a":null,"c":null}`, string(j))
}

type ozValue struct {
	N int
}

func (z ozValue) IsZero() bool {
	return z.N == -1
}

type ozPointer struct {
	N int
}

func (z *ozPointer) IsZero() bool {
	return z != nil && z.N == -1
}

type ozZeroer interface {
	IsZero() bool
}

func TestWriteStructOmitZero(t *testing.T) {
	type Sample struct {
		H time.Time `json:"h,omitzero"`
		A [2]int    `json:"a,omitzero"`
		S struct {
			X int
			Y string
		} `json:"s,omitzero"`
		E []int `json:"e,omitempty,omitzero"`
		F []int `json:"f,omitzero"`
		N int   `json:"n"`
	}
	var sample Sample
	sample.N = 3
	sample.E = []int{}

	j, err := oj.Marshal(sample, ojg.GoOptions)
	tt.Nil(t, err)
	tt.Equal(t, `{"n":3}`, string(j))

	sample.F = []int{}
	j, err = oj.Marshal(sample, ojg.GoOptions)
	tt.Nil(t, err)
	tt.Equal(t, `{"f":[],"n":3}`, string(j))
	sample.F = nil

	sample.A[1] = 1
	j, err = oj.Marshal(&sample, ojg.GoOptions)
	tt.Nil(t, err)
	tt.Equal(t, `{"a":[0,1],"n":3}`, string(j))

	sample.A = [2]int{}
	sample.S.X = 1
	j, err = oj.Marshal(sample, ojg.GoOptions)
	tt.Nil(t, err)
	tt.Equal(t, `{"n":3,"s":{"X":1,"Y":""}}`, string(j))
}

func TestWriteStructOmitZeroIsZero(t *testing.T) {
	type Sample struct {
		V  ozValue    `json:"v,omitzero"`
		P  ozPointer  `json:"p,omitzero"`
		PP *ozPointer `json:"pp,omitzero"`
		I  ozZeroer   `json:"i,omitzero"`
		N  int        `json:"n"`
	}
	sample := Sample{N: 3}
	j, err := oj.Marshal(sample, ojg.GoOptions)
	tt.Nil(t, err)
	tt.Equal(t, `{"n":3,"p":{"N":0},"v":{"N":0}}`, string(j))

	sample.V.N = -1
	sample.P.N = -1
	sample.PP = &ozPointer{N: -1}
	sample.I = ozValue{N: -1}
	j, err = oj.Marshal(&sample, ojg.GoOptions)
	tt.Nil(t, err)
	tt.Equal(t, `{"n":3}`, string(j))

	j, err = oj.Marshal(sample, ojg.GoOptions)
	tt.Nil(t, err)
	tt.Equal(t, `{"n":3}`, string(j))

	sample.I = (*ozPointer)(nil)
	sample.PP = nil
	j, err = oj.Marshal(sample, ojg.GoOptions)
	tt.Nil(t, err)
	tt.Equal(t, `{"n":3}`, string(j))
	j, err = oj.Marshal(&sample, ojg.GoOptions)
	tt.Nil(t, err)
	tt.Equal(t, `{"n":3}`, string(j))
}

func TestWriteStructOmitZeroKinds(t *testing.T) {
	type Inner struct {
		S string
		L []int
		I any
		P *int
		F [2]float64
	}
	type Sample struct {
		B  bool           `json:"b,omitzero"`
		F  float64        `json:"f,omitzero"`
		S  string         `json:"s,omitzero"`
		M  map[string]int `json:"m,omitzero"`
		I  any            `json:"i,omitzero"`
		P  *int           `json:"p,omitzero"`
		AS [2]string      `json:"as,omitzero"`
		AI [1]Inner       `json:"ai,omitzero"`
		U  struct{}       `json:"u,omitzero"`
		X  Inner          `json:"x,omitzero"`
	}
	n := 0
	for _, d := range []struct {
		set    func(s *Sample)
		expect string
	}{
		{set: func(s *Sample) {}, expect: `{}`},
		{set: func(s *Sample) { s.S = "abc"[:0]; s.AS[1] = "abc"[:0]; s.X.S = "abc"[:0] }, expect: `{}`},
		{set: func(s *Sample) { s.B = true }, expect: `{"b":true}`},
		{set: func(s *Sample) { s.F = 0.5 }, expect: `{"f":0.5}`},
		{set: func(s *Sample) { s.S = "x" }, expect: `{"s":"x"}`},
		{set: func(s *Sample) { s.M = map[string]int{} }, expect: `{"m":{}}`},
		{set: func(s *Sample) { s.I = 0 }, expect: `{"i":0}`},
		{set: func(s *Sample) { s.P = &n }, expect: `{"p":0}`},
		{set: func(s *Sample) { s.AS[1] = "x" }, expect: `{"as":["","x"]}`},
		{set: func(s *Sample) { s.AI[0].F[1] = 1 }, expect: `{"ai":[{"F":[0,1],"I":null,"L":[],"P":null,"S":""}]}`},
		{set: func(s *Sample) { s.X.I = 1 }, expect: `{"x":{"F":[0,0],"I":1,"L":[],"P":null,"S":""}}`},
	} {
		var sample Sample
		d.set(&sample)
		j, err := oj.Marshal(sample, ojg.GoOptions)
		tt.Nil(t, err)
		tt.Equal(t, d.expect, string(j), "by value")
		j, err = oj.Marshal(&sample, ojg.GoOptions)
		tt.Nil(t, err)
		tt.Equal(t, d.expect, string(j), "by pointer")
	}
	// A negative zero is zero but has a bit set.
	neg := math.Copysign(0, -1)
	type Negative struct {
		F32 float32       `json:"f32,omitzero"`
		F64 float64       `json:"f64,omitzero"`
		C64 complex64     `json:"c64,omitzero"`
		C   complex128    `json:"c,omitzero"`
		A   [2]float64    `json:"a,omitzero"`
		AC  [1]complex128 `json:"ac,omitzero"`
	}
	j, err := oj.Marshal(&Negative{
		F32: float32(neg),
		F64: neg,
		C64: complex(float32(neg), 0),
		C:   complex(0, neg),
		A:   [2]float64{0, neg},
		AC:  [1]complex128{complex(neg, neg)},
	}, ojg.GoOptions)
	tt.Nil(t, err)
	tt.Equal(t, `{}`, string(j))
}

func TestWriteStructOmitZeroEmbedded(t *testing.T) {
	type hidden struct {
		A int `json:"a,omitzero"`
	}
	type Sample struct {
		hidden
		B int `json:"b"`
	}
	j, err := oj.Marshal(Sample{B: 2}, ojg.GoOptions)
	tt.Nil(t, err)
	tt.Equal(t, `{"b":2}`, string(j))

	j, err = oj.Marshal(Sample{hidden: hidden{A: 1}, B: 2}, ojg.GoOptions)
	tt.Nil(t, err)
	tt.Equal(t, `{"a":1,"b":2}`, string(j))

	type Pointed struct {
		A int `json:"a,omitzero"`
	}
	type PtrSample struct {
		*Pointed
		B int `json:"b"`
	}
	j, err = oj.Marshal(PtrSample{B: 2}, ojg.GoOptions)
	tt.Nil(t, err)
	tt.Equal(t, `{"b":2}`, string(j))

	j, err = oj.Marshal(PtrSample{Pointed: &Pointed{}, B: 2}, ojg.GoOptions)
	tt.Nil(t, err)
	tt.Equal(t, `{"b":2}`, string(j))

	j, err = oj.Marshal(PtrSample{Pointed: &Pointed{A: 1}, B: 2}, ojg.GoOptions)
	tt.Nil(t, err)
	tt.Equal(t, `{"a":1,"b":2}`, string(j))
}

type A interface {
}

type B struct {
	A
}

func TestWriteAnonInterface(t *testing.T) {
	j, err := oj.Marshal(&B{})
	tt.Nil(t, err)
	tt.Equal(t, `{"A":null}`, string(j))
}

// func TestWriteDev(t *testing.T) {
// 	b := B{}
// 	b.A = 7

// 	j, err := oj.Marshal(&b)
// 	tt.Nil(t, err)

// 	fmt.Printf("%s - %s\n", err, j)
// }

type (
	namedInt     int
	namedInt8    int8
	namedInt16   int16
	namedInt32   int32
	namedInt64   int64
	namedUint    uint
	namedUint8   uint8
	namedUint16  uint16
	namedUint32  uint32
	namedUint64  uint64
	namedFloat32 float32
	namedFloat64 float64
	namedBool    bool
)

type namedFields struct {
	I   namedInt
	I8  namedInt8
	I16 namedInt16
	I32 namedInt32
	I64 namedInt64
	U   namedUint
	U8  namedUint8
	U16 namedUint16
	U32 namedUint32
	U64 namedUint64
	F32 namedFloat32
	F64 namedFloat64
	B   namedBool
	D   time.Duration
}

type namedStringFields struct {
	I   namedInt     `json:"i,string"`
	I8  namedInt8    `json:"i8,string"`
	I16 namedInt16   `json:"i16,string"`
	I32 namedInt32   `json:"i32,string"`
	I64 namedInt64   `json:"i64,string"`
	U   namedUint    `json:"u,string"`
	U8  namedUint8   `json:"u8,string"`
	U16 namedUint16  `json:"u16,string"`
	U32 namedUint32  `json:"u32,string"`
	U64 namedUint64  `json:"u64,string"`
	F32 namedFloat32 `json:"f32,string"`
	F64 namedFloat64 `json:"f64,string"`
	B   namedBool    `json:"b,string"`
}

func TestWriteNamedTypeFieldNoAddr(t *testing.T) {
	full := namedFields{
		I: -1, I8: -8, I16: -16, I32: -32, I64: -64,
		U: 1, U8: 8, U16: 16, U32: 32, U64: 64,
		F32: 1.5, F64: 2.5, B: true, D: time.Second,
	}
	// A struct passed by value can not be addressed so each field is read
	// with reflect. A field of a named type such as time.Duration used to
	// panic on a type assertion to the underlying type.
	tt.Equal(t,
		`{"b":true,"d":1000000000,"f32":1.5,"f64":2.5,"i":-1,"i16":-16,"i32":-32,"i64":-64,"i8":-8,"u":1,"u16":16,"u32":32,"u64":64,"u8":8}`,
		oj.JSON(full, &ojg.Options{Sort: true}))

	out, err := oj.Marshal(struct{ Timeout time.Duration }{Timeout: time.Second})
	tt.Nil(t, err)
	tt.Equal(t, `{"Timeout":1000000000}`, string(out))

	fullStr := namedStringFields{
		I: -1, I8: -8, I16: -16, I32: -32, I64: -64,
		U: 1, U8: 8, U16: 16, U32: 32, U64: 64,
		F32: 1.5, F64: 2.5, B: true,
	}
	for _, v := range []any{full, namedFields{}, fullStr, namedStringFields{}} {
		for _, opt := range []*ojg.Options{
			{Sort: true},
			{Sort: true, OmitEmpty: true},
			{Sort: true, UseTags: true},
			{Sort: true, UseTags: true, OmitEmpty: true},
			{Sort: true, UseTags: true, Indent: 2},
		} {
			var expect string
			switch tv := v.(type) {
			case namedFields:
				expect = oj.JSON(&tv, opt)
			case namedStringFields:
				expect = oj.JSON(&tv, opt)
			}
			tt.Equal(t, expect, oj.JSON(v, opt), "%T %+v", v, *opt)
		}
	}
}

func TestWriteStructEmbedNonStruct(t *testing.T) {
	type Count int
	type Out struct {
		Count
		Y int
	}
	// An embedded type that is not a struct has no fields to flatten so
	// it is written as a field named after the type, like encoding/json.
	o := Out{Count: 4, Y: 5}
	tt.Equal(t, `{"Count":4,"Y":5}`, oj.JSON(&o, &ojg.Options{Sort: true, UseTags: true}))
	tt.Equal(t, `{"Count":4,"Y":5}`, oj.JSON(&o, &ojg.Options{Sort: true, KeyExact: true}))
	tt.Equal(t, `{"count":4,"y":5}`, oj.JSON(&o, &ojg.Options{Sort: true}))
	tt.Equal(t, `{"count":4,"y":5}`, oj.JSON(&o, &ojg.Options{Sort: true, OmitEmpty: true}))

	type PtrOut struct {
		*Count
		Y int
	}
	c := Count(4)
	tt.Equal(t, `{"Count":4,"Y":5}`, oj.JSON(&PtrOut{Count: &c, Y: 5}, &ojg.Options{Sort: true, UseTags: true}))
}

func TestWriteStructEmbedNilPtr(t *testing.T) {
	type In struct {
		A int
	}
	type Out struct {
		*In
		Y int
	}
	// The fields of a nil embedded pointer are skipped, like encoding/json.
	o := Out{Y: 1}
	for _, opt := range []*ojg.Options{
		{Sort: true, UseTags: true},
		{Sort: true, KeyExact: true},
		{Sort: true, UseTags: true, OmitEmpty: true},
	} {
		tt.Equal(t, `{"Y":1}`, oj.JSON(o, opt), "%+v", *opt)
		tt.Equal(t, `{"Y":1}`, oj.JSON(&o, opt), "%+v", *opt)
	}
	tt.Equal(t, `{"y":1}`, oj.JSON(o, &ojg.Options{Sort: true}))
	out, err := oj.Marshal(o)
	tt.Nil(t, err)
	tt.Equal(t, `{"Y":1}`, string(out))

	o.In = &In{A: 2}
	tt.Equal(t, `{"A":2,"Y":1}`, oj.JSON(o, &ojg.Options{Sort: true, UseTags: true}))
	tt.Equal(t, `{"A":2,"Y":1}`, oj.JSON(&o, &ojg.Options{Sort: true, UseTags: true}))
}

type ShadowIn struct {
	A int
	B int
}

type ShadowOther struct {
	A int
	C int
}

type ShadowTag struct {
	X int `json:"A"`
}

type ShadowOuter struct {
	ShadowIn
	A int
}

type shadowDeep struct {
	ShadowOuter
}

type shadowSameDepth struct {
	ShadowIn
	ShadowOther
}

type shadowTagWins struct {
	ShadowIn
	ShadowTag
}

type ShadowTag2 struct {
	Y int `json:"A"`
}

type shadowOuterFirst struct {
	A int
	ShadowIn
}

type shadowTwoTags struct {
	ShadowTag
	*ShadowTag2
}

func TestWriteStructEmbedShadow(t *testing.T) {
	// A field of an embedded struct is hidden by a less nested field with
	// the same key. Fields with the same key at the same depth are dropped
	// unless only one of them is tagged. The same rules as encoding/json.
	for _, d := range []struct {
		v     any
		tag   string
		exact string
		low   string
	}{
		{
			v:     ShadowOuter{ShadowIn: ShadowIn{A: 1, B: 2}, A: 9},
			tag:   `{"A":9,"B":2}`,
			exact: `{"A":9,"B":2}`,
			low:   `{"a":9,"b":2}`,
		},
		{
			v:     shadowDeep{ShadowOuter{ShadowIn: ShadowIn{A: 1, B: 2}, A: 9}},
			tag:   `{"A":9,"B":2}`,
			exact: `{"A":9,"B":2}`,
			low:   `{"a":9,"b":2}`,
		},
		{
			v:     shadowSameDepth{ShadowIn{A: 1, B: 2}, ShadowOther{A: 3, C: 4}},
			tag:   `{"B":2,"C":4}`,
			exact: `{"B":2,"C":4}`,
			low:   `{"b":2,"c":4}`,
		},
		{
			v:     shadowTagWins{ShadowIn{A: 1, B: 2}, ShadowTag{X: 3}},
			tag:   `{"A":3,"B":2}`,
			exact: `{"A":1,"B":2,"X":3}`,
			low:   `{"a":1,"b":2,"x":3}`,
		},
		{
			v:     shadowOuterFirst{A: 9, ShadowIn: ShadowIn{A: 1, B: 2}},
			tag:   `{"A":9,"B":2}`,
			exact: `{"A":9,"B":2}`,
			low:   `{"a":9,"b":2}`,
		},
		{
			v:     shadowTwoTags{ShadowTag{X: 3}, &ShadowTag2{Y: 4}},
			tag:   `{}`,
			exact: `{"X":3,"Y":4}`,
			low:   `{"x":3,"y":4}`,
		},
	} {
		// Same as encoding/json.
		out, err := json.Marshal(d.v)
		tt.Nil(t, err)
		tt.Equal(t, d.tag, oj.JSON(oj.MustParse(out), &ojg.Options{Sort: true}), "encoding/json %T", d.v)

		tt.Equal(t, d.tag, oj.JSON(d.v, &ojg.Options{Sort: true, UseTags: true}), "%T", d.v)
		tt.Equal(t, d.tag, oj.JSON(d.v, &ojg.Options{Sort: true, UseTags: true, OmitEmpty: true}), "%T", d.v)
		tt.Equal(t, d.exact, oj.JSON(d.v, &ojg.Options{Sort: true, KeyExact: true}), "%T", d.v)
		tt.Equal(t, d.low, oj.JSON(d.v, &ojg.Options{Sort: true}), "%T", d.v)
		tt.Equal(t, d.tag, oj.JSON(oj.MustParseString(oj.JSON(d.v, &ojg.Options{UseTags: true, Indent: 2})), &ojg.Options{Sort: true}), "%T", d.v)

		b, err := oj.Marshal(d.v)
		tt.Nil(t, err)
		tt.Equal(t, d.tag, oj.JSON(oj.MustParse(b), &ojg.Options{Sort: true}), "%T", d.v)
		tt.Equal(t, strings.Count(d.tag, ":"), strings.Count(string(b), ":"), "duplicate key %T %s", d.v, b)
	}
}

type promoIn struct {
	A int
	B string
}

type promoOuter struct {
	promoIn
	X int
}

type promoPtr struct {
	*promoIn
	X int
}

type promoUnicode struct {
	Ä      int    //nolint:asciicheck // a non-ASCII field name is what is tested
	Énorme string //nolint:asciicheck
	X      int
}

type promoInt int

type promoNonStruct struct {
	promoInt
	X int
}

func TestWriteStructUnexportedEmbedAndUnicode(t *testing.T) {
	// Exported fields of an unexported embedded struct and exported fields
	// with a non-ASCII name are written, the same as encoding/json.
	for _, d := range []struct {
		v   any
		tag string
		low string
	}{
		{v: promoOuter{promoIn{A: 1, B: "b"}, 2}, tag: `{"A":1,"B":"b","X":2}`, low: `{"a":1,"b":"b","x":2}`},
		{v: promoPtr{&promoIn{A: 1, B: "b"}, 2}, tag: `{"A":1,"B":"b","X":2}`, low: `{"a":1,"b":"b","x":2}`},
		{v: promoPtr{X: 2}, tag: `{"X":2}`, low: `{"x":2}`},
		{v: promoUnicode{Ä: 1, Énorme: "e", X: 2}, tag: `{"X":2,"Ä":1,"Énorme":"e"}`, low: `{"x":2,"Énorme":"e","ä":1}`},
		{v: promoNonStruct{3, 2}, tag: `{"X":2}`, low: `{"x":2}`},
	} {
		out, err := json.Marshal(d.v)
		tt.Nil(t, err)
		tt.Equal(t, d.tag, oj.JSON(oj.MustParse(out), &ojg.Options{Sort: true}), "encoding/json %T", d.v)

		tt.Equal(t, d.tag, oj.JSON(d.v, &ojg.Options{Sort: true, UseTags: true}), "%T", d.v)
		tt.Equal(t, d.tag, oj.JSON(d.v, &ojg.Options{Sort: true, KeyExact: true}), "%T", d.v)
		tt.Equal(t, d.low, oj.JSON(d.v, &ojg.Options{Sort: true}), "%T", d.v)
		tt.Equal(t, d.tag, oj.JSON(oj.MustParseString(oj.JSON(d.v, &ojg.Options{UseTags: true, Indent: 2})), &ojg.Options{Sort: true}), "%T", d.v)
	}
	// An unexported embedded struct is not written as a nested object.
	tt.Equal(t, `{"X":2}`, oj.JSON(promoOuter{promoIn{A: 1, B: "b"}, 2}, &ojg.Options{Sort: true, UseTags: true, NestEmbed: true}))
}

type TagEmbedIn struct {
	C int
}

type tagEmbedValue struct {
	TagEmbedIn `json:"in"`
	X          int
}

type tagEmbedPtr struct {
	*TagEmbedIn `json:"in"`
	X           int
}

type tagEmbedOmit struct {
	*TagEmbedIn `json:"in,omitempty"`
	X           int
}

type tagEmbedSkip struct {
	TagEmbedIn `json:"-"`
	X          int
}

type tagEmbedNoName struct {
	TagEmbedIn `json:",omitempty"`
	X          int
}

func TestWriteStructTaggedEmbed(t *testing.T) {
	// With UseTags an embedded struct with a name in its json tag is written
	// as a field with that name and one tagged "-" is left out, the same as
	// encoding/json.
	for _, d := range []struct {
		v     any
		tag   string
		exact string
	}{
		{v: tagEmbedValue{TagEmbedIn{C: 3}, 2}, tag: `{"X":2,"in":{"C":3}}`, exact: `{"C":3,"X":2}`},
		{v: &tagEmbedPtr{&TagEmbedIn{C: 3}, 2}, tag: `{"X":2,"in":{"C":3}}`, exact: `{"C":3,"X":2}`},
		{v: tagEmbedPtr{X: 2}, tag: `{"X":2,"in":null}`, exact: `{"X":2}`},
		{v: tagEmbedOmit{X: 2}, tag: `{"X":2}`, exact: `{"X":2}`},
		{v: tagEmbedSkip{TagEmbedIn{C: 3}, 2}, tag: `{"X":2}`, exact: `{"C":3,"X":2}`},
		{v: tagEmbedNoName{TagEmbedIn{C: 3}, 2}, tag: `{"C":3,"X":2}`, exact: `{"C":3,"X":2}`},
	} {
		out, err := json.Marshal(d.v)
		tt.Nil(t, err)
		tt.Equal(t, d.tag, oj.JSON(oj.MustParse(out), &ojg.Options{Sort: true}), "encoding/json %T", d.v)

		tt.Equal(t, d.tag, oj.JSON(d.v, &ojg.Options{Sort: true, UseTags: true}), "%T", d.v)
		tt.Equal(t, d.tag, oj.JSON(oj.MustParseString(oj.JSON(d.v, &ojg.Options{UseTags: true})), &ojg.Options{Sort: true}), "%T", d.v)
		tt.Equal(t, d.tag, oj.JSON(oj.MustParseString(oj.JSON(d.v, &ojg.Options{UseTags: true, Indent: 2})), &ojg.Options{Sort: true}), "%T", d.v)
		// Tags are not used so the embedded struct is still flattened.
		tt.Equal(t, d.exact, oj.JSON(d.v, &ojg.Options{Sort: true, KeyExact: true}), "%T", d.v)
	}
}

type omitNode struct {
	Name string
	Next *omitNode
	Kids []omitNode
	Map  map[string]*omitNode
	Peer *omitPeer
}

type omitPeer struct {
	Num  int
	Node *omitNode
}

func TestWriteStructOmitEmptyRecursive(t *testing.T) {
	// The first write of the type has to be with OmitEmpty. That used to
	// overflow the stack.
	node := omitNode{
		Name: "a",
		Next: &omitNode{Name: "b"},
		Kids: []omitNode{{Name: "c"}},
		Map:  map[string]*omitNode{"x": {Name: "d"}},
		Peer: &omitPeer{Node: &omitNode{Name: "e"}},
	}
	expect := `{"kids":[{"name":"c"}],"map":{"x":{"name":"d"}},"name":"a","next":{"name":"b"},"peer":{"node":{"name":"e"}}}`
	tt.Equal(t, expect, oj.JSON(&node, &ojg.Options{Sort: true, OmitEmpty: true}))
	tt.Equal(t, expect, oj.JSON(node, &ojg.Options{Sort: true, OmitEmpty: true}))

	indented := oj.JSON(&node, &ojg.Options{OmitEmpty: true, Indent: 2})
	tt.Equal(t, expect, oj.JSON(oj.MustParseString(indented), &ojg.Options{Sort: true}))
}

func TestWriteStructOmitEmptyAfterPlain(t *testing.T) {
	type Node struct {
		Name string
		Num  int
		Next *Node
	}
	// OmitEmpty is also for the nested values if the type was written without
	// it before.
	node := Node{Name: "a", Next: &Node{Name: "b"}}
	tt.Equal(t, `{"name":"a","next":{"name":"b","next":null,"num":0},"num":0}`, oj.JSON(&node, &ojg.Options{Sort: true}))
	tt.Equal(t, `{"name":"a","next":{"name":"b"}}`, oj.JSON(&node, &ojg.Options{Sort: true, OmitEmpty: true}))
}

func TestWriteStructOmitEmptyTagNested(t *testing.T) {
	type Ref struct {
		Kind string `json:"kind"`
	}
	type Meta struct {
		Name string `json:"name"`
		Refs []Ref  `json:"refs,omitempty"`
	}
	type Out struct {
		Meta `json:"meta,omitempty"`
		Main *Ref `json:"main,omitempty"`
	}
	// An omitempty tag is only for the field itself. The fields of the value
	// are not omitted, even after the type was written with OmitEmpty.
	o := Out{Meta: Meta{Refs: []Ref{{}}}, Main: &Ref{}}
	tt.Equal(t, `{"main":{},"meta":{"refs":[{}]}}`, oj.JSON(&o, &ojg.Options{Sort: true, UseTags: true, OmitEmpty: true}))
	tt.Equal(t, `{"main":{"kind":""},"meta":{"name":"","refs":[{"kind":""}]}}`, oj.JSON(&o, &ojg.Options{Sort: true, UseTags: true}))
}

type quotedPtrs struct {
	B   *bool    `json:"b,string"`
	I   *int     `json:"i,string"`
	I8  *int8    `json:"i8,string"`
	I16 *int16   `json:"i16,string"`
	I32 *int32   `json:"i32,string"`
	I64 *int64   `json:"i64,string"`
	U   *uint    `json:"u,string"`
	U8  *uint8   `json:"u8,string"`
	U16 *uint16  `json:"u16,string"`
	U32 *uint32  `json:"u32,string"`
	U64 *uint64  `json:"u64,omitempty,string"`
	F32 *float32 `json:"f32,string"`
	F64 *float64 `json:"f64,string"`
	// The string option is ignored for these.
	S *string    `json:"s,string,omitempty"`
	T *time.Time `json:"t,string,omitempty"`
}

func TestMarshalQuotedPointers(t *testing.T) {
	b, i, i8, i16, i32, i64 := true, -1, int8(-2), int16(-3), int32(-4), int64(-5)
	u, u8, u16, u32, u64 := uint(1), uint8(2), uint16(3), uint32(4), uint64(math.MaxUint64)
	f32, f64, s, when := float32(1.5), 2.5, "x", time.Unix(0, 0).UTC()
	opt := ojg.Options{UseTags: true, Sort: true, TimeFormat: time.RFC3339}
	q := quotedPtrs{
		B: &b, I: &i, I8: &i8, I16: &i16, I32: &i32, I64: &i64,
		U: &u, U8: &u8, U16: &u16, U32: &u32, U64: &u64,
		F32: &f32, F64: &f64, S: &s, T: &when,
	}
	tt.Equal(t, `{"b":"true","f32":"1.5","f64":"2.5","i":"-1","i16":"-3","i32":"-4","i64":"-5","i8":"-2","s":"x","t":"1970-01-01T00:00:00Z","u":"1","u16":"3","u32":"4","u64":"18446744073709551615","u8":"2"}`, oj.JSON(&q, &opt))
	tt.Equal(t, `{"b":null,"f32":null,"f64":null,"i":"-1","i16":null,"i32":null,"i64":null,"i8":null,"u":null,"u16":null,"u32":null,"u8":null}`, oj.JSON(quotedPtrs{I: &i}, &opt))
}

type numbers struct {
	N json.Number `json:"n"`
	Z json.Number `json:"z"`
	O json.Number `json:"o,omitempty"`
	Q json.Number `json:"q,omitempty,string"`
}

func TestWriteNumberFields(t *testing.T) {
	opt := ojg.Options{UseTags: true, Sort: true}
	tt.Equal(t, `{"n":12.5,"o":-1e5,"q":"3","z":0}`, oj.JSON(&numbers{N: "12.5", O: "-1e5", Q: "3"}, &opt))
	tt.Equal(t, `{"n":12.5,"z":0}`, oj.JSON(numbers{N: "12.5"}, &opt))
	opt.Indent = 2
	tt.Equal(t, `{
  "n": 12.5,
  "z": 0
}`, oj.JSON(&numbers{N: "12.5"}, &opt))
}

// An empty json.Number is written as 0, the same as encoding/json does.
func TestWriteEmptyNumber(t *testing.T) {
	var n json.Number
	opt := ojg.Options{Sort: true}
	tt.Equal(t, `0`, oj.JSON(n, &opt))
	tt.Equal(t, `[0,1]`, oj.JSON([]any{n, 1}, &opt))
	tt.Equal(t, `[0]`, oj.JSON([]json.Number{n}, &opt))
	tt.Equal(t, `{"a":0,"b":1.5}`, oj.JSON(map[string]any{"a": n, "b": json.Number("1.5")}, &opt))
	tt.Equal(t, `{"a":0}`, oj.JSON(map[string]json.Number{"a": n}, &opt))

	b, err := oj.Marshal(&struct{ N *json.Number }{N: &n})
	tt.Nil(t, err)
	tt.Equal(t, `{"N":0}`, string(b))
}

func TestWriteTypedMapOmitNilEmptyString(t *testing.T) {
	m := map[string]string{"x": ""}
	opt := oj.Options{OmitNil: true}
	tt.Equal(t, `{"x":""}`, oj.JSON(m, &opt))

	opt.Indent = 2
	tt.Equal(t, `{
  "x": ""
}`, oj.JSON(m, &opt))
}
