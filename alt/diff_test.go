// Copyright (c) 2021, Peter Ohler, All rights reserved.

package alt_test

import (
	"testing"
	"time"

	"github.com/ohler55/ojg/alt"
	"github.com/ohler55/ojg/gen"
	"github.com/ohler55/ojg/pretty"
	"github.com/ohler55/ojg/tt"
)

func TestDiffPrimitive(t *testing.T) {
	type prim struct {
		v0     any
		v1     any
		expect bool
	}
	for _, p := range []prim{
		{v0: nil, v1: nil, expect: true},
		{v0: nil, v1: true, expect: false},
		{v0: false, v1: true, expect: false},
		{v0: false, v1: false, expect: true},

		{v0: 3, v1: int64(3), expect: true},
		{v0: 3, v1: int32(3), expect: true},
		{v0: 3, v1: int16(3), expect: true},
		{v0: 3, v1: int8(3), expect: true},
		{v0: 3, v1: uint64(3), expect: true},
		{v0: 3, v1: uint32(3), expect: true},
		{v0: 3, v1: uint16(3), expect: true},
		{v0: 3, v1: uint8(3), expect: true},
		{v0: 3, v1: uint(3), expect: true},
		{v0: 3, v1: gen.Int(3), expect: true},
		{v0: 3, v1: gen.Float(3.0), expect: true},
		{v0: 3, v1: 3.0, expect: true},
		{v0: 3, v1: float32(3.0), expect: true},
		{v0: 3, v1: float32(3.1), expect: false},
		{v0: 3, v1: gen.Float(3.1), expect: false},
		{v0: 3, v1: 3.1, expect: false},
		{v0: 3, v1: 4, expect: false},
		{v0: 3, v1: true, expect: false},

		{v0: 3.0, v1: float32(3.0), expect: true},
		{v0: 3.0, v1: 3, expect: true},
		{v0: 3.0, v1: uint(3), expect: true},
		{v0: 3.0, v1: uint8(3), expect: true},
		{v0: 3.0, v1: uint16(3), expect: true},
		{v0: 3.0, v1: uint32(3), expect: true},
		{v0: 3.0, v1: uint64(3), expect: true},
		{v0: 3.0, v1: int64(3), expect: true},
		{v0: 3.0, v1: int32(3), expect: true},
		{v0: 3.0, v1: int16(3), expect: true},
		{v0: 3.0, v1: int8(3), expect: true},
		{v0: 3.0, v1: gen.Float(3.0), expect: true},
		{v0: 3.0, v1: gen.Int(3), expect: true},
		{v0: 3.0, v1: true, expect: false},

		{v0: "abc", v1: "abc", expect: true},
		{v0: "abc", v1: "abx", expect: false},
	} {
		diffs := alt.Diff(p.v0, p.v1)
		tt.Equal(t, p.expect, len(diffs) == 0, "Diff(", p.v0, p.v1, ")")
	}
}

func TestCompare(t *testing.T) {
	dif := alt.Compare([]any{1, 2}, []any{1, 2, 3})
	tt.Equal(t, 1, len(dif))
	tt.Equal(t, 2, dif[0])

	dif = alt.Compare([]any{1, 2}, []any{1, 2})
	tt.Equal(t, 0, len(dif))
}

func TestCompareTime(t *testing.T) {
	t0 := time.Date(2021, time.March, 3, 16, 34, 04, 0, time.UTC)
	t1 := time.Date(2021, time.March, 3, 16, 34, 04, 499, time.UTC)

	alt.TimeTolerance = time.Microsecond
	dif := alt.Compare(t0, t1)
	tt.Equal(t, 0, len(dif))

	alt.TimeTolerance = time.Nanosecond
	dif = alt.Compare(t0, t1)
	tt.Equal(t, 1, len(dif))
}

