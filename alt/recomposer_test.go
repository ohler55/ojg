// Copyright (c) 2020, Peter Ohler, All rights reserved.

package alt_test

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"net"
	"reflect"
	"testing"
	"time"

	"github.com/ohler55/ojg"
	"github.com/ohler55/ojg/alt"
	"github.com/ohler55/ojg/gen"
	"github.com/ohler55/ojg/jp"
	"github.com/ohler55/ojg/oj"
	"github.com/ohler55/ojg/pretty"
	"github.com/ohler55/ojg/tt"
)

type WithList struct {
	List []int
	Fun  func() bool
}

type Parent struct {
	Child
	Num      int
	Children []*Child
	Friends  []fmt.Stringer
	Spouse   *Parent
}

type Child struct {
	Name string
}

type PickANumber struct {
	AsString string
	AsFloat  float64
	AsInt    int64
	AsNumber json.Number
}

func (c *Child) String() string {
	return c.Name
}

func sillyRecompose(data map[string]any) (any, error) {
	i, ok := data["val"].(int)
	if !ok {
		return nil, fmt.Errorf("val is not an int")
	}
	return &silly{val: i}, nil
}

func TestRecomposeBasic(t *testing.T) {
	src := map[string]any{
		"type": "Dummy",
		"val":  3,
		"nest": []any{
			int8(-8), int16(-16), int32(-32),
			uint(0), uint8(8), uint16(16), uint32(32), uint64(64),
			float32(1.2),
			map[string]any{},
		},
	}
	r, err := alt.NewRecomposer("type", map[any]alt.RecomposeFunc{&Dummy{}: nil})
	tt.Nil(t, err, "NewRecomposer")
	var v any
	v, err = r.Recompose(src)
	tt.Nil(t, err, "Recompose")
	d, _ := v.(*Dummy)
	tt.NotNil(t, d, "Dummy")
	tt.Equal(t, []any{-8, -16, -32, 0, 8, 16, 32, 64, 1.2, map[string]any{}}, d.Nest)
}

func TestRecomposeNode(t *testing.T) {
	tm := time.Date(2020, time.April, 12, 16, 34, 04, 123456789, time.UTC)
	src := map[string]any{
		"type": "Dummy",
		"val":  gen.Int(3),
		"nest": gen.Array{gen.Int(-8), gen.Bool(true), gen.Float(1.2), gen.String("abc"),
			gen.Object{"big": gen.Big("123"), "time": gen.Time(tm)},
		},
	}
	r, err := alt.NewRecomposer("type", map[any]alt.RecomposeFunc{&Dummy{}: nil})
	tt.Nil(t, err, "NewRecomposer")
	var v any
	v, err = r.Recompose(src)
	tt.Nil(t, err, "Recompose")
	d, _ := v.(*Dummy)
	tt.NotNil(t, d, "Dummy")
	tt.Equal(t, []any{-8, true, 1.2, "abc", map[string]any{"big": "123", "time": tm}}, d.Nest)
}

func TestRecomposeFunc(t *testing.T) {
	type SillyWrap struct {
		Silly *silly
	}
	src := map[string]any{
		"silly": map[string]any{"type": "silly", "val": 3},
	}
	r, err := alt.NewRecomposer("type", map[any]alt.RecomposeFunc{&silly{}: sillyRecompose})
	tt.Nil(t, err, "NewRecomposer")
	var v any
	var wrap SillyWrap
	v, err = r.Recompose(src, &wrap)
	tt.Nil(t, err, "Recompose")
	w, _ := v.(*SillyWrap)
	tt.NotNil(t, w, "silly wrap")
	tt.Equal(t, 3, w.Silly.val)

	v, err = r.Recompose(src)
	tt.Nil(t, err, "Recompose")
	m, _ := v.(map[string]any)
	tt.NotNil(t, m["silly"])

	src = map[string]any{
		"silly": map[string]any{"type": "silly", "val": true},
	}
	_, err = r.Recompose(src, &wrap)
	tt.NotNil(t, err, "Recompose should return and error")
}

func TestRecomposeReflect(t *testing.T) {
	src := map[string]any{"type": "Dummy", "val": 3, "extra": true, "fun": true}
	r, err := alt.NewRecomposer("type", map[any]alt.RecomposeFunc{&Dummy{}: nil})
	tt.Nil(t, err, "NewRecomposer")
	var v any
	v, err = r.Recompose(src)
	tt.Nil(t, err, "Recompose")
	d, _ := v.(*Dummy)
	tt.NotNil(t, d, "check type")
	tt.Equal(t, 3, d.Val)
}

func TestRecomposeAttrSetter(t *testing.T) {
	src := map[string]any{"type": "Setter", "a": 3, "b": "bee"}
	r, err := alt.NewRecomposer("type", map[any]alt.RecomposeFunc{&Setter{}: nil})
	tt.Nil(t, err, "NewRecomposer")
	var v any
	v, err = r.Recompose(src)
	tt.Nil(t, err, "Recompose")
	s, _ := v.(*Setter)
	tt.NotNil(t, s, "check type")
	tt.Equal(t, "Setter{a:3,b:bee}", s.String())

	src = map[string]any{"type": "Setter", "a": 3, "b": "bee", "c": 5}
	_, err = r.Recompose(src)
	tt.NotNil(t, err, "Recompose from bad source")
}

func TestRecomposeReflectList(t *testing.T) {
	src := map[string]any{"type": "WithList", "list": []any{1, 2, 3}}
	r, err := alt.NewRecomposer("type", map[any]alt.RecomposeFunc{&WithList{}: nil})
	tt.Nil(t, err, "NewRecomposer")
	var v any
	v, err = r.Recompose(src)
	tt.Nil(t, err, "Recompose")
	wl, _ := v.(*WithList)
	tt.NotNil(t, wl, "check type")
	tt.Equal(t, "[]int [1 2 3]", fmt.Sprintf("%T %v", wl.List, wl.List))
}

func TestRecomposeBadMap(t *testing.T) {
	_, err := alt.NewRecomposer("type", map[any]alt.RecomposeFunc{3: nil})
	tt.NotNil(t, err, "NewRecomposer")
}

func TestRecomposeBadField(t *testing.T) {
	src := map[string]any{"type": "Dummy", "val": true}
	r, err := alt.NewRecomposer("type", map[any]alt.RecomposeFunc{&Dummy{}: nil})
	tt.Nil(t, err, "NewRecomposer")
	_, err = r.Recompose(src)
	tt.NotNil(t, err, "Recompose")
}

func TestRecomposeReflectListBad(t *testing.T) {
	src := map[string]any{"type": "WithList", "list": []any{1, true, 3}}
	r, err := alt.NewRecomposer("type", map[any]alt.RecomposeFunc{&WithList{}: nil})
	tt.Nil(t, err, "NewRecomposer")
	_, err = r.Recompose(src)
	tt.NotNil(t, err, "Recompose")
}

func TestRecomposeBadListItem(t *testing.T) {
	src := map[string]any{
		"type": "Dummy",
		"val":  3,
		"nest": []any{func() {}},
	}
	r, err := alt.NewRecomposer("type", map[any]alt.RecomposeFunc{&Dummy{}: nil})
	tt.Nil(t, err, "NewRecomposer")
	_, err = r.Recompose(src)
	tt.NotNil(t, err, "Recompose")
}

func TestRecomposeListResult(t *testing.T) {
	src := []any{
		map[string]any{"type": "Dummy", "val": 1},
		map[string]any{"type": "Dummy", "val": 2},
	}
	r, err := alt.NewRecomposer("type", map[any]alt.RecomposeFunc{&Dummy{}: nil})
	tt.Nil(t, err, "NewRecomposer")
	var v any
	v, err = r.Recompose(src, []*Dummy{})
	tt.Nil(t, err, "Recompose")
	da, _ := v.([]*Dummy)
	tt.NotNil(t, da, "check type")
	tt.Equal(t, 2, len(da))
	for i, d := range da {
		tt.Equal(t, i+1, d.Val)
	}
}

