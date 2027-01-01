// Copyright (c) 2020, Peter Ohler, All rights reserved.

package jp_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/ohler55/ojg"
	"github.com/ohler55/ojg/gen"
	"github.com/ohler55/ojg/jp"
	"github.com/ohler55/ojg/oj"
	"github.com/ohler55/ojg/pretty"
	"github.com/ohler55/ojg/sen"
	"github.com/ohler55/ojg/tt"
)

type edata struct {
	src     string
	value   any
	noMatch bool
}

func scriptBenchData(size int64) any {
	list := []any{}
	for i := int64(0); i < size; i++ {
		list = append(list, map[string]any{string([]byte{'a' + byte(i%26)}): i, "x": i})
	}
	return list
}

func TestScriptBasicEval(t *testing.T) {
	data := []any{
		map[string]any{
			"a": 1,
			"b": 2,
			"c": 3,
		},
		map[string]any{
			"a": int64(52),
			"b": 4,
			"c": 6,
		},
	}
	e := jp.Or(
		jp.Lt(jp.Get(jp.A().C("a")), jp.ConstInt(52)),
		jp.Eq(jp.Get(jp.A().C("x")), jp.ConstString("cool")),
	)
	tt.Equal(t, "(@.a < 52 || @.x == 'cool')", e.String())
	s := e.Script()
	tt.Equal(t, "(@.a < 52 || @.x == 'cool')", s.String())
	f := e.Filter()
	tt.Equal(t, "[?(@.a < 52 || @.x == 'cool')]", f.String())

	stack := s.Eval([]any{}, data)
	tt.Equal(t, `[{"a":1,"b":2,"c":3}]`, oj.JSON(stack, &oj.Options{Sort: true}))
}

func TestScriptRegexpReuse(t *testing.T) {
	s := jp.MustNewScript("(match(@, 'a.'))")
	tt.Equal(t, []any{"ab", "ab"}, s.Eval([]any{}, []any{"ab", "a\r", "ab"}))

	s = jp.MustNewScript("(search(@, 'ab') && !match(@, 'ab'))")
	tt.Equal(t, []any{"abc"}, s.Eval([]any{}, []any{"ab", "abc"}))

	// The same pattern for consecutive members reuses the compiled regexp.
	s = jp.MustNewScript("(match(@, 'a.'))")
	tt.Equal(t, []any{"ab", "ab"}, s.Eval([]any{}, []any{"ab", "xy", "ab"}))

	// A pattern from the data that does not compile matches nothing.
	s = jp.MustNewScript("(search(@.x, @.y))")
	tt.Equal(t, []any{}, s.Eval([]any{}, []any{map[string]any{"x": "a(", "y": "a("}}))
	s = jp.MustNewScript("(@.x =~ @.y)")
	tt.Equal(t, []any{}, s.Eval([]any{}, []any{map[string]any{"x": "a(", "y": "a("}}))
}

func BenchmarkScriptRegexp(b *testing.B) {
	data := make([]any, 1000)
	for i := range data {
		data[i] = "abc123"
	}
	s := jp.MustNewScript("(match(@, '[a-z]+[0-9]+'))")
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.Eval([]any{}, data)
	}
}