func TestDiffSlice(t *testing.T) {
	diffs := alt.Diff(
		[]any{1, 2, []any{3, 4}},
		[]any{1, 2, []any{4, 4}},
	)
	tt.Equal(t, 1, len(diffs))
	tt.Equal(t, alt.Path{2, 0}, diffs[0])

	diffs = alt.Diff([]any{1, 2}, 5)
	tt.Equal(t, 1, len(diffs))
	tt.Equal(t, alt.Path{nil}, diffs[0])

	diffs = alt.Diff(
		[]any{1, 2, []any{3, 4}},
		[]any{1, 2, []any{3, 4, 5}},
		alt.Path{2, 2},
	)
	tt.Equal(t, 0, len(diffs))

	dif := alt.Compare(
		[]any{1, 2, []any{3, 4}},
		[]any{1, 2, []any{3, 5}},
	)
	tt.Equal(t, alt.Path{2, 1}, dif)

	diffs = alt.Diff(
		[]any{1, 2, []any{3, 4, 5}},
		[]any{1, 2, []any{3, 4}},
	)
	tt.Equal(t, 1, len(diffs))
	tt.Equal(t, alt.Path{2, 2}, diffs[0])
}

func TestDiffSliceIgnores(t *testing.T) {
	diffs := alt.Diff(
		[]any{1, 2, []any{3, 4}},
		[]any{1, 2, []any{3, 4, 5}},
		alt.Path{2, 2},
	)
	tt.Equal(t, 0, len(diffs))

	diffs = alt.Diff(
		[]any{1, 2, []any{3, 4}},
		[]any{1, 2, []any{3, 5}},
		alt.Path{2, 1},
	)
	tt.Equal(t, 0, len(diffs))

	diffs = alt.Diff(
		[]any{1, 2, []any{3, 4}},
		[]any{1, 2, []any{3, 5}},
		alt.Path{2, nil},
	)
	tt.Equal(t, 0, len(diffs))
}

func TestDiffSliceLengthIgnores(t *testing.T) {
	diffs := alt.Diff([]any{1, 2}, []any{1}, alt.Path{1})
	tt.Equal(t, "[]", pretty.SEN(diffs))

	diffs = alt.Diff([]any{1}, []any{1, 2, 3}, alt.Path{1})
	tt.Equal(t, "[[2]]", pretty.SEN(diffs))
}

func TestDiffMap(t *testing.T) {
	diffs := alt.Diff(
		map[string]any{"x": 1, "y": 2, "z": map[string]any{"a": 3, "b": 4}},
		map[string]any{"x": 1, "y": 2, "z": map[string]any{"a": 4, "b": 4}},
	)
	tt.Equal(t, 1, len(diffs))
	tt.Equal(t, alt.Path{"z", "a"}, diffs[0])

	dif := alt.Compare(
		map[string]any{"x": 1, "y": 2, "z": map[string]any{"a": 3, "b": 4}},
		map[string]any{"x": 1, "y": 2, "z": true},
	)
	tt.Equal(t, alt.Path{"z"}, dif)
}

func TestDiffMapIgnores(t *testing.T) {
	diffs := alt.Diff(
		map[string]any{"x": 1, "y": 2, "z": map[string]any{"a": 3, "b": 4}},
		map[string]any{"x": 1, "y": 2, "z": map[string]any{"a": 4, "b": 4}},
		alt.Path{"z"},
	)
	tt.Equal(t, 0, len(diffs))

	diffs = alt.Diff(
		map[string]any{"x": 1, "y": 2, "z": map[string]any{"a": 3, "b": 4}},
		map[string]any{"x": 1, "y": 2, "z": map[string]any{"a": 4, "b": 4}},
		alt.Path{"z", nil},
	)
	tt.Equal(t, 0, len(diffs))
}

func TestDiffSimplifier(t *testing.T) {
	diffs := alt.Diff(
		&silly{val: 3},
		&silly{val: 3},
	)
	tt.Equal(t, 0, len(diffs))
}

func TestDiffTypes(t *testing.T) {
	diffs := alt.Diff(
		&silly{val: 3},
		&Dummy{Val: 3},
	)
	tt.Equal(t, 1, len(diffs))
}

func TestDiffReflect(t *testing.T) {
	diffs := alt.Diff(
		&Dummy{Val: 3},
		&Dummy{Val: 3},
	)
	tt.Equal(t, 0, len(diffs))
}

