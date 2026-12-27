package oj_test

import (
	"testing"

	"github.com/ohler55/ojg"
	"github.com/ohler55/ojg/oj"
	"github.com/ohler55/ojg/sen"
	"github.com/ohler55/ojg/tt"
)

func TestBytesFieldRoundTrip(t *testing.T) {
	type Sample struct{ G []byte }
	sample := &Sample{G: []byte{1, 2, 255}}

	for _, indent := range []int{0, 2} {
		asString := ojg.Options{BytesAs: ojg.BytesAsString, Indent: indent}
		asBase64 := ojg.Options{BytesAs: ojg.BytesAsBase64, Indent: indent}
		for _, opts := range []*ojg.Options{&asString, &asBase64} {
			json := oj.JSON(sample, opts)
			var jsonBack Sample
			tt.Nil(t, oj.Unmarshal([]byte(json), &jsonBack))
			tt.Equal(t, sample.G, jsonBack.G, json)

			s := sen.String(sample, opts)
			var senBack Sample
			tt.Nil(t, sen.Unmarshal([]byte(s), &senBack))
			tt.Equal(t, sample.G, senBack.G, s)
		}

		for _, out := range []string{oj.JSON(sample, &asBase64), sen.String(sample, &asBase64)} {
			back := sen.MustParse([]byte(out)).(map[string]any)
			tt.Equal(t, "AQL/", back["g"], out)
		}
	}
}