func TestScriptParse(t *testing.T) {
	for i, d := range []xdata{
		{src: "($.x == 'abc')", expect: "($.x == 'abc')"},
		{src: " ($.x == 'abc') ", expect: "($.x == 'abc')"},
		{src: "(@.x == 'abc')", expect: "(@.x == 'abc')"},
		{src: "(@.x == 'a/bc')", expect: "(@.x == 'a/bc')"},
		{src: "(@.x<5)", expect: "(@.x < 5)"},
		{src: "(@.x<123)", expect: "(@.x < 123)"},
		{src: "(@.x == 3)", expect: "(@.x == 3)"},
		{src: "(@['x'] == 3)", expect: "(@.x == 3)"},
		{src: "(@['@x'] == 3)", expect: "(@['@x'] == 3)"},
		{src: "(@.*.xyz==true)", expect: "(@.*.xyz == true)"},
		{src: "(@.x.* == 3)", expect: "(@.x.* == 3)"},
		{src: "(@.. == 3)", expect: "(@.. == 3)"},
		{src: "(@[3] == 3)", expect: "(@[3] == 3)"},
		{src: "(@[3,4] == 3)", expect: "(@[3,4] == 3)"},
		{src: "(@[3,'four'] == 3)", expect: "(@[3,'four'] == 3)"},
		{src: "(@[1:5] == 3)", expect: "(@[1:5] == 3)"},
		{src: "(@ == 3)", expect: "(@ == 3)"},
		{src: "($ == 3.4e-3)", expect: "($ == 0.0034)"},
		{src: "($ == 3e-3)", expect: "($ == 0.003)"},
		{src: "(3 == @.x)", expect: "(3 == @.x)"},
		{src: "(@ == $)", expect: "(@ == $)"},
		{src: "(@.x[?(@.a == true)].b == false)", expect: "(@.x[?(@.a == true)].b == false)"},
		{src: "(@.x[?(@.a == 5)] == 11)", expect: "(@.x[?(@.a == 5)] == 11)"},
		{src: "((@.x == 3) || (@.y > 5))", expect: "(@.x == 3 || @.y > 5)"},
		{src: "@.x == 3 || @.y > 5", expect: "(@.x == 3 || @.y > 5)"},
		{src: "((@.x == 3) || (@.y > 5 && @.z))", expect: "(@.x == 3 || @.y > 5 && @.z)"},
		{src: "(@.x == 3 || @.y > 5) && @.z", expect: "((@.x == 3 || @.y > 5) && @.z)"},
		{src: "(@.x < 3 && @.x > 1 || @.z == 3)", expect: "(@.x < 3 && @.x > 1 || @.z == 3)"},
		{src: "@.x < 3 && @.x > 1 || @.z == 3", expect: "(@.x < 3 && @.x > 1 || @.z == 3)"},
		{src: "@.x + 3 > @.y - 3", expect: "(@.x + 3 > @.y - 3)"},
		{src: "@.x + 3 * 2 - 1 > 3", expect: "(@.x + 3 * 2 - 1 > 3)"},
		{src: "(!(3 == @.x))", expect: "(!(3 == @.x))"},
		{src: "!(3 == @.x)", expect: "(!(3 == @.x))"},
		{src: " !(3 == @.x) ", expect: "(!(3 == @.x))"},
		{src: "!@.x && @.y", expect: "(!@.x && @.y)"},
		{src: "(@.x in [1,2,3])", expect: "(@.x in [1,2,3])"},
		{src: "(@.x in ['a' , 'b', 'c'])", expect: "(@.x in ['a','b','c'])"},
		{src: "(@ empty true)", expect: "(@ empty true)"},
		{src: "(@ has true)", expect: "(@ has true)"},
		{src: "(@ exists true)", expect: "(@ exists true)"},
		{src: "(@)", expect: "(@ exists true)"},
		{src: "(@.x)", expect: "(@.x exists true)"},
		{src: "@", expect: "(@ exists true)"},
		{src: "(@ =~ /abc/)", expect: "(@ ~= /abc/)"},
		{src: "(@ ~= /a\\/c/)", expect: "(@ ~= /a\\/c/)"},
		{src: "@ =~ /abc/", expect: "(@ ~= /abc/)"},
		{src: " @.quux ~= /(?i)abc/ ", expect: "(@.quux ~= /(?i)abc/)"},
		{
			src:    " @.text ~= /(?i)expected/ && !(@.text ~= /(?i)notexpected/)",
			expect: "(@.text ~= /(?i)expected/ && !(@.text ~= /(?i)notexpected/))",
		},

		{src: "(length(@.xyz))", expect: "(length(@.xyz))"},
		{src: "(3 == length(@.xyz))", expect: "(3 == length(@.xyz))"},
		{src: "(length(@.xyz) == 3)", expect: "(length(@.xyz) == 3)"},
		{src: "(length(@.xyz) == Nothing)", expect: "(length(@.xyz) == Nothing)"},
		{src: "(length(@.xyz == 3)", err: "not terminated at 20 in (length(@.xyz == 3)"},
		{src: "(leng(@.xyz) == 3)", err: "'leng' is not a value or function at 2 in (leng(@.xyz) == 3)"},
		{src: "length(@.xyz == 3", err: "not terminated at 18 in length(@.xyz == 3"},

		{src: "(count(@.xyz))", expect: "(count(@.xyz))"},
		{src: "(3 == count(@.xyz))", expect: "(3 == count(@.xyz))"},
		{src: "(count(@.xyz) == 3)", expect: "(count(@.xyz) == 3)"},
		{src: "(count(7) == 3)", err: "expected a query argument to count at 9 in (count(7) == 3)"},
		{src: "(count(@.xyz == 3)", err: "expected a query argument to count at 18 in (count(@.xyz == 3)"},
		{src: "(value(@.xyz) == 3)", expect: "(value(@.xyz) == 3)"},
		{src: "(length(value(@.*)) > 1)", expect: "(length(value(@.*)) > 1)"},
		{src: "(value(7) == 3)", err: "expected a query argument to value at 9 in (value(7) == 3)"},
		{src: "(coun(@.xyz) == 3)", err: "'coun' is not a value or function at 2 in (coun(@.xyz) == 3)"},

		{src: "(match(@.x, 'xy.'))", expect: "(match(@.x, 'xy.'))"},
		{src: "(match(@.x, 'xy.') == false)", expect: "(match(@.x, 'xy.') == false)"},
		{src: "(false == match(@.x, 'xy.'))", expect: "(false == match(@.x, 'xy.'))"},
		{src: "(matc(@.x, 'xy.'))", err: "'matc' is not a value or function at 2 in (matc(@.x, 'xy.'))"},

		{src: "(search(@.x, 'xy.'))", expect: "(search(@.x, 'xy.'))"},
		{src: "(search(@.x, 'xy.') == false)", expect: "(search(@.x, 'xy.') == false)"},
		{src: "(false == search(@.x, 'xy.'))", expect: "(false == search(@.x, 'xy.'))"},
		{src: "(sear(@.x, 'xy.'))", err: "'sear' is not a value or function at 2 in (sear(@.x, 'xy.'))"},

		{src: "@.x == 4", expect: "(@.x == 4)"},
		{src: "(@.x ++ 4)", err: "'++' is not a valid operation at 8 in (@.x ++ 4)"},
		{src: "(@[1:5} == 3)", err: "invalid slice syntax at 8 in (@[1:5} == 3)"},
		{src: "(@ =~ /a[c/)", err: "error parsing regexp: missing closing ]: `[c` at 12 in (@ =~ /a[c/)"},
		{src: "@.x in [1,2,3", err: "expected a comma or an array close at 14 in @.x in [1,2,3"},

		{src: "((($.x == 'abc')))", expect: "($.x == 'abc')"},
	} {
		if testing.Verbose() {
			fmt.Printf("... %s\n", d.src)
		}
		s, err := jp.NewScript(d.src)
		if 0 < len(d.err) {
			tt.NotNil(t, err, d.src)
			tt.Equal(t, d.err, err.Error(), i, ": ", d.src)
		} else {
			tt.Nil(t, err, d.src)
			tt.Equal(t, d.expect, s.String(), i, ": ", d.src)
		}
	}
}

func TestScriptMatch(t *testing.T) {
	s, err := jp.NewScript("(@.x == 3)")
	tt.Nil(t, err)
	tt.Equal(t, true, s.Match(map[string]any{"x": 3}))
	tt.Equal(t, true, s.Match(gen.Object{"x": gen.Int(3)}))
}

