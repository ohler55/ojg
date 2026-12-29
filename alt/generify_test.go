// Copyright (c) 2020, Peter Ohler, All rights reserved.

package alt_test

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/ohler55/ojg/alt"
	"github.com/ohler55/ojg/gen"
	"github.com/ohler55/ojg/tt"
)

func TestGenerifyBase(t *testing.T) {
	tm := time.Date(2020, time.April, 12, 16, 34, 04, 123456789, time.UTC)
	a := []any{
		true,
		gen.False,
		int8(-8),
		int16(-16),
		int32(-32),
		int64(-64),
		uint(0),
		uint8(8),
		uint16(16),
		uint32(32),
		uint64(64),
		gen.Int(77),
		float32(3.5),
		3.7,
		gen.Float(3.7),
		"string",
		gen.String("string"),
		tm,
		gen.Time(tm),
	}
	v := alt.Generify(a)
	tt.Equal(t, gen.Array{
		gen.True,
		gen.False,
		gen.Int(-8),
		gen.Int(-16),
		gen.Int(-32),
		gen.Int(-64),
		gen.Int(0),
		gen.Int(8),
		gen.Int(16),
		gen.Int(32),
		gen.Int(64),
		gen.Int(77),
		gen.Float(3.5),
		gen.Float(3.7),
		gen.Float(3.7),
		gen.String("string"),
		gen.String("string"),
		gen.Time(tm),
		gen.Time(tm),
	}, v)
}

func TestGenerifyStruct(t *testing.T) {
	d := Dummy{Val: 3, Nest: &Dummy{Val: 2}}
	v := alt.Generify(&d, &alt.Options{OmitNil: true, CreateKey: "type"})
	tt.Equal(t, gen.Object{
		"type": gen.String("Dummy"),
		"val":  gen.Int(3),
		"nest": gen.Object{"type": gen.String("Dummy"), "val": gen.Int(2)},
	}, v)
	v = alt.Generify(&d, &alt.Options{CreateKey: "^", FullTypePath: true, OmitNil: true})
	tt.Equal(t, gen.Object{
		"^":   gen.String("github.com/ohler55/ojg/alt_test/Dummy"),
		"val": gen.Int(3),
		"nest": gen.Object{
			"^":   gen.String("github.com/ohler55/ojg/alt_test/Dummy"),
			"val": gen.Int(2),
		},
	}, v)
}

func TestGenerifyComplex(t *testing.T) {
	c := complex(1.2, 3.4)
	v := alt.Generify(c)
	tt.Equal(t, gen.Object{"type": gen.String("complex"), "real": gen.Float(1.2), "imag": gen.Float(3.4)}, v)
}

func TestGenerifyMap(t *testing.T) {
	m := map[int]int{1: 1, 2: 4, 3: 9}
	v := alt.Generify(m)
	tt.Equal(t, gen.Object{"1": gen.Int(1), "2": gen.Int(4), "3": gen.Int(9)}, v)

	m2 := map[string]int{"1": 1, "2": 4, "3": 9}
	v = alt.Generify(m2)
	tt.Equal(t, gen.Object{"1": gen.Int(1), "2": gen.Int(4), "3": gen.Int(9)}, v)
}

func TestGenerifyArray(t *testing.T) {
	a := []*Dummy{{Val: 1}, {Val: 2}, {Val: 3}}
	v := alt.Generify(a, &alt.Options{OmitNil: true, CreateKey: "type"})
	tt.Equal(t, gen.Array{
		gen.Object{"type": gen.String("Dummy"), "val": gen.Int(1)},
		gen.Object{"type": gen.String("Dummy"), "val": gen.Int(2)},
		gen.Object{"type": gen.String("Dummy"), "val": gen.Int(3)},
	}, v)
}

func TestGenerifyOdd(t *testing.T) {
	odd := []any{func() {}, nil}
	v := alt.Generify(odd)
	tt.Equal(t, gen.Array{nil, nil}, v)
}

func TestGenerifySimplifier(t *testing.T) {
	s := silly{val: 3}
	v := alt.Generify(&s)
	tt.Equal(t, gen.Object{"type": gen.String("silly"), "val": gen.Int(3)}, v)
}

func TestGenerifyGeneric(t *testing.T) {
	g := genny{val: 3}
	v := alt.Generify(&g)
	tt.Equal(t, gen.Object{"type": gen.String("genny"), "val": gen.Int(3)}, v)
}

