// Copyright (c) 2020, Peter Ohler, All rights reserved.

package jp_test

import (
	"fmt"
	"testing"

	"github.com/ohler55/ojg"
	"github.com/ohler55/ojg/alt"
	"github.com/ohler55/ojg/gen"
	"github.com/ohler55/ojg/jp"
	"github.com/ohler55/ojg/pretty"
	"github.com/ohler55/ojg/sen"
	"github.com/ohler55/ojg/tt"
)

type RemObj struct {
	Field any
}

var (
	pw = pretty.Writer{
		Options:  ojg.Options{Sort: true},
		Width:    80,
		MaxDepth: 5,
		SEN:      true,
	}

	remTestData = []*delData{
		{path: "key[2]", data: `{key:[1,2,3,4]}`, expect: `{key: [1 2 4]}`},
		{path: "@.key[2]", data: `{key:[1,2,3,4]}`, expect: `{key: [1 2 4]}`},
		{path: "$[1][2]", data: `[1 [1,2,3,4]]`, expect: `[1 [1 2 4]]`},
		{path: "$[1]", data: `[1,2,3,4]`, expect: `[1 3 4]`},
		{path: "@[1]", data: `[1,2,3,4]`, expect: `[1 3 4]`},
		{path: "key", data: `{key:[1,2,3,4]}`, expect: `{}`},
		{path: "key[*]", data: `{key:[1,2,3,4]}`, expect: `{key: []}`},
		{path: "key.gee", data: `{key:{gee:3}}`, expect: `{key: {}}`},
		{path: "*[0]", data: `{one:[1],two:[1,2]}`, expect: `{one: [] two: [2]}`},
		{path: "*[0]", data: `[[1],[1,2]]`, expect: `[[] [2]]`},
		{path: "key[0]", data: `[[1],[1,2]]`, expect: `[[1] [1 2]]`},
		{path: "one.two[2]", data: `{one:{two:[1,2,3,4]}}`, expect: `{one: {two: [1 2 4]}}`},
		{path: "one.two[2]", data: `{one:{two:2}}`, expect: `{one: {two: 2}}`},
		{path: "key[-2]", data: `{key:[1,2,3,4]}`, expect: `{key: [1 2 4]}`},
		{path: "[-1][-2]", data: `[1,2,[1,2,3,4]]`, expect: `[1 2 [1 2 4]]`},
		{path: "[0][-1][-2]", data: `[[1,2,[1,2,3,4]]]`, expect: `[[1 2 [1 2 4]]]`},
		{path: "*.two[*]", data: `{one:{two:[1,2,3,4]}}`, expect: `{one: {two: []}}`},
		{path: "*.two[*]", data: `{one:1}`, expect: `{one: 1}`},
		{path: "*.two.*", data: `{one:{two:{x:1 y:2}}}`, expect: `{one: {two: {}}}`},
		{path: "*[*][*]", data: `[[1,2,[1,2,3,4]]]`, expect: `[[1 2 []]]`},
		{path: "['a','b']['x','y'][1]", data: `{a:[] b:{x:[1,2,3]}}`, expect: `{a: [] b: {x: [1 3]}}`},
		{path: "[0,1][0,-1][1]", data: `[[[][1,2,3]]]`, expect: `[[[] [1 3]]]`},
		{path: "[1:4:2][1]", data: `[[][1,2,3][4,5][6,7][8,9]]`, expect: "[[] [1 3] [4 5] [6] [8 9]]"},
		{path: "[3:0:-2][1]", data: `[[][1,2,3][4,5][6,7][8,9]]`, expect: "[[] [1 3] [4 5] [6] [8 9]]"},
		{path: "[-4:-1:2][1]", data: `[[][1,2,3][4,5][6,7][8,9]]`, expect: "[[] [1 3] [4 5] [6] [8 9]]"},
		{path: "[-6:-1:2][1]", data: `[[][1,2,3][4,5][6,7][8,9]]`, expect: "[[] [1 2 3] [4] [6 7] [8 9]]"},
		{path: "[:3][1:4:2][1]", data: `[[[][1,2,3][4,5][6,7][8,9]]]`, expect: "[[[] [1 3] [4 5] [6] [8 9]]]"},
		{path: "[-1::-1][1:4:2][1]", data: `[[[][1,2,3][4,5][6,7][8,9]]]`, expect: "[[[] [1 3] [4 5] [6] [8 9]]]"},
		{path: "[?(@.x == 1)].y", data: `[{x:1 y:2}]`, expect: `[{x: 1}]`},
		{path: "[?(@[0] != 0)][?(@.x == 1)].y", data: `[[{x:1 y:2}]]`, expect: `[[{x: 1}]]`},
		{path: "['a','b']", data: `{a:1 b:2 c:3}`, expect: `{c: 3}`},
		{path: "[0]['a','b']", data: `[{a:1 b:2 c:3}]`, expect: `[{c: 3}]`},
		{path: "[1,2]", data: `[1,2,3]`, expect: `[1]`},
		{path: "[0][1,2]", data: `[[1,2,3]]`, expect: `[[1]]`},
		{path: "[0,-1]", data: `[1,2,3,4]`, expect: `[2 3]`},
		{path: "[0][-1,-3]", data: `[[1,2,3,4]]`, expect: `[[1 3]]`},
		{path: "[-5,1]", data: `[1,2,3,4]`, expect: `[1 3 4]`},
		{path: "[1:4:2]", data: `[0,1,2,3,4,5]`, expect: "[0 2 4 5]"},
		{path: "[0][1:4:2]", data: `[[0,1,2,3,4,5]]`, expect: "[[0 2 4 5]]"},
		{path: "[-3:-6:-2]", data: `[0,1,2,3,4,5]`, expect: "[0 2 4 5]"},
		{path: "[0][-3:-6:-2]", data: `[[0,1,2,3,4,5]]`, expect: "[[0 2 4 5]]"},
		{path: "[7:8]", data: `[0,1,2,3,4,5]`, expect: "[0 1 2 3 4 5]"},
		{path: "[0][7:8]", data: `[[0,1,2,3,4,5]]`, expect: "[[0 1 2 3 4 5]]"},
		{path: "[?(@.x < 3)]", data: `[{x:1}{x:2}{x:3}]`, expect: `[{x: 3}]`},
		{path: "[0][?(@.x < 3)]", data: `[[{x:1}{x:2}{x:3}]]`, expect: `[[{x: 3}]]`},
		{path: "[?(@.x < 3)]", data: `{a:{x:1} b:{x:2} c:{x:3}}`, expect: `{c: {x: 3}}`},
		{path: "[0][?(@.x < 3)]", data: `[{a:{x:1} b:{x:2} c:{x:3}}]`, expect: `[{c: {x: 3}}]`},
	}
	remOneTestData = []*delData{
		{path: "key[2]", data: "{key:[1,2,3,4]}", expect: "{key: [1 2 4]}"},
		{path: "*[1]", data: "[[0,1,2][3,2,1]]", expect: "[[0 2] [3 2 1]]"},
		{path: "*[*]", data: "[[0,1,2][3,2,1]]", expect: "[[1 2] [3 2 1]]"},
		{path: "@[*][1]", data: "[[0,1,2][3,2,1]]", expect: "[[0 2] [3 2 1]]"},
		{path: "*[*]", data: "{one:[1,2]}", expect: "{one: [2]}"},
		{path: "*.*", data: "{one:{two: 2 three: 3}}", expect: "{one: {two: 2}}"},
		{path: "[1:3:2][1]", data: `[[][1,2,3][4,5][6,7][8,9]]`, expect: "[[] [1 3] [4 5] [6 7] [8 9]]"},
		{path: "[3:1:-2][1]", data: `[[][1,2,3][4,5][6,7][8,9]]`, expect: "[[] [1 2 3] [4 5] [6] [8 9]]"},
		{path: "[-4:-2:2][1]", data: `[[][1,2,3][4,5][6,7][8,9]]`, expect: "[[] [1 3] [4 5] [6 7] [8 9]]"},
		{path: "[-6:-2:2][1]", data: `[[][1,2,3][4,5][6,7][8,9]]`, expect: "[[] [1 2 3] [4] [6 7] [8 9]]"},
		{path: "[:3][1:4:2][1]", data: `[[[][1,2,3][4,5][6,7][8,9]]]`, expect: "[[[] [1 3] [4 5] [6 7] [8 9]]]"},
		{path: "[-1::-1][1:4:2][1]", data: `[[[][1,2,3][4,5][6,7][8,9]]]`, expect: "[[[] [1 3] [4 5] [6 7] [8 9]]]"},
		{path: "[0][1:9:2][1:4:2]", data: `[[[][1,2,3][4,5][6,7][8,9]]]`, expect: "[[[] [1 3] [4 5] [6 7] [8 9]]]"},
		{path: "[1:3:2][-9:4:2]", data: `[[][1,2,3][4,5][6,7][8,9]]`, expect: "[[] [2 3] [4 5] [6 7] [8 9]]"},

		{path: "@[2]", data: `[1,2,3,4]`, expect: `[1 2 4]`},
		{path: "$[2]", data: `[1,2,3,4]`, expect: `[1 2 4]`},
		{path: "$[1][2]", data: `[1 [1,2,3,4]]`, expect: `[1 [1 2 4]]`},
		{path: "['a','b']['x','y'][1]", data: `{a:[] b:{x:[1,2,3]}}`, expect: `{a: [] b: {x: [1 3]}}`},
		{path: "[0,1][0,-1][1]", data: `[[[][1,2,3]]]`, expect: `[[[] [1 3]]]`},
		{path: "[?(@.x == 1)].y", data: `[{x:1 y:2}]`, expect: `[{x: 1}]`},
		{path: "['a','b']", data: `{a:1 b:2 c:3}`, expect: `{b: 2 c: 3}`},
		{path: "[0]['a','b']", data: `[{a:1 b:2 c:3}]`, expect: `[{b: 2 c: 3}]`},
		{path: "[1,2]", data: `[1,2,3]`, expect: `[1 3]`},
		{path: "[0][1,2]", data: `[[1,2,3]]`, expect: `[[1 3]]`},
		{path: "[-1]", data: `[1,2,3]`, expect: `[1 2]`},
		{path: "[-1,-2]", data: `[1,2,3,4]`, expect: `[1 2 4]`},
		{path: "[0][-1,-5]", data: `[[1,2,3,4]]`, expect: `[[1 2 3]]`},
		{path: "[1:3:2]", data: `[0,1,2,3,4,5]`, expect: "[0 2 3 4 5]"},
		{path: "[-3:-5:-2]", data: `[0,1,2,3,4,5]`, expect: "[0 1 2 4 5]"},
		{path: "[0][1:3:2]", data: `[[0,1,2,3,4,5]]`, expect: "[[0 2 3 4 5]]"},
		{path: "[?(@.x < 3)]", data: `[{x:1}{x:2}{x:3}]`, expect: `[{x: 2} {x: 3}]`},
		{path: "[0][?(@.x < 3)]", data: `[[{x:1}{x:2}{x:3}]]`, expect: `[[{x: 2} {x: 3}]]`},
		{path: "[?(@.x < 3)]", data: `{a:{x:1} b:{x:2} c:{x:3}}`, expect: `{b: {x: 2} c: {x: 3}}`},
		{path: "[0][?(@.x < 3)]", data: `[{a:{x:1} b:{x:2} c:{x:3}}]`, expect: `[{b: {x: 2} c: {x: 3}}]`},
	}
)