func TestRecomposeArrayResult(t *testing.T) {
	src := gen.Array{
		gen.Object{"type": gen.String("Dummy"), "val": gen.Int(1)},
		gen.Object{"type": gen.String("Dummy"), "val": gen.Int(2)},
	}
	r, err := alt.NewRecomposer("type", map[any]alt.RecomposeFunc{&Dummy{}: nil})
	tt.Nil(t, err, "NewRecomposer")
	var v any
	v, err = r.Recompose(src, []*Dummy{})
	tt.Nil(t, err, "Recompose")
	da, _ := v.([]*Dummy)
	tt.NotNil(t, da, "check type")
	tt.Equal(t, 2, len(da))
	for i, d := range da {
		tt.Equal(t, i+1, d.Val)
	}

	src = gen.Array{
		gen.Object{"type": gen.String("Dummy"), "nest": gen.Object{"type": gen.String("Dummy"), "val": gen.String("x")}},
	}
	_, err = r.Recompose(src, []*Dummy{})
	tt.NotNil(t, err, "Recompose from bad source")
}

func TestRecomposeListBadResult(t *testing.T) {
	src := []any{true}
	r, err := alt.NewRecomposer("type", map[any]alt.RecomposeFunc{})
	tt.Nil(t, err, "NewRecomposer")
	_, err = r.Recompose(src, []*Dummy{})
	tt.NotNil(t, err, "Recompose")
}

func TestRecomposeListBadTarget(t *testing.T) {
	r, err := alt.NewRecomposer("type", map[any]alt.RecomposeFunc{})
	tt.Nil(t, err, "NewRecomposer")
	_, err = r.Recompose("[]", 7)
	tt.NotNil(t, err, "Recompose")
}

func TestRecomposeNested(t *testing.T) {
	src := Parent{
		Child: Child{Name: "Pat"},
		Num:   3,
		Children: []*Child{
			{Name: "Andy"},
			{Name: "Robin"},
		},
		Friends: []fmt.Stringer{
			&Child{Name: "Ash"},
			&Child{Name: "Riley"},
		},
		Spouse: &Parent{Child: Child{Name: "Bobby"}},
	}
	simple := alt.Decompose(&src, &alt.Options{OmitNil: true})

	// Since friends is a slice of interfaces a hint is needed to determine
	// the type. Use ^ as an example.
	_ = jp.C("friends").W().C("^").Set(simple, "Child")
	// Make sure the recomposer knows about the Child type so the hint has
	// something to refer to.
	r, err := alt.NewRecomposer("^", map[any]alt.RecomposeFunc{&Parent{}: nil})
	tt.Nil(t, err, "NewRecomposer")

	var v any
	v, err = r.Recompose(simple, &Parent{})
	tt.Nil(t, err, "Recompose")
	p, _ := v.(*Parent)
	format := "check type - %T"
	tt.NotNil(t, p, format, v)

	diff := alt.Compare(&src, p)
	tt.Equal(t, 0, len(diff), "compare diff - ", diff)
}

func TestRecomposeSlice(t *testing.T) {
	src := []Child{
		{Name: "Andy"},
		{Name: "Robin"},
	}
	simple := alt.Decompose(&src, &alt.Options{})

	r, err := alt.NewRecomposer("", nil)
	tt.Nil(t, err, "NewRecomposer")
	var slice []Child
	var v any
	v, err = r.Recompose(simple, &slice)
	tt.Nil(t, err, "Recompose")

	diff := alt.Compare(src, v)
	tt.Equal(t, 0, len(diff), "compare to source: diff - ", diff)

	diff = alt.Compare(slice, v)
	tt.Equal(t, 0, len(diff), "compare target and return: diff - ", diff)
}

func TestRecomposePtrSlice(t *testing.T) {
	src := []*Child{
		{Name: "Andy"},
		{Name: "Robin"},
	}
	simple := alt.Decompose(&src, &alt.Options{})
	r, err := alt.NewRecomposer("", nil)
	tt.Nil(t, err, "NewRecomposer")

	var slice []*Child
	var v any
	v, err = r.Recompose(simple, &slice)
	tt.Nil(t, err, "Recompose")

	diff := alt.Compare(src, v)
	tt.Equal(t, 0, len(diff), "compare to source: diff - ", diff)

	diff = alt.Compare(slice, v)
	tt.Equal(t, 0, len(diff), "compare target and return: diff - ", diff)
}

func TestRecomposePtrMap(t *testing.T) {
	src := map[string]*Child{
		"a": {Name: "Andy"},
		"r": {Name: "Robin"},
	}
	simple := alt.Decompose(src, &alt.Options{})
	r, err := alt.NewRecomposer("", nil)
	tt.Nil(t, err, "NewRecomposer")

	var out map[string]*Child
	var v any
	v, err = r.Recompose(simple, &out)
	tt.Nil(t, err, "Recompose")

	diff := alt.Compare(src, v)
	tt.Equal(t, 0, len(diff), "compare to source: diff - ", diff)

	diff = alt.Compare(out, v)
	tt.Equal(t, 0, len(diff), "compare target and return: diff - ", diff)

	// Try with allocated map.
	out = map[string]*Child{}
	v, err = r.Recompose(simple, &out)
	tt.Nil(t, err, "Recompose")

	diff = alt.Compare(src, v)
	tt.Equal(t, 0, len(diff), "compare to source: diff - ", diff)

	diff = alt.Compare(out, v)
	tt.Equal(t, 0, len(diff), "compare target and return: diff - ", diff)
}

func TestRecomposeNotSettable(t *testing.T) {
	type NotSet struct {
		X chan bool
	}
	src := map[string]any{"x": 3}
	var out NotSet
	_, err := alt.Recompose(src, &out)
	tt.NotNil(t, err, "Recompose")
}

func TestRecomposeMap(t *testing.T) {
	src := map[string]any{"x": 3}
	var out map[string]any
	var v any
	v, err := alt.Recompose(src, &out)
	tt.Nil(t, err, "Recompose")

	diff := alt.Compare(src, v)
	tt.Equal(t, 0, len(diff), "compare to source: diff - ", diff)

	diff = alt.Compare(out, v)
	tt.Equal(t, 0, len(diff), "compare target and return: diff - ", diff)

	out = map[string]any{}
	v, err = alt.Recompose(src, out)
	tt.Nil(t, err, "Recompose")

	diff = alt.Compare(src, v)
	tt.Equal(t, 0, len(diff), "compare to source: diff - ", diff)

	diff = alt.Compare(out, v)
	tt.Equal(t, 0, len(diff), "compare target and return: diff - ", diff)

	v, err = alt.Recompose(src)
	tt.Nil(t, err, "Recompose")

	diff = alt.Compare(src, v)
	tt.Equal(t, 0, len(diff), "compare to source: diff - ", diff)
}

func TestRecomposeBadComposerFunc(t *testing.T) {
	src := map[string]any{"^": "Dummy", "x": 3}
	r, err := alt.NewRecomposer("^",
		map[any]alt.RecomposeFunc{&Dummy{}: func(_ map[string]any) (any, error) {
			return nil, fmt.Errorf("failed")
		}})
	tt.Nil(t, err, "NewRecomposer")
	_, err = r.Recompose(src)
	tt.NotNil(t, err, "Recompose")
}

func TestRecomposeGenComposerFunc(t *testing.T) {
	src := gen.Object{"^": gen.String("Dummy"), "val": gen.Int(3)}
	r, err := alt.NewRecomposer("^",
		map[any]alt.RecomposeFunc{&Dummy{}: func(_ map[string]any) (any, error) {
			return nil, fmt.Errorf("failed")
		}})
	tt.Nil(t, err, "NewRecomposer")
	_, err = r.Recompose(src)
	tt.NotNil(t, err, "Recompose")

	r, err = alt.NewRecomposer("^",
		map[any]alt.RecomposeFunc{&Dummy{}: func(data map[string]any) (any, error) {
			return &Dummy{Val: int(alt.Int(jp.C("val").First(data)))}, nil
		}})
	tt.Nil(t, err, "NewRecomposer")
	var v any
	v, err = r.Recompose(src)
	tt.Nil(t, err, "Recompose")
	d, _ := v.(*Dummy)
	tt.NotNil(t, d)
	tt.Equal(t, 3, d.Val)
}

