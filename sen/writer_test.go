// Copyright (c) 2020, Peter Ohler, All rights reserved.

package sen_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/ohler55/ojg"
	"github.com/ohler55/ojg/gen"
	"github.com/ohler55/ojg/oj"
	"github.com/ohler55/ojg/sen"
	"github.com/ohler55/ojg/tt"
)

type wdata struct {
	// Empty means no error expected while non empty should be compared
	// err.Error().
	expect  string
	value   any
	options *sen.Options
	indent  int
}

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

type Dummy struct {
	Val int
}

func (d *Dummy) String() string {
	return fmt.Sprintf("{val: %d}", d.Val)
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
	opt := &sen.Options{}
	tm := time.Date(2020, time.May, 7, 19, 29, 19, 123456789, time.UTC)
	tm2 := time.Unix(-10, -100000000)
	for i, d := range []wdata{
		{value: nil, expect: "null"},
		{value: true, expect: "true"},
		{value: false, expect: "false"},
		{value: "string", expect: "string"},
		{value: "str#ing", expect: `"str#ing"`},
		{value: "\\\tx\n\r\b\f\"&<>\u2028\u2029\x07\U0001D122",
			expect: `"\\	x
\r\b\f\"&<>\u2028\u2029\u0007𝄢"`, options: &sen.Options{HTMLUnsafe: true}},
		{value: []byte{'a', 'b', 'c'}, expect: "abc", options: &oj.Options{BytesAs: ojg.BytesAsString}},
		{value: []byte{'a', 'b', 'c'}, expect: "YWJj", options: &oj.Options{BytesAs: ojg.BytesAsBase64}},
		{value: []byte{'a', 'b', 'c'}, expect: "[97 98 99]", options: &oj.Options{BytesAs: ojg.BytesAsArray}},
		{value: "<x>", expect: `<x>`, options: &sen.Options{HTMLUnsafe: true}},
		{value: "<x>", expect: `"\u003cx\u003e"`, options: &sen.Options{HTMLUnsafe: false}},
		{value: "ぴーたー", expect: "ぴーたー", options: &sen.Options{}},
		{value: gen.String("string"), expect: "string"},
		{value: []any{true, nil}, expect: "[true null]"},
		{value: gen.Array{gen.Bool(true), nil}, expect: "[true null]"},
		{value: []any{true, false}, indent: 2, expect: "[\n  true\n  false\n]"},
		{value: []any{}, indent: 2, expect: "[]"},
		{value: []any{[]any{}, []any{}}, expect: "[[][]]"},
		{value: []any{map[string]any{}, map[string]any{}}, expect: "[{}{}]"},
		{value: map[string]any{}, indent: 0, expect: "{}", options: &sen.Options{Sort: true}},
		{value: gen.Array{gen.True, gen.False}, indent: 2, expect: "[\n  true\n  false\n]"},
		{value: map[string]any{"t": true, "f": false}, expect: `{f:false t:true}`, options: &sen.Options{Sort: true}},
		{value: gen.Object{"t": gen.True, "f": gen.False}, expect: `{f:false t:true}`, options: &sen.Options{Sort: true}},
		{value: gen.Array{gen.True, gen.False}, expect: "[true false]", options: opt},
		{value: gen.Array{gen.False, gen.True}, expect: "[false true]", options: opt},
		{value: []any{-1, int8(2), int16(-3), int32(4), int64(-5)}, expect: "[-1 2 -3 4 -5]"},
		{value: []any{uint(1), 'A', uint8(2), uint16(3), uint32(4), uint64(5)}, expect: "[1 65 2 3 4 5]"},
		{value: gen.Array{gen.Int(1), gen.Float(1.2)}, expect: "[1 1.2]"},
		{value: []any{float32(1.2), float64(2.1)}, expect: "[1.2 2.1]"},
		{value: []any{math.NaN()}, expect: `[NaN]`, options: &oj.Options{Strict: false}},
		{value: []any{math.Inf(1)}, expect: `["+Inf"]`, options: &oj.Options{Strict: false}},
		{value: []any{math.Inf(-1)}, expect: `["-Inf"]`, options: &oj.Options{Strict: false}},
		{value: []any{float32(math.NaN())}, expect: `[NaN]`, options: &oj.Options{Strict: false}},
		{value: []any{float32(math.Inf(1))}, expect: `["+Inf"]`, options: &oj.Options{Strict: false}},
		{value: []any{float32(math.Inf(-1))}, expect: `["-Inf"]`, options: &oj.Options{Strict: false}},
		{value: []any{tm}, expect: "[1588879759123456789]"},
		{value: []any{tm}, expect: `[{^:Time value:"2020-05-07T19:29:19.123456789Z"}]`,
			options: &sen.Options{TimeMap: true, CreateKey: "^", TimeFormat: time.RFC3339Nano}},
		{value: []any{tm}, expect: `[{^:"time/Time" value:"2020-05-07T19:29:19.123456789Z"}]`,
			options: &sen.Options{TimeMap: true, CreateKey: "^", TimeFormat: time.RFC3339Nano, FullTypePath: true}},
		{value: tm2, expect: "-10.100000000", options: &sen.Options{TimeFormat: "second"}},
		{value: gen.Array{gen.Time(tm)}, expect: "[1588879759123456789]"},
		{value: gen.Array{gen.Time(tm)}, expect: `["2020-05-07T19:29:19.123456789Z"]`, options: &sen.Options{TimeFormat: time.RFC3339Nano}},
		{value: gen.Array{gen.Time(tm)}, expect: "[1588879759.123456789]", options: &sen.Options{TimeFormat: "second"}},
		{value: gen.Array{gen.Time(tm)}, expect: `[{@:1588879759123456789}]`, options: &sen.Options{TimeWrap: "@"}},
		{value: map[string]any{"t": true, "x": nil}, expect: "{t:true}", options: &sen.Options{OmitNil: true}},
		{value: map[string]any{"t": true, "f": false}, expect: "{\n  f: false\n  t: true\n}", options: &sen.Options{Sort: true, Indent: 2}},

		{value: map[string]any{"t": true}, expect: "{\n  t: true\n}", options: &sen.Options{Indent: 2}},
		{value: map[string]any{"t": true, "n": nil, "f": false}, expect: "{f:false t:true}",
			options: &sen.Options{OmitNil: true, Sort: true}},
		{value: map[string]any{"t": true, "n": nil, "f": false}, expect: "{\n  f: false\n  t: true\n}",
			options: &sen.Options{OmitNil: true, Sort: true, Indent: 2}},
		{value: map[string]any{"t": true, "n": nil, "f": false}, expect: "{\n  f: false\n  n: null\n  t: true\n}",
			options: &sen.Options{OmitNil: false, Sort: true, Indent: 2}},
		{value: map[string]any{"t": true, "n": nil, "f": false}, expect: "{f:false t:true}",
			options: &sen.Options{OmitNil: true, Sort: true}},
		{value: map[string]any{"t": true, "n": nil, "f": false}, expect: "{f:false n:null t:true}",
			options: &sen.Options{OmitNil: false, Sort: true}},
		{value: map[string]any{"n": nil}, expect: "{n:null}"},
		{value: map[string]any{"n": nil}, expect: "{\n}", options: &sen.Options{OmitNil: true, Sort: false, Indent: 2}},

		{value: map[string]any{"x": "", "y": []any{}, "z": map[string]any{}}, expect: "{}",
			options: &sen.Options{OmitEmpty: true}},
		{value: map[string]any{"x": "", "y": []any{}, "z": map[string]any{}}, expect: "{}",
			options: &sen.Options{OmitEmpty: true, Sort: true}},
		{value: map[string]any{"x": "", "y": []any{}, "z": map[string]any{}}, expect: "{\n}",
			options: &sen.Options{OmitEmpty: true, Indent: 2}},
		{value: map[string]any{"x": "", "y": []any{}, "z": map[string]any{}}, expect: "{\n}",
			options: &sen.Options{OmitEmpty: true, Sort: true, Indent: 2}},

		{value: gen.Object{"t": gen.True, "x": nil}, expect: "{t:true}", options: &sen.Options{OmitNil: true}},
		{value: gen.Object{"t": gen.True}, expect: "{\n  t: true\n}", options: &sen.Options{Indent: 2}},
		{value: gen.Object{"t": gen.True}, expect: "{\n  t: true\n}", options: &sen.Options{Indent: 2, Sort: true}},
		{value: gen.Object{"t": gen.True, "n": nil, "f": gen.False}, expect: "{f:false t:true}",
			options: &sen.Options{OmitNil: true, Sort: true}},
		{value: gen.Object{"t": gen.True, "n": nil, "f": gen.False}, expect: "{\n  f: false\n  t: true\n}",
			options: &sen.Options{OmitNil: true, Sort: true, Indent: 2}},
		{value: gen.Object{"t": gen.True, "n": nil, "f": gen.False}, expect: "{\n  f: false\n  n: null\n  t: true\n}",
			options: &sen.Options{OmitNil: false, Sort: true, Indent: 2}},
		{value: gen.Object{"t": gen.True, "n": nil, "f": gen.False}, expect: "{f:false t:true}",
			options: &sen.Options{OmitNil: true, Sort: true}},
		{value: gen.Object{"t": gen.True, "n": nil, "f": gen.False}, expect: "{f:false n:null t:true}",
			options: &sen.Options{OmitNil: false, Sort: true}},
		{value: gen.Object{"n": nil}, expect: "{n:null}"},
		{value: gen.Object{"n": nil}, expect: "{\n}", options: &sen.Options{OmitNil: true, Sort: false, Indent: 2}},

		{value: &simon{x: 3}, expect: `{type:simon x:3}`, options: &sen.Options{Sort: true}},
		{value: &genny{val: 3}, expect: `{type:genny val:3}`, options: &sen.Options{Sort: true}},
		{value: &genny{val: 3}, expect: "{\n  type: genny\n  val: 3\n}", options: &sen.Options{Sort: true, Indent: 2}},
		{value: &Dummy{Val: 3}, expect: `{val:3}`, options: &sen.Options{}},
		{value: &Dummy{Val: 3}, expect: "{\n  val: 3\n}", options: &sen.Options{Indent: 2}},
		{value: &Dummy{Val: 3}, expect: `{^:Dummy val:3}`, options: &sen.Options{Sort: true, CreateKey: "^"}},
		{value: []*Dummy{{Val: 3}}, expect: "[\n  {\n    val: 3\n  }\n]", options: &sen.Options{Indent: 2}},
		{value: []*Dummy{{Val: 3}}, expect: "[{val:3}]", options: &sen.Options{Indent: 0}},
		{value: map[string]*Dummy{"d": {Val: 3}}, expect: "{\n  d: {\n    val: 3\n  }\n}", options: &sen.Options{Indent: 2}},
		{value: complex(1, 7), expect: "{\n  imag: 7\n  real: 1\n}", options: &sen.Options{Indent: 2, Sort: true}},
		{value: complex(1, 7), expect: `"(1+7i)"`, options: &sen.Options{Indent: 2, NoReflect: true}},
		{value: complex(1, 7), expect: `"(1+7i)"`, options: &sen.Options{Indent: 0, NoReflect: true}},
	} {
		if testing.Verbose() {
			fmt.Printf("... %d: %s\n", i, oj.JSON(d.value))
		}
		var s string
		if d.options == nil {
			if 0 < d.indent {
				s = sen.String(d.value, d.indent)
			} else {
				s = sen.String(d.value)
			}
		} else {
			s = sen.String(d.value, d.options)
		}
		tt.Equal(t, d.expect, s, fmt.Sprintf("%d: %v", i, d.value))
	}
}

