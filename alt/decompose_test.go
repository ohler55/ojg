// Copyright (c) 2020, Peter Ohler, All rights reserved.

package alt_test

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/ohler55/ojg"
	"github.com/ohler55/ojg/alt"
	"github.com/ohler55/ojg/tt"
)

type Dummy struct {
	Val    int
	Nest   any
	hidden int
}

type Bummy struct {
	Dummy
	Num int
}

type Rummy struct {
	Bummy
}

type Anno struct {
	Val   int    `json:"v,omitempty"`
	Str   int    `json:"str,omitempty,string"`
	Title int    `json:",omitempty"`
	Skip  int    `json:"-"`
	Dash  int    `json:"-,omitempty"`
	Buf   []byte `json:"buf,omitempty"`
}

type Pointy struct {
	X   *int   `json:"x,omitempty"`
	Buf []byte `json:"buf,omitempty"`
}

type silly struct {
	val int
}

func (s *silly) Simplify() any {
	return map[string]any{"type": "silly", "val": s.val}
}

func TestDecomposeOmitZero(t *testing.T) {
	type Sample struct {
		H time.Time `json:"h,omitzero"`
		A [2]int    `json:"a,omitzero"`
		N int       `json:"n"`
	}
	sample := Sample{N: 3}
	v := alt.Decompose(&sample, &ojg.Options{UseTags: true})
	tt.Equal(t, map[string]any{"n": int64(3)}, v)

	sample.A[1] = 1
	v = alt.Decompose(sample, &ojg.Options{UseTags: true})
	tt.Equal(t, map[string]any{"a": []any{int64(0), int64(1)}, "n": int64(3)}, v)
	v = alt.Decompose(&sample, &ojg.Options{UseTags: true})
	tt.Equal(t, map[string]any{"a": []any{int64(0), int64(1)}, "n": int64(3)}, v)

	sample.A = [2]int{}
	v = alt.Alter(sample, &ojg.Options{UseTags: true})
	tt.Equal(t, map[string]any{"n": int64(3)}, v)
}

func TestDecomposeNumbers(t *testing.T) {
	a := []any{int8(-8), int16(-16), int32(-32), uint(0), uint8(8), uint16(16), uint32(32), uint64(64), float32(3.2)}
	v := alt.Dup(a)
	tt.Equal(t, []any{-8, -16, -32, 0, 8, 16, 32, 64, 3.2}, v)

	a = []any{uint(math.MaxInt64) + 1, uint64(math.MaxInt64) + 2}
	a2 := alt.Dup(a).([]any)
	tt.Equal(t, float64(uint(math.MaxInt64)+1), a2[0])
	tt.Equal(t, float64(uint(math.MaxInt64)+2), a2[1])

	a2 = alt.Dup(a, &alt.Options{LargeUintAsString: true}).([]any)
	tt.Equal(t, []any{"9223372036854775808", "9223372036854775809"}, a2)
}

type decFloat32 float32

type decFloats struct {
	Val   float32
	Ptr   *float32
	Named decFloat32
	Omit  float32
}

func TestDecomposeFloat32(t *testing.T) {
	for _, f := range []float64{1000000, 12345, 1234.5, 65.25, 19.99, 99.95, 0.1, -0.3} {
		f32 := float32(f)
		s := decFloats{Val: f32, Ptr: &f32, Named: decFloat32(f32), Omit: f32}
		opt := alt.Options{OmitEmpty: true}
		for name, v := range map[string]any{
			"Decompose":       alt.Decompose(f32),
			"Decompose slice": alt.Decompose([]float32{f32}).([]any)[0],
			"Decompose map":   alt.Decompose(map[string]float32{"a": f32}).(map[string]any)["a"],
			"Decompose named": alt.Decompose(decFloat32(f32)),
			"Alter":           alt.Alter(f32),
			"Recompose":       alt.MustRecompose([]any{f32}).([]any)[0],
		} {
			tt.Equal(t, true, v == f, "%s: expected %g, got %T %v", name, f, v, v)
		}
		for name, v := range map[string]any{
			"struct":           alt.Decompose(s),
			"struct OmitEmpty": alt.Decompose(s, &opt),
		} {
			m, _ := v.(map[string]any)
			for _, k := range []string{"val", "ptr", "named", "omit"} {
				tt.Equal(t, true, m[k] == f, "%s %s: expected %g, got %T %v", name, k, f, m[k], m[k])
			}
		}
		// The fields of a struct given as a pointer remain a float32.
		for name, v := range map[string]any{
			"pointer":           alt.Decompose(&s),
			"pointer OmitEmpty": alt.Decompose(&s, &opt),
		} {
			m, _ := v.(map[string]any)
			tt.Equal(t, true, m["ptr"] == f, "%s ptr: expected %g, got %T %v", name, f, m["ptr"], m["ptr"])
			for _, k := range []string{"val", "named", "omit"} {
				tt.Equal(t, true, m[k] == f32, "%s %s: expected %g, got %T %v", name, k, f32, m[k], m[k])
			}
		}
	}
}