func TestExprRemoveAll(t *testing.T) {
	for i, d := range remTestData {
		if testing.Verbose() {
			fmt.Printf("... %d: %s\n", i, d.path)
		}
		x, err := jp.ParseString(d.path)
		tt.Nil(t, err, i, " : ", x)

		var data any
		var out any
		if !d.noSimple {
			data, err = sen.Parse([]byte(d.data))
			tt.Nil(t, err, i, " : ", x)
			out, err = x.Remove(data)
			if 0 < len(d.err) {
				tt.NotNil(t, err, i, " : ", x)
				tt.Equal(t, d.err, err.Error(), i, " : ", x)
			} else {
				result := string(pw.Encode(out))
				tt.Equal(t, d.expect, result, i, " : ", x)
			}
		}
		if !d.noNode {
			data, err = sen.Parse([]byte(d.data))
			tt.Nil(t, err, i, " : ", x)
			data = alt.Generify(data)
			out = x.MustRemove(data)
			if 0 < len(d.err) {
				tt.NotNil(t, err, i, " : ", x)
				tt.Equal(t, d.err, err.Error(), i, " gen: ", x)
			} else {
				result := string(pw.Encode(out))
				tt.Equal(t, d.expect, result, i, " gen: ", x)
			}
		}
	}
}

func TestExprRemoveOne(t *testing.T) {
	for i, d := range remOneTestData {
		if testing.Verbose() {
			fmt.Printf("... %d: %s\n", i, d.path)
		}
		x, err := jp.ParseString(d.path)
		tt.Nil(t, err, i, " : ", x)

		var data any
		var out any
		if !d.noSimple {
			data, err = sen.Parse([]byte(d.data))
			tt.Nil(t, err, i, " : ", x)
			out, err = x.RemoveOne(data)
			if 0 < len(d.err) {
				tt.NotNil(t, err, i, " : ", x)
				tt.Equal(t, d.err, err.Error(), i, " : ", x)
			} else {
				result := string(pw.Encode(out))
				tt.Equal(t, d.expect, result, i, " : ", x)
			}
		}
		if !d.noNode {
			data, err = sen.Parse([]byte(d.data))
			tt.Nil(t, err, i, " : ", x)
			data = alt.Generify(data)
			out = x.MustRemoveOne(data)
			if 0 < len(d.err) {
				tt.NotNil(t, err, i, " : ", x)
				tt.Equal(t, d.err, err.Error(), i, " gen: ", x)
			} else {
				result := string(pw.Encode(out))
				tt.Equal(t, d.expect, result, i, " gen: ", x)
			}
		}
	}
}

