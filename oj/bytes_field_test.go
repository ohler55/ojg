package oj_test

import (
	"testing"

	"github.com/ohler55/ojg"
	"github.com/ohler55/ojg/oj"
	"github.com/ohler55/ojg/sen"
	"github.com/ohler55/ojg/tt"
)

func TestBytesFieldFollowsBytesAs(t *testing.T) {
	type Sample struct{ G []byte }
	sample := &Sample{G: []byte("hi")}

	for _, indent := range []int{0, 2} {
		asString := ojg.Options{BytesAs: ojg.BytesAsString, Indent: indent}
		asBase64 := ojg.Options{BytesAs: ojg.BytesAsBase64, Indent: indent}
		var back map[string]any

		for _, out := range []string{oj.JSON(sample, &asString), sen.String(sample, &asString)} {
			back = sen.MustParse([]byte(out)).(map[string]any)
			tt.Equal(t, "hi", back["g"], out)
		}
		for _, out := range []string{oj.JSON(sample, &asBase64), sen.String(sample, &asBase64)} {
			back = sen.MustParse([]byte(out)).(map[string]any)
			tt.Equal(t, "aGk=", back["g"], out)
		}
	}
}