func TestRecomposeNotSlice(t *testing.T) {
	src := map[string]any{"x": 3}
	var out []any
	_, err := alt.Recompose(src, &out)
	tt.NotNil(t, err, "Recompose")
}

func TestRecomposeNotMap(t *testing.T) {
	src := []any{3}
	var out map[string]any
	_, err := alt.Recompose(src, &out)
	tt.NotNil(t, err, "Recompose")
}

func TestRecomposeOtherMap(t *testing.T) {
	src := map[string]int{"x": 3}
	var out map[string]any
	v, err := alt.Recompose(src, &out)
	tt.Nil(t, err, "Recompose")
	vo, _ := v.(map[string]any)
	tt.NotNil(t, vo)
	tt.Equal(t, 3, vo["x"].(int64))
}

func TestRecomposeOtherMap2(t *testing.T) {
	src := map[string]int64{"x": 3}
	var out map[string]any
	v, err := alt.Recompose(src, &out)
	tt.Nil(t, err, "Recompose")
	vo, _ := v.(map[string]any)
	tt.NotNil(t, vo)
	tt.Equal(t, 3, vo["x"].(int64))
}

func TestRecomposeSimpleMap(t *testing.T) {
	src := map[string]any{"x": map[string]any{"val": 3}}
	var out map[string]Dummy
	v, err := alt.Recompose(src, &out)
	tt.Nil(t, err, "Recompose")
	vo, _ := v.(map[string]Dummy)
	tt.NotNil(t, vo)
	tt.Equal(t, 3, vo["x"].Val)
}

func TestRecomposeAlternateKeys(t *testing.T) {
	src := map[string]any{"Val": 3}
	var out Anno
	v, err := alt.Recompose(src, &out)
	tt.Nil(t, err, "Recompose")
	a, _ := v.(*Anno)
	tt.NotNil(t, a)
	tt.Equal(t, 3, a.Val)

	src = map[string]any{"val": 3}
	v, err = alt.Recompose(src, &out)
	tt.Nil(t, err, "Recompose")
	a, _ = v.(*Anno)
	tt.NotNil(t, a)
	tt.Equal(t, 3, a.Val)

	src = map[string]any{"v": 3}
	v, err = alt.Recompose(src, &out)
	tt.Nil(t, err, "Recompose")
	a, _ = v.(*Anno)
	tt.NotNil(t, a)
	tt.Equal(t, 3, a.Val)
}

func TestRecomposeInterface(t *testing.T) {
	src := map[string]any{"^": "Child", "name": "Pat"}

	r, err := alt.NewRecomposer("^", map[any]alt.RecomposeFunc{&Child{}: nil})
	tt.Nil(t, err, "NewRecomposer")

	var out fmt.Stringer
	v, err := r.Recompose(src, &out)
	tt.Nil(t, err, "Recompose")
	s, _ := v.(fmt.Stringer)
	tt.NotNil(t, s)
	tt.Equal(t, "Pat", s.String())
}

type BooFlu struct {
	Boo bool    `json:",string"`
	Flu float64 `json:",string"`
}

type quotedInts struct {
	U uint64 `json:"u,string"`
	I int64  `json:"i,string"`
}

func TestRecomposeTagsLargeInt(t *testing.T) {
	var q quotedInts
	_, err := alt.Recompose(map[string]any{"u": "18446744073709551615", "i": "-9223372036854775808"}, &q)
	tt.Nil(t, err, "Recompose")
	tt.Equal(t, true, uint64(math.MaxUint64) == q.U, "max uint64")
	tt.Equal(t, true, int64(math.MinInt64) == q.I, "min int64")

	_, err = alt.Recompose(map[string]any{"u": "9223372036854775808"}, &q)
	tt.Nil(t, err, "Recompose")
	tt.Equal(t, true, uint64(math.MaxInt64)+1 == q.U, "max int64 + 1")

	_, err = alt.Recompose(map[string]any{"u": "18446744073709551616"}, &q)
	tt.NotNil(t, err, "too large for a uint64")
	_, err = alt.Recompose(map[string]any{"i": "9223372036854775808"}, &q)
	tt.NotNil(t, err, "too large for an int64")
	_, err = alt.Recompose(map[string]any{"u": "-1"}, &q)
	tt.NotNil(t, err, "negative for a uint64")
}

type quotedPointers struct {
	B *bool    `json:"b,string"`
	I *int     `json:"i,string"`
	U *uint64  `json:"u,string"`
	F *float64 `json:"f,string"`
	N *int     `json:"n"`
}

func TestRecomposeTagsPointer(t *testing.T) {
	var q quotedPointers
	_, err := alt.Recompose(map[string]any{"b": "true", "i": "-3", "u": "18446744073709551615", "f": "1.5"}, &q)
	tt.Nil(t, err, "Recompose")
	tt.Equal(t, true, *q.B)
	tt.Equal(t, -3, *q.I)
	tt.Equal(t, true, uint64(math.MaxUint64) == *q.U, "max uint64")
	tt.Equal(t, 1.5, *q.F)

	q = quotedPointers{}
	_, err = alt.Recompose(map[string]any{"b": false, "i": 4, "u": nil}, &q)
	tt.Nil(t, err, "Recompose not quoted")
	tt.Equal(t, false, *q.B)
	tt.Equal(t, 4, *q.I)
	tt.Equal(t, true, q.U == nil)

	_, err = alt.Recompose(map[string]any{"i": "x"}, &q)
	tt.NotNil(t, err, "not a number")
	_, err = alt.Recompose(map[string]any{"n": "3"}, &q)
	tt.NotNil(t, err, "no string option")
}

func TestRecomposeTags(t *testing.T) {
	src := map[string]any{"v": 3, "Title": 2, "skip": 7, "-": 4, "str": "1"}
	var out Anno
	v, err := alt.Recompose(src, &out)
	tt.Nil(t, err, "Recompose")
	a, _ := v.(*Anno)
	tt.NotNil(t, a)
	tt.Equal(t, 3, a.Val)
	tt.Equal(t, 2, a.Title)
	tt.Equal(t, 0, a.Skip)
	tt.Equal(t, 1, a.Str)
	tt.Equal(t, 4, a.Dash)

	src = map[string]any{"str": "1x"}
	_, err = alt.Recompose(src, &out)
	tt.NotNil(t, err, "Recompose tag str invalid")

	var bf BooFlu
	src = map[string]any{"boo": "true", "flu": "1.23"}
	_, err = alt.Recompose(src, &bf)
	tt.Nil(t, err, "Recompose tag string ok")

	src = map[string]any{"boo": true, "flu": 1.23}
	_, err = alt.Recompose(src, &bf)
	tt.Nil(t, err, "Recompose tag not string")

	src = map[string]any{"boo": "yes"}
	_, err = alt.Recompose(src, &bf)
	tt.NotNil(t, err, "Recompose tag invalid string")

	src = map[string]any{"boo": "true", "flu": "1x2"}
	_, err = alt.Recompose(src, &bf)
	tt.NotNil(t, err, "Recompose tag invalid string")
}

func TestRecomposeNil(t *testing.T) {
	r, err := alt.NewRecomposer("", nil)
	tt.Nil(t, err, "NewRecomposer")
	var v any
	var a []any
	v, err = r.Recompose(nil, &a)
	tt.Nil(t, err, "Recompose")
	tt.Equal(t, []any{}, v)

	var list WithList
	v, err = r.Recompose(map[string]any{"list": nil}, &list)
	tt.Nil(t, err, "Recompose")
	l2, _ := v.(*WithList)
	tt.NotNil(t, l2)

	m := map[string]any{}
	v, err = r.Recompose(nil, m)
	tt.Nil(t, err, "Recompose")
	tt.Equal(t, map[string]any{}, v)

	var d Dummy
	v, err = r.Recompose(nil, &d)
	tt.Nil(t, err, "Recompose")
	d2, _ := v.(*Dummy)
	tt.NotNil(t, d2)

}

func TestMustNewRecomposePanic(t *testing.T) {
	tt.Panic(t, func() {
		_ = alt.MustNewRecomposer("^", nil, map[any]alt.RecomposeAnyFunc{true: nil})
	})
}