func TestExprRemoveReflect(t *testing.T) {
	x, err := jp.ParseString("field[1]")
	tt.Nil(t, err)
	obj := &RemObj{Field: []any{1, 2, 3, 4}}
	result := x.MustRemove(obj)
	tt.Equal(t, "{field: [1 3 4]}", string(pw.Encode(result)))
	tt.Equal(t, "{field: [1 3 4]}", string(pw.Encode(obj)))

	obj = &RemObj{Field: []any{1, 2, 3, 4}}
	result = x.MustRemoveOne(obj)
	tt.Equal(t, "{field: [1 3 4]}", string(pw.Encode(result)))
	tt.Equal(t, "{field: [1 3 4]}", string(pw.Encode(obj)))

	x, err = jp.ParseString("field[1][0]")
	tt.Nil(t, err)
	obj = &RemObj{Field: []any{1, []any{2, 3}, 4}}
	result = x.MustRemove(obj)
	tt.Equal(t, "{field: [1 [3] 4]}", string(pw.Encode(result)))
	tt.Equal(t, "{field: [1 [3] 4]}", string(pw.Encode(obj)))

	x, err = jp.ParseString("field[1][0]")
	tt.Nil(t, err)
	obj = &RemObj{Field: 3}
	result = x.MustRemove(obj)
	tt.Equal(t, "{field: 3}", string(pw.Encode(result)))
	tt.Equal(t, "{field: 3}", string(pw.Encode(obj)))
}

func TestExprRemoveOneMap(t *testing.T) {
	x, err := jp.ParseString("*.two")
	tt.Nil(t, err)
	data := sen.MustParse([]byte("{one:{two:2} two:{two:4}}"))
	var result any
	result, err = x.RemoveOne(data)
	tt.Nil(t, err)
	// No telling what order items are removed from a map nor can the print
	// order be counted on to be consistent so just verify there is only one
	// match on the result and the original data.
	tt.Equal(t, 1, len(x.Get(result)))
	tt.Equal(t, 1, len(x.Get(data)))
}

func TestExprRemoveOneFail(t *testing.T) {
	x, err := jp.ParseString("..")
	tt.Nil(t, err)
	data := sen.MustParse([]byte("{one:[0,1,2] two:[3,2,1]}"))
	_, err = x.RemoveOne(data)
	tt.NotNil(t, err)
}

func TestExprRemoveFail(t *testing.T) {
	x, err := jp.ParseString("")
	tt.Nil(t, err)
	data := sen.MustParse([]byte("{one:[0,1,2] two:[3,2,1]}"))
	_, err = x.Remove(data)
	tt.NotNil(t, err)
}

func TestExprRemoveChildReflect(t *testing.T) {
	x, err := jp.ParseString("obj.field[1]")
	tt.Nil(t, err)
	data := map[string]any{"obj": &RemObj{Field: []any{1, 2, 3, 4}}}
	result := x.MustRemove(data)
	tt.Equal(t, "{obj: {field: [1 3 4]}}", string(pw.Encode(result)))
	tt.Equal(t, "{obj: {field: [1 3 4]}}", string(pw.Encode(data)))
}

func TestExprRemoveChildReflectReflect(t *testing.T) {
	x, err := jp.ParseString("field.field[1]")
	tt.Nil(t, err)
	data := &RemObj{Field: &RemObj{Field: []any{1, 2}}}
	result := x.MustRemove(data)
	tt.Equal(t, "{field: {field: [1]}}", string(pw.Encode(result)))
	tt.Equal(t, "{field: {field: [1]}}", string(pw.Encode(data)))
}

func TestExprRemoveNthReflect(t *testing.T) {
	x, err := jp.ParseString("[1].field[1]")
	tt.Nil(t, err)
	data := []*RemObj{{}, {Field: []any{1, 2}}}
	result := x.MustRemove(data)
	tt.Equal(t, "[{field: null} {field: [1]}]", string(pw.Encode(result)))
	tt.Equal(t, "[{field: null} {field: [1]}]", string(pw.Encode(data)))

	data = []*RemObj{{}, {Field: []any{1, 2}}}
	result = x.MustRemoveOne(data)
	tt.Equal(t, "[{field: null} {field: [1]}]", string(pw.Encode(result)))
	tt.Equal(t, "[{field: null} {field: [1]}]", string(pw.Encode(data)))
}

func TestExprRemoveNthReflectLast(t *testing.T) {
	x, err := jp.ParseString("[1].one.two")
	tt.Nil(t, err)
	data := []map[string]any{{}, {"one": map[string]any{"two": 2}}}
	result := x.MustRemove(data)
	tt.Equal(t, "[{} {one: {}}]", string(pw.Encode(result)))
	tt.Equal(t, "[{} {one: {}}]", string(pw.Encode(data)))
}

func TestExprRemoveNthReflectLastMap(t *testing.T) {
	x, err := jp.ParseString("@[1].one")
	tt.Nil(t, err)
	data := []map[string]int{{}, {"one": 1, "two": 2}}
	result := x.MustRemove(data)
	tt.Equal(t, "[{} {two: 2}]", string(pw.Encode(result)))
	tt.Equal(t, "[{} {two: 2}]", string(pw.Encode(data)))
}

func TestExprRemoveNthReflectLastSlice(t *testing.T) {
	x, err := jp.ParseString("@[1][-2]")
	tt.Nil(t, err)
	data := [][]int{{}, {1, 2, 3}}
	result := x.MustRemove(data)
	tt.Equal(t, "[[] [1 3]]", string(pw.Encode(result)))
	tt.Equal(t, "[[] [1 3]]", string(pw.Encode(data)))

	data = [][]int{{}, {1, 2, 3}}
	result = x.MustRemoveOne(data)
	tt.Equal(t, "[[] [1 3]]", string(pw.Encode(result)))
	tt.Equal(t, "[[] [1 3]]", string(pw.Encode(data)))
}