func TestScriptNormalizeEval(t *testing.T) {
	s, err := jp.NewScript("(@ == 3)")
	tt.Nil(t, err)
	for _, v := range []any{
		int8(3),
		int16(3),
		int32(3),
		int64(3),
		uint(3),
		uint8(3),
		uint16(3),
		uint32(3),
		uint64(3),
		float32(3.0),
		3.0,
		gen.Int(3),
		gen.Float(3.0),
	} {
		result, _ := s.Eval([]any{}, []any{v}).([]any)
		tt.Equal(t, 1, len(result), fmt.Sprintf("%T %v", v, v))
	}

	s, err = jp.NewScript("(@ == 'x')")
	tt.Nil(t, err)
	result, _ := s.Eval([]any{}, []any{"x"}).([]any)
	tt.Equal(t, 1, len(result), "string normalize")
	result, _ = s.Eval([]any{}, gen.Array{gen.String("x")}).([]any)
	tt.Equal(t, 1, len(result), "gen.String normalize")

	s, err = jp.NewScript("(@ == true)")
	tt.Nil(t, err)
	result, _ = s.Eval([]any{}, gen.Array{gen.True}).([]any)
	tt.Equal(t, 1, len(result), "bool normalize")

	type (
		customBool    bool
		customInt     int
		customInt8    int8
		customInt16   int16
		customInt32   int32
		customInt64   int64
		customUint    uint
		customUint8   uint8
		customUint16  uint16
		customUint32  uint32
		customUint64  uint64
		customFloat32 float32
		customFloat64 float64
		customString  string
	)

	for _, tc := range []struct {
		v         any
		scriptStr string
	}{
		{customBool(true), "(@ == true)"},
		{customInt(3), "(@ == 3)"},
		{customInt8(3), "(@ == 3)"},
		{customInt16(3), "(@ == 3)"},
		{customInt32(3), "(@ == 3)"},
		{customInt64(3), "(@ == 3)"},
		{customUint(3), "(@ == 3)"},
		{customUint8(3), "(@ == 3)"},
		{customUint16(3), "(@ == 3)"},
		{customUint32(3), "(@ == 3)"},
		{customUint64(3), "(@ == 3)"},
		{customFloat32(3.0), "(@ == 3.0)"},
		{customFloat64(3.0), "(@ == 3.0)"},
		{customString("x"), "(@ == 'x')"},
	} {
		s, err = jp.NewScript(tc.scriptStr)
		tt.Nil(t, err)
		result, _ = s.Eval([]any{}, []any{tc.v}).([]any)
		tt.Equal(t, 1, len(result), fmt.Sprintf("custom type %T normalize", tc.v))
	}
}

func TestScriptFloat32(t *testing.T) {
	type reading float32
	data := []any{
		map[string]any{"id": 1, "value": float32(0.1)},
		map[string]any{"id": 2, "value": reading(0.1)},
		map[string]any{"id": 3, "value": float64(float32(0.1))},
	}
	tt.Equal(t, []any{1, 2}, jp.MustParseString("$[?(@.value == 0.1)].id").Get(data))
	tt.Equal(t, []any{3}, jp.MustParseString("$[?(@.value > 0.1)].id").Get(data))
}

func TestScriptBigNumberEval(t *testing.T) {
	s, err := jp.NewScript("(@ > 5)")
	tt.Nil(t, err)
	result, _ := s.Eval([]any{}, []any{
		json.Number("7"),
		json.Number("12345678901234567890"),
		gen.Big("6.000000000000000000001"),
	}).([]any)
	tt.Equal(t, 3, len(result))

	s, err = jp.NewScript("(@ == '7')")
	tt.Nil(t, err)
	result, _ = s.Eval([]any{}, []any{json.Number("7")}).([]any)
	tt.Equal(t, 0, len(result))

	// Text that is neither an int64 nor a float64 stays a string.
	s, err = jp.NewScript("(@ == '1e999')")
	tt.Nil(t, err)
	result, _ = s.Eval([]any{}, []any{json.Number("1e999")}).([]any)
	tt.Equal(t, 1, len(result))
}

func TestScriptNonListEval(t *testing.T) {
	s, err := jp.NewScript("(@ == 3)")
	tt.Nil(t, err)
	result, _ := s.Eval([]any{}, "bad").([]any)
	tt.Equal(t, 0, len(result))
}

