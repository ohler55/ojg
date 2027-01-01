// Copyright (c) 2020, Peter Ohler, All rights reserved.

package jp_test

import (
	"fmt"
	"testing"

	"github.com/ohler55/ojg/gen"
	"github.com/ohler55/ojg/jp"
	"github.com/ohler55/ojg/oj"
	"github.com/ohler55/ojg/tt"
)

type delData struct {
	path     string
	data     string // JSON
	expect   string // JSON
	err      string
	noNode   bool
	noSimple bool
}

var (
	delTestData = []*delData{
		{path: "@.a", data: `{}`, expect: `{}`},
		{path: "@.a", data: `{"a":3}`, expect: `{}`},
		{path: "[1]", data: `[1,2,3]`, expect: `[1,null,3]`},
		{path: "a.*", data: `{"a":{"x":1,"y":2}}`, expect: `{"a":{}}`},
		{path: "[*]", data: `[1,2,3]`, expect: `[null,null,null]`},
		{path: "a[0]", data: `{}`, expect: `{}`},
		{path: "a[1,2]", data: `{"a":[0,1,2,3]}`, expect: `{"a":[0,null,null,3]}`},
		{path: "[0,3]", data: `[1]`, expect: `[null]`},
		{path: "[*]['a',3]", data: `[{"a":1},[]]`, expect: `[{},[]]`},
		{path: "['a','b']", data: `{"a":1,"b":2,"c":3}`, expect: `{"c":3}`},

		{path: "", data: `{}`, err: "can not delete with an empty expression"},
		{path: "$", data: `{}`, err: "can not delete with an expression ending with a Root"},
		{path: "@", data: `{}`, err: "can not delete with an expression ending with a At"},
		{path: "a.b", data: `{"a":4}`, err: "/can not follow a .+ at 'a'/"},
		{path: "[0].1", data: `[1]`, err: "/can not follow a .+ at '\\[0\\]'/"},
		{path: "[1]", data: `[1]`, expect: `[1]`},
		{path: "$[-9007199254740991]", data: `[1]`, expect: `[1]`},
	}
	delOneTestData = []*delData{
		{path: "@.a", data: `{}`, expect: `{}`},
		{path: "@.a", data: `{"a":3}`, expect: `{}`},
		{path: "[1]", data: `[1,2,3]`, expect: `[1,null,3]`},
		{path: "a.*", data: `{"a":{"x":1}}`, expect: `{"a":{}}`},
		{path: "[*]", data: `[1,2,3]`, expect: `[null,2,3]`},
		{path: "..a", data: `{"x":{"a":1,"b":2}}`, expect: `{"x":{"b":2}}`},
		{path: "a[0]", data: `{}`, expect: `{}`},
		{path: "a[1,2]", data: `{"a":[0,1,2,3]}`, expect: `{"a":[0,null,2,3]}`},
		{path: "$[0,1,2][0][0]", data: `[[[1]],[[2]],[[3]]]`, expect: `[[[null]],[[2]],[[3]]]`},
		{path: "$['a','b','c'].x", data: `{"a":{},"b":{"x":2},"c":{"x":3}}`, expect: `{"a":{},"b":{},"c":{"x":3}}`},
		{path: "[3,0]", data: `[1]`, expect: `[null]`},
		{path: "[*][3,'a']", data: `[[],{"a":1}]`, expect: `[[],{}]`},
		{path: "['a','b']", data: `{"a":1,"b":2,"c":3}`, expect: `{"b":2,"c":3}`},

		{path: "", data: `{}`, err: "can not delete with an empty expression"},
		{path: "$", data: `{}`, err: "can not delete with an expression ending with a Root"},
		{path: "@", data: `{}`, err: "can not delete with an expression ending with a At"},
		{path: "a.b", data: `{"a":4}`, err: "/can not follow a .+ at 'a'/"},
		{path: "[0].1", data: `[1]`, err: "/can not follow a .+ at '\\[0\\]'/"},
		{path: "[1]", data: `[1]`, expect: `[1]`},
		{path: "$[-5]", data: `[1]`, expect: `[1]`},
	}
)