func TestGenerifyNode(t *testing.T) {
	n := gen.Array{gen.Int(1)}
	v := alt.Generify(n)
	tt.Equal(t, gen.Array{gen.Int(1)}, v)
}

func TestGenerifyNamedAndPointer(t *testing.T) {
	type (
		Str   string
		Flag  bool
		Small int8
		Code  uint16
		Ratio float32
		Job   struct {
			State   Str
			Timeout time.Duration
			Retries *int
		}
	)
	str := "abc"
	num := 3
	for _, d := range []struct {
		value  any
		expect gen.Node
	}{
		{value: Str("abc"), expect: gen.String("abc")},
		{value: Flag(true), expect: gen.True},
		{value: Small(-8), expect: gen.Int(-8)},
		{value: Code(16), expect: gen.Int(16)},
		{value: Ratio(3.5), expect: gen.Float(3.5)},
		{value: time.Second, expect: gen.Int(1000000000)},
		{value: &str, expect: gen.String("abc")},
		{value: &num, expect: gen.Int(3)},
		{value: &Job{State: "ready", Timeout: time.Second, Retries: &num}, expect: gen.Object{
			"type":    gen.String("Job"),
			"state":   gen.String("ready"),
			"timeout": gen.Int(1000000000),
			"retries": gen.Int(3),
		}},
	} {
		t.Run(fmt.Sprintf("Generify %T", d.value), func(t *testing.T) {
			tt.Equal(t, d.expect, alt.Generify(d.value))
		})
		t.Run(fmt.Sprintf("GenAlter %T", d.value), func(t *testing.T) {
			tt.Equal(t, d.expect, alt.GenAlter(d.value))
		})
	}
}

func TestGenAlterBase(t *testing.T) {
	tm := time.Date(2020, time.April, 12, 16, 34, 04, 123456789, time.UTC)
	a := []any{
		true,
		gen.False,
		int8(-8),
		int16(-16),
		int32(-32),
		int64(-64),
		uint(0),
		uint8(8),
		uint16(16),
		uint32(32),
		uint64(64),
		gen.Int(77),
		float32(3.5),
		3.7,
		gen.Float(3.7),
		"string",
		gen.String("string"),
		tm,
		gen.Time(tm),
	}
	v := alt.GenAlter(a)
	tt.Equal(t, gen.Array{
		gen.True,
		gen.False,
		gen.Int(-8),
		gen.Int(-16),
		gen.Int(-32),
		gen.Int(-64),
		gen.Int(0),
		gen.Int(8),
		gen.Int(16),
		gen.Int(32),
		gen.Int(64),
		gen.Int(77),
		gen.Float(3.5),
		gen.Float(3.7),
		gen.Float(3.7),
		gen.String("string"),
		gen.String("string"),
		gen.Time(tm),
		gen.Time(tm),
	}, v)
}

func TestGenAlterStruct(t *testing.T) {
	d := Dummy{Val: 3, Nest: &Dummy{Val: 2}}
	v := alt.GenAlter(&d, &alt.Options{OmitNil: true, CreateKey: "type"})
	tt.Equal(t, gen.Object{
		"type": gen.String("Dummy"),
		"val":  gen.Int(3),
		"nest": gen.Object{"type": gen.String("Dummy"), "val": gen.Int(2)}}, v)

	v = alt.GenAlter(&d, &alt.Options{CreateKey: "^", FullTypePath: true, OmitNil: true})
	tt.Equal(t, gen.Object{
		"^":   gen.String("github.com/ohler55/ojg/alt_test/Dummy"),
		"val": gen.Int(3),
		"nest": gen.Object{
			"^":   gen.String("github.com/ohler55/ojg/alt_test/Dummy"),
			"val": gen.Int(2),
		},
	}, v)
}

func TestGenAlterComplex(t *testing.T) {
	c := complex(1.2, 3.4)
	v := alt.GenAlter(c)
	tt.Equal(t, gen.Object{"type": gen.String("complex"), "real": gen.Float(1.2), "imag": gen.Float(3.4)}, v)
}