func TestScriptEval(t *testing.T) {
	for i, d := range []edata{
		{src: "(@ == 3)", value: int64(3)},
		{src: "(@ == 3)", value: 3.0},
		{src: "(@ == 3.0)", value: "abc", noMatch: true},
		{src: "(3.0 == @)", value: "abc", noMatch: true},
		{src: "(@ == 3.0)", value: int64(3)},
		{src: "(@ == 'abc')", value: "abc"},

		{src: "(@ != 3)", value: int64(3), noMatch: true},
		{src: "(@ != 3)", value: int64(4)},
		{src: "(@ != 3)", value: 3.1},
		{src: "(@ != 3.0)", value: int64(4)},
		{src: "(@ != 'abc')", value: "xyz"},

		{src: "(@ < 3)", value: int64(3), noMatch: true},
		{src: "(@ < 3)", value: int64(2)},
		{src: "(@ < 3)", value: 2.1},
		{src: "(@ < 3.0)", value: int64(2)},
		{src: "(@ < 3.0)", value: 2.9},
		{src: "(@ < 'abc')", value: "aaa"},

		{src: "(@ <= 3)", value: int64(4), noMatch: true},
		{src: "(@ <= 3)", value: int64(3)},
		{src: "(@ <= 3)", value: 2.1},
		{src: "(@ <= 3.0)", value: int64(2)},
		{src: "(@ <= 3.0)", value: 2.9},
		{src: "(@ <= 'abc')", value: "abc"},
		{src: "(@.a <= null)", value: map[string]any{"a": nil}},
		{src: "(@.a <= true)", value: map[string]any{"a": true}},
		{src: "(@.a <= false)", value: map[string]any{"a": true}, noMatch: true},
		{src: "(@.a <= @.b)", value: map[string]any{"a": []any{int64(1)}, "b": []any{1.0}}},
		{src: "(@.a <= @.b)", value: map[string]any{"a": []any{int64(1)}, "b": []any{int64(2)}}, noMatch: true},
		{src: "(@.a <= @.b)", value: map[string]any{"a": map[string]any{"x": int64(1)}, "b": map[string]any{"x": 1.0}}},
		{src: "(@.x <= @.y)", value: map[string]any{"a": 1}},
		{src: "(@.x <= null)", value: map[string]any{"a": 1}, noMatch: true},

		{src: "(@ > 3)", value: int64(3), noMatch: true},
		{src: "(@ > 3)", value: int64(4)},
		{src: "(@ > 3)", value: 3.1},
		{src: "(@ > 3.0)", value: int64(4)},
		{src: "(@ > 3.0)", value: 3.1},
		{src: "(@ > 'abc')", value: "abd"},

		{src: "(@ >= 3)", value: int64(2), noMatch: true},
		{src: "(@ >= 3)", value: int64(3)},
		{src: "(@ >= 3)", value: 3.1},
		{src: "(@ >= 3.0)", value: int64(4)},
		{src: "(@ >= 3.0)", value: 3.1},
		{src: "(@ >= 'abc')", value: "abd"},
		{src: "(@.a >= null)", value: map[string]any{"a": nil}},
		{src: "(@.a >= false)", value: map[string]any{"a": false}},
		{src: "(@.a >= true)", value: map[string]any{"a": false}, noMatch: true},
		{src: "(@.a >= @.b)", value: map[string]any{"a": []any{int64(1)}, "b": []any{1.0}}},
		{src: "(@.a >= @.b)", value: map[string]any{"a": map[string]any{"x": int64(1)}, "b": map[string]any{"x": 1.0}}},
		{src: "(@.a >= @.b)", value: map[string]any{"a": []any{}, "b": map[string]any{}}, noMatch: true},
		{src: "(@.x >= @.y)", value: map[string]any{"a": 1}},

		{src: "(@ in [1,2,3])", value: int64(2)},
		{src: "(@ in ['a','b','c'])", value: "b"},
		{src: "(2 in @)", value: []any{int64(1), int64(2), int64(3)}},
		{src: "(@.a in @.b)", value: map[string]any{"a": []any{int64(1)}, "b": []any{[]any{1.0}}}},
		{src: "(@.a in @.b)", value: map[string]any{"a": []any{int64(1)}, "b": []any{[]any{int64(2)}}}, noMatch: true},
		{src: "(@.a in @.b)", value: map[string]any{"a": map[string]any{"x": int64(1)}, "b": []any{map[string]any{"x": 1.0}}}},
		{src: "(@.a in @.b)", value: map[string]any{"a": map[string]any{"x": int64(1)}, "b": []any{map[string]any{"x": int64(2)}}}, noMatch: true},
		{src: "(@ in [1])", value: 1.0},
		{src: "(@.a in @.b)", value: gen.Object{"a": gen.Int(2), "b": gen.Array{gen.Int(1), gen.Int(2)}}},
		{src: "(@.a in @.b)", value: gen.Object{"a": gen.String("y"), "b": gen.Array{gen.String("x"), gen.String("y")}}},
		{src: "(@.a in @.b)", value: gen.Object{"a": gen.Int(3), "b": gen.Array{gen.Int(1), gen.Int(2)}}, noMatch: true},
		{src: "(@.a in @.b)", value: map[string]any{"a": int64(2), "b": []int{1, 2}}},
		{src: "(@.a in @.b)", value: map[string]any{"a": "y", "b": [2]string{"x", "y"}}},
		{src: "(@.a in @.b)", value: map[string]any{"a": int64(3), "b": []int{1, 2}}, noMatch: true},
		{src: "(@ in [1.0])", value: int64(1)},

		{src: "(@ empty false)", value: []any{int64(1)}},
		{src: "(@ empty true)", value: []any{}},
		{src: "(@ empty true)", value: map[string]any{}},
		{src: "(@ empty true)", value: ""},
		{src: "(@ empty true)", value: []any{1}, noMatch: true},
		{src: "(@ empty true)", value: map[string]any{"x": 1}, noMatch: true},
		{src: "(@ empty true)", value: "x", noMatch: true},
		{src: "(@ empty true)", value: gen.Array{}},
		{src: "(@ empty true)", value: gen.Object{}},
		{src: "(@ empty false)", value: gen.Array{gen.Int(1)}},
		{src: "(@ empty false)", value: gen.Object{"x": gen.Int(1)}},
		{src: "(@ empty true)", value: gen.Array{gen.Int(1)}, noMatch: true},
		{src: "(@ empty true)", value: gen.Object{"x": gen.Int(1)}, noMatch: true},
		{src: "(@ empty true)", value: []int{}},
		{src: "(@ empty true)", value: [0]string{}},
		{src: "(@ empty true)", value: map[string]int{}},
		{src: "(@ empty false)", value: []int{1}},
		{src: "(@ empty true)", value: []int{1}, noMatch: true},
		{src: "(@ empty true)", value: map[string]int{"x": 1}, noMatch: true},

		{src: "(@ has true)", value: 5},
		{src: "(@ has false)", value: jp.Nothing},

		{src: "(@ exists true)", value: 5},
		{src: "(@)", value: 5},
		{src: "(@.x exists false)", value: map[string]any{}},

		{src: "(@ ~= /a.c/)", value: "abc"},
		{src: "(@ =~ 'a.c')", value: "abc"},
		{src: "(@ ~= 'a.c')", value: "abb", noMatch: true},
		{src: "(@ =~ 'a.c')", value: int64(3), noMatch: true},

		// A bare @.x is an existence check.
		{src: "(@.x || @.y)", value: map[string]any{"a": false, "b": false}, noMatch: true},
		{src: "(@.x || @.y)", value: map[string]any{"x": false, "y": false}},
		{src: "(@.a || @.y)", value: map[string]any{"x": false, "y": true}},

		{src: "(@.x && @.y)", value: map[string]any{"a": true, "y": false}, noMatch: true},
		{src: "(@.y && @.x)", value: map[string]any{"a": true, "y": false}, noMatch: true},
		{src: "(@.x && @.y)", value: map[string]any{"x": true, "y": true}},

		// && binds more tightly than ||.
		{src: "(@.x || @.y && @.z)", value: map[string]any{"x": true}},
		{src: "(@.x && @.y || @.z)", value: map[string]any{"z": true}},
		{src: "(@.x == 1 || @.y == 2 && @.z == 3)", value: map[string]any{"x": 1}},
		{src: "(@.x == 1 || @.y == 2 && @.z == 3)", value: map[string]any{"y": 2}, noMatch: true},
		{src: "((@.x || @.y) && @.z)", value: map[string]any{"x": true}, noMatch: true},

		{src: "(!@.x)", value: map[string]any{"x": true}, noMatch: true},
		{src: "(!@.x)", value: map[string]any{"y": true}},

		// A not applies to one term, up to the next && or ||.
		{src: "(!@.x && @.y)", value: map[string]any{"x": 1}, noMatch: true},
		{src: "(!@.x || @.y)", value: map[string]any{"x": 1, "y": 2}},
		{src: "(!@.x && @.y || @.z)", value: map[string]any{"x": 1}, noMatch: true},
		{src: "(!@.x == 1 && @.y)", value: map[string]any{"x": 2, "y": 3}},
		{src: "(!@.x == 1 && @.y)", value: map[string]any{"x": 2}, noMatch: true},
		{src: "(@.x&&!@.y)", value: map[string]any{"x": 1}},
		{src: "(@.x&&!@.y)", value: map[string]any{"x": 1, "y": 2}, noMatch: true},
		{src: "(@.x||!@.y)", value: map[string]any{"z": 1}},
		{src: "(@.x||!@.y)", value: map[string]any{"y": 2}, noMatch: true},

		// A parenthesized @.x is still an existence check.
		{src: "((@.x) && (@.y))", value: map[string]any{"x": 1, "y": 2}},
		{src: "((@.x) || (@.y && @.z))", value: map[string]any{"x": 1}},
		{src: "(!(@.x))", value: map[string]any{"x": 1}, noMatch: true},
		{src: "(!(@.x))", value: map[string]any{"x": false}, noMatch: true},
		{src: "(!(@.x))", value: map[string]any{"y": 1}},

		{src: "(@.x + @.y == 0)", value: map[string]any{"x": 1, "y": 2}, noMatch: true},
		{src: "(@.x + @.y == 3)", value: map[string]any{"x": 1, "y": 2}},
		{src: "(@.x + @.y == 3.1)", value: map[string]any{"x": 1.1, "y": 2}},
		{src: "(@.x + @.y == 3.2)", value: map[string]any{"x": 1, "y": 2.2}},
		{src: "(@.x + @.y == 3.5)", value: map[string]any{"x": 1.2, "y": 2.3}},
		{src: "(@.x + @.y == Nothing)", value: map[string]any{"x": 1.2, "y": "abc"}},
		{src: "(@.x + @.y == Nothing)", value: map[string]any{"x": 1, "y": "abc"}},
		{src: "(@.x + @.y == 'abcdef')", value: map[string]any{"x": "abc", "y": "def"}},
		{src: "(@.x + @.y == Nothing)", value: map[string]any{"x": "abc", "y": nil}},

		{src: "(@.x - @.y == 0)", value: map[string]any{"x": 1, "y": 2}, noMatch: true},
		{src: "(@.x - @.y == 2)", value: map[string]any{"x": 3, "y": 1}},
		{src: "(@.x - @.y == 1.1)", value: map[string]any{"x": 3.1, "y": 2}},
		{src: "(@.x - @.y == 0.5)", value: map[string]any{"x": 3, "y": 2.5}},
		{src: "(@.x - @.y == 1.5)", value: map[string]any{"x": 3.5, "y": 2.0}},
		{src: "(@.x - @.y == Nothing)", value: map[string]any{"x": 1.2, "y": "abc"}},
		{src: "(@.x - @.y == Nothing)", value: map[string]any{"x": 1, "y": "abc"}},
		{src: "(@.x-1 == @.y)", value: map[string]any{"x": 1, "y": 0}},
		{src: `(@["x-1"] == @.y)`, value: map[string]any{"x-1": 1, "y": 1}},

		{src: "(@.x * @.y == 0)", value: map[string]any{"x": 1, "y": 2}, noMatch: true},
		{src: "(@.x * @.y == 2)", value: map[string]any{"x": 1, "y": 2}},
		{src: "(@.x * @.y == 2.2)", value: map[string]any{"x": 1.1, "y": 2}},
		{src: "(@.x * @.y == 2.2)", value: map[string]any{"x": 1, "y": 2.2}},
		{src: "(@.x * @.y == 5.0)", value: map[string]any{"x": 2.0, "y": 2.5}},
		{src: "(@.x * @.y == Nothing)", value: map[string]any{"x": 1.2, "y": "abc"}},
		{src: "(@.x * @.y == Nothing)", value: map[string]any{"x": 1, "y": "abc"}},

		{src: "(@.x / @.y == 0)", value: map[string]any{"x": 2, "y": 1}, noMatch: true},
		{src: "(@.x / @.y == 0)", value: map[string]any{"x": 1, "y": 2}},
		{src: "(@.x / @.y == 1.1)", value: map[string]any{"x": 2.2, "y": 2}},
		{src: "(@.x / @.y == 2.5)", value: map[string]any{"x": 5, "y": 2.0}},
		{src: "(@.x / @.y == 2.0)", value: map[string]any{"x": 5.0, "y": 2.5}},
		{src: "(@.x / @.y == Nothing)", value: map[string]any{"x": 1.2, "y": "abc"}},
		{src: "(@.x / @.y == Nothing)", value: map[string]any{"x": 1, "y": "abc"}},
		{src: "(@.x / @.y == Nothing)", value: map[string]any{"x": 1, "y": 0}},

		{src: "($.x + @.y == 0)", value: map[string]any{"x": 1, "y": 2}, noMatch: true},

		{src: "(length(@.x) == 3)", value: map[string]any{"x": []any{1, 2, 3}}},
		{src: "(length(@.x) == 2)", value: map[string]any{"x": []any{1, 2, 3}}, noMatch: true},
		{src: "(length(@.x) == 3)", value: map[string]any{"x": "abc"}},
		{src: "(length(@.x) == 4)", value: map[string]any{"x": "aж☺😀"}},
		{src: "(length(@.x) == 3)", value: map[string]any{"x": map[string]any{"a": 1, "b": 2, "c": 3}}},
		{src: "(length(@.x) == 2)", value: map[string]any{"x": []int{1, 2}}},
		{src: "(length(@.x) == 2)", value: map[string]any{"x": [2]string{"a", "b"}}},
		{src: "(length(@.x) == 0)", value: map[string]any{"x": map[string]int{}}},
		{src: "(length(@.x) == 1)", value: map[string]any{"x": map[string]int{"a": 1}}},
		{src: "(length(@.x) == length(@.y))", value: map[string]any{"x": []int{1}, "y": map[string]int{"a": 1, "b": 2}}, noMatch: true},
		{src: "(length(@.x) == Nothing)", value: map[string]any{"y": "abc"}},

		{src: "(count(@.x[*]) == 3)", value: map[string]any{"x": []any{1, 2, 3}}},
		{src: "(count(@.y[*]) == 0)", value: map[string]any{"x": []any{1, 2, 3}}},
		{src: "(count(@.x[*]) == 2)", value: map[string]any{"x": []any{1, 2, 3}}, noMatch: true},
		{src: "(count(@.x) == 1)", value: map[string]any{"x": "abc"}},
		{src: "(count(@.x.*) == 3)", value: map[string]any{"x": map[string]any{"a": 1, "b": 2, "c": 3}}},

		{src: "(value(@.x.*) == 3)", value: map[string]any{"x": map[string]any{"a": 3}}},
		{src: "(value(@.x.*) == 3)", value: map[string]any{"x": map[string]any{"a": 3, "b": 3}}, noMatch: true},
		{src: "(value(@.x.*) == Nothing)", value: map[string]any{"x": map[string]any{"a": 3, "b": 3}}},
		{src: "(value(@.x.*) == Nothing)", value: map[string]any{"x": map[string]any{}}},
		{src: "(value(@..y) == 'abc')", value: map[string]any{"x": map[string]any{"y": "abc"}}},
		{src: "(length(value(@.x[*])) == 3)", value: map[string]any{"x": []any{"abc"}}},

		{src: "(match(@.x, 'ab.'))", value: map[string]any{"x": "abc"}},
		{src: "(match(@.x, 'ab'))", value: map[string]any{"x": "abc"}, noMatch: true},
		{src: "(match(@.x, 'ab|cd'))", value: map[string]any{"x": "cd"}},
		{src: "(match(@.x, 'ab|cd'))", value: map[string]any{"x": "abx"}, noMatch: true},
		{src: "(match(@.x, 'ab|cd'))", value: map[string]any{"x": "xcd"}, noMatch: true},
		{src: "(match(@.x, '^ab'))", value: map[string]any{"x": "ab"}},
		{src: "(match(@.x, '^ab'))", value: map[string]any{"x": "abc"}, noMatch: true},
		{src: "(match(@.x, 'ab$'))", value: map[string]any{"x": "ab"}},
		{src: "(match(@.x, 'ab$'))", value: map[string]any{"x": "xab"}, noMatch: true},
		{src: "(match(@.x, '^ab$'))", value: map[string]any{"x": "ab"}},
		{src: "(match(@.x, '^ab$'))", value: map[string]any{"x": "abc"}, noMatch: true},
		{src: "(match(@.x, '^ab|cd$'))", value: map[string]any{"x": "cd"}},
		{src: "(match(@.x, '^ab|cd$'))", value: map[string]any{"x": "abx"}, noMatch: true},
		{src: "(match(@.x, 'a)(b'))", value: map[string]any{"x": "ab"}, noMatch: true},
		{src: "(match(@.x, ''))", value: map[string]any{"x": ""}},
		{src: "(match(@.x, ''))", value: map[string]any{"x": "a"}, noMatch: true},
		{src: "(match(@.x, 5))", value: map[string]any{"x": ""}, noMatch: true},
		{src: "(match(@.x, '.'))", value: map[string]any{"x": "\r"}, noMatch: true},
		{src: "(match(@.x, 'a.c'))", value: map[string]any{"x": "a\rc"}, noMatch: true},
		{src: `(match(@.x, 'a.\\r'))`, value: map[string]any{"x": "ab\r"}},
		{src: `(match(@.x, 'a.\\r'))`, value: map[string]any{"x": "a\n\r"}, noMatch: true},
		{src: "(match(@.x, '.*'))", value: map[string]any{"x": "a\rc"}, noMatch: true},
		{src: "(match(@.x, '(a.)c'))", value: map[string]any{"x": "a\rc"}, noMatch: true},
		{src: `(match(@.x, 'a\\.\\r'))`, value: map[string]any{"x": "a.\r"}},
		{src: `(match(@.x, 'a\\\\.\\r'))`, value: map[string]any{"x": "a\\\r\r"}, noMatch: true},
		{src: `(match(@.x, 'a[.]\\r'))`, value: map[string]any{"x": "a.\r"}},
		{src: `(match(@.x, 'a[^.]\\r'))`, value: map[string]any{"x": "ab\r"}},
		{src: "(match(@.x, '(?s)a.c'))", value: map[string]any{"x": "a\rc"}},
		{src: `(match(@.x, '\\Q.\\E\\r'))`, value: map[string]any{"x": ".\r"}},
		{src: `(match(@.x, '.\\'))`, value: map[string]any{"x": "\r"}, noMatch: true},
		{src: "(match(@.x, 'a' + 'b'))", value: map[string]any{"x": "ab"}},
		{src: "(match(@.x, @.y + '.'))", value: map[string]any{"x": "ab", "y": "a"}},

		{src: "(search(@.x, 'ab'))", value: map[string]any{"x": "abc"}},
		{src: "(search(@.x, 'abx'))", value: map[string]any{"x": "abc"}, noMatch: true},
		{src: "(search(@.x, ''))", value: map[string]any{"x": ""}},
		{src: "(search(@.x, ''))", value: map[string]any{"x": "abc"}},
		{src: "(search(@.x, @.y))", value: map[string]any{"x": "abc"}, noMatch: true},
		{src: "(search(@.x, '.'))", value: map[string]any{"x": "\r"}, noMatch: true},
		{src: "(search(@.x, '.'))", value: map[string]any{"x": "\ra"}},
		{src: "(search(@.x, 'a.c'))", value: map[string]any{"x": "xa\rcx"}, noMatch: true},
		{src: "(search(@.x, '[[:alpha:].]'))", value: map[string]any{"x": ".\r"}},
		{src: "(search(@.x, '[]a.]'))", value: map[string]any{"x": ".\r"}},
		{src: "(search(@.x, '[^]a.]'))", value: map[string]any{"x": "b\r"}},
		{src: "(search(@.x, @.y + 'c') && @.z)", value: map[string]any{"x": "abc", "y": "b", "z": true}},
	} {
		if testing.Verbose() {
			if d.value == nil {
				fmt.Printf("... %d: %s in nil\n", i, d.src)
			} else {
				fmt.Printf("... %d: %s in %s\n", i, d.src, oj.JSON(d.value))
			}
		}
		s, err := jp.NewScript(d.src)
		tt.Nil(t, err)
		result, _ := s.Eval([]any{}, []any{d.value}).([]any)
		if d.noMatch {
			tt.Equal(t, 0, len(result), "%s in %s", d.src, sen.String(d.value))
		} else {
			tt.Equal(t, 1, len(result), "%s in %s", d.src, sen.String(d.value))
		}
	}
}