func TestWriteBasic(t *testing.T) {
	var b strings.Builder

	err := sen.Write(&b, []any{true, false})
	tt.Nil(t, err)
	tt.Equal(t, "[true false]", b.String())

	opt := sen.Options{WriteLimit: 8}
	b.Reset()
	err = sen.Write(&b, []any{true, false}, &opt)
	tt.Nil(t, err)
	tt.Equal(t, "[true false]", b.String())

	// A second time.
	b.Reset()
	err = sen.Write(&b, []any{true, false}, &opt)
	tt.Nil(t, err)
	tt.Equal(t, "[true false]", b.String())

	b.Reset()
	err = sen.Write(&b, []any{false, true}, 2)
	tt.Nil(t, err)
	tt.Equal(t, "[\n  false\n  true\n]", b.String())

	b.Reset()
	// Force a realloc of string buffer.
	err = sen.Write(&b, strings.Repeat("Xyz ", 63)+"\U0001D122", 2)
	tt.Nil(t, err)
	tt.Equal(t, 258, len(b.String()))

	// Make sure a comma separator is added in unsorted-unindent mode.
	b.Reset()
	err = sen.Write(&b, map[string]any{"t": true, "f": false})
	tt.Nil(t, err)
	tt.Equal(t, 16, len(b.String()))
	b.Reset()
	err = sen.Write(&b, gen.Object{"t": gen.True, "f": gen.False})
	tt.Nil(t, err)
	tt.Equal(t, 16, len(b.String()))

	b.Reset()
	opt.Sort = true
	err = sen.Write(&b, map[string]any{"t": true, "f": false}, &opt)
	tt.Nil(t, err)
	tt.Equal(t, 16, len(b.String()))
	b.Reset()
	err = sen.Write(&b, gen.Object{"t": gen.True, "f": gen.False}, &opt)
	tt.Nil(t, err)
	tt.Equal(t, 16, len(b.String()))
}