func TestRecomposerRegister(t *testing.T) {
	type Sample struct {
		Int  int
		When time.Time
	}
	r := alt.MustNewRecomposer("^", nil)
	err := r.RegisterComposer(&Sample{}, nil)
	tt.Nil(t, err)
	err = r.RegisterAnyComposer(time.Time{},
		func(v any) (any, error) {
			if secs, ok := v.(int); ok {
				return time.Unix(int64(secs), 0), nil
			}
			return nil, fmt.Errorf("can not convert a %T to a time.Time", v)
		})
	tt.Nil(t, err)
	data := map[string]any{"^": "Sample", "int": 3, "when": 1612872722}
	v := r.MustRecompose(data)
	sample, _ := v.(*Sample)
	tt.NotNil(t, sample)
	tt.Equal(t, 3, sample.Int)
	tt.Equal(t, int64(1612872722), sample.When.Unix())

	// Register two composers for time.
	r = alt.MustNewRecomposer("^", nil)
	err = r.RegisterComposer(&Sample{}, nil)
	tt.Nil(t, err)
	err = r.RegisterAnyComposer(time.Time{},
		func(v any) (any, error) {
			if secs, ok := v.(int); ok {
				return time.Unix(int64(secs), 0), nil
			}
			return nil, nil
		})
	tt.Nil(t, err)
	err = r.RegisterComposer(time.Time{},
		func(v map[string]any) (any, error) {
			for _, m := range v {
				if secs, ok := m.(int); ok {
					return time.Unix(int64(secs), 0), nil
				}
				break
			}
			return nil, fmt.Errorf("can not convert a %T to a time.Time", v)
		})
	tt.Nil(t, err)
	data = map[string]any{"^": "Sample", "int": 3, "when": map[string]any{"@": 1612872722}}
	v = r.MustRecompose(data)
	sample, _ = v.(*Sample)
	tt.NotNil(t, sample)
	tt.Equal(t, 3, sample.Int)
	tt.Equal(t, int64(1612872722), sample.When.Unix())

	data = map[string]any{"^": "Sample", "int": 3, "when": true}
	v = r.MustRecompose(data)
	sample, _ = v.(*Sample)
	tt.NotNil(t, sample)
	tt.Equal(t, time.Time{}.Unix(), sample.When.Unix())
}

func TestRecomposeReflectBool(t *testing.T) {
	type Sample struct {
		Boo bool
	}
	r := alt.MustNewRecomposer("^", map[any]alt.RecomposeFunc{&Sample{}: nil})
	data := map[string]any{"^": "Sample", "boo": true}
	var sample Sample
	v := r.MustRecompose(data, &sample)
	tt.NotNil(t, v)
}

func TestRecomposerAnyComposePtr(t *testing.T) {
	type Sample struct {
		When time.Time
	}
	r := alt.MustNewRecomposer("^", nil)
	err := r.RegisterAnyComposer(time.Time{},
		func(v any) (any, error) {
			if secs, ok := v.(int); ok {
				t := time.Unix(int64(secs), 0)
				return &t, nil
			}
			return nil, fmt.Errorf("can not convert a %T to a time.Time", v)
		})
	tt.Nil(t, err)
	data := map[string]any{"^": "Sample", "when": 1612872722}
	var sample Sample
	_ = r.MustRecompose(data, &sample)
	tt.Equal(t, int64(1612872722), sample.When.Unix())

	data = map[string]any{"^": "Sample", "when": true}
	tt.Panic(t, func() {
		_ = r.MustRecompose(data, &sample)
	})
}

func TestRecomposeReflectPrivate(t *testing.T) {
	type Sample struct {
		X int
		y int
	}
	r := alt.MustNewRecomposer("^", map[any]alt.RecomposeFunc{&Sample{}: nil})
	data := map[string]any{"^": "Sample", "x": 1, "y": 2}
	var sample Sample
	v := r.MustRecompose(data, &sample)
	tt.NotNil(t, v)
	tt.Equal(t, 0, sample.y)
	tt.Equal(t, 1, sample.X)
}

func TestRecomposeEmbeddedMap(t *testing.T) {
	type Sample struct {
		Ss map[string]string
		Sb map[string]bool
	}
	r := alt.MustNewRecomposer("^", nil)
	src := map[string]any{
		"ss": map[string]any{"one": "two"},
		"sb": map[string]any{"yes": true},
	}
	var sample Sample
	_ = r.MustRecompose(src, &sample)
	tt.Equal(t, "two", sample.Ss["one"])
	tt.Equal(t, true, sample.Sb["yes"])
}

type TagMap map[string]any

func (tm *TagMap) UnmarshalJSON(data []byte) error {
	*tm = map[string]any{}
	simple, err := oj.Parse(data)
	if err != nil {
		return err
	}
	for _, kv := range simple.([]any) {
		k := jp.C("key").First(kv).(string)
		if k == "fail" {
			return fmt.Errorf("intentional fail")
		}
		(*tm)[k] = jp.C("value").First(kv)
	}
	return nil
}

func recomposeToJSON(v any) (any, error) {
	return []byte(oj.JSON(v)), nil
}

func TestRecomposeUnmarshaller(t *testing.T) {
	src := []any{map[string]any{"key": "k1", "value": 1}}

	r := alt.MustNewRecomposer("^", nil)
	r.RegisterUnmarshalerComposer(recomposeToJSON)

	var tags TagMap
	_ = alt.MustRecompose(src, &tags)
	tt.Equal(t, 1, len(tags))
	tt.Equal(t, 1, tags["k1"])

	src = []any{map[string]any{"key": "fail", "value": 1}}

	_, err := alt.Recompose(src, &tags)
	tt.NotNil(t, err)
}

func TestRecomposeUnmarshallerField(t *testing.T) {
	type Wrap struct {
		X TagMap
	}
	src := map[string]any{"X": []any{map[string]any{"key": "k1", "value": 1}}}

	r := alt.MustNewRecomposer("^", nil)
	r.RegisterUnmarshalerComposer(recomposeToJSON)

	var wrap Wrap
	_ = alt.MustRecompose(src, &wrap)

	tt.Equal(t, 1, len(wrap.X))
	tt.Equal(t, 1, wrap.X["k1"])

	src = map[string]any{"X": []any{map[string]any{"key": "fail", "value": 1}}}
	_, err := alt.Recompose(src, &wrap)
	tt.NotNil(t, err)
}

func TestRecomposeUnmarshallerList(t *testing.T) {
	src := []any{[]any{map[string]any{"key": "k1", "value": 1}}}

	r := alt.MustNewRecomposer("^", nil)
	r.RegisterUnmarshalerComposer(recomposeToJSON)

	var list []TagMap
	_ = alt.MustRecompose(src, &list)
	tt.Equal(t, 1, len(list))
	tt.Equal(t, 1, len(list[0]))
	tt.Equal(t, 1, list[0]["k1"])
}

func TestRecomposeUnmarshallerElement(t *testing.T) {
	type TagWrap struct {
		L []*TagMap
		A [1]*TagMap
		M map[string]TagMap
		N map[string]*TagMap
	}
	tags := func(key string) []any {
		return []any{map[string]any{"key": key, "value": 1}}
	}
	var wrap TagWrap
	_ = alt.MustRecompose(map[string]any{
		"l": []any{tags("k2"), nil},
		"a": []any{tags("k3")},
		"m": map[string]any{"x": tags("k4")},
		"n": map[string]any{"x": tags("k5")},
	}, &wrap)
	tt.Equal(t, 2, len(wrap.L))
	tt.Equal(t, 1, (*wrap.L[0])["k2"])
	tt.Equal(t, 1, (*wrap.A[0])["k3"])
	tt.Equal(t, 1, wrap.M["x"]["k4"])
	tt.Equal(t, 1, (*wrap.N["x"])["k5"])

	for _, src := range []map[string]any{
		{"l": []any{tags("fail")}},
		{"m": map[string]any{"x": tags("fail")}},
	} {
		_, err := alt.Recompose(src, &wrap)
		tt.NotNil(t, err)
	}
}