func TestDecomposeStruct(t *testing.T) {
	d := Dummy{Val: 3, Nest: &Dummy{Val: 2}, hidden: 3}
	v := alt.Decompose(&d)
	tt.Equal(t, map[string]any{"type": "Dummy", "val": 3, "nest": map[string]any{"type": "Dummy", "val": 2}}, v)

	v = alt.Decompose(&d, &alt.Options{CreateKey: "^", FullTypePath: true, OmitNil: true})
	tt.Equal(t, map[string]any{
		"^":   "github.com/ohler55/ojg/alt_test/Dummy",
		"val": 3,
		"nest": map[string]any{
			"^":   "github.com/ohler55/ojg/alt_test/Dummy",
			"val": 2,
		},
	}, v)

	a := Anno{Val: 3}
	v = alt.Decompose(&a, &alt.Options{UseTags: true})
	tt.Equal(t, map[string]any{"v": 3}, v)

	a = Anno{Val: 0, Str: 1}
	v = alt.Decompose(&a, &alt.Options{UseTags: true})
	tt.Equal(t, map[string]any{"str": "1"}, v)

	a = Anno{Val: 0, Str: 0}
	v = alt.Decompose(&a, &alt.Options{UseTags: true})
	tt.Equal(t, map[string]any{}, v)

	a = Anno{Dash: 1, Skip: 2, Title: 3}
	v = alt.Decompose(&a, &alt.Options{UseTags: true})
	tt.Equal(t, map[string]any{"-": 1, "Title": 3}, v)

	a = Anno{Buf: []byte{}, Val: 3}
	v = alt.Decompose(&a, &alt.Options{UseTags: true})
	tt.Equal(t, map[string]any{"v": 3}, v)

	a = Anno{Buf: []byte{'a', 'b'}, Val: 3}
	v = alt.Decompose(&a, &alt.Options{UseTags: true})
	tt.Equal(t, map[string]any{"v": 3, "buf": "ab"}, v)

	v = alt.Decompose(&a, &alt.Options{UseTags: true, BytesAs: ojg.BytesAsArray})
	tt.Equal(t, map[string]any{"v": 3, "buf": []any{97, 98}}, v)

	v = alt.Decompose(&a, &alt.Options{UseTags: true, BytesAs: ojg.BytesAsBase64})
	tt.Equal(t, map[string]any{"v": 3, "buf": "YWI="}, v)
}

func TestDecomposeStructWithPointers(t *testing.T) {
	x := 3
	p := Pointy{X: &x, Buf: []byte("byte me")}
	v := alt.Decompose(&p)
	tt.Equal(t, map[string]any{"type": "Pointy", "x": 3, "buf": "byte me"}, v)

	v = alt.Decompose(&p, &alt.Options{CreateKey: "", UseTags: true, BytesAs: ojg.BytesAsBase64})
	tt.Equal(t, map[string]any{"x": 3, "buf": "Ynl0ZSBtZQ=="}, v)

	v = alt.Decompose(&p, &alt.Options{CreateKey: "", UseTags: true, BytesAs: ojg.BytesAsArray})
	tt.Equal(t, map[string]any{"x": 3, "buf": []any{98, 121, 116, 101, 32, 109, 101}}, v)

	// TBD try empty for each
}