func TestScriptEvalPedanticRegex(t *testing.T) {
	jp.PedanticRegex = true
	defer func() { jp.PedanticRegex = false }()

	for i, d := range []edata{
		// I-Regexp has no anchors, so ^ and $ match themselves (RFC 9485).
		{src: "(match(@.x, '^ab'))", value: map[string]any{"x": "^ab"}},
		{src: "(match(@.x, '^ab'))", value: map[string]any{"x": "ab"}, noMatch: true},
		{src: "(match(@.x, 'ab$'))", value: map[string]any{"x": "ab$"}},
		{src: "(match(@.x, 'ab$'))", value: map[string]any{"x": "ab"}, noMatch: true},
		{src: "(match(@.x, 'a^b'))", value: map[string]any{"x": "a^b"}},
		{src: "(match(@.x, '^ab|cd$'))", value: map[string]any{"x": "cd$"}},
		{src: "(match(@.x, '^ab|cd$'))", value: map[string]any{"x": "cd"}, noMatch: true},
		{src: "(match(@.x, '[^a]b'))", value: map[string]any{"x": "cb"}},
		{src: "(match(@.x, '[^a]b'))", value: map[string]any{"x": "ab"}, noMatch: true},
		{src: `(match(@.x, '\\^b'))`, value: map[string]any{"x": "^b"}},
		{src: "(search(@.x, '^b'))", value: map[string]any{"x": "a^bc"}},
		{src: "(search(@.x, '^b'))", value: map[string]any{"x": "bc"}, noMatch: true},
		{src: "(search(@.x, 'b$'))", value: map[string]any{"x": "ab$c"}},
		{src: "(search(@.x, 'b$'))", value: map[string]any{"x": "ab"}, noMatch: true},
		{src: "(search(@.x, '[$]'))", value: map[string]any{"x": "a$"}},
		// a pattern with a form the scan does not follow keeps its anchors
		{src: "(search(@.x, '(?i)^ab'))", value: map[string]any{"x": "ABc"}},
		{src: "(search(@.x, '(?i)^ab'))", value: map[string]any{"x": "^ab"}, noMatch: true},
		// the =~ operator takes a Go regexp
		{src: "(@.x =~ /^ab$/)", value: map[string]any{"x": "ab"}},
	} {
		s, err := jp.NewScript(d.src)
		tt.Nil(t, err, i)
		result, _ := s.Eval([]any{}, []any{d.value}).([]any)
		if d.noMatch {
			tt.Equal(t, 0, len(result), "%s in %s", d.src, sen.String(d.value))
		} else {
			tt.Equal(t, 1, len(result), "%s in %s", d.src, sen.String(d.value))
		}
	}
}