func TestRecomposeTextUnmarshaler(t *testing.T) {
	type IPWrap struct {
		V net.IP
		L []net.IP
		M map[string]net.IP
	}
	var wrap IPWrap
	_ = alt.MustRecompose(map[string]any{
		"v": "10.0.0.1",
		"l": []any{"10.0.0.3"},
		"m": map[string]any{"x": "10.0.0.4"},
	}, &wrap)
	tt.Equal(t, "10.0.0.1", wrap.V.String())
	tt.Equal(t, "10.0.0.3", wrap.L[0].String())
	tt.Equal(t, "10.0.0.4", wrap.M["x"].String())

	// Not a string so recomposed according to the kind.
	_ = alt.MustRecompose(map[string]any{"v": []any{10, 0, 0, 5}}, &wrap)
	tt.Equal(t, "10.0.0.5", wrap.V.String())

	_, err := alt.Recompose(map[string]any{"v": "not an address"}, &wrap)
	tt.NotNil(t, err)
}

// Rank has both of the unmarshal functions.
type Rank int

func (r *Rank) UnmarshalJSON(b []byte) error {
	_, err := fmt.Sscanf(string(b), `"rank %d"`, (*int)(r))
	return err
}

func (r *Rank) UnmarshalText(b []byte) error {
	return fmt.Errorf("should not be called")
}

func TestRecomposeUnmarshallerScalar(t *testing.T) {
	type RankWrap struct {
		L []Rank
		A [1]Rank
		B [1]*Rank
		M map[string]Rank
		N map[string]*Rank
		D []time.Duration // no functions to unmarshal with
		F Rank            // a field, not an element
		P *Rank
	}
	r := alt.MustNewRecomposer("^", nil)
	r.RegisterUnmarshalerComposer(recomposeToJSON)
	var wrap RankWrap
	_ = r.MustRecompose(map[string]any{
		"l": []any{"rank 3", nil},
		"a": []any{"rank 4"},
		"b": []any{"rank 8"},
		"m": map[string]any{"x": "rank 5"},
		"n": map[string]any{"x": "rank 6"},
		"d": []any{7},
		"f": 1,
		"p": 2,
	}, &wrap)
	tt.Equal(t, 1, int(wrap.F))
	tt.Equal(t, 2, int(*wrap.P))
	tt.Equal(t, 3, int(wrap.L[0]))
	tt.Equal(t, 0, int(wrap.L[1]))
	tt.Equal(t, 4, int(wrap.A[0]))
	tt.Equal(t, 8, int(*wrap.B[0]))
	tt.Equal(t, 5, int(wrap.M["x"]))
	tt.Equal(t, 6, int(*wrap.N["x"]))
	tt.Equal(t, 7, int(wrap.D[0]))

	for _, src := range []map[string]any{
		{"l": []any{1}},
		{"b": []any{"1"}},
		{"m": map[string]any{"x": "1"}},
	} {
		_, err := r.Recompose(src, &wrap)
		tt.NotNil(t, err)
	}
}

type Label string

func (l *Label) UnmarshalText(b []byte) error {
	return fmt.Errorf("should not be called")
}

func TestRecomposeUnmarshallerNamedField(t *testing.T) {
	type RankWrap struct {
		F Rank
		P *Rank
		T *TagMap
		D *time.Duration // no functions to unmarshal with
		S *Label
	}
	r := alt.MustNewRecomposer("^", nil)
	r.RegisterUnmarshalerComposer(recomposeToJSON)
	var wrap RankWrap
	_ = r.MustRecompose(map[string]any{
		"f": "rank 3",
		"p": "rank 4",
		"t": []any{map[string]any{"key": "k1", "value": 1}},
		"d": 5,
		"s": "abc",
	}, &wrap)
	tt.Equal(t, 3, int(wrap.F))
	tt.Equal(t, 4, int(*wrap.P))
	tt.Equal(t, 1, (*wrap.T)["k1"])
	tt.Equal(t, 5, int(*wrap.D))
	tt.Equal(t, "abc", string(*wrap.S))

	// Numbers from Decompose() are set as they are.
	_ = r.MustRecompose(map[string]any{"f": 1, "p": 2}, &wrap)
	tt.Equal(t, 1, int(wrap.F))
	tt.Equal(t, 2, int(*wrap.P))

	for _, src := range []map[string]any{
		{"f": "1"},
		{"p": "1"},
		{"t": []any{map[string]any{"key": "fail", "value": 1}}},
		{"d": "1s"},
	} {
		_, err := r.Recompose(src, &wrap)
		tt.NotNil(t, err)
	}
}

func TestRecomposeSameName(t *testing.T) {
	r := alt.MustNewRecomposer("^", nil)
	first := func() int {
		type Same struct{ X int }
		var s Same
		_ = r.MustRecompose(map[string]any{"x": 1}, &s)
		return s.X
	}
	second := func() (sum int) {
		type Same struct{ Y int }
		var list []Same
		_ = r.MustRecompose([]any{map[string]any{"y": 2}, map[string]any{"y": 3}}, &list)
		for _, s := range list {
			sum += s.Y
		}
		return
	}
	tt.Equal(t, 1, first())
	tt.Equal(t, 5, second())
	tt.Equal(t, 1, first())

	// No name at all.
	var a struct{ A int }
	var b struct{ B int }
	_ = r.MustRecompose(map[string]any{"a": 1}, &a)
	_ = r.MustRecompose(map[string]any{"b": 2}, &b)
	tt.Equal(t, 1, a.A)
	tt.Equal(t, 2, b.B)
}

func TestRecomposeComposerElement(t *testing.T) {
	type DayWrap struct {
		P *time.Time
		L []*time.Time
		M map[string]time.Time
	}
	r := alt.MustNewRecomposer("^", nil, map[any]alt.RecomposeAnyFunc{
		time.Time{}: func(v any) (any, error) {
			return time.ParseInLocation("2006-01-02", v.(string), time.UTC)
		},
	})
	r.RegisterUnmarshalerComposer(recomposeToJSON)
	var wrap DayWrap
	_ = r.MustRecompose(map[string]any{
		"p": "2026-01-02",
		"l": []any{"2026-01-03"},
		"m": map[string]any{"x": "2026-01-04"},
	}, &wrap)
	tt.Equal(t, 2, wrap.P.Day())
	tt.Equal(t, 3, wrap.L[0].Day())
	tt.Equal(t, 4, wrap.M["x"].Day())
}

func TestRecomposeComposerSameName(t *testing.T) {
	// Has the same name as a time.Time but the composer is not for that.
	type Time struct{ Hour int }
	r := alt.MustNewRecomposer("^", map[any]alt.RecomposeFunc{
		&Time{}: func(m map[string]any) (any, error) { return &Time{Hour: 7}, nil },
	})
	r.RegisterUnmarshalerComposer(recomposeToJSON)

	var times []*time.Time
	_ = r.MustRecompose([]any{"2026-01-03T00:00:00Z"}, &times)
	tt.Equal(t, 3, times[0].Day())

	var timeMap map[string]time.Time
	_ = r.MustRecompose(map[string]any{"x": "2026-01-04T00:00:00Z"}, &timeMap)
	tt.Equal(t, 4, timeMap["x"].Day())

	var hours []*Time
	_ = r.MustRecompose([]any{map[string]any{}}, &hours)
	tt.Equal(t, 7, hours[0].Hour)
}

func TestRecomposeNumber(t *testing.T) {
	src := json.Number("0.1234567890123456789")

	r, err := alt.NewRecomposer("type", nil)
	tt.Nil(t, err, "NewRecomposer")
	r.NumConvMethod = ojg.NumConvFloat64

	var v any
	v, err = r.Recompose(src)
	tt.Nil(t, err, "Recompose")
	tt.Equal(t, 0.123456789012345678, v)

	tt.Panic(t, func() { _ = r.MustRecompose(json.Number("1.2.3")) })

	r.NumConvMethod = ojg.NumConvString
	v, err = r.Recompose(src)
	tt.Nil(t, err, "Recompose")
	tt.Equal(t, "0.1234567890123456789", v)
}

