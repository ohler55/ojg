// Copyright (c) 2021, Peter Ohler, All rights reserved.

package asm_test

import (
	"testing"

	"github.com/ohler55/ojg/asm"
	"github.com/ohler55/ojg/sen"
	"github.com/ohler55/ojg/tt"
)

func TestFloat(t *testing.T) {
	root := testPlan(t,
		`[
           [set $.asm.a [float 1]]
           [set $.asm.b [float 2.2]]
           [set $.asm.c [float "1.23"]]
           [set $.asm.d [float [time "2021-02-09T01:02:03.123456Z"]]]
           [set $.asm.e [float true]]
           [set $.asm.f [float abc]]
           [set $.asm.g [float [time "1600-01-01T00:00:00Z"]]]
           [set $.asm.h [float [time "1969-12-31T23:59:59.999999999Z"]]]
         ]`,
		"{src: []}",
	)
	opt := sopt
	opt.Indent = 2
	tt.Equal(t,
		`{
  a: 1
  b: 2.2
  c: 1.23
  d: 1.612832523123456e+09
  e: null
  f: null
  g: -1.1676096e+10
  h: -1e-09
}`, sen.String(root["asm"], &opt))
}

func TestFloatArgCount(t *testing.T) {
	p := asm.NewPlan([]any{
		[]any{"float", 1, 2},
	})
	err := p.Execute(map[string]any{})
	tt.NotNil(t, err)
}