func TestWriteWide(t *testing.T) {
	var b strings.Builder
	opt := ojg.Options{Indent: 300}
	err := sen.Write(&b, []any{[]any{true, nil}}, &opt)
	tt.Nil(t, err)
	tt.Equal(t, 529, len(b.String()))

	b.Reset()
	err = sen.Write(&b, gen.Array{gen.Array{gen.True, nil}}, &opt)
	tt.Nil(t, err)
	tt.Equal(t, 529, len(b.String()))

	b.Reset()
	err = sen.Write(&b, map[string]any{"x": map[string]any{"y": true, "z": nil}}, &opt)
	tt.Nil(t, err)
	tt.Equal(t, 538, len(b.String()))

	b.Reset()
	err = sen.Write(&b, gen.Object{"x": gen.Object{"y": gen.True, "z": nil}}, &opt)
	tt.Nil(t, err)
	tt.Equal(t, 538, len(b.String()))

	opt = ojg.Options{Indent: 300, Sort: true}
	b.Reset()
	err = sen.Write(&b, map[string]any{"x": map[string]any{"y": true, "z": nil}}, &opt)
	tt.Nil(t, err)
	tt.Equal(t, 538, len(b.String()))
}

func TestWriteDeep(t *testing.T) {
	var b strings.Builder
	opt := sen.Options{Tab: true}
	a := []any{map[string]any{"x": true}}
	for i := 40; 0 < i; i-- {
		a = []any{a}
	}
	err := sen.Write(&b, a, &opt)
	tt.Nil(t, err)
	tt.Equal(t, 1795, len(b.String()))

	b.Reset()
	g := gen.Array{gen.Object{"x": gen.True}}
	for i := 40; 0 < i; i-- {
		g = gen.Array{g}
	}
	err = sen.Write(&b, g, &opt)
	tt.Nil(t, err)
	tt.Equal(t, 1795, len(b.String()))

	opt.Sort = true
	b.Reset()
	err = sen.Write(&b, a, &opt)
	tt.Nil(t, err)
	tt.Equal(t, 1795, len(b.String()))
}

func TestWriteShort(t *testing.T) {
	opt := sen.Options{Indent: 2, WriteLimit: 2}
	err := sen.Write(&shortWriter{max: 3}, []any{true, nil}, &opt)
	tt.NotNil(t, err)
	err = sen.Write(&shortWriter{max: 3}, gen.Array{gen.True, nil}, &opt)
	tt.NotNil(t, err)

	opt.Indent = 0
	err = sen.Write(&shortWriter{max: 3}, []any{true, nil}, &opt)
	tt.NotNil(t, err)
	err = sen.Write(&shortWriter{max: 3}, gen.Array{gen.True, nil}, &opt)
	tt.NotNil(t, err)

	obj := map[string]any{"t": true, "n": nil}
	sobj := gen.Object{"t": gen.True, "n": nil}
	opt.Indent = 0
	for i := 2; i < 15; i += 2 {
		err = sen.Write(&shortWriter{max: i}, obj, &opt)
		tt.NotNil(t, err)
		err = sen.Write(&shortWriter{max: i}, sobj, &opt)
		tt.NotNil(t, err)

		opt.Sort = true
		err = sen.Write(&shortWriter{max: i}, obj, &opt)
		tt.NotNil(t, err)
		err = sen.Write(&shortWriter{max: i}, sobj, &opt)
		tt.NotNil(t, err)
	}
	opt.Indent = 2
	for i := 2; i < 15; i += 2 {
		err = sen.Write(&shortWriter{max: i}, obj, &opt)
		tt.NotNil(t, err)
		err = sen.Write(&shortWriter{max: i}, sobj, &opt)
		tt.NotNil(t, err)

		opt.Sort = false
		err = sen.Write(&shortWriter{max: i}, obj, &opt)
		tt.NotNil(t, err)
		err = sen.Write(&shortWriter{max: i}, sobj, &opt)
		tt.NotNil(t, err)
	}
}

func TestWriteBad(t *testing.T) {
	var b strings.Builder
	err := sen.Write(&b, []any{true, &Panik{}})
	tt.NotNil(t, err)
}

func TestStringBad(t *testing.T) {
	out := sen.String([]any{true, &Panik{}})
	tt.Equal(t, 0, len(out))
}

func TestMustWritePanic(t *testing.T) {
	tt.Panic(t, func() { sen.MustWrite(&shortWriter{max: 3}, []any{func() {}}) })
}

func TestBytes(t *testing.T) {
	wr := sen.Writer{Options: ojg.Options{Sort: true}}
	obj := map[string]any{"t": true, "n": nil}
	b := sen.Bytes(obj, &wr)
	tt.Equal(t, "{n:null t:true}", string(b))
}

func TestWriteStructWide(t *testing.T) {
	type Nest struct {
		Dig   *Nest
		Level int
	}
	var b strings.Builder
	opt := sen.Options{Tab: true, OmitNil: true}
	var n *Nest
	for i := 40; 0 < i; i-- {
		n = &Nest{Dig: n, Level: i}
	}
	err := sen.Write(&b, n, &opt)
	tt.Nil(t, err)
	tt.Equal(t, 2901, len(b.String()))

	b.Reset()
	opt.Tab = false
	opt.Indent = 8
	err = sen.Write(&b, n, &opt)
	tt.Nil(t, err)
	tt.Equal(t, 12969, len(b.String()))

	b.Reset()
	opt.Indent = 0
	err = sen.Write(&b, n, &opt)
	tt.Nil(t, err)
	tt.Equal(t, 586, len(b.String()))
}

