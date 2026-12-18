// Copyright (c) 2020, Peter Ohler, All rights reserved.

package jp_test

import (
	"regexp"
	"testing"

	"github.com/ohler55/ojg/jp"
	"github.com/ohler55/ojg/tt"
)

func TestEquation(t *testing.T) {
	eq := jp.Neq(jp.ConstInt(3), jp.ConstFloat(1.5))
	tt.Equal(t, "(3 != 1.5)", eq.String())

	eq = jp.Eq(jp.ConstBool(true), jp.ConstNil())
	tt.Equal(t, "(true == null)", eq.String())

	eq = jp.Eq(jp.ConstBool(true), jp.ConstNothing())
	tt.Equal(t, "(true == Nothing)", eq.String())

	eq = jp.Get(jp.A().C("xyz"))
	tt.Equal(t, "(@.xyz)", eq.String())

	eq = jp.Lt(jp.ConstInt(3), jp.ConstInt(4))
	tt.Equal(t, "(3 < 4)", eq.String())

	eq = jp.Lte(jp.ConstInt(3), jp.ConstInt(4))
	tt.Equal(t, "(3 <= 4)", eq.String())

	eq = jp.Gt(jp.ConstInt(3), jp.ConstInt(4))
	tt.Equal(t, "(3 > 4)", eq.String())

	eq = jp.Gte(jp.ConstInt(3), jp.ConstInt(4))
	tt.Equal(t, "(3 >= 4)", eq.String())

	eq = jp.Or(jp.ConstBool(true), jp.ConstBool(false))
	tt.Equal(t, "(true || false)", eq.String())

	eq = jp.And(jp.ConstBool(true), jp.ConstBool(false))
	tt.Equal(t, "(true && false)", eq.String())

	eq = jp.Not(jp.ConstBool(true))
	tt.Equal(t, "!true", eq.String())

	eq = jp.Add(jp.ConstInt(3), jp.ConstInt(4))
	tt.Equal(t, "(3 + 4)", eq.String())

	eq = jp.Sub(jp.ConstInt(3), jp.ConstInt(4))
	tt.Equal(t, "(3 - 4)", eq.String())

	eq = jp.Multiply(jp.ConstInt(3), jp.ConstInt(4))
	tt.Equal(t, "(3 * 4)", eq.String())

	eq = jp.Divide(jp.ConstInt(3), jp.ConstInt(4))
	tt.Equal(t, "(3 / 4)", eq.String())

	eq = jp.In(jp.ConstInt(3), jp.ConstList([]any{int64(1), int64(2), int64(3)}))
	tt.Equal(t, "(3 in [1,2,3])", eq.String())

	eq = jp.Empty(jp.ConstList([]any{int64(1)}), jp.ConstBool(true))
	tt.Equal(t, "([1] empty true)", eq.String())

	eq = jp.Has(jp.ConstList([]any{int64(1)}), jp.ConstBool(true))
	tt.Equal(t, "([1] has true)", eq.String())

	eq = jp.Exists(jp.ConstList([]any{int64(1)}), jp.ConstBool(true))
	tt.Equal(t, "([1] exists true)", eq.String())

	eq = jp.Regex(jp.ConstString("abc"), jp.ConstRegex(regexp.MustCompile("a.c")))
	tt.Equal(t, "('abc' ~= /a.c/)", eq.String())

	eq = jp.Length(jp.A().C("xyz"))
	tt.Equal(t, "length(@.xyz)", eq.String())

	eq = jp.Count(jp.A().C("xyz"))
	tt.Equal(t, "count(@.xyz)", eq.String())

	eq = jp.Value(jp.A().C("xyz"))
	tt.Equal(t, "value(@.xyz)", eq.String())

	eq = jp.Match(jp.Get(jp.A().C("xyz")), jp.ConstString("xy."))
	tt.Equal(t, "match(@.xyz, 'xy.')", eq.String())

	eq = jp.Search(jp.Get(jp.A().C("xyz")), jp.ConstString("xy."))
	tt.Equal(t, "search(@.xyz, 'xy.')", eq.String())
}

func TestEquationScript(t *testing.T) {
	eq := jp.And(nil, nil)
	tt.Equal(t, "(null && null)", eq.Script().String())

	eq = jp.Not(nil)
	tt.Equal(t, "(!null)", eq.Script().String())
}

func TestParseEquation(t *testing.T) {
	eq := jp.MustParseEquation("!(@.text ~= /(?i)notexpected/)")
	tt.Equal(t, "!(@.text ~= /(?i)notexpected/)", eq.String())
}