func TestDecomposeEmbeddedStruct(t *testing.T) {
	b := Bummy{Dummy: Dummy{Val: 3}, Num: 5}
	v := alt.Decompose(&b, &alt.Options{NestEmbed: false, OmitNil: true})
	tt.Equal(t, map[string]any{"val": 3, "num": 5}, v)

	v = alt.Decompose(&b, &alt.Options{NestEmbed: true, OmitNil: true})
	tt.Equal(t, map[string]any{"dummy": map[string]any{"val": 3}, "num": 5}, v)

	v = alt.Decompose(&b, &alt.Options{NestEmbed: true, OmitNil: true, CreateKey: "^"})
	tt.Equal(t, map[string]any{
		"^":     "Bummy",
		"dummy": map[string]any{"^": "Dummy", "val": 3}, "num": 5}, v)

	v = alt.Decompose(&b, &alt.Options{NestEmbed: true, OmitNil: true, CreateKey: "^", FullTypePath: true})
	tt.Equal(t, map[string]any{
		"^":     "github.com/ohler55/ojg/alt_test/Bummy",
		"dummy": map[string]any{"^": "github.com/ohler55/ojg/alt_test/Dummy", "val": 3}, "num": 5}, v)

	r := Rummy{Bummy: Bummy{Dummy: Dummy{Val: 3}, Num: 5}}
	v = alt.Decompose(&r, &alt.Options{NestEmbed: true, OmitNil: true, CreateKey: "^"})
	tt.Equal(t, map[string]any{
		"^": "Rummy",
		"bummy": map[string]any{
			"^":     "Bummy",
			"dummy": map[string]any{"^": "Dummy", "val": 3}, "num": 5}}, v)
	d := Dummy{Nest: &silly{val: 3}}
	v = alt.Decompose(&d, &alt.Options{OmitNil: true})
	tt.Equal(t, map[string]any{"nest": map[string]any{"type": "silly", "val": 3}, "val": 0}, v)
}

func TestDecomposeStructEmpty(t *testing.T) {
	type Empty struct {
		A int
		B bool
		C string
		D []any
		E map[string]any
	}
	obj := &Empty{
		A: 0,
		B: false,
		C: "",
		D: []any{},
		E: map[string]any{},
	}
	v := alt.Decompose(obj, &alt.Options{CreateKey: "", OmitNil: true, OmitEmpty: true})
	tt.Equal(t, map[string]any{}, v)

	v = alt.Decompose(obj, &alt.Options{CreateKey: "", Sort: true})
	tt.Equal(t, map[string]any{
		"a": 0,
		"b": false,
		"c": "",
		"d": []any{},
		"e": map[string]any{},
	}, v)
}

func TestDecomposeNestedPtr(t *testing.T) {
	type Inner struct {
		X int
	}
	type Wrap struct {
		*Inner
	}
	obj := &Wrap{Inner: &Inner{X: 3}}
	v := alt.Decompose(obj, &alt.Options{CreateKey: ""})
	tt.Equal(t, map[string]any{"x": 3}, v)
}

func TestDecomposeComplex(t *testing.T) {
	c := complex(1.2, 3.4)
	v := alt.Decompose(c)
	tt.Equal(t, map[string]any{"type": "complex", "real": 1.2, "imag": 3.4}, v)
}

func TestDecomposeMap(t *testing.T) {
	m := map[int]int{1: 1, 2: 4, 3: 9}
	v := alt.Decompose(m)
	tt.Equal(t, map[string]any{"1": 1, "2": 4, "3": 9}, v)

	m2 := map[string]int{"1": 1, "2": 4, "3": 9}
	v = alt.Decompose(m2)
	tt.Equal(t, map[string]any{"1": 1, "2": 4, "3": 9}, v)
}

func TestDecomposeMapEmpty(t *testing.T) {
	// remove empty and nil
	m := map[string]any{"a": 0, "b": false, "c": map[string]any{"x": "", "y": []any{}, "z": nil}}
	v := alt.Decompose(m, &ojg.Options{OmitNil: true, OmitEmpty: true})
	tt.Equal(t, map[string]any{}, v)
}

func TestDecomposeArray(t *testing.T) {
	a := []*Dummy{{Val: 1}, {Val: 2}, {Val: 3}}
	v := alt.Decompose(a)
	tt.Equal(t, []any{
		map[string]any{"type": "Dummy", "val": 1},
		map[string]any{"type": "Dummy", "val": 2},
		map[string]any{"type": "Dummy", "val": 3},
	}, v)
}

func TestDecomposeOdd(t *testing.T) {
	odd := []any{func() {}, nil}
	v := alt.Decompose(odd)
	tt.Equal(t, []any{nil, nil}, v)
}