func TestWriteStructCreateKey(t *testing.T) {
	type Sample struct {
		X int
		Y int
	}
	sample := Sample{X: 1, Y: 2}
	opt := sen.Options{Indent: 2, CreateKey: "^"}
	s := sen.String(&sample, &opt)
	tt.Equal(t, `{
  ^: "Sample"
  x: 1
  y: 2
}`, s)

	opt.FullTypePath = true
	s = sen.String(&sample, &opt)
	tt.Equal(t, `{
  ^: "github.com/ohler55/ojg/sen_test/Sample"
  x: 1
  y: 2
}`, s)

	opt.Indent = 0
	s = sen.String(&sample, &opt)
	tt.Equal(t, `{^:"github.com/ohler55/ojg/sen_test/Sample" x:1 y:2}`, s)

	opt.FullTypePath = false
	s = sen.String(&sample, &opt)
	tt.Equal(t, `{^:Sample x:1 y:2}`, s)
}

func TestWriteStruct(t *testing.T) {
	type Sample struct {
		X []int
		Y map[string]int
		Z *int
	}
	sample := Sample{X: []int{1}, Y: map[string]int{"y": 2}}
	opt := sen.Options{Indent: 2, OmitNil: true}
	s := sen.String(&sample, &opt)
	tt.Equal(t, `{
  x: [
    1
  ]
  y: {
    y: 2
  }
}`, s)
}

func TestWriteStructSkip(t *testing.T) {
	type Skippy struct {
		X int `json:"a,omitempty"`
		Y int `json:"b,omitempty"`
	}
	opt := sen.Options{Indent: 2, OmitNil: true, UseTags: true}
	skippy := Skippy{X: 0, Y: 1}
	s := sen.String(&skippy, &opt)
	tt.Equal(t, `{
  b: 1
}`, s)
	opt.Indent = 0
	s = sen.String(&skippy, &opt)
	tt.Equal(t, `{b:1}`, s)

	opt.Indent = 2
	skippy.X = 1
	skippy.Y = 0
	s = sen.String(&skippy, &opt)
	tt.Equal(t, `{
  a: 1
}`, s)

	opt.Indent = 0
	s = sen.String(&skippy, &opt)
	tt.Equal(t, `{a:1}`, s)
}

func TestWriteSliceWide(t *testing.T) {
	type Nest struct {
		Dig []Nest
	}
	opt := sen.Options{Tab: true}
	n := &Nest{}
	for i := 20; 0 < i; i-- {
		n = &Nest{Dig: []Nest{*n}}
	}
	s := sen.String(n, &opt)
	tt.Equal(t, 1810, len(s))

	opt.Tab = false
	opt.Indent = 4
	s = sen.String(n, &opt)
	tt.Equal(t, 6671, len(s))

	opt.Indent = 0
	s = sen.String(n, &opt)
	tt.Equal(t, 168, len(s))
}

func TestWriteSliceArray(t *testing.T) {
	type Matrix struct {
		Rows [][4]int
	}
	opt := sen.Options{Indent: 2}
	m := &Matrix{Rows: [][4]int{{1, 2, 3, 4}}}
	s := sen.String(m, &opt)
	tt.Equal(t, `{
  rows: [
    [
      1
      2
      3
      4
    ]
  ]
}`, s)

	opt.Indent = 0
	s = sen.String(m, &opt)
	tt.Equal(t, `{rows:[[1 2 3 4]]}`, s)
}

func TestWriteSliceMap(t *testing.T) {
	type SMS struct {
		Maps []map[string]int
	}
	opt := sen.Options{Indent: 2, Sort: true}
	m := &SMS{Maps: []map[string]int{{"x": 1, "y": 2}}}
	s := sen.String(m, &opt)
	tt.Equal(t, `{
  maps: [
    {
      x: 1
      y: 2
    }
  ]
}`, s)

	opt.Indent = 0
	s = sen.String(m, &opt)
	tt.Equal(t, `{maps:[{x:1 y:2}]}`, s)

	opt.OmitEmpty = true
	s = sen.String(&SMS{}, &opt)
	tt.Equal(t, `{}`, s)
}

func TestWriteMapWide(t *testing.T) {
	type Nest struct {
		Dig map[string]*Nest
	}
	opt := sen.Options{Tab: true, OmitNil: true}
	n := &Nest{map[string]*Nest{"x": nil}}
	for i := 16; 0 < i; i-- {
		n = &Nest{Dig: map[string]*Nest{"x": n}}
	}
	s := sen.String(n, &opt)
	tt.Equal(t, 1330, len(s))

	opt.Tab = false
	opt.Indent = 4
	s = sen.String(n, &opt)
	tt.Equal(t, 4619, len(s))

	opt.Indent = 0
	s = sen.String(n, &opt)
	tt.Equal(t, 168, len(s))

	opt.OmitEmpty = true
	s = sen.String(&Nest{}, &opt)
	tt.Equal(t, "{}", s)
}

func TestWriteMapSlice(t *testing.T) {
	m := map[string][]int{"x": {1, 2, 3}, "y": {}}
	opt := sen.Options{Indent: 2, OmitNil: true, Sort: true}
	s := sen.String(m, &opt)
	tt.Equal(t, `{
  x: [
    1
    2
    3
  ]
}`, s)

	opt.OmitNil = false
	s = sen.String(m, &opt)
	tt.Equal(t, `{
  x: [
    1
    2
    3
  ]
  y: []
}`, s)

	opt.OmitNil = false
	opt.Indent = 0
	s = sen.String(m, &opt)
	tt.Equal(t, `{x:[1 2 3] y:[]}`, s)

	opt.OmitNil = true
	s = sen.String(m, &opt)
	tt.Equal(t, `{x:[1 2 3]}`, s)
}

func TestWriteMapMap(t *testing.T) {
	m := map[string]map[string]int{"x": {"y": 3}, "z": {}}
	opt := sen.Options{Indent: 2, OmitNil: true, Sort: true}
	s := sen.String(m, &opt)
	tt.Equal(t, `{
  x: {
    y: 3
  }
}`, s)

	opt.Indent = 0
	s = sen.String(m, &opt)
	tt.Equal(t, `{x:{y:3}}`, s)
}