func TestScriptInspect(t *testing.T) {
	type idata struct {
		src    string
		expect string
	}
	for i, d := range []idata{
		{src: "(@ == 3)", expect: `{left: @ op: "==" right: 3}`},
		{src: "(3 == @)", expect: `{left: 3 op: "==" right: @}`},
		{src: "(@.x - @.y == 0)", expect: `{left: {left: @.x op: "-" right: @.y} op: "==" right: 0}`},
		{src: "(0 == @.x - @.y)", expect: `{left: 0 op: "==" right: {left: @.x op: "-" right: @.y}}`},
		{src: "(!@.x)", expect: `{left: @.x op: "!" right: null}`},
		{src: "(!@.x && @.y)", expect: `{left: {left: @.x op: "!" right: null} op: && right: @.y}`},
		{src: "(length(@.a) == 3)", expect: `{left: {left: @.a op: length right: null} op: "==" right: 3}`},
		{src: "(@.x && !@.y)", expect: `{left: @.x op: && right: {left: @.y op: "!" right: null}}`},
	} {
		if testing.Verbose() {
			fmt.Printf("... %d: %s\n", i, d.src)
		}
		s, err := jp.NewScript(d.src)
		tt.Nil(t, err)
		f := s.Inspect()
		tt.Equal(t, d.expect, pretty.SEN(f))
	}
}

