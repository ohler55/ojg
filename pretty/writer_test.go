// Copyright (c) 2021, Peter Ohler, All rights reserved.

package pretty_test

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/ohler55/ojg"
	"github.com/ohler55/ojg/gen"
	"github.com/ohler55/ojg/oj"
	"github.com/ohler55/ojg/pretty"
	"github.com/ohler55/ojg/sen"
	"github.com/ohler55/ojg/tt"
)

const sample = `[true false [3 2 1] {a:1 b:2 c:3 d:[x y z []]}]`

var testColor = ojg.Options{
	Color:       true,
	SyntaxColor: "s",
	KeyColor:    "k",
	NullColor:   "n",
	BoolColor:   "b",
	NumberColor: "0",
	StringColor: "q",
	TimeColor:   "t",
	NoColor:     "x",
	TimeFormat:  time.RFC3339Nano,
}

type Dummy struct {
	Val int
}

func (d *Dummy) String() string {
	return fmt.Sprintf("{val: %d}", d.Val)
}

type genny struct {
	val int
}

func (g *genny) Generic() gen.Node {
	return gen.Object{"type": gen.String("genny"), "val": gen.Int(g.val)}
}

type Pan int

func (p Pan) Simplify() any {
	panic("force fail")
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

func TestJSONDepth(t *testing.T) {
	val, err := sen.Parse([]byte(sample))
	tt.Nil(t, err)
	opt := sen.DefaultOptions
	s := pretty.JSON(val, &opt, 80.1)
	tt.Equal(t, `[
  true,
  false,
  [
    3,
    2,
    1
  ],
  {
    "a": 1,
    "b": 2,
    "c": 3,
    "d": [
      "x",
      "y",
      "z",
      []
    ]
  }
]`, s)

	s = pretty.JSON(val, &opt, 80.0)
	tt.Equal(t, `[
  true,
  false,
  [3, 2, 1],
  {
    "a": 1,
    "b": 2,
    "c": 3,
    "d": ["x", "y", "z", []]
  }
]`, s)

	s = pretty.JSON(val, &opt, 80.3)
	tt.Equal(t, `[
  true,
  false,
  [3, 2, 1],
  {"a": 1, "b": 2, "c": 3, "d": ["x", "y", "z", []]}
]`, s)

	s = pretty.JSON(val, &opt, 0.4)
	tt.Equal(t, `[true, false, [3, 2, 1], {"a": 1, "b": 2, "c": 3, "d": ["x", "y", "z", []]}]`, s)
}

func TestJSONEdge(t *testing.T) {
	val, err := sen.Parse([]byte(sample))
	tt.Nil(t, err)
	opt := sen.DefaultOptions
	s := pretty.JSON(val, &opt, 60.4)
	tt.Equal(t, `[
  true,
  false,
  [3, 2, 1],
  {"a": 1, "b": 2, "c": 3, "d": ["x", "y", "z", []]}
]`, s)

	s = pretty.JSON(val, &opt, 40.4)
	tt.Equal(t, `[
  true,
  false,
  [3, 2, 1],
  {
    "a": 1,
    "b": 2,
    "c": 3,
    "d": ["x", "y", "z", []]
  }
]`, s)

	s = pretty.JSON(val, &opt, 20.4)
	tt.Equal(t, `[
  true,
  false,
  [3, 2, 1],
  {
    "a": 1,
    "b": 2,
    "c": 3,
    "d": [
      "x",
      "y",
      "z",
      []
    ]
  }
]`, s)
}

func TestJSONIntArg(t *testing.T) {
	val, err := sen.Parse([]byte(sample))
	tt.Nil(t, err)
	opt := sen.DefaultOptions
	s := pretty.JSON(val, &opt, 30)
	tt.Equal(t, `[
  true,
  false,
  [3, 2, 1],
  {
    "a": 1,
    "b": 2,
    "c": 3,
    "d": ["x", "y", "z", []]
  }
]`, s)
}

func TestJSONOjOptions(t *testing.T) {
	val, err := sen.Parse([]byte(sample))
	tt.Nil(t, err)
	opt := oj.DefaultOptions
	s := pretty.JSON(val, &opt, 80.2)
	tt.Equal(t, `[
  true,
  false,
  [3, 2, 1],
  {
    "a": 1,
    "b": 2,
    "c": 3,
    "d": ["x", "y", "z", []]
  }
]`, s)
}

func TestInit(t *testing.T) {
	val, err := sen.Parse([]byte(sample))
	tt.Nil(t, err)
	s := pretty.JSON(val, &sen.Options{}, 80.2)
	tt.Equal(t, `[
  true,
  false,
  [3, 2, 1],
  {
    "a": 1,
    "b": 2,
    "c": 3,
    "d": ["x", "y", "z", []]
  }
]`, s)
}

func TestTypes(t *testing.T) {
	when := time.Date(2021, 2, 9, 10, 11, 12, 111, time.UTC)
	val := []any{nil, 1.25, float32(1.5), "abc", when, map[string]any{}}
	opt := ojg.DefaultOptions
	opt.TimeFormat = time.RFC3339Nano
	s := pretty.JSON(val, &opt)
	tt.Equal(t, `[null, 1.25, 1.5, "abc", "2021-02-09T10:11:12.000000111Z", {}]`, s)

	opt = testColor
	s = pretty.JSON(val, &opt)
	tt.Equal(t, `s[xnnullxs,x 01.25xs,x 01.5xs,x q"abc"xs,x t"2021-02-09T10:11:12.000000111Z"xs,x s{xs}xs]x`, s)
}

func TestQuotedString(t *testing.T) {
	val := []any{"\\\t\n\r\b\f\"&<>\u2028\u2029\x07\U0001D122 ぴーたー"}
	s := pretty.JSON(val, &ojg.Options{HTMLUnsafe: false})
	tt.Equal(t, `["\\\t\n\r\b\f\"\u0026\u003c\u003e\u2028\u2029\u0007𝄢 ぴーたー"]`, s)
	s = pretty.JSON(val, &ojg.Options{HTMLUnsafe: true})
	tt.Equal(t, `["\\\t\n\r\b\f\"&<>\u2028\u2029\u0007𝄢 ぴーたー"]`, s)
}

func TestByteSlice(t *testing.T) {
	val := []byte{'a', 'b', 'c'}
	s := pretty.JSON(val, &ojg.Options{BytesAs: ojg.BytesAsString})
	tt.Equal(t, `"abc"`, s)
	s = pretty.JSON(val, &ojg.Options{BytesAs: ojg.BytesAsBase64})
	tt.Equal(t, `"YWJj"`, s)
	s = pretty.JSON(val, &ojg.Options{BytesAs: ojg.BytesAsArray})
	tt.Equal(t, "[97, 98, 99]", s)
}

func TestIntTypes(t *testing.T) {
	val := []any{
		[]any{int8(-8), int16(-16), int32(-32), int64(-64), int(-1)},
		[]any{uint8(8), uint16(16), uint32(32), uint64(64), uint(1)},
	}
	s := pretty.JSON(val, 80.2)
	tt.Equal(t, `[
  [-8, -16, -32, -64, -1],
  [8, 16, 32, 64, 1]
]`, s)

	tt.Equal(t, fmt.Sprint(uint(math.MaxUint)), pretty.JSON(uint(math.MaxUint)))
	opt := testColor
	tt.Equal(t, "s[x\n  018446744073709551615xs,x\n  018446744073709551615x\ns]x",
		pretty.JSON([]any{uint64(math.MaxUint64), uint64(math.MaxUint64)}, &opt, 40.4))
}

func TestGen(t *testing.T) {
	when := time.Date(2021, 2, 9, 10, 11, 12, 111, time.UTC)
	val := gen.Array{
		gen.True,
		gen.Int(3),
		gen.Float(1.5),
		gen.String("abc"),
		gen.Object{"x": nil, "y": gen.False},
		gen.Time(when),
	}
	opt := ojg.DefaultOptions
	opt.TimeFormat = time.RFC3339Nano
	s := pretty.JSON(val, &opt, 80.3)
	tt.Equal(t, `[
  true,
  3,
  1.5,
  "abc",
  {"x": null, "y": false},
  "2021-02-09T10:11:12.000000111Z"
]`, s)
}

func TestPanic(t *testing.T) {
	s := pretty.JSON(Pan(1), &ojg.Options{})
	tt.Equal(t, "", s)
}

func TestSEN(t *testing.T) {
	when := time.Date(2021, 2, 9, 10, 11, 12, 111, time.UTC)
	p := sen.Parser{}
	val, err := p.Parse([]byte(`[true {abc: 123 def: null} 1.25, xyz]`))
	a, _ := val.([]any)
	a = append(a, when)
	tt.Nil(t, err)
	opt := testColor
	s := pretty.SEN(a, &opt, 80.2)

	tt.Equal(t, `s[x
  btruex
  s{xkabcxs:x 0123x kdefxs:x nnullxs}x
  01.25x
  qxyzx
  t"2021-02-09T10:11:12.000000111Z"x
s]x`, s)
}

func TestSENGenMap(t *testing.T) {
	val := gen.Object{"a": gen.Int(1), "b": gen.Int(2)}
	opt := testColor
	s := pretty.SEN(val, &opt)
	tt.Equal(t, `s{xkaxs:x 01x kbxs:x 02xs}x`, s)
}

func TestDeep(t *testing.T) {
	val := []any{}
	for i := 0; i < 10; i++ {
		val = []any{val}
	}
	opt := ojg.DefaultOptions
	s := pretty.SEN(val, &opt, 10.1)
	tt.Equal(t, `[
 [
  [
   [
    [
     [
      [
       [
        [
         [
          [
          ]
         ]
        ]
       ]
      ]
     ]
    ]
   ]
  ]
 ]
]`, s)

	// Deeper still to hit the max indent.
	for i := 0; i < 120; i++ {
		val = []any{val}
	}
	s = pretty.SEN(val, &opt, 120.1)
	tt.Equal(t, 16902, len(s))

	// Deep map
	m := map[string]any{}
	for i := 0; i < 130; i++ {
		m = map[string]any{"o": m}
	}
	s = pretty.SEN(m, &opt, 120.1)
	tt.Equal(t, 17292, len(s))
}

func TestWriteJSON(t *testing.T) {
	val, err := sen.Parse([]byte(sample))
	tt.Nil(t, err)
	opt := ojg.DefaultOptions
	opt.WriteLimit = 20
	var b strings.Builder
	err = pretty.WriteJSON(&b, val, &opt, 80.2)
	tt.Nil(t, err)
	tt.Equal(t, `[
  true,
  false,
  [3, 2, 1],
  {
    "a": 1,
    "b": 2,
    "c": 3,
    "d": ["x", "y", "z", []]
  }
]`, b.String())
}

func TestWriteSEN(t *testing.T) {
	val, err := sen.Parse([]byte(sample))
	tt.Nil(t, err)
	opt := ojg.DefaultOptions
	opt.WriteLimit = 20
	var b strings.Builder
	err = pretty.WriteSEN(&b, val, &opt, 80.2)
	tt.Nil(t, err)
	tt.Equal(t, `[
  true
  false
  [3 2 1]
  {
    a: 1
    b: 2
    c: 3
    d: [x y z []]
  }
]`, b.String())
}

func TestWritePanic(t *testing.T) {
	opt := testColor
	var b strings.Builder
	err := pretty.WriteSEN(&b, Pan(1), &opt)
	tt.Nil(t, err)
	tt.Equal(t, "x", b.String())
}

func TestWriteShort(t *testing.T) {
	opt := ojg.DefaultOptions
	opt.WriteLimit = 2
	err := pretty.WriteJSON(&shortWriter{max: 3}, []any{"abcdef"}, &opt)
	tt.NotNil(t, err)
}

func TestGenericer(t *testing.T) {
	s := pretty.JSON(&genny{val: 3})
	tt.Equal(t, `{"type": "genny", "val": 3}`, s)
}

func TestCreateKey(t *testing.T) {
	opt := ojg.DefaultOptions
	opt.CreateKey = "^"
	s := pretty.JSON(&Dummy{Val: 3}, &opt)
	tt.Equal(t, `{"^": "Dummy", "val": 3}`, s)
}

func TestAsString(t *testing.T) {
	s := pretty.JSON(&Dummy{Val: 3})
	tt.Equal(t, `{"val": 3}`, s)
}

func TestJSONMaxWidth(t *testing.T) {
	var b strings.Builder
	w := pretty.Writer{Width: 200, MaxDepth: 3}
	err := w.Write(&b, []any{1, 2, 3})
	tt.Nil(t, err)
	tt.Equal(t, `[1, 2, 3]`, b.String())
	tt.Equal(t, 128, w.Width)
}

func TestEncodeAfterWrite(t *testing.T) {
	for _, limit := range []int{0, 4} {
		var b strings.Builder
		w := pretty.Writer{Options: ojg.Options{WriteLimit: limit}, Width: 80, MaxDepth: 3}
		tt.Nil(t, w.Write(&b, []any{1, 2, 3}))

		tt.Equal(t, `[4, 5, 6]`, string(w.Encode([]any{4, 5, 6})), "limit %d", limit)
		tt.Equal(t, `[1, 2, 3]`, b.String(), "limit %d", limit)

		// A later Write must still go to the writer it is given.
		tt.Nil(t, w.Write(&b, []any{7}))
		tt.Equal(t, `[1, 2, 3][7]`, b.String(), "limit %d", limit)
	}
}

func TestMarshalAfterWrite(t *testing.T) {
	for _, limit := range []int{0, 4} {
		var b strings.Builder
		w := pretty.Writer{Options: ojg.Options{WriteLimit: limit}, Width: 80, MaxDepth: 3, SEN: true}
		tt.Nil(t, w.Write(&b, []any{1, 2, 3}))

		out, err := w.Marshal([]any{4, 5, 6})
		tt.Nil(t, err)
		tt.Equal(t, `[4 5 6]`, string(out), "limit %d", limit)
		tt.Equal(t, `[1 2 3]`, b.String(), "limit %d", limit)
	}
}

func TestAlignArg(t *testing.T) {
	out := pretty.SEN([]any{
		[]any{1, 2, 3},
		[]any{100, 200, 300},
	}, true, 20.3)
	tt.Equal(t, `[
  [  1   2   3]
  [100 200 300]
]`, out)
}

func TestAlignMap(t *testing.T) {
	out := pretty.JSON(map[string]any{
		"longer key": 1,
		"medium":     2,
		"short":      3,
	}, true, 20.3)
	tt.Equal(t, `{
  "longer key": 1,
  "medium":     2,
  "short":      3
}`, out)
}

func TestSENEmpty(t *testing.T) {
	out := pretty.SEN(map[string]any{
		"a": "",
		"b": []any{},
		"c": map[string]any{},
	}, &ojg.Options{OmitEmpty: true})
	tt.Equal(t, `{}`, out)

	genOut := pretty.SEN(gen.Object{
		"a": gen.String(""),
		"b": gen.Array{},
		"c": gen.Object{},
	}, &ojg.Options{OmitEmpty: true})
	tt.Equal(t, `{}`, genOut)
}

func TestWriteOmitZero(t *testing.T) {
	type Sample struct {
		H time.Time `json:"h,omitzero"`
		N int       `json:"n"`
	}
	out := pretty.JSON(&Sample{N: 3}, &ojg.Options{UseTags: true})
	tt.Equal(t, `{"n": 3}`, out)
}

func TestWriteFloatFormat(t *testing.T) {
	var wr pretty.Writer
	wr.FloatFormat = "%05.2f"
	j := wr.Encode(1.234)
	tt.Equal(t, `01.23`, string(j))

	j = wr.Encode(float32(1.234))
	tt.Equal(t, `01.23`, string(j))
}

func TestWriteNaN(t *testing.T) {
	var wr pretty.Writer
	wr.SEN = true
	wr.Strict = false

	j, err := wr.Marshal(math.NaN())
	tt.Nil(t, err)
	tt.Equal(t, `NaN`, string(j))

	j, err = wr.Marshal(float32(math.NaN()))
	tt.Nil(t, err)
	tt.Equal(t, `NaN`, string(j))

	j, err = wr.Marshal(math.Inf(-1))
	tt.Nil(t, err)
	tt.Equal(t, `"-Inf"`, string(j))

	j, err = wr.Marshal(float32(math.Inf(1)))
	tt.Nil(t, err)
	tt.Equal(t, `"+Inf"`, string(j))

	wr.SEN = false
	j, err = wr.Marshal(math.NaN())
	tt.Nil(t, err)
	tt.Equal(t, `"NaN"`, string(j))

	j, err = wr.Marshal(float32(math.NaN()))
	tt.Nil(t, err)
	tt.Equal(t, `"NaN"`, string(j))

	j, err = wr.Marshal(math.Inf(1))
	tt.Nil(t, err)
	tt.Equal(t, `"+Inf"`, string(j))

	j, err = wr.Marshal(float32(math.Inf(1)))
	tt.Nil(t, err)
	tt.Equal(t, `"+Inf"`, string(j))

	wr.Strict = true
	_, err = wr.Marshal(math.NaN())
	tt.NotNil(t, err)

	_, err = wr.Marshal(float32(math.NaN()))
	tt.NotNil(t, err)

	_, err = wr.Marshal(math.Inf(1))
	tt.NotNil(t, err)

	_, err = wr.Marshal(float32(math.Inf(1)))
	tt.NotNil(t, err)
}

func TestJSONNumber(t *testing.T) {
	data := []any{json.Number("10000000000000000000"), map[string]any{"x": json.Number("1e400")}}
	tt.Equal(t, `[10000000000000000000, {"x": 1e400}]`, pretty.JSON(data, 80.3))

	opt := testColor
	tt.Equal(t, `s[x010000000000000000000xs,x s{xk"x"xs:x 01e400xs}xs]x`, pretty.JSON(data, &opt))
}

func TestJSONEmptyNumber(t *testing.T) {
	data := []any{json.Number(""), map[string]any{"x": json.Number("")}}
	tt.Equal(t, `[0, {"x": 0}]`, pretty.JSON(data, 80.3))
}

func TestFloat32Field(t *testing.T) {
	type Item struct {
		Price float32
	}
	tt.Equal(t, `{"price": 19.99}`, pretty.JSON(Item{Price: 19.99}))
	tt.Equal(t, `{"price": 19.99}`, pretty.JSON(&Item{Price: 19.99}))
}