func TestWriteMapString(t *testing.T) {
	m := map[string]map[string]string{"x": {"y": "", "w": "xyz"}, "z": {}}
	opt := sen.Options{Indent: 2, OmitNil: true, Sort: true, OmitEmpty: true}
	s := sen.String(m, &opt)
	tt.Equal(t, `{
  x: {
    w: xyz
  }
}`, s)

	opt.Indent = 0
	s = sen.String(m, &opt)
	tt.Equal(t, `{x:{w:xyz}}`, s)
}

func TestWriteStructOther(t *testing.T) {
	type Sample struct {
		X *int
		Y int
	}
	x := 1
	sample := Sample{X: &x, Y: 2}
	opt := sen.Options{Indent: 2}
	b := sen.Bytes(&sample, &opt)
	tt.Equal(t, `{
  x: 1
  y: 2
}`, string(b))

	opt.Indent = 0
	b = sen.Bytes(&sample, &opt)
	tt.Equal(t, `{x:1 y:2}`, string(b))
}

func TestWriteStructOmit(t *testing.T) {
	type Sample struct {
		X *int
	}
	sample := Sample{X: nil}
	opt := sen.Options{Indent: 2, OmitNil: true}
	b := sen.Bytes(&sample, &opt)
	tt.Equal(t, `{}`, string(b))

	opt.Indent = 0
	b = sen.Bytes(&sample, &opt)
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
	opt := sen.Options{Indent: 2}
	b := sen.Bytes(&o, &opt)
	tt.Equal(t, `{
  in: {
    x: 1
  }
  y: 2
}`, string(b))

	opt.Indent = 0
	b = sen.Bytes(&o, &opt)
	tt.Equal(t, `{in:{x:1} y:2}`, string(b))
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
	opt := ojg.Options{Indent: 2, NestEmbed: true}
	b := sen.Bytes(&o, &opt)
	tt.Equal(t, `{
  in: {
    x: 1
  }
  y: 2
}`, string(b))

	opt.Indent = 0
	b = sen.Bytes(&o, &opt)
	tt.Equal(t, `{in:{x:1} y:2}`, string(b))
}