func TestGenAlterMap(t *testing.T) {
	m := map[int]int{1: 1, 2: 4, 3: 9}
	v := alt.GenAlter(m)
	tt.Equal(t, gen.Object{"1": gen.Int(1), "2": gen.Int(4), "3": gen.Int(9)}, v)

	m2 := map[string]int{"1": 1, "2": 4, "3": 9}
	v = alt.GenAlter(m2)
	tt.Equal(t, gen.Object{"1": gen.Int(1), "2": gen.Int(4), "3": gen.Int(9)}, v)

	m3 := map[string]any{"1": 1, "2": nil, "3": true}
	v = alt.GenAlter(m3, &alt.Options{OmitNil: true})
	tt.Equal(t, gen.Object{"1": gen.Int(1), "3": gen.True}, v)

}

func TestGenAlterArray(t *testing.T) {
	a := []*Dummy{{Val: 1}, {Val: 2}, {Val: 3}}
	v := alt.GenAlter(a)
	tt.Equal(t, gen.Array{
		gen.Object{"type": gen.String("Dummy"), "val": gen.Int(1)},
		gen.Object{"type": gen.String("Dummy"), "val": gen.Int(2)},
		gen.Object{"type": gen.String("Dummy"), "val": gen.Int(3)},
	}, v)
}

func TestGenAlterArrayOptions(t *testing.T) {
	for _, d := range []struct {
		name   string
		value  any
		opt    alt.Options
		expect gen.Node
	}{
		{
			name:   "create key",
			value:  []any{&Dummy{Val: 1}},
			opt:    alt.Options{OmitNil: true, CreateKey: "^"},
			expect: gen.Array{gen.Object{"^": gen.String("Dummy"), "val": gen.Int(1)}},
		},
		{
			name:   "no create key",
			value:  map[string]any{"list": []any{&Dummy{Val: 1}}},
			opt:    alt.Options{OmitNil: true},
			expect: gen.Object{"list": gen.Array{gen.Object{"val": gen.Int(1)}}},
		},
		{
			name:   "keep nil",
			value:  []any{[]any{map[string]any{"a": nil}}},
			opt:    alt.Options{},
			expect: gen.Array{gen.Array{gen.Object{"a": nil}}},
		},
	} {
		t.Run(d.name, func(t *testing.T) {
			// Generify leaves the value as it is so it has to go first.
			tt.Equal(t, d.expect, alt.Generify(d.value, &d.opt))
			tt.Equal(t, d.expect, alt.GenAlter(d.value, &d.opt))
		})
	}
}

func TestGenAlterOdd(t *testing.T) {
	odd := []any{func() {}, nil}
	v := alt.GenAlter(odd)
	tt.Equal(t, gen.Array{nil, nil}, v)
}

func TestGenAlterSimplifier(t *testing.T) {
	s := silly{val: 3}
	v := alt.GenAlter(&s)
	tt.Equal(t, gen.Object{"type": gen.String("silly"), "val": gen.Int(3)}, v)
}

func TestGenAlterGeneric(t *testing.T) {
	g := genny{val: 3}
	v := alt.GenAlter(&g)
	tt.Equal(t, gen.Object{"type": gen.String("genny"), "val": gen.Int(3)}, v)
}

func TestGenAlterNode(t *testing.T) {
	n := gen.Array{gen.Int(1)}
	v := alt.GenAlter(n)
	tt.Equal(t, gen.Array{gen.Int(1)}, v)
}

func TestGenerifyJSONNumber(t *testing.T) {
	type numbers struct {
		Num json.Number
		Ptr *json.Number
	}
	big := json.Number("123456789012345678901234567890")
	for _, f := range []func(v any, options ...*alt.Options) gen.Node{alt.Generify, alt.GenAlter} {
		for src, expect := range map[json.Number]string{
			"12":    "gen.Int 12",
			"-1.5":  "gen.Float -1.5",
			"1e400": "gen.Big 1e400",
			"":      "gen.Int 0",
			big:     "gen.Big 123456789012345678901234567890",
			// Not numbers.
			"1.2.3": `gen.String "1.2.3"`,
			"[1]":   `gen.String "[1]"`,
		} {
			n := f(src)
			tt.Equal(t, expect, fmt.Sprintf("%T %s", n, n), string(src))
		}
		tt.Equal(t, `[123456789012345678901234567890]`, f([]any{big}).String())

		n := f(&numbers{Num: "12", Ptr: &big}, &alt.Options{})
		tt.Equal(t, "gen.Int 12", fmt.Sprintf("%T %s", n.(gen.Object)["num"], n.(gen.Object)["num"]))
		tt.Equal(t, "gen.Big 123456789012345678901234567890", fmt.Sprintf("%T %s", n.(gen.Object)["ptr"], n.(gen.Object)["ptr"]))
	}
}