func TestExprRemoveWildReflectMap(t *testing.T) {
	x, err := jp.ParseString("*.field[1]")
	tt.Nil(t, err)
	data := map[string]any{"one": &RemObj{Field: []any{1, 2}}}
	result := x.MustRemove(data)
	tt.Equal(t, "{one: {field: [1]}}", string(pw.Encode(result)))
	tt.Equal(t, "{one: {field: [1]}}", string(pw.Encode(data)))

	x, err = jp.ParseString("one.*")
	tt.Nil(t, err)
	data = map[string]any{"one": map[string]int{"x": 1, "y": 2}}
	result = x.MustRemove(data)
	tt.Equal(t, "{one: {}}", string(pw.Encode(result)))
	tt.Equal(t, "{one: {}}", string(pw.Encode(data)))

	data = map[string]any{"one": map[string]int{"x": 1, "y": 2}}
	result = x.MustRemoveOne(data)
	tt.Equal(t, "{one: {y: 2}}", string(pw.Encode(result)))
	tt.Equal(t, "{one: {y: 2}}", string(pw.Encode(data)))
}

func TestExprRemoveWildReflectSlice(t *testing.T) {
	x, err := jp.ParseString("*.field[1]")
	tt.Nil(t, err)
	data := []any{&RemObj{Field: []any{1, 2}}}
	result := x.MustRemove(data)
	tt.Equal(t, "[{field: [1]}]", string(pw.Encode(result)))
	tt.Equal(t, "[{field: [1]}]", string(pw.Encode(data)))

	x, err = jp.ParseString("[0][*]")
	tt.Nil(t, err)
	data = []any{[]int{1, 2}}
	result = x.MustRemove(data)
	tt.Equal(t, "[[]]", string(pw.Encode(result)))
	tt.Equal(t, "[[]]", string(pw.Encode(data)))

	data = []any{[]int{1, 2}}
	result = x.MustRemoveOne(data)
	tt.Equal(t, "[[2]]", string(pw.Encode(result)))
	tt.Equal(t, "[[2]]", string(pw.Encode(data)))
}

func TestExprRemoveNthNodeInSimple(t *testing.T) {
	x, err := jp.ParseString("@[1][-2]")
	tt.Nil(t, err)
	data := []any{[]any{}, gen.Array{gen.Int(1), gen.Int(2), gen.Int(3)}}
	result := x.MustRemove(data)
	tt.Equal(t, "[[] [1 3]]", string(pw.Encode(result)))
	tt.Equal(t, "[[] [1 3]]", string(pw.Encode(data)))
}

func TestExprRemoveWildReflectWildSlice(t *testing.T) {
	x, err := jp.ParseString("[*][1]")
	tt.Nil(t, err)
	data := [][]int{{}, {1, 2, 3}}
	result := x.MustRemove(data)
	tt.Equal(t, "[[] [1 3]]", string(pw.Encode(result)))
	tt.Equal(t, "[[] [1 3]]", string(pw.Encode(data)))

	data = [][]int{{}, {1, 2, 3}}
	result = x.MustRemoveOne(data)
	tt.Equal(t, "[[] [1 3]]", string(pw.Encode(result)))
	tt.Equal(t, "[[] [1 3]]", string(pw.Encode(data)))
}

func TestExprRemoveWildReflectWildMap(t *testing.T) {
	x, err := jp.ParseString("*[1]")
	tt.Nil(t, err)
	data := map[string][]int{"one": {}, "two": {1, 2, 3}}
	result := x.MustRemove(data)
	tt.Equal(t, "{one: [] two: [1 3]}", string(pw.Encode(result)))
	tt.Equal(t, "{one: [] two: [1 3]}", string(pw.Encode(data)))

	data = map[string][]int{"one": {4, 5}, "two": {1, 2, 3}}
	result = x.MustRemoveOne(data)
	tt.Equal(t, "{one: [4] two: [1 2 3]}", string(pw.Encode(result)))
	tt.Equal(t, "{one: [4] two: [1 2 3]}", string(pw.Encode(data)))

	x, err = jp.ParseString("[*].*[1]")
	tt.Nil(t, err)
	data2 := []map[string][]int{{"one": {4, 5}, "two": {1, 2, 3}}}
	result = x.MustRemoveOne(data2)
	tt.Equal(t, "[{one: [4] two: [1 2 3]}]", string(pw.Encode(result)))
	tt.Equal(t, "[{one: [4] two: [1 2 3]}]", string(pw.Encode(data2)))

	x, err = jp.ParseString("[*][0][1]")
	tt.Nil(t, err)
	data3 := [][]any{{[]any{1, 2, 3}}}
	result = x.MustRemoveOne(data3)
	tt.Equal(t, "[[[1 3]]]", string(pw.Encode(result)))
	tt.Equal(t, "[[[1 3]]]", string(pw.Encode(data3)))

	data4 := []int{1, 2, 3}
	result = x.MustRemoveOne(data4)
	tt.Equal(t, "[1 2 3]", string(pw.Encode(result)))
	tt.Equal(t, "[1 2 3]", string(pw.Encode(data4)))
}

func TestExprRemoveWildArrayInSimple(t *testing.T) {
	x, err := jp.ParseString("[1][*]")
	tt.Nil(t, err)
	data := []any{[]any{}, gen.Array{gen.Int(1), gen.Int(2), gen.Int(3)}}
	result := x.MustRemove(data)
	tt.Equal(t, "[[] []]", string(pw.Encode(result)))
	tt.Equal(t, "[[] []]", string(pw.Encode(data)))

	data = []any{[]any{}, gen.Array{gen.Int(1), gen.Int(2), gen.Int(3)}}
	result = x.MustRemoveOne(data)
	tt.Equal(t, "[[] [2 3]]", string(pw.Encode(result)))
	tt.Equal(t, "[[] [2 3]]", string(pw.Encode(data)))
}

func TestExprRemoveWildObjectInSimple(t *testing.T) {
	x, err := jp.ParseString("[1].*")
	tt.Nil(t, err)
	data := []any{[]any{}, gen.Object{"one": gen.Int(1), "two": gen.Int(2), "three": gen.Int(3)}}
	result := x.MustRemove(data)
	tt.Equal(t, "[[] {}]", string(pw.Encode(result)))
	tt.Equal(t, "[[] {}]", string(pw.Encode(data)))

	data = []any{[]any{}, gen.Object{"one": gen.Int(1), "two": gen.Int(2), "three": gen.Int(3)}}
	result = x.MustRemoveOne(data)
	tt.Equal(t, "[[] {three: 3 two: 2}]", string(pw.Encode(result)))
	tt.Equal(t, "[[] {three: 3 two: 2}]", string(pw.Encode(data)))
}

func TestExprRemoveDescent(t *testing.T) {
	x, err := jp.ParseString("..[1]")
	tt.Nil(t, err)
	data := sen.MustParse([]byte(`[[1,2,[1,2,3,4]]]`))
	tt.Panic(t, func() { _ = x.MustRemove(data) })

	x, err = jp.ParseString("$..")
	tt.Nil(t, err)
	tt.Panic(t, func() { _ = x.MustRemove(data) })
}