func TestWriteNestedPtr(t *testing.T) {
	type Inner struct {
		X int
	}
	type Wrap struct {
		*Inner
	}
	obj := &Wrap{Inner: &Inner{X: 3}}
	b := sen.Bytes(obj)
	tt.Equal(t, `{x:3}`, string(b))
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
	j := sen.Bytes(&Marsha{val: 3})
	tt.Equal(t, `{"v":3}`, string(j))

	tt.Panic(t, func() { _ = sen.Bytes(&Marsha{val: 5}) })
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
	j := sen.Bytes(&TM{val: 3})
	tt.Equal(t, `"-- 3 --"`, string(j))

	tt.Panic(t, func() { _ = sen.Bytes(&TM{val: 5}) })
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

func TestWriteElement(t *testing.T) {
	when := time.Date(2026, 1, 2, 3, 4, 5, 6000, time.UTC)
	raw := json.RawMessage(`{"x":1}`)
	for _, d := range []struct {
		value  any
		expect string
	}{
		{value: []time.Time{when}, expect: `["2026-01-02T03:04:05.000006Z"]`},
		{value: []*time.Time{&when, nil}, expect: `["2026-01-02T03:04:05.000006Z" null]`},
		{value: [1]time.Time{when}, expect: `["2026-01-02T03:04:05.000006Z"]`},
		{value: map[string]time.Time{"a": when}, expect: `{a:"2026-01-02T03:04:05.000006Z"}`},
		{value: map[string]*time.Time{"a": &when, "b": nil}, expect: `{a:"2026-01-02T03:04:05.000006Z" b:null}`},
		{value: struct{ F []time.Time }{F: []time.Time{when}}, expect: `{f:["2026-01-02T03:04:05.000006Z"]}`},
		{value: []json.RawMessage{raw, nil}, expect: `[{"x":1} null]`},
		{value: map[string]json.RawMessage{"a": raw}, expect: `{a:{"x":1}}`},
		{value: []Marsha{{val: 3}}, expect: `[{"v":3}]`},
		{value: []*Marsha{{val: 3}, nil}, expect: `[{"v":3} null]`},
		{value: &struct{ F [1]Marsha }{F: [1]Marsha{{val: 3}}}, expect: `{f:[{"v":3}]}`},
		{value: map[string]*Marsha{"a": {val: 3}}, expect: `{a:{"v":3}}`},
		{value: []TM{{val: 3}}, expect: `["-- 3 --"]`},
		{value: []simon{{x: 3}}, expect: `[{type:simon x:3}]`},
		{value: []genny{{val: 3}}, expect: `[{type:genny val:3}]`},
		{value: &struct{ F Both }{F: Both{val: 3}}, expect: `{f:"json 3"}`},
		{value: struct{ F Both }{F: Both{val: 3}}, expect: `{f:"json 3"}`},
		{value: struct{ F time.Time }{F: when}, expect: `{f:"2026-01-02T03:04:05.000006Z"}`},
		{value: struct{ F Marsha }{F: Marsha{val: 3}}, expect: `{f:{}}`},
		{value: &struct{ F Marsha }{F: Marsha{val: 3}}, expect: `{f:{"v":3}}`},
		{value: struct{ F TM }{F: TM{val: 3}}, expect: `{f:{}}`},
		{value: &struct{ F TM }{F: TM{val: 3}}, expect: `{f:"-- 3 --"}`},
		{value: []Both{{val: 3}}, expect: `["json 3"]`},
		{value: map[string]*Both{"a": {val: 3}}, expect: `{a:"json 3"}`},
		{value: &struct{ F BothText }{F: BothText{val: 3}}, expect: `{f:"text 3"}`},
		{value: struct{ F BothText }{F: BothText{val: 3}}, expect: `{f:{}}`},
		{value: []BothText{{val: 3}}, expect: `["text 3"]`},
		{value: map[string]*BothText{"a": {val: 3}}, expect: `{a:"text 3"}`},
		{value: []json.Marshaler{&Marsha{val: 3}, nil}, expect: `[{"v":3} null]`},
		{value: []Dummy{{Val: 3}}, expect: `[{val:3}]`},
		{value: map[string][]int{"a": {1, 2}}, expect: `{a:[1 2]}`},
	} {
		tt.Equal(t, d.expect, string(sen.Bytes(d.value, &ojg.Options{Sort: true})), "%T", d.value)
	}
	tt.Equal(t, `{
  a: [
    "2026-01-02T03:04:05.000006Z"
    null
  ]
}`, sen.String(map[string][]*time.Time{"a": {&when, nil}}, &ojg.Options{Indent: 2}))
	tt.Equal(t, `{
  f: [
    {"v":3}
  ]
}`, sen.String(&struct{ F [1]Marsha }{F: [1]Marsha{{val: 3}}}, &ojg.Options{Indent: 2}))
	tt.Equal(t, `{
  a: "2026-01-02T03:04:05.000006Z"
}`, sen.String(map[string]time.Time{"a": when}, &ojg.Options{Indent: 2}))
}

func TestWriteElementTime(t *testing.T) {
	when := time.Date(2026, 1, 2, 3, 4, 5, 6000, time.UTC)
	for _, opt := range []*ojg.Options{
		{TimeFormat: "second"},
		{TimeFormat: "second", Indent: 2},
	} {
		for _, v := range []any{
			[]time.Time{when},
			[]*time.Time{&when},
			map[string]time.Time{"a": when},
			map[string]*time.Time{"a": &when},
		} {
			s := strings.Join(strings.Fields(sen.String(v, opt)), "")
			tt.Equal(t, `/^(\[|{a:)1767323045.000006000(\]|})$/`, s, "%T", v)
		}
	}
}

func TestWriteElementOmit(t *testing.T) {
	for _, opt := range []*ojg.Options{
		{OmitNil: true},
		{OmitNil: true, Indent: 2},
	} {
		tt.Equal(t, `{}`, sen.String(map[string]json.RawMessage{"a": nil, "b": {}}, opt))
		tt.Equal(t, `{}`, sen.String(map[string]*time.Time{"a": nil}, opt))
	}
}

func TestWriteFloatFormat(t *testing.T) {
	var wr sen.Writer
	wr.FloatFormat = "%05.2f"
	j := wr.MustSEN(1.234)
	tt.Equal(t, `01.23`, string(j))

	j = wr.MustSEN(float32(1.234))
	tt.Equal(t, `01.23`, string(j))
}

func TestWriteNaN(t *testing.T) {
	var (
		wr sen.Writer
		bb bytes.Buffer
	)
	wr.Strict = true
	err := wr.Write(&bb, math.NaN())
	tt.NotNil(t, err)

	err = wr.Write(&bb, math.Inf(1))
	tt.NotNil(t, err)

	err = wr.Write(&bb, float32(math.NaN()))
	tt.NotNil(t, err)

	err = wr.Write(&bb, float32(math.Inf(1)))
	tt.NotNil(t, err)
}

func TestWriteNumber(t *testing.T) {
	var (
		wr sen.Writer
		bb bytes.Buffer
	)
	err := wr.Write(&bb, json.Number("123"))
	tt.Nil(t, err)
	tt.Equal(t, "123", bb.String())
}

// A string that is written has to be read back as the same string. The
// literals and a leading byte order mark are read back as something else
// when they are not quoted.
func TestWriteStringRoundTrip(t *testing.T) {
	for _, s := range []string{
		"null",
		"true",
		"false",
		"\ufeffx",
		"\uf8ffx",
		"a-b",
		"abc",
	} {
		out := sen.String(s)
		v, err := sen.Parse([]byte(out))
		tt.Nil(t, err)
		tt.Equal(t, s, v)
	}
}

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
		`{b:true d:1000000000 f32:1.5 f64:2.5 i:-1 i16:-16 i32:-32 i64:-64 i8:-8 u:1 u16:16 u32:32 u64:64 u8:8}`,
		sen.String(full, &ojg.Options{Sort: true}))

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
				expect = sen.String(&tv, opt)
			case namedStringFields:
				expect = sen.String(&tv, opt)
			}
			tt.Equal(t, expect, sen.String(v, opt), "%T %+v", v, *opt)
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
	tt.Equal(t, `{Count:4 Y:5}`, sen.String(&o, &ojg.Options{Sort: true, UseTags: true}))
	tt.Equal(t, `{Count:4 Y:5}`, sen.String(&o, &ojg.Options{Sort: true, KeyExact: true}))
	tt.Equal(t, `{count:4 y:5}`, sen.String(&o, &ojg.Options{Sort: true}))
	tt.Equal(t, `{count:4 y:5}`, sen.String(&o, &ojg.Options{Sort: true, OmitEmpty: true}))

	type PtrOut struct {
		*Count
		Y int
	}
	c := Count(4)
	tt.Equal(t, `{Count:4 Y:5}`, sen.String(&PtrOut{Count: &c, Y: 5}, &ojg.Options{Sort: true, UseTags: true}))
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
		tt.Equal(t, `{Y:1}`, sen.String(o, opt), "%+v", *opt)
		tt.Equal(t, `{Y:1}`, sen.String(&o, opt), "%+v", *opt)
	}
	tt.Equal(t, `{y:1}`, sen.String(o, &ojg.Options{Sort: true}))

	o.In = &In{A: 2}
	tt.Equal(t, `{A:2 Y:1}`, sen.String(o, &ojg.Options{Sort: true, UseTags: true}))
	tt.Equal(t, `{A:2 Y:1}`, sen.String(&o, &ojg.Options{Sort: true, UseTags: true}))
}

type SenShadowIn struct {
	A int
	B int
}

type SenShadowOther struct {
	A int
	C int
}

type SenShadowTag struct {
	X int `json:"A"`
}

type SenShadowOuter struct {
	SenShadowIn
	A int
}

type senShadowDeep struct {
	SenShadowOuter
}

type senShadowSameDepth struct {
	SenShadowIn
	SenShadowOther
}

type senShadowTagWins struct {
	SenShadowIn
	SenShadowTag
}

type SenShadowTag2 struct {
	Y int `json:"A"`
}

type senShadowOuterFirst struct {
	A int
	SenShadowIn
}

type senShadowTwoTags struct {
	SenShadowTag
	*SenShadowTag2
}

