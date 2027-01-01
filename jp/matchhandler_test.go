// copyright (c) 2024, Peter Ohler, All rights reserved.

package jp_test

import (
	"fmt"
	"testing"

	"github.com/ohler55/ojg/jp"
	"github.com/ohler55/ojg/pretty"
	"github.com/ohler55/ojg/sen"
	"github.com/ohler55/ojg/tt"
)

type matchHandlerData struct {
	target string
	src    string
	expect string
}

func (md *matchHandlerData) runTest(t *testing.T, i int) {
	var buf []byte
	h := jp.NewMatchHandler(func(path jp.Expr, data any) {
		buf = fmt.Appendf(buf, "%s: %v\n", path, pretty.SEN(data))
	}, jp.MustParseString(md.target))
	err := sen.TokenizeString(md.src, h)
	tt.Nil(t, err)
	tt.Equal(t, md.expect, string(buf), "%d: %s - %s", i, md.target, md.src)
}

func TestMatchHandlerRoot(t *testing.T) {
	for i, md := range []*matchHandlerData{
		{target: "$", src: "123", expect: "$: 123\n"},
		{target: "$", src: "2.5", expect: "$: 2.5\n"},
		{target: "$", src: "abc", expect: "$: abc\n"},
		{target: "$", src: "null", expect: "$: null\n"},
		{target: "$", src: "true", expect: "$: true\n"},
		{target: "$", src: "123456789012345678901234567890", expect: "$: 123456789012345678901234567890\n"},
	} {
		md.runTest(t, i)
	}
}

func TestMatchHandlerChild(t *testing.T) {
	for i, md := range []*matchHandlerData{
		{target: "$.a", src: "{a:1 b:2}", expect: "$.a: 1\n"},
		{target: "$.a.b", src: "{a:{b:1} b:2}", expect: "$.a.b: 1\n"},
	} {
		md.runTest(t, i)
	}
}

func TestMatchHandlerNth(t *testing.T) {
	for i, md := range []*matchHandlerData{
		{target: "$[1]", src: "[1 2 3 4]", expect: "$[1]: 2\n"},
		{target: "$[1][2]", src: "[1 [2 4 8] 3 4]", expect: "$[1][2]: 8\n"},
	} {
		md.runTest(t, i)
	}
}

func TestMatchHandlerObjectChild(t *testing.T) {
	for i, md := range []*matchHandlerData{
		{target: "$.a", src: "{a:{b:2}}", expect: "$.a: {b: 2}\n"},
		{target: "$.a", src: "{a:{b:{c: 2}}}", expect: "$.a: {b: {c: 2}}\n"},
	} {
		md.runTest(t, i)
	}
}

func TestMatchHandlerArrayNth(t *testing.T) {
	for i, md := range []*matchHandlerData{
		{target: "$[1]", src: "[1 [2 3 4] 5]", expect: "$[1]: [2 3 4]\n"},
	} {
		md.runTest(t, i)
	}
}

func TestMatchHandlerFilter(t *testing.T) {
	for i, md := range []*matchHandlerData{
		{target: "$[?@.x == 1]", src: "[{x:0 y:0} {x:1 y:1}]", expect: "$[1]: {x: 1 y: 1}\n"},
		{target: "$[?@.x == 2]", src: "[{x:0 y:0} {x:1 y:1}]", expect: ""},
	} {
		md.runTest(t, i)
	}
}

func TestMatchHandlerFilterOrder(t *testing.T) {
	for i, md := range []*matchHandlerData{
		// Object members found by a filter are reported in key order.
		{target: "$[?(@ > 0)]", src: "{c:3 a:1 b:2}", expect: "$.a: 1\n$.b: 2\n$.c: 3\n"},
		// A shorter path sorts before a longer one with the same prefix.
		{target: "$[?(@.a)]..b", src: "[{a:1 b:{b:2}}]", expect: "$[0].b: {b: 2}\n$[0].b.b: 2\n"},
	} {
		md.runTest(t, i)
	}
}