func TestExprRemoveEmptyExpr(t *testing.T) {
	x, err := jp.ParseString("")
	tt.Nil(t, err)
	data := []any{}
	tt.Panic(t, func() { _ = x.MustRemove(data) })
	tt.Panic(t, func() { _ = x.MustRemoveOne(data) })
}

func TestExprRemoveUnionReflectMap(t *testing.T) {
	x, err := jp.ParseString("['a','b'].field[0]")
	tt.Nil(t, err)
	data := map[string]any{"a": &RemObj{Field: []any{1, 2, 3}}}
	result := x.MustRemove(data)
	tt.Equal(t, "{a: {field: [2 3]}}", string(pw.Encode(result)))
	tt.Equal(t, "{a: {field: [2 3]}}", string(pw.Encode(data)))

	x, err = jp.ParseString("['field','x'][0]")
	tt.Nil(t, err)
	data2 := &RemObj{Field: []any{1, 2, 3}}
	result = x.MustRemove(data2)
	tt.Equal(t, "{field: [2 3]}", string(pw.Encode(result)))
	tt.Equal(t, "{field: [2 3]}", string(pw.Encode(data2)))

	x, err = jp.ParseString("['field','x'][0][1]")
	tt.Nil(t, err)
	data2 = &RemObj{Field: []any{[]any{1, 2, 3}}}
	result = x.MustRemove(data2)
	tt.Equal(t, "{field: [[1 3]]}", string(pw.Encode(result)))
	tt.Equal(t, "{field: [[1 3]]}", string(pw.Encode(data2)))

	x, err = jp.ParseString("['x','field']['field','x'][1]")
	tt.Nil(t, err)
	data2 = &RemObj{Field: &RemObj{Field: []any{1, 2, 3}}}
	result = x.MustRemove(data2)
	tt.Equal(t, "{field: {field: [1 3]}}", string(pw.Encode(result)))
	tt.Equal(t, "{field: {field: [1 3]}}", string(pw.Encode(data2)))

	data2 = &RemObj{Field: &RemObj{Field: []any{1, 2, 3}}}
	result = x.MustRemoveOne(data2)
	tt.Equal(t, "{field: {field: [1 3]}}", string(pw.Encode(result)))
	tt.Equal(t, "{field: {field: [1 3]}}", string(pw.Encode(data2)))

	x, err = jp.ParseString("['a','c']")
	tt.Nil(t, err)
	data3 := map[string][]any{"a": {1}, "b": {2}, "c": {3}}
	result = x.MustRemove(data3)
	tt.Equal(t, "{b: [2]}", string(pw.Encode(result)))
	tt.Equal(t, "{b: [2]}", string(pw.Encode(data3)))

	data3 = map[string][]any{"a": {1}, "b": {2}, "c": {3}}
	result = x.MustRemoveOne(data3)
	tt.Equal(t, "{b: [2] c: [3]}", string(pw.Encode(result)))
	tt.Equal(t, "{b: [2] c: [3]}", string(pw.Encode(data3)))
}

func TestExprRemoveUnionReflectSlice(t *testing.T) {
	x, err := jp.ParseString("[0,2].field[0]")
	tt.Nil(t, err)
	data := []any{&RemObj{Field: []any{1, 2, 3}}}
	result := x.MustRemove(data)
	tt.Equal(t, "[{field: [2 3]}]", string(pw.Encode(result)))
	tt.Equal(t, "[{field: [2 3]}]", string(pw.Encode(data)))

	data2 := []*RemObj{{Field: []any{1, 2, 3}}}
	result = x.MustRemove(data2)
	tt.Equal(t, "[{field: [2 3]}]", string(pw.Encode(result)))
	tt.Equal(t, "[{field: [2 3]}]", string(pw.Encode(data2)))

	x, err = jp.ParseString("[0,-1][1]")
	tt.Nil(t, err)
	data3 := [][]any{{1, 2, 3}, {4, 5, 6}}
	result = x.MustRemove(data3)
	tt.Equal(t, "[[1 3] [4 6]]", string(pw.Encode(result)))
	tt.Equal(t, "[[1 3] [4 6]]", string(pw.Encode(data3)))

	data3 = [][]any{{1, 2, 3}, {4, 5, 6}}
	result = x.MustRemoveOne(data3)
	tt.Equal(t, "[[1 3] [4 5 6]]", string(pw.Encode(result)))
	tt.Equal(t, "[[1 3] [4 5 6]]", string(pw.Encode(data3)))

	x, err = jp.ParseString("[0,2][0,1][1]")
	tt.Nil(t, err)
	data4 := [][]any{{[]any{1, 2, 3}}}
	result = x.MustRemove(data4)
	tt.Equal(t, "[[[1 3]]]", string(pw.Encode(result)))
	tt.Equal(t, "[[[1 3]]]", string(pw.Encode(data4)))

	x, err = jp.ParseString("[0,2]")
	tt.Nil(t, err)
	data4 = [][]any{{1}, {2}, {3}}
	result = x.MustRemove(data4)
	tt.Equal(t, "[[2]]", string(pw.Encode(result)))
	tt.Equal(t, "[[1] [2] [3]]", string(pw.Encode(data4))) // should be unchanged

	data4 = [][]any{{1}, {2}, {3}}
	result = x.MustRemoveOne(data4)
	tt.Equal(t, "[[2] [3]]", string(pw.Encode(result)))
	tt.Equal(t, "[[1] [2] [3]]", string(pw.Encode(data4))) // should be unchanged

	x, err = jp.ParseString("[0,-1]")
	tt.Nil(t, err)
	data4 = [][]any{{1}, {2}, {3}}
	result = x.MustRemove(data4)
	tt.Equal(t, "[[2]]", string(pw.Encode(result)))

	x, err = jp.ParseString("[-1,-2]")
	tt.Nil(t, err)
	data4 = [][]any{{1}, {2}, {3}}
	result = x.MustRemoveOne(data4)
	tt.Equal(t, "[[1] [3]]", string(pw.Encode(result)))
}