func TestDecomposeSimplifier(t *testing.T) {
	s := silly{val: 3}
	v := alt.Decompose(&s)
	tt.Equal(t, map[string]any{"type": "silly", "val": 3}, v)

	v = alt.Alter([]any{[]byte("abc")}, &alt.Options{UseTags: true})
	tt.Equal(t, []any{"abc"}, v)

	v = alt.Alter([]any{[]byte("abc")}, &alt.Options{UseTags: true, BytesAs: ojg.BytesAsArray})
	tt.Equal(t, []any{[]any{97, 98, 99}}, v)

	v = alt.Alter([]any{[]byte("abc")}, &alt.Options{UseTags: true, BytesAs: ojg.BytesAsBase64})
	tt.Equal(t, []any{"YWJj"}, v)
}

func TestDecomposeTime(t *testing.T) {
	tm := time.Date(2021, time.February, 9, 12, 13, 14, 0, time.UTC)
	a := []any{tm}
	v := alt.Decompose(a, &ojg.Options{TimeFormat: "nano"})
	tt.Equal(t, []any{1612872794000000000}, v)
}

func TestDecomposeAliasedTypes(t *testing.T) {
	type Stringy string
	type Inty int
	type Uinty uint
	type Uinty32 uint32
	type Floaty float64
	type Booly bool
	tcs := [][]any{
		{Stringy("stringy"), "stringy"},
		{Inty(1), 1},
		{Uinty(1), uint(1)},
		{Uinty(uint(math.MaxInt64) + 1), float64(uint(math.MaxInt64) + 1)},
		{Uinty32(2), uint(2)},
		{Floaty(1.3), 1.3},
		{Booly(true), true},
	}
	for i, tc := range tcs {
		input := tc[0]
		expect := tc[1]
		dec := alt.Decompose(input)
		tt.Equal(t, expect, dec, fmt.Sprintf("case %d failed", i))
	}
}

func TestAlterNumbers(t *testing.T) {
	a := []any{int8(-8), int16(-16), int32(-32), uint(0), uint8(8), uint16(16), uint32(32), uint64(64), float32(3.2)}
	v := alt.Alter(a)
	tt.Equal(t, []any{-8, -16, -32, 0, 8, 16, 32, 64, 3.2}, v)

	a = []any{uint(math.MaxInt64) + 1, uint64(math.MaxInt64) + 2}
	_ = alt.Alter(a).([]any)
	tt.Equal(t, float64(uint(math.MaxInt64)+1), a[0])
	tt.Equal(t, float64(uint(math.MaxInt64)+2), a[1])

	a = []any{uint(math.MaxInt64) + 1, uint64(math.MaxInt64) + 2}
	_ = alt.Alter(a, &alt.Options{LargeUintAsString: true}).([]any)
	tt.Equal(t, []any{"9223372036854775808", "9223372036854775809"}, a)
}

func TestAlterStruct(t *testing.T) {
	d := Dummy{Val: 3, Nest: &Dummy{Val: 2}}
	v := alt.Alter(&d)
	tt.Equal(t, map[string]any{"type": "Dummy", "val": 3, "nest": map[string]any{"type": "Dummy", "val": 2}}, v)

	v = alt.Alter(&d, &alt.Options{CreateKey: "^", FullTypePath: true, OmitNil: true})
	tt.Equal(t, map[string]any{
		"^":   "github.com/ohler55/ojg/alt_test/Dummy",
		"val": 3,
		"nest": map[string]any{
			"^":   "github.com/ohler55/ojg/alt_test/Dummy",
			"val": 2,
		},
	}, v)
}

func TestAlterComplex(t *testing.T) {
	c := complex(1.2, 3.4)
	v := alt.Alter(c)
	tt.Equal(t, map[string]any{"type": "complex", "real": 1.2, "imag": 3.4}, v)
}

func TestAlterMap(t *testing.T) {
	m := map[int]int{1: 1, 2: 4, 3: 9}
	v := alt.Alter(m)
	tt.Equal(t, map[string]any{"1": 1, "2": 4, "3": 9}, v)

	m2 := map[string]int{"1": 1, "2": 4, "3": 9}
	v = alt.Alter(m2)
	tt.Equal(t, map[string]any{"1": 1, "2": 4, "3": 9}, v)
}

func TestAlterMapEmpty(t *testing.T) {
	// remove empty and nil
	m := map[string]any{"a": 0, "b": false, "c": map[string]any{"x": "", "y": []any{}, "z": nil}}
	v := alt.Alter(m, &ojg.Options{OmitNil: true, OmitEmpty: true})
	tt.Equal(t, map[string]any{}, v)
	tt.Equal(t, map[string]any{}, m)
}