func TestWriteStructEmbedShadow(t *testing.T) {
	// A field of an embedded struct is hidden by a less nested field with
	// the same key, the same as encoding/json.
	for _, d := range []struct {
		v     any
		tag   string
		exact string
	}{
		{v: SenShadowOuter{SenShadowIn: SenShadowIn{A: 1, B: 2}, A: 9}, tag: `{A:9 B:2}`, exact: `{A:9 B:2}`},
		{v: senShadowDeep{SenShadowOuter{SenShadowIn: SenShadowIn{A: 1, B: 2}, A: 9}}, tag: `{A:9 B:2}`, exact: `{A:9 B:2}`},
		{v: senShadowSameDepth{SenShadowIn{A: 1, B: 2}, SenShadowOther{A: 3, C: 4}}, tag: `{B:2 C:4}`, exact: `{B:2 C:4}`},
		{v: senShadowTagWins{SenShadowIn{A: 1, B: 2}, SenShadowTag{X: 3}}, tag: `{A:3 B:2}`, exact: `{A:1 B:2 X:3}`},
		{v: senShadowOuterFirst{A: 9, SenShadowIn: SenShadowIn{A: 1, B: 2}}, tag: `{A:9 B:2}`, exact: `{A:9 B:2}`},
		{v: senShadowTwoTags{SenShadowTag{X: 3}, &SenShadowTag2{Y: 4}}, tag: `{}`, exact: `{X:3 Y:4}`},
	} {
		tt.Equal(t, d.tag, sen.String(d.v, &ojg.Options{Sort: true, UseTags: true}), "%T", d.v)
		tt.Equal(t, d.tag, sen.String(d.v, &ojg.Options{Sort: true, UseTags: true, OmitEmpty: true}), "%T", d.v)
		tt.Equal(t, d.exact, sen.String(d.v, &ojg.Options{Sort: true, KeyExact: true}), "%T", d.v)
		tt.Equal(t, d.tag, sen.String(sen.MustParse([]byte(sen.String(d.v, &ojg.Options{UseTags: true, Indent: 2}))), &ojg.Options{Sort: true}), "%T", d.v)

		out, err := json.Marshal(d.v)
		tt.Nil(t, err)
		tt.Equal(t, d.tag, sen.String(sen.MustParse(out), &ojg.Options{Sort: true}), "encoding/json %T", d.v)
	}
}

type senPromoIn struct {
	A int
	B string
}

type senPromoOuter struct {
	senPromoIn
	X int
}

type senPromoPtr struct {
	*senPromoIn
	X int
}

type SenPromoUnicode struct {
	Ä      int    //nolint:asciicheck // a non-ASCII field name is what is tested
	Énorme string //nolint:asciicheck
	X      int
}

func TestWriteStructUnexportedEmbedAndUnicode(t *testing.T) {
	// Exported fields of an unexported embedded struct and exported fields
	// with a non-ASCII name are written, the same as encoding/json.
	for _, d := range []struct {
		v   any
		tag string
	}{
		{v: senPromoOuter{senPromoIn{A: 1, B: "b"}, 2}, tag: `{A:1 B:b X:2}`},
		{v: senPromoPtr{&senPromoIn{A: 1, B: "b"}, 2}, tag: `{A:1 B:b X:2}`},
		{v: senPromoPtr{X: 2}, tag: `{X:2}`},
		{v: SenPromoUnicode{Ä: 1, Énorme: "e", X: 2}, tag: `{X:2 Ä:1 Énorme:e}`},
	} {
		tt.Equal(t, d.tag, sen.String(d.v, &ojg.Options{Sort: true, UseTags: true}), "%T", d.v)
		tt.Equal(t, d.tag, sen.String(d.v, &ojg.Options{Sort: true, KeyExact: true}), "%T", d.v)
		tt.Equal(t, d.tag, sen.String(sen.MustParse([]byte(sen.String(d.v, &ojg.Options{UseTags: true, Indent: 2}))), &ojg.Options{Sort: true}), "%T", d.v)

		out, err := json.Marshal(d.v)
		tt.Nil(t, err)
		tt.Equal(t, d.tag, sen.String(sen.MustParse(out), &ojg.Options{Sort: true}), "encoding/json %T", d.v)
	}
}

type SenTagEmbedIn struct {
	C int
}

type senTagEmbedValue struct {
	SenTagEmbedIn `json:"in"`
	X             int
}

type senTagEmbedPtr struct {
	*SenTagEmbedIn `json:"in"`
	X              int
}

type senTagEmbedSkip struct {
	SenTagEmbedIn `json:"-"`
	X             int
}

func TestWriteStructTaggedEmbed(t *testing.T) {
	// With UseTags an embedded struct with a name in its json tag is written
	// as a field with that name and one tagged "-" is left out, the same as
	// encoding/json.
	for _, d := range []struct {
		v   any
		tag string
	}{
		{v: senTagEmbedValue{SenTagEmbedIn{C: 3}, 2}, tag: `{X:2 in:{C:3}}`},
		{v: &senTagEmbedPtr{&SenTagEmbedIn{C: 3}, 2}, tag: `{X:2 in:{C:3}}`},
		{v: senTagEmbedPtr{X: 2}, tag: `{X:2 in:null}`},
		{v: senTagEmbedSkip{SenTagEmbedIn{C: 3}, 2}, tag: `{X:2}`},
	} {
		tt.Equal(t, d.tag, sen.String(d.v, &ojg.Options{Sort: true, UseTags: true}), "%T", d.v)
		tt.Equal(t, d.tag, sen.String(sen.MustParse([]byte(sen.String(d.v, &ojg.Options{UseTags: true, Indent: 2}))), &ojg.Options{Sort: true}), "%T", d.v)

		out, err := json.Marshal(d.v)
		tt.Nil(t, err)
		tt.Equal(t, d.tag, sen.String(sen.MustParse(out), &ojg.Options{Sort: true}), "encoding/json %T", d.v)
	}
}

type senOmitNode struct {
	Name string
	Next *senOmitNode
	Kids []senOmitNode
	Map  map[string]*senOmitNode
	Peer *senOmitPeer
}

type senOmitPeer struct {
	Num  int
	Node *senOmitNode
}