func TestExprRemoveSliceReflect(t *testing.T) {
	x, err := jp.ParseString("[0:3].field[0]")
	tt.Nil(t, err)
	data := []*RemObj{{Field: []any{1, 2, 3}}}
	result := x.MustRemove(data)
	tt.Equal(t, "[{field: [2 3]}]", string(pw.Encode(result)))
	tt.Equal(t, "[{field: [2 3]}]", string(pw.Encode(data)))

	data2 := []map[string]any{{"field": []any{1, 2, 3}}}
	result = x.MustRemove(data2)
	tt.Equal(t, "[{field: [2 3]}]", string(pw.Encode(result)))
	tt.Equal(t, "[{field: [2 3]}]", string(pw.Encode(data2)))

	x, err = jp.ParseString("[0:3][0]")
	tt.Nil(t, err)
	data3 := [][]any{{1, 2, 3}, {4, 5, 6}}
	result = x.MustRemove(data3)
	tt.Equal(t, "[[2 3] [5 6]]", string(pw.Encode(result)))
	tt.Equal(t, "[[2 3] [5 6]]", string(pw.Encode(data3)))

	data3 = [][]any{{1, 2, 3}, {4, 5, 6}}
	result = x.MustRemoveOne(data3)
	tt.Equal(t, "[[2 3] [4 5 6]]", string(pw.Encode(result)))
	tt.Equal(t, "[[2 3] [4 5 6]]", string(pw.Encode(data3)))

	x, err = jp.ParseString("[-1:-3:-1][0]")
	tt.Nil(t, err)
	data3 = [][]any{{1, 2, 3}, {4, 5, 6}}
	result = x.MustRemove(data3)
	tt.Equal(t, "[[2 3] [5 6]]", string(pw.Encode(result)))
	tt.Equal(t, "[[2 3] [5 6]]", string(pw.Encode(data3)))

	data3 = [][]any{{1, 2, 3}, {4, 5, 6}}
	result = x.MustRemoveOne(data3)
	tt.Equal(t, "[[1 2 3] [5 6]]", string(pw.Encode(result)))
	tt.Equal(t, "[[1 2 3] [5 6]]", string(pw.Encode(data3)))

	x, err = jp.ParseString("[3:][0]")
	tt.Nil(t, err)
	data3 = [][]any{{1, 2, 3}, {4, 5, 6}}
	result = x.MustRemove(data3)
	tt.Equal(t, "[[1 2 3] [4 5 6]]", string(pw.Encode(result)))
	tt.Equal(t, "[[1 2 3] [4 5 6]]", string(pw.Encode(data3)))

	x, err = jp.ParseString("[1:3]")
	tt.Nil(t, err)
	data3 = [][]any{{1}, {2}, {3}, {4}}
	result = x.MustRemove(data3)
	tt.Equal(t, "[[1] [4]]", string(pw.Encode(result)))

	data3 = [][]any{{1}, {2}, {3}, {4}}
	result = x.MustRemoveOne(data3)
	tt.Equal(t, "[[1] [3] [4]]", string(pw.Encode(result)))

	x, err = jp.ParseString("[-2:-4:-1]")
	tt.Nil(t, err)
	data3 = [][]any{{1}, {2}, {3}, {4}}
	result = x.MustRemove(data3)
	tt.Equal(t, "[[1] [4]]", string(pw.Encode(result)))

	data3 = [][]any{{1}, {2}, {3}, {4}}
	result = x.MustRemoveOne(data3)
	tt.Equal(t, "[[1] [2] [4]]", string(pw.Encode(result)))

	x, err = jp.ParseString("[5:6]")
	tt.Nil(t, err)
	data3 = [][]any{{1}, {2}, {3}, {4}}
	result = x.MustRemove(data3)
	tt.Equal(t, "[[1] [2] [3] [4]]", string(pw.Encode(result)))

	data3 = [][]any{{1}, {2}, {3}, {4}}
	result = x.MustRemoveOne(data3)
	tt.Equal(t, "[[1] [2] [3] [4]]", string(pw.Encode(result)))
}

func TestExprRemoveFilterSlice(t *testing.T) {
	x, err := jp.ParseString("[?(@.x == 1)].y")
	tt.Nil(t, err)
	data := []map[string]any{{"x": 1, "y": 2}}
	result := x.MustRemove(data)
	tt.Equal(t, "[{x: 1}]", string(pw.Encode(result)))
	tt.Equal(t, "[{x: 1}]", string(pw.Encode(data)))

	data = []map[string]any{{"x": 1, "y": 2}}
	result = x.MustRemoveOne(data)
	tt.Equal(t, "[{x: 1}]", string(pw.Encode(result)))
	tt.Equal(t, "[{x: 1}]", string(pw.Encode(data)))

	x, err = jp.ParseString("[?(@.x < 3)]")
	tt.Nil(t, err)
	data = []map[string]any{{"x": 1}, {"x": 2}, {"x": 3}}
	result = x.MustRemove(data)
	tt.Equal(t, "[{x: 3}]", string(pw.Encode(result)))

	data = []map[string]any{{"x": 1}, {"x": 2}, {"x": 3}}
	result = x.MustRemoveOne(data)
	tt.Equal(t, "[{x: 2} {x: 3}]", string(pw.Encode(result)))
}

func TestExprRemoveFilterMap(t *testing.T) {
	x, err := jp.ParseString("[?(@.x == 1)].y")
	tt.Nil(t, err)
	data := map[string]map[string]any{"a": {"x": 1, "y": 2}, "b": {"x": 1, "y": 3}}
	result := x.MustRemove(data)
	tt.Equal(t, "{a: {x: 1} b: {x: 1}}", string(pw.Encode(result)))
	tt.Equal(t, "{a: {x: 1} b: {x: 1}}", string(pw.Encode(data)))

	data = map[string]map[string]any{"a": {"x": 1, "y": 2}, "b": {"x": 1, "y": 3}}
	result = x.MustRemoveOne(data)
	tt.Equal(t, "{a: {x: 1} b: {x: 1 y: 3}}", string(pw.Encode(result)))
	tt.Equal(t, "{a: {x: 1} b: {x: 1 y: 3}}", string(pw.Encode(data)))

	x, err = jp.ParseString("[?(@.x < 3)]")
	tt.Nil(t, err)
	data = map[string]map[string]any{"a": {"x": 1}, "b": {"x": 2}, "c": {"x": 3}}
	result = x.MustRemove(data)
	tt.Equal(t, "{c: {x: 3}}", string(pw.Encode(result)))

	data = map[string]map[string]any{"a": {"x": 1}, "b": {"x": 2}, "c": {"x": 3}}
	result = x.MustRemoveOne(data)
	tt.Equal(t, "{b: {x: 2} c: {x: 3}}", string(pw.Encode(result)))
}

func TestExprRemoveIndexedFilter(t *testing.T) {
	x := jp.MustParseString("$[2][?@ > 11]")

	data := indexedData()
	result := x.MustRemove(data)
	tt.Equal(t, 11, jp.N(2).N(0).First(result))
	tt.Equal(t, false, jp.N(2).N(1).Has(result))
	tt.Equal(t, false, jp.N(2).N(2).Has(result))

	data = indexedData()
	result = x.MustRemoveOne(data)
	tt.Equal(t, 11, jp.N(2).N(0).First(result))
	tt.Equal(t, 13, jp.N(2).N(1).First(result))
	tt.Equal(t, false, jp.N(2).N(2).Has(result))
}