func TestAlterArray(t *testing.T) {
	a := []*Dummy{{Val: 1}, {Val: 2}, {Val: 3}}
	v := alt.Alter(a)
	tt.Equal(t, []any{
		map[string]any{"type": "Dummy", "val": 1},
		map[string]any{"type": "Dummy", "val": 2},
		map[string]any{"type": "Dummy", "val": 3},
	}, v)
}

func TestAlterOdd(t *testing.T) {
	odd := []any{func() {}, nil}
	v := alt.Alter(odd)
	tt.Equal(t, []any{nil, nil}, v)
}

func TestAlterSimplifier(t *testing.T) {
	s := silly{val: 3}
	v := alt.Alter(&s)
	tt.Equal(t, map[string]any{"type": "silly", "val": 3}, v)
}

func TestDecomposeConverter(t *testing.T) {
	c := ojg.Converter{
		Int: []func(val int64) (any, bool){
			func(val int64) (any, bool) { return val + 1, true },
		},
	}
	val := []any{1, true}
	v := alt.Decompose(val, &alt.Options{Converter: &c})
	tt.Equal(t, []any{2, true}, v)
}

func TestAlterConverter(t *testing.T) {
	c := alt.Converter{
		Int: []func(val int64) (any, bool){
			func(val int64) (any, bool) { return val + 1, true },
		},
	}
	val := []any{1, true}
	v := alt.Alter(val, &alt.Options{Converter: &c})
	tt.Equal(t, []any{2, true}, v)
}

func BenchmarkDecompose(b *testing.B) {
	a := Anno{
		Val:   1,
		Str:   2,
		Title: 3,
		Skip:  4,
		Dash:  5,
		Buf:   []byte("abcd"),
	}
	_ = alt.Decompose(&a, &alt.Options{UseTags: true})
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = alt.Decompose(&a, &alt.Options{UseTags: true})
	}
}

type EmbCount int

type embNonStruct struct {
	EmbCount
	Y int
}

type EmbIn struct {
	A int
}

type embNilPtr struct {
	*EmbIn
	Y int
}

func TestDecomposeEmbedNonStruct(t *testing.T) {
	// An embedded type that is not a struct is a field named after the
	// type, like encoding/json.
	v := embNonStruct{EmbCount: 4, Y: 5}
	tt.Equal(t, map[string]any{"EmbCount": 4, "Y": 5}, alt.Decompose(v, &ojg.Options{UseTags: true}))
	tt.Equal(t, map[string]any{"EmbCount": 4, "Y": 5}, alt.Decompose(&v, &ojg.Options{KeyExact: true}))
	tt.Equal(t, map[string]any{"embCount": 4, "y": 5}, alt.Decompose(v, &ojg.Options{}))
}

func TestDecomposeEmbedNilPtr(t *testing.T) {
	// The fields of a nil embedded pointer are skipped, like encoding/json.
	v := embNilPtr{Y: 1}
	for _, opt := range []*ojg.Options{{UseTags: true}, {KeyExact: true}, {UseTags: true, OmitEmpty: true}} {
		tt.Equal(t, map[string]any{"Y": 1}, alt.Decompose(v, opt), "%+v", *opt)
		tt.Equal(t, map[string]any{"Y": 1}, alt.Decompose(&v, opt), "%+v", *opt)
	}
	tt.Equal(t, map[string]any{"y": 1}, alt.Decompose(v, &ojg.Options{}))
	v.EmbIn = &EmbIn{A: 2}
	tt.Equal(t, map[string]any{"A": 2, "Y": 1}, alt.Decompose(v, &ojg.Options{UseTags: true}))
}

type DecShadowIn struct {
	A int
	B int
}

type DecShadowOther struct {
	A int
	C int
}

type DecShadowTag struct {
	X int `json:"A"`
}

type DecShadowOuter struct {
	DecShadowIn
	A int
}

type decShadowSameDepth struct {
	DecShadowIn
	DecShadowOther
}

type decShadowTagWins struct {
	DecShadowIn
	DecShadowTag
}

type DecShadowTag2 struct {
	Y int `json:"A"`
}

type decShadowOuterFirst struct {
	A int
	DecShadowIn
}

type decShadowTwoTags struct {
	DecShadowTag
	*DecShadowTag2
}