func BenchmarkOjScriptDev(b *testing.B) {
	s := jp.Lt(jp.Get(jp.A().C("a")), jp.ConstInt(52)).Script()
	data := scriptBenchData(100)
	stack := []any{}
	b.ReportAllocs()
	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		stack = stack[:0]
		stack, _ = s.Eval(stack, data).([]any)
	}
}

func TestScriptMatchWithNotGroup(t *testing.T) {
	data := map[string]any{
		"text": "my Expected text NotExpected",
	}
	expr := jp.MustNewScript("!(@.text ~= /(?i)notexpected/)")
	tt.Equal(t, false, expr.Match(data))
}

func TestScriptRegisterUnaryFunction(t *testing.T) {
	jp.RegisterUnaryFunction("downcase", false, func(arg any) any {
		if str, ok := arg.(string); ok {
			arg = strings.ToLower(str)
		}
		return arg
	})
	s := jp.MustNewScript("downcase(@.x)")
	tt.Equal(t, "(downcase(@.x))", s.String())

	s = jp.MustNewScript(`("abcd" == downcase(@.x))`)
	tt.Equal(t, 1, len(s.Eval([]any{}, []any{map[string]any{"x": "AbCd"}}).([]any)))

	s = jp.MustNewScript(`("AbCd" == downcase(@.x))`)
	tt.Equal(t, 0, len(s.Eval([]any{}, []any{map[string]any{"x": "AbCd"}}).([]any)))

	tt.Panic(t, func() { jp.RegisterUnaryFunction("length", false, func(arg any) any { return nil }) })
}