func TestExprDel(t *testing.T) {
	for i, d := range delTestData {
		if testing.Verbose() {
			fmt.Printf("... %d: %s\n", i, d.path)
		}
		x, err := jp.ParseString(d.path)
		tt.Nil(t, err, i, " : ", x)

		var data any
		if !d.noSimple {
			data, err = oj.ParseString(d.data)
			tt.Nil(t, err, i, " : ", x)
			err = x.Del(data)
			if 0 < len(d.err) {
				tt.NotNil(t, err, i, " : ", x)
				tt.Equal(t, d.err, err.Error(), i, " : ", x)
			} else {
				result := oj.JSON(data, &oj.Options{Sort: true})
				tt.Equal(t, d.expect, result, i, " : ", x)
			}
		}
		if !d.noNode {
			var p gen.Parser
			data, err = p.Parse([]byte(d.data))
			tt.Nil(t, err, i, " : ", x)
			err = x.Del(data)
			if 0 < len(d.err) {
				tt.NotNil(t, err, i, " : ", x)
				tt.Equal(t, d.err, err.Error(), i, " : ", x)
			} else {
				result := oj.JSON(data, &oj.Options{Sort: true})
				tt.Equal(t, d.expect, result, i, " : ", x)
			}
		}
	}
}

func TestExprDelOne(t *testing.T) {
	for i, d := range delOneTestData {
		if testing.Verbose() {
			fmt.Printf("... %d: %s\n", i, d.path)
		}
		x, err := jp.ParseString(d.path)
		tt.Nil(t, err, i, " : ", x)

		var data any
		if !d.noSimple {
			data, err = oj.ParseString(d.data)
			tt.Nil(t, err, i, " : ", x)
			err = x.DelOne(data)
			if 0 < len(d.err) {
				tt.NotNil(t, err, i, " : ", x)
				tt.Equal(t, d.err, err.Error(), i, " : ", x)
			} else {
				result := oj.JSON(data, &oj.Options{Sort: true})
				tt.Equal(t, d.expect, result, i, " : ", x)
			}
		}
		if !d.noNode {
			var p gen.Parser
			data, err = p.Parse([]byte(d.data))
			tt.Nil(t, err, i, " : ", x)
			err = x.DelOne(data)
			if 0 < len(d.err) {
				tt.NotNil(t, err, i, " : ", x)
				tt.Equal(t, d.err, err.Error(), i, " : ", x)
			} else {
				result := oj.JSON(data, &oj.Options{Sort: true})
				tt.Equal(t, d.expect, result, i, " : ", x)
			}
		}
	}
}

func TestExprDelOutOfRangeIsNoOp(t *testing.T) {
	// An out-of-range index matches nothing, so Del and DelOne leave the data
	// untouched instead of returning an error, just like a missing map key.
	// Set still reports an error for the same index.
	for _, tc := range []struct{ path, raw string }{
		{"$[1]", `[1]`},
		{"$[5]", `[1]`},
		{"$[5]", `[1,2]`},
		{"$[-5]", `[1]`},
		{"$[-5]", `[1,2]`},
		{"$[-9007199254740991]", `[1]`},
	} {
		path, raw := tc.path, tc.raw
		x := jp.MustParseString(path)
		data, err := oj.ParseString(raw)
		tt.Nil(t, err, path, " : ", raw)
		tt.Nil(t, x.Del(data), path, " : ", raw)
		tt.Equal(t, raw, oj.JSON(data, &oj.Options{Sort: true}), path, " : ", raw)
		data, err = oj.ParseString(raw)
		tt.Nil(t, err, path, " : ", raw)
		tt.Nil(t, x.DelOne(data), path, " : ", raw)
		tt.Equal(t, raw, oj.JSON(data, &oj.Options{Sort: true}), path, " : ", raw)
	}
}

func TestExprMustDel(t *testing.T) {
	data := map[string]any{"a": 1, "b": 2, "c": 3}
	tt.Panic(t, func() { jp.C("b").N(0).MustDel(data) })
}

func TestExprMustDelOne(t *testing.T) {
	data := map[string]any{"a": 1, "b": 2, "c": 3}
	tt.Panic(t, func() { jp.C("b").N(0).MustDelOne(data) })
}