func TestRecomposeReflectNumber(t *testing.T) {
	src := map[string]any{
		"asString": json.Number("0.1234567890123456789"),
		"asFloat":  json.Number("0.1234567890123456789"),
		"asInt":    json.Number("1234567890123456789"),
		"asNumber": json.Number("0.1234567890123456789"),
	}
	r, err := alt.NewRecomposer("type", nil)
	tt.Nil(t, err, "NewRecomposer")

	var pan PickANumber

	_, err = r.Recompose(src, &pan)
	tt.Nil(t, err, "Recompose")

	tt.Equal(t, `{
  asFloat: 0.12345678901234568
  asInt: 1234567890123456789
  asNumber: "0.1234567890123456789"
  asString: "0.1234567890123456789"
}`, pretty.SEN(&pan))

	src["asFloat"] = json.Number("1.2.3")
	tt.Panic(t, func() { _ = r.MustRecompose(src, &pan) })

	src["asFloat"] = json.Number("123.4")
	src["asInt"] = json.Number("123.4")
	tt.Panic(t, func() { _ = r.MustRecompose(src, &pan) })
}

func TestRecomposeNumericValueIntoJSONNumber(t *testing.T) {
	r, err := alt.NewRecomposer("type", nil)
	tt.Nil(t, err, "NewRecomposer")
	r.JSONNumbers = true

	for _, tc := range []struct {
		input any
		want  json.Number
	}{
		{int64(math.MaxInt64), "9223372036854775807"},
		{int64(-7), "-7"},
		{float64(12.5), "12.5"},
	} {
		var result PickANumber
		_, err := r.Recompose(map[string]any{"asNumber": tc.input}, &result)
		tt.Nil(t, err, tc.input)
		tt.Equal(t, tc.want, result.AsNumber, tc.input)
	}
}

type Triple [3]int

func TestRecomposeReflectArray(t *testing.T) {
	r, err := alt.NewRecomposer("type", nil)
	tt.Nil(t, err, "NewRecomposer")

	var tri Triple

	_ = r.MustRecompose([]any{1, 2, 3}, &tri)
	tt.Equal(t, `[1 2 3]`, pretty.SEN(tri))

	tri = Triple{0, 0, 0}
	_ = r.MustRecompose([]any{1, 2, 3, 4}, &tri)
	tt.Equal(t, `[1 2 3]`, pretty.SEN(tri))

	tt.Panic(t, func() { _ = r.MustRecompose(map[string]any{"a": 1}, &tri) })
}

func TestRecomposeAnonymousEmbeddedStructs(t *testing.T) {
	type AnonBed struct {
		F1 int
		F2 struct {
			F21 int
			F22 struct {
				F221 int
				F222 int
			}
			F23 int
		}
		F3 int
	}
	r := alt.MustNewRecomposer("^", nil)
	src := map[string]any{
		"f1": 1,
		"f2": map[string]any{
			"f21": 21,
			"f22": map[string]any{
				"f221": 221,
				"f222": 222,
			},
			"f23": 23,
		},
		"f3": 3,
	}
	var ab AnonBed
	_ = r.MustRecompose(src, &ab)
	tt.Equal(t, `{
  f1: 1
  f2: {f21: 21 f22: {f221: 221 f222: 222} f23: 23}
  f3: 3
}`, pretty.SEN(ab))
}

type RecompCount int

type recompEmbNonStruct struct {
	RecompCount
	Y int
}

type RecompIn struct {
	A int
}

type recompEmbPtr struct {
	*RecompIn
	Y int
}

func TestRecomposeEmbedNonStruct(t *testing.T) {
	var out recompEmbNonStruct
	_, err := alt.Recompose(map[string]any{"RecompCount": 4, "Y": 5}, &out)
	tt.Nil(t, err)
	tt.Equal(t, recompEmbNonStruct{RecompCount: 4, Y: 5}, out)

	var out2 recompEmbNonStruct
	tt.Nil(t, oj.Unmarshal([]byte(`{"RecompCount":4,"Y":5}`), &out2))
	tt.Equal(t, recompEmbNonStruct{RecompCount: 4, Y: 5}, out2)
}

func TestRecomposeEmbedPtr(t *testing.T) {
	// A nil embedded pointer is set to a new struct when one of its fields
	// is in the data, like encoding/json.
	var out recompEmbPtr
	tt.Nil(t, oj.Unmarshal([]byte(`{"A":4,"Y":5}`), &out))
	tt.NotNil(t, out.RecompIn)
	tt.Equal(t, 4, out.A)
	tt.Equal(t, 5, out.Y)

	// It stays nil when none of its fields are.
	var out2 recompEmbPtr
	tt.Nil(t, oj.Unmarshal([]byte(`{"Y":5}`), &out2))
	tt.Nil(t, out2.RecompIn)
	tt.Equal(t, 5, out2.Y)

	// An existing struct is filled in, not replaced.
	in := &RecompIn{A: 1}
	out3 := recompEmbPtr{RecompIn: in}
	tt.Nil(t, oj.Unmarshal([]byte(`{"A":7}`), &out3))
	tt.Equal(t, true, in == out3.RecompIn)
	tt.Equal(t, 7, in.A)
}

type RecompShadowIn struct {
	A int
	B int
}

type RecompShadowOther struct {
	A int
	C int
}

type RecompShadowTag struct {
	X int `json:"A"`
}

type RecompShadowOuter struct {
	RecompShadowIn
	A int
}

type recompShadowDeep struct {
	RecompShadowOuter
}

type recompShadowSameDepth struct {
	RecompShadowIn
	RecompShadowOther
}

type recompShadowTagWins struct {
	RecompShadowIn
	RecompShadowTag
}

type RecompShadowTag2 struct {
	Y int `json:"A"`
}

type recompShadowOuterFirst struct {
	A int
	RecompShadowIn
}

type recompShadowTwoTags struct {
	RecompShadowTag
	*RecompShadowTag2
}

type recompEmpty struct{}

func TestRecomposeEmbedShadow(t *testing.T) {
	// A key goes to the least nested field, the same as encoding/json.
	src := []byte(`{"A":5,"B":6,"C":7}`)
	for _, target := range []func() any{
		func() any { return &RecompShadowOuter{} },
		func() any { return &recompShadowDeep{} },
		func() any { return &recompShadowSameDepth{} },
		func() any { return &recompShadowTagWins{} },
		func() any { return &recompShadowOuterFirst{} },
		func() any { return &recompShadowTwoTags{} },
		func() any { return &recompEmpty{} },
	} {
		expect := target()
		tt.Nil(t, json.Unmarshal(src, expect))

		out := target()
		tt.Nil(t, oj.Unmarshal(src, out))
		tt.Equal(t, expect, out, "oj.Unmarshal %T", out)

		out = target()
		_, err := alt.Recompose(oj.MustParse(src), out)
		tt.Nil(t, err)
		tt.Equal(t, expect, out, "alt.Recompose %T", out)
	}
	var out RecompShadowOuter
	tt.Nil(t, oj.Unmarshal(src, &out))
	tt.Equal(t, 5, out.A)
	tt.Equal(t, 0, out.RecompShadowIn.A)
}

type recompPromoIn struct {
	A int
	B string
}

type recompPromoOuter struct {
	recompPromoIn
	X int
}

type recompPromoPtr struct {
	*recompPromoIn
	X int
}

type RecompPromoUnicode struct {
	Ä      int    //nolint:asciicheck // a non-ASCII field name is what is tested
	Énorme string //nolint:asciicheck
	X      int
}