func TestScriptRegisterUnaryFunctionGet(t *testing.T) {
	jp.RegisterUnaryFunction("isnil", true, func(arg any) any {
		return arg == nil
	})
	data := []any{map[string]any{"x": 1}}
	// With get set a query argument is evaluated as a get and the function
	// receives the list of matches.
	s := jp.MustNewScript("(isnil(@.x))")
	tt.Equal(t, 0, len(s.Eval([]any{}, data).([]any)))

	// An argument that is not a query has nothing to get so the function
	// receives nil.
	s = jp.MustNewScript(`(isnil("abc"))`)
	tt.Equal(t, 1, len(s.Eval([]any{}, data).([]any)))
}

func TestScriptRegisterBinaryFunction(t *testing.T) {
	jp.RegisterBinaryFunction("equalfold", false, false, func(left, right any) any {
		if s0, ok := left.(string); ok {
			if s1, ok := right.(string); ok {
				return strings.EqualFold(s0, s1)
			}
		}
		return false
	})
	s := jp.MustNewScript("equalfold(@.x, @.y)")
	tt.Equal(t, "(equalfold(@.x, @.y))", s.String())

	tt.Equal(t, 1, len(s.Eval([]any{}, []any{map[string]any{"x": "abc", "y": "ABC"}}).([]any)))

	tt.Panic(t, func() { jp.RegisterBinaryFunction("length", false, false, func(left, right any) any { return nil }) })
}

func TestScriptExistEval(t *testing.T) {
	data := []any{
		map[string]any{
			"a": 1,
			"b": 2,
			"z": 4,
		},
		map[string]any{
			"a": 10,
			"b": 20,
			"c": 30,
		},
	}
	x := jp.MustParseString("[?(@.z)]")
	result := x.Get(data)

	tt.Equal(t, "[{a:1 b:2 z:4}]", sen.String(result, &ojg.Options{Sort: true}))
}

func TestScriptNilDataEval(t *testing.T) {
	for _, src := range []string{
		"[?(@.x > 1)]",
		"[?(@.x)]",
		"[?(@ > 1)]",
		"[?(@.a == 'x')]",
		"[?(!@.x)]",
		"$..[?(@.x)]",
	} {
		x, err := jp.ParseString(src)
		tt.Nil(t, err)

		tt.Equal(t, 0, len(x.Get(nil)), src)
		tt.Equal(t, 0, len(x.Locate(nil, 0)), src)
		tt.Equal(t, nil, x.First(nil), src)
		tt.Equal(t, false, x.Has(nil), src)

		got, found := x.FirstFound(nil)
		tt.Equal(t, nil, got, src)
		tt.Equal(t, false, found, src)
	}
}

func TestScriptDeepEquality(t *testing.T) {
	data := oj.MustParseString(`[
  {"a": [1, 2.0, {"x": "y"}], "b": [1, 2, {"x": "y"}]},
  {"a": [1, 2], "b": [1, 3]},
  {"a": {"k": [1]}, "b": {"k": [1.0]}},
  {"a": {"k": 1}, "b": {"k": 1, "m": 2}},
  {"a": [], "b": {}}
]`)
	eq := jp.MustParseString("$[?@.a==@.b]").Get(data)
	tt.Equal(t, 2, len(eq))
	tt.Equal(t, data.([]any)[0], eq[0])
	tt.Equal(t, data.([]any)[2], eq[1])

	neq := jp.MustParseString("$[?@.a!=@.b]").Get(data)
	tt.Equal(t, 3, len(neq))

	// An array or object compared with itself is equal.
	tt.Equal(t, 5, len(jp.MustParseString("$[?@==@]").Get(data)))
	tt.Equal(t, 5, len(jp.MustParseString("$[?$==$]").Get(data)))

	// Go slices that are not []any are compared with reflect.DeepEqual.
	godata := []any{
		map[string]any{"a": []int{1, 2}, "b": []int{1, 2}},
		map[string]any{"a": []int{1, 2}, "b": []int{2, 1}},
	}
	tt.Equal(t, 1, len(jp.MustParseString("$[?@.a==@.b]").Get(godata)))
}

func TestScriptNegatedOperand(t *testing.T) {
	data := []any{map[string]any{"a": true}, map[string]any{"a": false}, map[string]any{}}
	for _, src := range []string{
		"$[?(!@.a) == false]",
		"$[?false != (!@.a)]",
		"$[?(!@.a) == (!@.a)]",
	} {
		x := jp.MustParseString(src)
		out := x.String()
		tt.Equal(t, x.Get(data), jp.MustParseString(out).Get(data), src, " written as ", out)
	}
	eq := jp.Eq(jp.Not(jp.Get(jp.A().C("a"))), jp.ConstBool(false))
	tt.Equal(t, "((!(@.a)) == false)", eq.String())
	tt.Equal(t, "((!@.a) == false)", eq.Script().String())
}

func TestScriptEqualNestedAndInNormalize(t *testing.T) {
	data := []any{
		map[string]any{
			"a": []any{1, float32(2.5), gen.Int(3)},
			"b": []any{int64(1), float64(2.5), json.Number("3")},
			"m": map[string]any{"k": int32(1)},
			"n": map[string]any{"k": int64(1)},
			"x": 2,
			"s": []any{1, 2, 3},
		},
	}

	tt.Equal(t, 1, len(jp.MustParseString("$[?@.a == [1, 2.5, 3]]").Get(data)))
	tt.Equal(t, 1, len(jp.MustParseString("$[?@.a == @.b]").Get(data)))
	tt.Equal(t, 1, len(jp.MustParseString("$[?@.m == @.n]").Get(data)))
	tt.Equal(t, 1, len(jp.MustParseString("$[?@.x in @.s]").Get(data)))
}
