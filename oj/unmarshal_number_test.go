package oj_test

import (
	"encoding/json"
	"testing"

	"github.com/ohler55/ojg/oj"
	"github.com/ohler55/ojg/tt"
)

func TestUnmarshalNumberIntoJSONNumber(t *testing.T) {
	type Sample struct{ Y json.Number }

	for input, expected := range map[string]json.Number{
		`{"y":5}`:    "5",
		`{"y":-7}`:   "-7",
		`{"y":12.5}`: "12.5",
		`{"y":"8"}`:  "8",
	} {
		var sample Sample
		tt.Nil(t, oj.Unmarshal([]byte(input), &sample), input)
		tt.Equal(t, expected, sample.Y, input)
	}
}