func TestDecomposeEmbedShadow(t *testing.T) {
	// A field of an embedded struct is hidden by a less nested field with
	// the same key, the same as encoding/json.
	opt := &ojg.Options{UseTags: true}
	tt.Equal(t, map[string]any{"A": 9, "B": 2},
		alt.Decompose(DecShadowOuter{DecShadowIn: DecShadowIn{A: 1, B: 2}, A: 9}, opt))
	tt.Equal(t, map[string]any{"B": 2, "C": 4},
		alt.Decompose(decShadowSameDepth{DecShadowIn{A: 1, B: 2}, DecShadowOther{A: 3, C: 4}}, opt))
	tt.Equal(t, map[string]any{"A": 3, "B": 2},
		alt.Decompose(decShadowTagWins{DecShadowIn{A: 1, B: 2}, DecShadowTag{X: 3}}, opt))
	tt.Equal(t, map[string]any{"A": 1, "B": 2, "X": 3},
		alt.Decompose(decShadowTagWins{DecShadowIn{A: 1, B: 2}, DecShadowTag{X: 3}}, &ojg.Options{KeyExact: true}))
	tt.Equal(t, map[string]any{"A": 9, "B": 2},
		alt.Decompose(decShadowOuterFirst{A: 9, DecShadowIn: DecShadowIn{A: 1, B: 2}}, opt))
	tt.Equal(t, map[string]any{},
		alt.Decompose(decShadowTwoTags{DecShadowTag{X: 3}, &DecShadowTag2{Y: 4}}, opt))
}

type decPromoIn struct {
	A int
	B string
}

type decPromoOuter struct {
	decPromoIn
	X int
}

type decPromoPtr struct {
	*decPromoIn
	X int
}

type DecPromoUnicode struct {
	Ä      int    //nolint:asciicheck // a non-ASCII field name is what is tested
	Énorme string //nolint:asciicheck
	X      int
}

func TestDecomposeUnexportedEmbedAndUnicode(t *testing.T) {
	// Exported fields of an unexported embedded struct and exported fields
	// with a non-ASCII name are used, the same as encoding/json.
	opt := &ojg.Options{UseTags: true}
	tt.Equal(t, map[string]any{"A": 1, "B": "b", "X": 2},
		alt.Decompose(decPromoOuter{decPromoIn{A: 1, B: "b"}, 2}, opt))
	tt.Equal(t, map[string]any{"A": 1, "B": "b", "X": 2},
		alt.Decompose(&decPromoPtr{&decPromoIn{A: 1, B: "b"}, 2}, opt))
	tt.Equal(t, map[string]any{"X": 2}, alt.Decompose(&decPromoPtr{X: 2}, opt))
	tt.Equal(t, map[string]any{"Ä": 1, "Énorme": "e", "X": 2},
		alt.Decompose(DecPromoUnicode{Ä: 1, Énorme: "e", X: 2}, opt))
	tt.Equal(t, map[string]any{"Ä": 1, "Énorme": "e", "X": 2},
		alt.Decompose(DecPromoUnicode{Ä: 1, Énorme: "e", X: 2}, &ojg.Options{KeyExact: true}))
}

type DecTagEmbedIn struct {
	C int
}

type decTagEmbedValue struct {
	DecTagEmbedIn `json:"in"`
	X             int
}

type decTagEmbedPtr struct {
	*DecTagEmbedIn `json:"in"`
	X              int
}

type decTagEmbedSkip struct {
	DecTagEmbedIn `json:"-"`
	X             int
}

func TestDecomposeTaggedEmbed(t *testing.T) {
	// With UseTags an embedded struct with a name in its json tag is used as
	// a field with that name and one tagged "-" is left out, the same as
	// encoding/json.
	opt := &ojg.Options{UseTags: true}
	tt.Equal(t, map[string]any{"in": map[string]any{"C": 3}, "X": 2},
		alt.Decompose(decTagEmbedValue{DecTagEmbedIn{C: 3}, 2}, opt))
	tt.Equal(t, map[string]any{"in": map[string]any{"C": 3}, "X": 2},
		alt.Decompose(&decTagEmbedPtr{&DecTagEmbedIn{C: 3}, 2}, opt))
	tt.Equal(t, map[string]any{"in": nil, "X": 2}, alt.Decompose(&decTagEmbedPtr{X: 2}, opt))
	tt.Equal(t, map[string]any{"X": 2}, alt.Decompose(decTagEmbedSkip{DecTagEmbedIn{C: 3}, 2}, opt))
	// Tags are not used so the embedded struct is still flattened.
	tt.Equal(t, map[string]any{"C": 3, "X": 2},
		alt.Decompose(decTagEmbedValue{DecTagEmbedIn{C: 3}, 2}, &ojg.Options{KeyExact: true}))
}