func TestRecomposeUnexportedEmbedAndUnicode(t *testing.T) {
	// Exported fields of an unexported embedded struct are set, the same as
	// encoding/json. A nil pointer to an unexported embedded struct can not
	// be set so its fields are skipped.
	src := map[string]any{"A": 1, "B": "b", "X": 2}

	var out recompPromoOuter
	alt.MustRecompose(src, &out)
	tt.Equal(t, recompPromoOuter{recompPromoIn{A: 1, B: "b"}, 2}, out)

	in := &recompPromoIn{}
	ptr := recompPromoPtr{recompPromoIn: in}
	alt.MustRecompose(src, &ptr)
	tt.Equal(t, true, in == ptr.recompPromoIn)
	tt.Equal(t, recompPromoIn{A: 1, B: "b"}, *in)
	tt.Equal(t, 2, ptr.X)

	var nilPtr recompPromoPtr
	alt.MustRecompose(src, &nilPtr)
	tt.Nil(t, nilPtr.recompPromoIn)
	tt.Equal(t, 2, nilPtr.X)

	var uni RecompPromoUnicode
	alt.MustRecompose(map[string]any{"Ä": 1, "Énorme": "e", "X": 2}, &uni)
	tt.Equal(t, RecompPromoUnicode{Ä: 1, Énorme: "e", X: 2}, uni)

	// Same as encoding/json.
	var jout recompPromoOuter
	tt.Nil(t, json.Unmarshal([]byte(`{"A":1,"B":"b","X":2}`), &jout))
	tt.Equal(t, out, jout)
}

type RecompTagEmbedIn struct {
	C int
}

type recompTagEmbedValue struct {
	RecompTagEmbedIn `json:"in"`
	X                int
}

type recompTagEmbedPtr struct {
	*RecompTagEmbedIn `json:"in"`
	X                 int
}

type recompTagEmbedSkip struct {
	RecompTagEmbedIn `json:"-"`
	X                int
}

func TestRecomposeTaggedEmbed(t *testing.T) {
	// An embedded struct with a name in its json tag is set from the value
	// with that name and one tagged "-" is left alone, the same as
	// encoding/json.
	src := map[string]any{"in": map[string]any{"C": 3}, "C": 4, "X": 2}

	var val recompTagEmbedValue
	alt.MustRecompose(src, &val)
	tt.Equal(t, recompTagEmbedValue{RecompTagEmbedIn{C: 3}, 2}, val)

	var ptr recompTagEmbedPtr
	alt.MustRecompose(src, &ptr)
	tt.NotNil(t, ptr.RecompTagEmbedIn)
	tt.Equal(t, 3, ptr.C)
	tt.Equal(t, 2, ptr.X)

	var skip recompTagEmbedSkip
	alt.MustRecompose(src, &skip)
	tt.Equal(t, recompTagEmbedSkip{X: 2}, skip)

	var uval recompTagEmbedValue
	tt.Nil(t, oj.Unmarshal([]byte(`{"in":{"C":3},"C":4,"X":2}`), &uval))
	tt.Equal(t, val, uval)

	// Same as encoding/json.
	var jval recompTagEmbedValue
	tt.Nil(t, json.Unmarshal([]byte(`{"in":{"C":3},"C":4,"X":2}`), &jval))
	tt.Equal(t, val, jval)
	var jskip recompTagEmbedSkip
	tt.Nil(t, json.Unmarshal([]byte(`{"in":{"C":3},"C":4,"X":2}`), &jskip))
	tt.Equal(t, skip, jskip)
}

func TestRecomposeNullElements(t *testing.T) {
	var ints []int
	_, err := alt.Recompose([]any{1, nil, 3}, &ints)
	tt.Nil(t, err, "Recompose []int")
	tt.Equal(t, "[1 0 3]", fmt.Sprintf("%v", ints))

	var strs []string
	_, err = alt.Recompose([]any{nil, "a"}, &strs)
	tt.Nil(t, err, "Recompose []string")
	tt.Equal(t, `["" "a"]`, fmt.Sprintf("%q", strs))

	var arr [3]float64
	_, err = alt.Recompose([]any{1.5, nil, 2.5}, &arr)
	tt.Nil(t, err, "Recompose [3]float64")
	tt.Equal(t, "[1.5 0 2.5]", fmt.Sprintf("%v", arr))

	var nested [][]bool
	_, err = alt.Recompose([]any{[]any{true, nil}}, &nested)
	tt.Nil(t, err, "Recompose [][]bool")
	tt.Equal(t, "[[true false]]", fmt.Sprintf("%v", nested))
}

func TestRecomposeNullInterface(t *testing.T) {
	type sample struct {
		M map[string]any
		L []any
	}
	m := map[string]any{"b": 2}
	for _, d := range []struct {
		src    any
		target any
		expect string
	}{
		{src: map[string]any{"a": nil, "b": 1}, target: &map[string]any{}, expect: "map[a:<nil> b:1]"},
		{src: map[string]any{"a": nil}, target: m, expect: "map[a:<nil> b:2]"},
		{src: []any{nil, 1}, target: &[]any{}, expect: "[<nil> 1]"},
		{src: []any{nil, 1}, target: &[2]any{true, true}, expect: "[<nil> 1]"},
		{src: []any{[]any{nil}}, target: &[][]any{}, expect: "[[<nil>]]"},
		{
			src:    map[string]any{"m": map[string]any{"a": nil}, "l": []any{nil}},
			target: &sample{},
			expect: "&{map[a:<nil>] [<nil>]}",
		},
	} {
		v, err := alt.Recompose(d.src, d.target)
		tt.Nil(t, err, d.expect)
		tt.Equal(t, d.expect, fmt.Sprintf("%v", v))
	}
	tt.Equal(t, 2, len(m))
}

func TestRecomposeOverflow(t *testing.T) {
	var i8 int8
	_, err := alt.Recompose(int64(1000), &i8)
	tt.NotNil(t, err, "Recompose int64(1000) into int8")
	_, err = alt.Recompose(int64(127), &i8)
	tt.Nil(t, err, "Recompose int64(127) into int8")
	tt.Equal(t, int8(127), i8)

	var u8 uint8
	_, err = alt.Recompose(int64(-1), &u8)
	tt.NotNil(t, err, "Recompose int64(-1) into uint8")

	// Exact integer values at the type limits must not be rejected.
	var i64 int64
	_, err = alt.Recompose(int64(9223372036854775807), &i64)
	tt.Nil(t, err, "Recompose int64 max")
	tt.Equal(t, int64(9223372036854775807), i64)

	var u64 uint64
	_, err = alt.Recompose(uint64(18446744073709551615), &u64)
	tt.Nil(t, err, "Recompose uint64 max")
	tt.Equal(t, uint64(18446744073709551615), u64)

	// Numbers too large for int64 arrive as json.Number.
	u64 = 0
	_, err = alt.Recompose(json.Number("18446744073709551615"), &u64)
	tt.Nil(t, err, "Recompose json.Number uint64 max")
	tt.Equal(t, uint64(18446744073709551615), u64)
	_, err = alt.Recompose(json.Number("18446744073709551615"), &i64)
	tt.NotNil(t, err, "Recompose json.Number uint64 max into int64")
}

func TestRecomposeOverflowBoundaries(t *testing.T) {
	// A float64 of exactly 1<<63 is how MaxInt64 arrives from
	// oj.Unmarshal; it must be accepted as MaxInt64.
	var i64 int64
	_, err := alt.Recompose(float64(1<<63), &i64)
	tt.Nil(t, err, "Recompose float64(1<<63) into int64")
	tt.Equal(t, int64(9223372036854775807), i64)

	// The largest float32, written as json.Marshal writes it, must
	// round-trip instead of overflowing.
	var f32 float32
	_, err = alt.Recompose(3.4028235e+38, &f32)
	tt.Nil(t, err, "Recompose MaxFloat32 literal into float32")
	tt.Equal(t, float32(math.MaxFloat32), f32)
	_, err = alt.Recompose(1e40, &f32)
	tt.NotNil(t, err, "Recompose 1e40 into float32")

	// A real Inf fits a float32, as it did before the overflow
	// check, so an infinite float32 field survives a
	// Decompose/Recompose round trip.
	_, err = alt.Recompose(math.Inf(1), &f32)
	tt.Nil(t, err, "Recompose +Inf into float32")
	tt.Equal(t, float32(math.Inf(1)), f32)
	_, err = alt.Recompose(math.Inf(-1), &f32)
	tt.Nil(t, err, "Recompose -Inf into float32")
	tt.Equal(t, float32(math.Inf(-1)), f32)

	// A float64 target accepts any float64 value.
	var f64 float64
	_, err = alt.Recompose(1.5, &f64)
	tt.Nil(t, err, "Recompose 1.5 into float64")
	tt.Equal(t, 1.5, f64)
}