func TestDiffArrayIgnores(t *testing.T) {
	v1 := map[string]any{"x": []any{map[string]any{"a": 3}, map[string]any{"a": 3}}}
	v2 := map[string]any{"x": []any{map[string]any{"a": 3}, map[string]any{"a": 4}}}

	diffs := alt.Diff(v1, v2, alt.Path{"x", 1, "a"})
	tt.Equal(t, 0, len(diffs))

	diffs = alt.Diff(v1, v2, alt.Path{"x", 0, "a"})
	tt.Equal(t, 1, len(diffs))

	diffs = alt.Diff(v1, v2, alt.Path{"x", nil, "a"})
	tt.Equal(t, 0, len(diffs))
}

func TestDiffMapIgnores2(t *testing.T) {
	diffs := alt.Diff(
		map[string]any{"x": map[string]any{"a": 1, "b": 2}, "y": map[string]any{"a": 3, "b": 4}},
		map[string]any{"x": map[string]any{"a": 1, "b": 3}, "y": map[string]any{"a": 3, "b": 5}},
		alt.Path{"y", "b"},
	)
	tt.Equal(t, "[[x b]]", pretty.SEN(diffs))

	diffs = alt.Diff(
		map[string]any{"x": map[string]any{"a": 1, "b": 2}, "y": map[string]any{"a": 3, "b": 4}},
		map[string]any{"x": map[string]any{"a": 1, "b": 3}, "y": map[string]any{"a": 3, "b": 5}},
		alt.Path{nil, "b"},
	)
	tt.Equal(t, "[]", pretty.SEN(diffs))
}

func TestDiffArrayIgnores2(t *testing.T) {
	diffs := alt.Diff(
		[]any{map[string]any{"a": 1, "b": 2}, map[string]any{"a": 3, "b": 4}},
		[]any{map[string]any{"a": 1, "b": 3}, map[string]any{"a": 3, "b": 5}},
		alt.Path{1, "b"},
	)
	tt.Equal(t, "[[0 b]]", pretty.SEN(diffs))
}

func TestDiffArrayIgnores3(t *testing.T) {
	v1 := []any{
		map[string]any{"a": 1, "x": 1},
		map[string]any{"a": 2, "x": 2},
		map[string]any{"a": 3, "y": 3},
	}
	v2 := []any{
		map[string]any{"a": 1, "x": 9},
		map[string]any{"a": 2, "x": 2},
		map[string]any{"a": 3, "y": 9},
	}
	// The nil-headed ignore applies to every element while the int-headed
	// ignore applies only to element 2.
	diffs := alt.Diff(v1, v2, alt.Path{nil, "x"}, alt.Path{2, "y"})
	tt.Equal(t, 0, len(diffs))

	// Each int-headed ignore applies only to its own index.
	diffs = alt.Diff(
		[]any{map[string]any{"x": 1}, map[string]any{"y": 1}},
		[]any{map[string]any{"x": 9}, map[string]any{"y": 9}},
		alt.Path{0, "x"}, alt.Path{1, "y"},
	)
	tt.Equal(t, 0, len(diffs))
}

func TestPathString(t *testing.T) {
	tt.Equal(t, "a[3].b", alt.Path{"a", 3, "b"}.String())
}

func TestDiffMapNilVsMissing(t *testing.T) {
	diffs := alt.Diff(map[string]any{"a": nil}, map[string]any{})
	tt.Equal(t, 1, len(diffs))
	tt.Equal(t, alt.Path{"a"}, diffs[0])

	diffs = alt.Diff(map[string]any{}, map[string]any{"a": nil})
	tt.Equal(t, 1, len(diffs))
	tt.Equal(t, alt.Path{"a"}, diffs[0])

	diffs = alt.Diff(
		map[string]any{"x": map[string]any{"a": nil}},
		map[string]any{"x": map[string]any{}},
	)
	tt.Equal(t, 1, len(diffs))
	tt.Equal(t, alt.Path{"x", "a"}, diffs[0])

	diffs = alt.Diff(map[string]any{"a": nil}, map[string]any{}, alt.Path{"a"})
	tt.Equal(t, 0, len(diffs))

	dif := alt.Compare(map[string]any{"a": nil}, map[string]any{})
	tt.Equal(t, alt.Path{"a"}, dif)
}