func TestExprRemoveIndexedNth(t *testing.T) {
	x := jp.MustParseString("$[2][1]")
	data := indexedData()
	result := x.MustRemove(data)
	tt.Equal(t, 11, jp.N(2).N(0).First(result))
	tt.Equal(t, 13, jp.N(2).N(1).First(result))
	tt.Equal(t, false, jp.N(2).N(2).Has(result))

	x = jp.MustParseString("$[2][-1]")
	data = indexedData()
	result = x.MustRemove(data)
	tt.Equal(t, 11, jp.N(2).N(0).First(result))
	tt.Equal(t, 12, jp.N(2).N(1).First(result))
	tt.Equal(t, false, jp.N(2).N(2).Has(result))
}

func TestExprRemoveIndexedSlice(t *testing.T) {
	x := jp.MustParseString("$[2][0:2]") // first two
	data := indexedData()
	result := x.MustRemove(data)
	tt.Equal(t, 13, jp.N(2).N(0).First(result))
	tt.Equal(t, false, jp.N(2).N(1).Has(result))
	tt.Equal(t, false, jp.N(2).N(2).Has(result))
	data = indexedData()
	result = x.MustRemoveOne(data)
	tt.Equal(t, 12, jp.N(2).N(0).First(result))
	tt.Equal(t, 13, jp.N(2).N(1).First(result))
	tt.Equal(t, false, jp.N(2).N(2).Has(result))

	x = jp.MustParseString("$[2][-2:]") // last two
	data = indexedData()
	result = x.MustRemove(data)
	tt.Equal(t, 11, jp.N(2).N(0).First(result))
	tt.Equal(t, false, jp.N(2).N(1).Has(result))
	tt.Equal(t, false, jp.N(2).N(2).Has(result))
	data = indexedData()
	result = x.MustRemoveOne(data)
	tt.Equal(t, 11, jp.N(2).N(0).First(result))
	tt.Equal(t, 13, jp.N(2).N(1).First(result))
	tt.Equal(t, false, jp.N(2).N(2).Has(result))

	x = jp.MustParseString("$[2][999:-999]") // end less than start
	data = indexedData()
	result = x.MustRemove(data)
	tt.Equal(t, 11, jp.N(2).N(0).First(result))
	tt.Equal(t, 12, jp.N(2).N(1).First(result))
	tt.Equal(t, 13, jp.N(2).N(2).First(result))
	data = indexedData()
	result = x.MustRemoveOne(data)
	tt.Equal(t, 11, jp.N(2).N(0).First(result))
	tt.Equal(t, 12, jp.N(2).N(1).First(result))
	tt.Equal(t, 13, jp.N(2).N(2).First(result))
}

func TestExprRemoveOneIndexedReverseSlice(t *testing.T) {
	x := jp.MustParseString("$[2][::-2]")
	result := x.MustRemoveOne(indexedData())
	tt.Equal(t, 11, jp.N(2).N(0).First(result))
	tt.Equal(t, 12, jp.N(2).N(1).First(result))
	tt.Equal(t, false, jp.N(2).N(2).Has(result))
}

func TestExprRemoveIndexedUnion(t *testing.T) {
	x := jp.MustParseString("$[2][0,1]")

	data := indexedData()
	result := x.MustRemove(data)
	tt.Equal(t, 13, jp.N(2).N(0).First(result))
	tt.Equal(t, false, jp.N(2).N(1).Has(result))
	tt.Equal(t, false, jp.N(2).N(2).Has(result))

	data = indexedData()
	result = x.MustRemoveOne(data)
	tt.Equal(t, 12, jp.N(2).N(0).First(result))
	tt.Equal(t, 13, jp.N(2).N(1).First(result))
	tt.Equal(t, false, jp.N(2).N(2).Has(result))

	x = jp.MustParseString("$[2][0,-1]")
	data = indexedData()
	result = x.MustRemove(data)
	tt.Equal(t, 12, jp.N(2).N(0).First(result))
	tt.Equal(t, false, jp.N(2).N(1).Has(result))

	x = jp.MustParseString("$[2][-1,-2]")
	data = indexedData()
	result = x.MustRemoveOne(data)
	tt.Equal(t, 11, jp.N(2).N(0).First(result))
	tt.Equal(t, 13, jp.N(2).N(1).First(result))
	tt.Equal(t, false, jp.N(2).N(2).Has(result))
}

func TestExprRemoveIndexedWild(t *testing.T) {
	x := jp.MustParseString("$[2][*]")

	data := indexedData()
	result := x.MustRemove(data)
	tt.Equal(t, false, jp.N(2).N(0).Has(result))
	tt.Equal(t, false, jp.N(2).N(1).Has(result))
	tt.Equal(t, false, jp.N(2).N(2).Has(result))

	data = indexedData()
	result = x.MustRemoveOne(data)
	tt.Equal(t, 12, jp.N(2).N(0).First(result))
	tt.Equal(t, 13, jp.N(2).N(1).First(result))
	tt.Equal(t, false, jp.N(2).N(2).Has(result))
}

func TestExprRemoveKeyedChild(t *testing.T) {
	x := jp.MustParseString("$.b")

	data := keyedData()
	result := x.MustRemove(data)
	tt.Equal(t, false, jp.C("b").Has(result))
}

func TestExprRemoveOneKeyedChild(t *testing.T) {
	x := jp.MustParseString("$[*].b")
	for _, one := range []bool{true, false} {
		data := []any{
			&keyed{ordered: ordered{entries: []*entry{{key: "a", value: 1}}}},
			&keyed{ordered: ordered{entries: []*entry{{key: "a", value: 2}, {key: "b", value: nil}}}},
			&keyed{ordered: ordered{entries: []*entry{{key: "a", value: 3}, {key: "b", value: 4}}}},
			map[string]any{"a": 4, "b": 5},
		}
		// The first element has no b, so the first match is in the second.
		if one {
			x.MustRemoveOne(data)
			tt.Equal(t, []any{4, 5}, x.Get(data))
		} else {
			x.MustRemove(data)
			tt.Equal(t, []any{}, x.Get(data))
		}
		tt.Equal(t, []any{1, 2, 3, 4}, jp.MustParseString("$[*].a").Get(data))
	}
}

func TestExprRemoveKeyedFilter(t *testing.T) {
	x := jp.MustParseString("$.c[?@ > 11]")

	data := keyedData()
	result := x.MustRemove(data)
	tt.Equal(t, true, jp.C("c").C("c1").Has(result))
	tt.Equal(t, false, jp.C("c").C("c2").Has(result))
	tt.Equal(t, false, jp.C("c").C("c3").Has(result))

	data = keyedData()
	result = x.MustRemoveOne(data)
	tt.Equal(t, true, jp.C("c").C("c1").Has(result))
	tt.Equal(t, false, jp.C("c").C("c2").Has(result))
	tt.Equal(t, true, jp.C("c").C("c3").Has(result))
}