func TestWriteStructOmitEmptyRecursive(t *testing.T) {
	// The first write of the type has to be with OmitEmpty. That used to
	// overflow the stack.
	node := senOmitNode{
		Name: "a",
		Next: &senOmitNode{Name: "b"},
		Kids: []senOmitNode{{Name: "c"}},
		Map:  map[string]*senOmitNode{"x": {Name: "d"}},
		Peer: &senOmitPeer{Node: &senOmitNode{Name: "e"}},
	}
	expect := `{kids:[{name:c}] map:{x:{name:d}} name:a next:{name:b} peer:{node:{name:e}}}`
	tt.Equal(t, expect, sen.String(&node, &ojg.Options{Sort: true, OmitEmpty: true}))
	tt.Equal(t, expect, sen.String(node, &ojg.Options{Sort: true, OmitEmpty: true}))

	indented := sen.String(&node, &ojg.Options{OmitEmpty: true, Indent: 2})
	tt.Equal(t, expect, sen.String(sen.MustParse([]byte(indented)), &ojg.Options{Sort: true}))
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
	tt.Equal(t, `{name:a next:{name:b next:null num:0} num:0}`, sen.String(&node, &ojg.Options{Sort: true}))
	tt.Equal(t, `{name:a next:{name:b}}`, sen.String(&node, &ojg.Options{Sort: true, OmitEmpty: true}))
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
	tt.Equal(t, `{main:{} meta:{refs:[{}]}}`, sen.String(&o, &ojg.Options{Sort: true, UseTags: true, OmitEmpty: true}))
	tt.Equal(t, `{main:{kind:""} meta:{name:"" refs:[{kind:""}]}}`, sen.String(&o, &ojg.Options{Sort: true, UseTags: true}))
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
	tt.Equal(t, `{b:"true" f32:"1.5" f64:"2.5" i:"-1" i16:"-3" i32:"-4" i64:"-5" i8:"-2" s:x t:"1970-01-01T00:00:00Z" u:"1" u16:"3" u32:"4" u64:"18446744073709551615" u8:"2"}`, sen.String(&q, &opt))
	tt.Equal(t, `{b:null f32:null f64:null i:"-1" i16:null i32:null i64:null i8:null u:null u16:null u32:null u8:null}`, sen.String(quotedPtrs{I: &i}, &opt))
}

type numbers struct {
	N json.Number `json:"n"`
	Z json.Number `json:"z"`
	O json.Number `json:"o,omitempty"`
	Q json.Number `json:"q,omitempty,string"`
}

func TestWriteNumberFields(t *testing.T) {
	opt := ojg.Options{UseTags: true, Sort: true}
	tt.Equal(t, `{n:12.5 o:-1e5 q:"3" z:0}`, sen.String(&numbers{N: "12.5", O: "-1e5", Q: "3"}, &opt))
	tt.Equal(t, `{n:12.5 z:0}`, sen.String(numbers{N: "12.5"}, &opt))
	opt.Indent = 2
	tt.Equal(t, `{
  n: 12.5
  z: 0
}`, sen.String(&numbers{N: "12.5"}, &opt))
}

func TestBytesFieldBase64(t *testing.T) {
	type sample struct{ Data []byte }
	for _, indent := range []int{0, 2} {
		opts := &ojg.Options{BytesAs: ojg.BytesAsBase64, Indent: indent}
		out := sen.String(&sample{Data: []byte{1, 2, 255}}, opts)
		tt.Equal(t, "AQL/", sen.MustParse([]byte(out)).(map[string]any)["data"], out)
	}
}

// An empty json.Number is written as 0, the same as encoding/json does.
func TestWriteEmptyNumber(t *testing.T) {
	var n json.Number
	opt := ojg.Options{Sort: true}
	tt.Equal(t, `0`, sen.String(n, &opt))
	tt.Equal(t, `[0 1]`, sen.String([]any{n, 1}, &opt))
	tt.Equal(t, `{a:0 b:1.5}`, sen.String(map[string]any{"a": n, "b": json.Number("1.5")}, &opt))
}

func TestWriteTypedMapOmitNilEmptyString(t *testing.T) {
	m := map[string]string{"x": ""}
	opt := sen.Options{OmitNil: true}
	tt.Equal(t, `{x:""}`, sen.String(m, &opt))

	opt.Indent = 2
	tt.Equal(t, `{
  x: ""
}`, sen.String(m, &opt))
}

type valTextMarshaler string

func (v valTextMarshaler) MarshalText() ([]byte, error) {
	return []byte(v), nil
}

type valSimplifier struct {
	x int
}

func (v valSimplifier) Simplify() any {
	return map[string]any{"x": v.x}
}

type valGenericer struct {
	val int
}

func (v valGenericer) Generic() gen.Node {
	return gen.Int(v.val)
}

type valSimpAndJSON struct{}

func (valSimpAndJSON) Simplify() any                { return "simp" }
func (valSimpAndJSON) MarshalJSON() ([]byte, error) { return []byte(`"json"`), nil }

func TestWriterTypedNilPointer(t *testing.T) {
	var wr sen.Writer
	nilCases := []any{
		(*json.RawMessage)(nil),
		(*time.Time)(nil),
		(*valTextMarshaler)(nil),
		(*valSimplifier)(nil),
		(*valGenericer)(nil),
		(*valSimpAndJSON)(nil),
	}
	for i, v := range nilCases {
		if got := string(wr.MustSEN(v)); got != "null" {
			t.Errorf("case %d: MustSEN(%T) = %q, want %q", i, v, got, "null")
		}
		if got := wr.SEN(v); got != "null" {
			t.Errorf("case %d: SEN(%T) = %q, want %q", i, v, got, "null")
		}
		var buf bytes.Buffer
		if err := wr.Write(&buf, v); err != nil {
			t.Errorf("case %d: Write(%T) unexpected error: %v", i, v, err)
		} else if got := buf.String(); got != "null" {
			t.Errorf("case %d: Write(%T) = %q, want %q", i, v, got, "null")
		}
	}
	if got := string(wr.MustSEN(nilCases)); got != "[null null null null null null]" {
		t.Errorf("MustSEN(nilCases) = %q, want %q", got, "[null null null null null null]")
	}

	raw := json.RawMessage("[1,2]")
	tm := time.Date(2020, time.May, 7, 19, 29, 19, 0, time.UTC)
	txt := valTextMarshaler("hello")
	simp := valSimplifier{x: 3}
	gn := valGenericer{val: 7}
	both := valSimpAndJSON{}
	nonNilCases := []struct {
		v    any
		want string
	}{
		{&raw, "[1,2]"},
		{&tm, `"2020-05-07T19:29:19Z"`},
		{&txt, "hello"},
		{&simp, "{x:3}"},
		{&gn, "7"},
		{both, "simp"},
		{&both, "simp"},
	}
	for i, tc := range nonNilCases {
		if got := string(wr.MustSEN(tc.v)); got != tc.want {
			t.Errorf("non-nil case %d: MustSEN(%T) = %q, want %q", i, tc.v, got, tc.want)
		}
	}
}
