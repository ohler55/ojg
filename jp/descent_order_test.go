// Copyright (c) 2026, Peter Ohler, All rights reserved.

package jp_test

import (
	"testing"

	"github.com/ohler55/ojg/alt"
	"github.com/ohler55/ojg/jp"
	"github.com/ohler55/ojg/oj"
	"github.com/ohler55/ojg/tt"
)

func TestGetDescentDocumentOrder(t *testing.T) {
	// A value comes before its descendants and array elements come in order
	// (RFC 9535 section 2.5.2.2), the same order Locate reports paths in.
	for _, d := range []struct {
		path   string
		data   string
		expect string
	}{
		{path: "$..[1]", data: `{"o": [0, 1, [2, 3]]}`, expect: "[1,3]"},
		{path: "$..*", data: `{"o": [{"a": "b"}]}`, expect: `[[{"a":"b"}],{"a":"b"},"b"]`},
		{path: "$..a", data: `[{"a": 1, "b": [{"a": 2}]}, {"a": 3}]`, expect: "[1,2,3]"},
		{path: "$..[?(@.x)]", data: `[{"x": 1}, {"c": {"x": 2}}, {"x": 3}]`, expect: `[{"x":1},{"x":3},{"x":2}]`},
		{path: "$.a..b[0]", data: `{"a": [{"b": [1]}, [{"b": [2]}], {"b": [3]}]}`, expect: "[1,2,3]"},
	} {
		x := jp.MustParseString(d.path)
		data := oj.MustParseString(d.data)
		tt.Equal(t, d.expect, oj.JSON(x.Get(data)), d.path)
		tt.Equal(t, d.expect, oj.JSON(x.GetNodes(alt.Generify(data))), d.path)

		var located []any
		for _, loc := range x.Locate(data, 0) {
			located = append(located, loc.First(data))
		}
		tt.Equal(t, d.expect, oj.JSON(located), d.path)
		tt.Equal(t, oj.JSON(located[0]), oj.JSON(x.First(data)), d.path)
		tt.Equal(t, oj.JSON(located[0]), oj.JSON(x.FirstNode(alt.Generify(data))), d.path)
	}
}