func TestRecomposeOverflowCoverage(t *testing.T) {
	var u8 uint8
	_, err := alt.Recompose(uint64(256), &u8)
	tt.NotNil(t, err, "Recompose uint64(256) into uint8")
	_, err = alt.Recompose(uint64(255), &u8)
	tt.Nil(t, err, "Recompose uint64(255) into uint8")
	tt.Equal(t, uint8(255), u8)

	var i8 int8
	_, err = alt.Recompose(1000.0, &i8)
	tt.NotNil(t, err, "Recompose 1000.0 into int8")
	_, err = alt.Recompose(-1.0, &u8)
	tt.NotNil(t, err, "Recompose -1.0 into uint8")
	_, err = alt.Recompose(100.0, &u8)
	tt.Nil(t, err, "Recompose 100.0 into uint8")
	tt.Equal(t, uint8(100), u8)

	// Integer sources into float targets always fit.
	var f32 float32
	_, err = alt.Recompose(int64(-5), &f32)
	tt.Nil(t, err, "Recompose int64(-5) into float32")
	tt.Equal(t, float32(-5), f32)
	_, err = alt.Recompose(uint64(5), &f32)
	tt.Nil(t, err, "Recompose uint64(5) into float32")
	tt.Equal(t, float32(5), f32)
}

// hexBytes is a []byte with a text form of its own.
type hexBytes []byte

func (h *hexBytes) UnmarshalText(text []byte) (err error) {
	*h, err = hex.DecodeString(string(text))
	return
}

func TestRecomposeBytes(t *testing.T) {
	type Blob []byte
	type Bytey struct {
		Data  []byte
		Ptr   *[]byte
		Named Blob
		Hex   hexBytes
		List  [][]byte
		Map   map[string][]byte
		Array []byte
	}
	r := alt.MustNewRecomposer("", nil)
	r.BytesAs = ojg.BytesAsBase64
	var b Bytey
	_, err := r.Recompose(map[string]any{
		"data":  "aGk=",
		"ptr":   "aGk=",
		"named": "aGk=",
		"hex":   "6869",
		"list":  []any{"aGk=", "", nil},
		"map":   map[string]any{"a": "aGk="},
		"array": []any{104, 105},
	}, &b)
	tt.Nil(t, err)
	tt.Equal(t, "hi", string(b.Data))
	tt.Equal(t, "hi", string(*b.Ptr))
	tt.Equal(t, "hi", string(b.Named))
	tt.Equal(t, "hi", string(b.Hex))
	tt.Equal(t, 3, len(b.List))
	tt.Equal(t, "hi", string(b.List[0]))
	tt.Equal(t, true, b.List[1] != nil && len(b.List[1]) == 0)
	tt.Equal(t, true, b.List[2] == nil)
	tt.Equal(t, "hi", string(b.Map["a"]))
	tt.Equal(t, "hi", string(b.Array))

	var data []byte
	_, err = r.Recompose("aGk=", &data)
	tt.Nil(t, err)
	tt.Equal(t, "hi", string(data))

	_, err = r.Recompose("not base64", &data)
	tt.NotNil(t, err)

	var ints []int
	_, err = r.Recompose("aGk=", &ints)
	tt.NotNil(t, err)

	// Not base64 since the type has a text form of its own.
	var hp struct{ Hex *hexBytes }
	_, err = r.Recompose(map[string]any{"hex": "6869"}, &hp)
	tt.Nil(t, err)
	tt.Equal(t, "hi", string(*hp.Hex))
}

func TestRecomposeBytesAsString(t *testing.T) {
	type Bytey struct {
		Data []byte
		List [][]byte
	}
	// The first is valid base64, it must not be decoded.
	for _, text := range []string{"test", "hi", ""} {
		src := Bytey{Data: []byte(text), List: [][]byte{[]byte(text)}}
		var b Bytey
		_, err := alt.Recompose(alt.Decompose(&src), &b)
		tt.Nil(t, err)
		tt.Equal(t, text, string(b.Data))
		if len(b.List) == 1 {
			tt.Equal(t, text, string(b.List[0]))
		}
	}
	var data []byte
	_, err := alt.Recompose("test", &data)
	tt.Nil(t, err)
	tt.Equal(t, "test", string(data))
}

func TestRecomposeNullPointer(t *testing.T) {
	type sample struct{ X int }
	one := 1
	for _, d := range []struct {
		src    string
		target any
	}{
		{src: `[1,null]`, target: &[]*int{}},
		{src: `[null,{"x":1}]`, target: &[]*sample{}},
		{src: `[1,null]`, target: &[2]*int{}},
		{src: `[1,null]`, target: &[2]*int{&one, &one}},
		{src: `{"a":null,"b":2}`, target: &map[string]*int{}},
		{src: `{"a":null,"b":{"x":1}}`, target: &map[string]*sample{}},
		{src: `{"a":null}`, target: &map[string]*int{"a": &one}},
		{src: `{"1":null,"2":3}`, target: &map[int]*int{}},
		{src: `{"a":null,"b":{"x":1}}`, target: &map[RKey]*sample{}},
	} {
		tt.Nil(t, oj.Unmarshal([]byte(d.src), d.target), d.src)
		tt.Equal(t, d.src, oj.JSON(d.target, &oj.Options{Sort: true}), d.src)
	}
}

func TestRecomposeJSONNumbers(t *testing.T) {
	type Sum struct{ X any }
	r := alt.MustNewRecomposer("^", nil)
	tt.Nil(t, r.RegisterComposer(&Sum{}, func(m map[string]any) (any, error) {
		return &Sum{X: m["x"]}, nil
	}))
	src := map[string]any{"^": "Sum", "x": []any{int64(3), map[string]any{"y": int64(4)}, "z"}}
	for _, asFloat := range []bool{false, true} {
		r.JSONNumbers = asFloat
		var three, four any = int64(3), int64(4)
		if asFloat {
			three, four = 3.0, 4.0
		}
		expect := []any{three, map[string]any{"y": four}, "z"}
		tt.Equal(t, true, reflect.DeepEqual(expect, r.MustRecompose(src).(*Sum).X))
		tt.Equal(t, true, reflect.DeepEqual(expect, r.MustRecompose(src["x"])))

		var out struct {
			I int64
			A any
		}
		r.MustRecompose(map[string]any{"I": int64(9007199254740993), "A": int64(3)}, &out)
		tt.Equal(t, int64(9007199254740993), out.I)
		tt.Equal(t, true, reflect.DeepEqual(three, out.A))
	}
	// The source is not changed.
	tt.Equal(t, true, reflect.DeepEqual(int64(3), src["x"].([]any)[0]))
}

func TestRecomposeIntToString(t *testing.T) {
	var out struct{ S string }
	_, err := alt.Recompose(map[string]any{"S": int64(65)}, &out)
	tt.Nil(t, err)
	tt.Equal(t, "A", out.S)

	var list []string
	_, err = alt.Recompose([]any{int64(65)}, &list)
	tt.Nil(t, err)
	tt.Equal(t, "A", list[0])

	r := alt.DefaultRecomposer
	r.JSONNumbers = true
	_, err = r.Recompose([]any{int64(65)}, &list)
	tt.NotNil(t, err)
}

func TestRecomposeNamedBool(t *testing.T) {
	type Flag bool
	var out struct {
		A Flag
		B []Flag
		C map[string]Flag
		D *Flag
		E Flag `json:"e,string"`
	}
	_, err := alt.Recompose(map[string]any{
		"a": true,
		"b": []any{true},
		"c": map[string]any{"x": true},
		"d": true,
		"e": "true",
	}, &out)
	tt.Nil(t, err)
	tt.Equal(t, true, bool(out.A))
	tt.Equal(t, 1, len(out.B))
	tt.Equal(t, true, bool(out.B[0]))
	tt.Equal(t, true, bool(out.C["x"]))
	tt.NotNil(t, out.D)
	tt.Equal(t, true, bool(*out.D))
	tt.Equal(t, true, bool(out.E))

	// A value that is not a bool is still rejected.
	_, err = alt.Recompose(map[string]any{"a": 1}, &out)
	tt.NotNil(t, err)
}