func TestMatchHandlerSlice(t *testing.T) {
	for i, md := range []*matchHandlerData{
		{target: "$[1:3]", src: "[0 1 2 3]", expect: "$[1]: 1\n$[2]: 2\n"},
		{target: "$[1:3].a", src: "[{a:0}{a:1}{a:2}{a:3}]", expect: "$[1].a: 1\n$[2].a: 2\n"},
		{target: "$[:2]", src: "[[0][1][2]]", expect: "$[0]: [0]\n$[1]: [1]\n"},
		{target: "$[2:]", src: "[0 1 2 3]", expect: "$[2]: 2\n$[3]: 3\n"},
		{target: "$[1::2]", src: "[0 1 2 3 4]", expect: "$[1]: 1\n$[3]: 3\n"},
		{target: "$[1:3:0]", src: "[0 1 2 3]", expect: ""},
		{target: "$[1:3]", src: "{a:1}", expect: ""},
		{target: "$..a[1:]", src: "{x:{a:[0 1]}}", expect: "$.x.a[1]: 1\n"},
		// Anything counted from the end needs the whole array.
		{target: "$[-2:]", src: "[0 1 2 3]", expect: "$[2]: 2\n$[3]: 3\n"},
		{target: "$[:-3].a", src: "[{a:0}{a:1}{a:2}{a:3}]", expect: "$[0].a: 0\n"},
		{target: "$[2:0:-1]", src: "[0 1 2 3]", expect: "$[1]: 1\n$[2]: 2\n"},
		{target: "$.a[-1].b", src: "{a:[{b:0}{b:1}]}", expect: "$.a[1].b: 1\n"},
		{target: "$[0,-1]", src: "[0 1 2 3]", expect: "$[0]: 0\n$[3]: 3\n"},
		{target: "$[0,2]", src: "[0 1 2 3]", expect: "$[0]: 0\n$[2]: 2\n"},
	} {
		md.runTest(t, i)
	}
}

func TestMatchHandlerMixedUnion(t *testing.T) {
	for i, md := range []*matchHandlerData{
		{target: "$[0,2:4]", src: "[0 1 2 3 4]", expect: "$[0]: 0\n$[2]: 2\n$[3]: 3\n"},
		{target: "$['a',1:]", src: "{a:1 b:2}", expect: "$.a: 1\n"},
		{target: "$[0,?@.x == 2]", src: "[{x:0}{x:1}{x:2}]", expect: "$[0]: {x: 0}\n$[2]: {x: 2}\n"},
		{target: "$[0:2,-1:]", src: "[0 1 2 3]", expect: "$[0]: 0\n$[1]: 1\n$[3]: 3\n"},
	} {
		md.runTest(t, i)
	}
}

func TestMatchHandlerDescentRest(t *testing.T) {
	for i, md := range []*matchHandlerData{
		{
			target: "$..[?@.x == 1].y",
			src:    "{a:[{x:1 y:1}{x:2 y:2 z:[{x:1 y:3}]}]}",
			expect: "$.a[0].y: 1\n$.a[1].z[0].y: 3\n",
		},
		{target: "$.a..[-1]", src: "{a:[0 [1 2]] b:[3]}", expect: "$.a[1]: [1 2]\n$.a[1][1]: 2\n"},
	} {
		md.runTest(t, i)
	}
}

func TestMatchHandlerTargets(t *testing.T) {
	// A value collected for one target does not hide the matches of the others.
	src := "{a:[{x:0 y:{z:1}}{x:1 y:{z:2}}{x:2 y:{z:3}}] b:4}"
	for i, d := range []struct {
		targets []jp.Expr
		expect  string
	}{
		{
			targets: []jp.Expr{jp.MustParseString("$.a[?@.x == 1].x"), jp.MustParseString("$.a[?@.x == 1].y.z")},
			expect:  "$.a[1].x: 1\n$.a[1].y.z: 2\n",
		},
		{
			targets: []jp.Expr{jp.MustParseString("$.a[-1].x"), jp.MustParseString("$.a[0].x"), jp.MustParseString("$.b")},
			expect:  "$.a[0].x: 0\n$.a[2].x: 2\n$.b: 4\n",
		},
		{
			// An element that matches more than one target is reported once.
			targets: []jp.Expr{jp.MustParseString("$.a[-1:].x"), jp.MustParseString("$.a[1:].x")},
			expect:  "$.a[1].x: 1\n$.a[2].x: 2\n",
		},
		{
			targets: []jp.Expr{jp.MustParseString("$.a[1].y"), jp.MustParseString("$.a[1].y.z")},
			expect:  "$.a[1].y: {z: 2}\n$.a[1].y.z: 2\n",
		},
		{
			targets: []jp.Expr{jp.MustParseString("$.a[?@.x == 2].x"), jp.MustParseString("$..a[0]..z")},
			expect:  "$.a[0].y.z: 1\n$.a[2].x: 2\n",
		},
	} {
		var buf []byte
		err := sen.TokenizeString(src, jp.NewMatchHandler(func(path jp.Expr, data any) {
			buf = fmt.Appendf(buf, "%s: %v\n", path, pretty.SEN(data))
		}, d.targets...))
		tt.Nil(t, err)
		tt.Equal(t, d.expect, string(buf), "%d: %s", i, d.targets)
	}
}

func TestMatchHandlerTargetsChanged(t *testing.T) {
	// The fields are public so a derived handler can change the targets
	// while tokenizing. A collected value that no longer matches a target is
	// dropped instead of being reported.
	var called bool
	h := jp.NewMatchHandler(func(path jp.Expr, data any) {
		called = true
	}, jp.MustParseString("$[?(@ > 0)]"))
	h.ArrayStart()
	h.Int(1)
	h.Targets = nil
	h.ArrayEnd()
	tt.Equal(t, false, called)
	tt.Equal(t, 0, len(h.Stack))
}
