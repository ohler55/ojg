// Copyright (c) 2021, Peter Ohler, All rights reserved.

package sen_test

import (
	"testing"

	"github.com/ohler55/ojg/alt"
	"github.com/ohler55/ojg/sen"
	"github.com/ohler55/ojg/tt"
)

func TestUnmarshal(t *testing.T) {
	var obj map[string]any
	src := `{x:3}`
	err := sen.Unmarshal([]byte(src), &obj)
	tt.Nil(t, err)
	tt.Equal(t, src, sen.String(obj))

	obj = nil
	p := sen.Parser{}
	err = p.Unmarshal([]byte(src), &obj)
	tt.Nil(t, err)
	tt.Equal(t, src, sen.String(obj))

	obj = nil
	err = p.Unmarshal([]byte(src), &obj, &alt.Recomposer{})
	tt.Nil(t, err)
	tt.Equal(t, src, sen.String(obj))
}

func TestUnmarshalBytes(t *testing.T) {
	var b struct{ Data []byte }
	tt.Nil(t, sen.Unmarshal([]byte(`{data:"aGk="}`), &b))
	tt.Equal(t, "hi", string(b.Data))

	b.Data = nil
	p := sen.Parser{}
	tt.Nil(t, p.Unmarshal([]byte(`{data:"aGk="}`), &b))
	tt.Equal(t, "hi", string(b.Data))
}

func TestUnmarshalIntToString(t *testing.T) {
	var out struct{ S string }
	tt.Nil(t, sen.Unmarshal([]byte(`{s:65}`), &out))
	tt.Equal(t, "A", out.S)
}