func TestEquationUnary(t *testing.T) {
	jp.RegisterUnaryFunction("double", false, func(v any) any {
		return v.(int64) * 2
	})
	jp.RegisterUnaryFunction("triple", false, func(v any) any {
		return v.(int64) * 3
	})
	eq := jp.MustParseEquation("(double(@.x) < triple(@.y))")
	s := eq.Script()

	data := []any{
		map[string]any{"x": 2, "y": 1},
		map[string]any{"x": 2, "y": 2},
	}

	stack, _ := s.Eval([]any{}, data).([]any)
	tt.Equal(t, 1, len(stack))
	tt.Equal(t, 2, jp.MustParseString("[0].x").First(stack))
	tt.Equal(t, 2, jp.MustParseString("[0].y").First(stack))
}

func TestEquationAppendPrecedence(t *testing.T) {
	eq := jp.Multiply(jp.ConstInt(2), jp.Add(jp.ConstInt(3), jp.ConstInt(4)))
	tt.Equal(t, "(2 * (3 + 4))", eq.String())

	eq = jp.Multiply(jp.Add(jp.ConstInt(1), jp.ConstInt(2)), jp.ConstInt(3))
	tt.Equal(t, "((1 + 2) * 3)", eq.String())

	eq = jp.And(
		jp.Eq(jp.Get(jp.A().C("a")), jp.ConstInt(1)),
		jp.Or(
			jp.Eq(jp.Get(jp.A().C("b")), jp.ConstInt(2)),
			jp.Eq(jp.Get(jp.A().C("c")), jp.ConstInt(3)),
		),
	)
	tt.Equal(t, "(@.a == 1 && (@.b == 2 || @.c == 3))", eq.String())
}

func TestEquationStringFunctionCalls(t *testing.T) {
	jp.RegisterUnaryFunction("twice", false, func(v any) any {
		if n, ok := v.(int64); ok {
			return n * 2
		}
		return nil
	})
	jp.RegisterBinaryFunction("pluss", false, false, func(l, r any) any {
		a, aOK := l.(int64)
		b, bOK := r.(int64)
		if aOK && bOK {
			return a + b
		}
		return nil
	})
	ab := map[string]any{"a": "abc"}
	xy := map[string]any{"x": int64(2), "y": int64(1)}
	for _, tm := range []struct {
		src, expect string
		match       bool
		data        any
	}{
		// The argument of length can be a function call or an operation.
		{"length(value(@.a)) == 3", "(length(value(@.a)) == 3)", true, ab},
		{"length(value(@.a)) == 4", "(length(value(@.a)) == 4)", false, ab},
		{"length(length(length(@.a))) > 1", "(length(length(length(@.a))) > 1)", false, ab},
		{"length(@.a + 'd') == 4", "(length(@.a + 'd') == 4)", true, ab},
		{"value(@.a) == 'abc' && length(value(@.a)) == 3", "(value(@.a) == 'abc' && length(value(@.a)) == 3)", true, ab},
		// A registered function is written as a call.
		{"twice(@.x) == 4", "(twice(@.x) == 4)", true, xy},
		{"twice(@.x)", "twice(@.x)", false, xy}, // a bare call is not a test
		{"twice(@.a.b) == 2", "(twice(@.a.b) == 2)", true, map[string]any{"a": map[string]any{"b": int64(1)}}},
		{"twice(@.x * 2) == 8", "(twice(@.x * 2) == 8)", true, xy},
		{"pluss(@.x, @.y) == 3", "(pluss(@.x, @.y) == 3)", true, xy},
		{"pluss(twice(@.x), 1) == 5", "(pluss(twice(@.x), 1) == 5)", true, xy},
		{"pluss(@.s, 'a,b(c)') == 3", "(pluss(@.s, 'a,b(c)') == 3)", false, map[string]any{"s": "a,b(c)"}},
		{"twice(@.x) == 4 && @.a == 'abc'", "(twice(@.x) == 4 && @.a == 'abc')", true, map[string]any{"x": int64(2), "a": "abc"}},
		{"!(twice(@.x) == 4)", "!(twice(@.x) == 4)", false, xy},
		// A registered function and a built-in function as the argument of each other.
		{"twice(length(@.a)) == 6", "(twice(length(@.a)) == 6)", true, ab},
		{"length(twice(@.x)) == 0", "(length(twice(@.x)) == 0)", false, xy},
	} {
		eq := jp.MustParseEquation(tm.src)
		s := eq.String()
		tt.Equal(t, tm.expect, s)
		// The written form parses again, writes itself the same way, and
		// gives the same result as the original.
		round := jp.MustParseEquation(s)
		tt.Equal(t, s, round.String())
		tt.Equal(t, tm.match, eq.Script().Match(tm.data))
		tt.Equal(t, tm.match, round.Script().Match(tm.data))
	}
}
