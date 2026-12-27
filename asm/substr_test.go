// Copyright (c) 2021, Peter Ohler, All rights reserved.

package asm_test

import (
	"math"
	"testing"

	"github.com/ohler55/ojg/asm"
	"github.com/ohler55/ojg/sen"
	"github.com/ohler55/ojg/tt"
)

func TestSubstr(t *testing.T) {
	root := testPlan(t,
		`[
           [set $.asm.a [substr abcdef 2 2]]
           [set $.asm.b [substr abcdef 2]]
           [set $.asm.c [substr abcdef 2 -2]]
           [set $.asm.d [substr abcdef -3 2]]
           [set $.asm.e [substr abcdef -7 2]]
           [set $.asm.f [substr abcdef 3 4]]
           [set $.asm.g [substr abcdef 6]]
           [set $.asm.h [substr abcdef 7]]
           [set $.asm.i [substr abcdef 7 2]]
         ]`,
		"{src: []}",
	)
	opt := sopt
	opt.Indent = 2
	tt.Equal(t,
		`{
  a: cd
  b: cdef
  c: ""
  d: de
  e: ab
  f: def
  g: ""
  h: ""
  i: ""
}`, sen.String(root["asm"], &opt))
}

func TestSubstrArgCount(t *testing.T) {
	for _, d := range []struct {
		args   []any
		expect string
	}{
		{args: []any{"substr", "x"}, expect: "substr expects two or three arguments. 1 given"},
		{args: []any{"substr", "x", 1, 1, 1}, expect: "substr expects two or three arguments. 4 given"},
	} {
		p := asm.NewPlan(d.args)
		err := p.Execute(map[string]any{})
		tt.NotNil(t, err, d.args)
		if err != nil {
			tt.Equal(t, d.expect, err.Error(), d.args)
		}
	}
}

func TestSubstrArgType(t *testing.T) {
	p := asm.NewPlan([]any{
		[]any{"substr", 1, 1, 1},
	})
	err := p.Execute(map[string]any{})
	tt.NotNil(t, err)
}

func TestSubstrArgType2(t *testing.T) {
	p := asm.NewPlan([]any{
		[]any{"substr", "x", true, 1},
	})
	err := p.Execute(map[string]any{})
	tt.NotNil(t, err)
}

func TestSubstrArgType3(t *testing.T) {
	p := asm.NewPlan([]any{
		[]any{"substr", "x", 1, true},
	})
	err := p.Execute(map[string]any{})
	tt.NotNil(t, err)
}

func TestSubstrCountOverflow(t *testing.T) {
	p := asm.NewPlan([]any{
		[]any{"set", "$.out", []any{"substr", "abcdef", 2, int64(math.MaxInt64)}},
	})
	root := map[string]any{}
	err := p.Execute(root)
	tt.Nil(t, err)
	tt.Equal(t, "cdef", root["out"])
}