func TestExprRemoveKeyedUnion(t *testing.T) {
	x := jp.MustParseString("$.c['c1', 'c2']")

	data := keyedData()
	result := x.MustRemove(data)
	tt.Equal(t, false, jp.C("c").C("c1").Has(result))
	tt.Equal(t, false, jp.C("c").C("c2").Has(result))
	tt.Equal(t, true, jp.C("c").C("c3").Has(result))

	data = keyedData()
	result = x.MustRemoveOne(data)
	tt.Equal(t, false, jp.C("c").C("c1").Has(result))
	tt.Equal(t, true, jp.C("c").C("c2").Has(result))
	tt.Equal(t, true, jp.C("c").C("c3").Has(result))
}

func TestExprRemoveKeyedWild(t *testing.T) {
	x := jp.MustParseString("$.c[*]")

	data := keyedData()
	result := x.MustRemove(data)
	tt.Equal(t, false, jp.C("c").C("c1").Has(result))
	tt.Equal(t, false, jp.C("c").C("c2").Has(result))
	tt.Equal(t, false, jp.C("c").C("c3").Has(result))

	data = keyedData()
	result = x.MustRemoveOne(data)
	tt.Equal(t, false, jp.C("c").C("c1").Has(result))
	tt.Equal(t, true, jp.C("c").C("c2").Has(result))
	tt.Equal(t, true, jp.C("c").C("c3").Has(result))
}

func TestExprRemoveFilterRoot(t *testing.T) {
	x := jp.MustParseString("$.a[?(@ == $.x)]")
	for _, d := range []struct{ a, one, all any }{
		{a: []any{1, 2, 3, 2}, one: "[1 3 2]", all: "[1 3]"},
		{a: []int{1, 2, 3, 2}, one: "[1 3 2]", all: "[1 3]"},
		{a: gen.Array{gen.Int(1), gen.Int(2), gen.Int(2)}, one: "[1 2]", all: "[1]"},
		{a: map[string]any{"p": 1, "q": 2, "r": 2}, one: "{p: 1 r: 2}", all: "{p: 1}"},
		{a: map[string]int{"p": 1, "q": 2, "r": 2}, one: "{p: 1 r: 2}", all: "{p: 1}"},
		{a: gen.Object{"p": gen.Int(1), "q": gen.Int(2), "r": gen.Int(2)}, one: "{p: 1 r: 2}", all: "{p: 1}"},
	} {
		data := map[string]any{"x": 2, "a": d.a}
		result := x.MustRemoveOne(data)
		tt.Equal(t, d.one, string(pw.Encode(jp.C("a").First(result))), "%T", d.a)

		result, err := x.Remove(result)
		tt.Nil(t, err)
		tt.Equal(t, d.all, string(pw.Encode(jp.C("a").First(result))), "%T", d.a)
	}
	for _, a := range []any{keyedData(), indexedData()} {
		data := map[string]any{"x": 2, "a": a}
		tt.Equal(t, true, x.Has(data))
		tt.Equal(t, false, x.Has(x.MustRemoveOne(data)))
	}
	for _, a := range []any{keyedData(), indexedData()} {
		data := map[string]any{"x": 2, "a": a}
		tt.Equal(t, false, x.Has(x.MustRemove(data)))
	}

	// None of the elements has an x member of its own.
	x = jp.MustParseString("$.a[?($.x == @.x)]")
	data := map[string]any{"x": 2, "a": []any{map[string]any{"b": 1}}}
	tt.Equal(t, "{a: [{b: 1}] x: 2}", string(pw.Encode(x.MustRemove(data))))
	tt.Equal(t, "{a: [{b: 1}] x: 2}", string(pw.Encode(x.MustRemoveOne(data))))
}

func TestExprRemoveFilterRootMember(t *testing.T) {
	// The filter matches all members, no matter which one is removed first.
	x := jp.MustParseString("$[?($.a == 1)]")
	for _, data := range []any{
		map[string]any{"a": 1, "b": 2, "c": 3},
		map[string]int{"a": 1, "b": 2, "c": 3},
		gen.Object{"a": gen.Int(1), "b": gen.Int(2), "c": gen.Int(3)},
	} {
		tt.Equal(t, "{}", string(pw.Encode(x.MustRemove(data))), "%T", data)
	}
	data := keyedData()
	tt.Equal(t, 0, len(x.MustRemove(data).(*keyed).entries))
}

func TestExprRemoveTypedArray(t *testing.T) {
	for _, tc := range []struct {
		path   string
		expect string
	}{
		{"$.a[0]", "{a: [2 3]}"},
		{"$.a[-1]", "{a: [1 2]}"},
		{"$.a[0:2]", "{a: [3]}"},
		{"$.a[*]", "{a: []}"},
		{"$.a[0,2]", "{a: [2]}"},
		{"$.a[?(@ > 1)]", "{a: [1]}"},
	} {
		x := jp.MustParseString(tc.path)
		data := map[string]any{"a": [3]int{1, 2, 3}}
		tt.Equal(t, tc.expect, string(pw.Encode(x.MustRemove(data))), tc.path)
	}
	for _, tc := range []struct {
		path   string
		expect string
	}{
		{"$.a[0:2]", "{a: [2 3]}"},
		{"$.a[*]", "{a: [2 3]}"},
		{"$.a[0,2]", "{a: [2 3]}"},
		{"$.a[?(@ > 1)]", "{a: [1 3]}"},
	} {
		x := jp.MustParseString(tc.path)
		data := map[string]any{"a": [3]int{1, 2, 3}}
		tt.Equal(t, tc.expect, string(pw.Encode(x.MustRemoveOne(data))), tc.path)
	}
}

func TestExprRemoveOneOrder(t *testing.T) {
	for _, d := range []struct {
		path   string
		expect string
	}{
		{path: "$[*][0][0]", expect: "[[[]] [[2]] [[3]]]"},
		{path: "$[:][0][0]", expect: "[[[]] [[2]] [[3]]]"},
		{path: "$[::-1][0][0]", expect: "[[[1]] [[2]] [[]]]"},
		{path: "$[0,1,2][0][0]", expect: "[[[]] [[2]] [[3]]]"},
	} {
		x := jp.MustParseString(d.path)
		for _, data := range []any{
			[]any{[]any{[]any{1}}, []any{[]any{2}}, []any{[]any{3}}},
			gen.Array{
				gen.Array{gen.Array{gen.Int(1)}},
				gen.Array{gen.Array{gen.Int(2)}},
				gen.Array{gen.Array{gen.Int(3)}},
			},
			[][][]int{{{1}}, {{2}}, {{3}}},
		} {
			tt.Equal(t, d.expect, string(pw.Encode(x.MustRemoveOne(data))), "%s on a %T", d.path, data)
		}
	}
}
