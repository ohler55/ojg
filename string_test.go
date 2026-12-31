// Copyright (c) 2021, Peter Ohler, All rights reserved.

package ojg_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/ohler55/ojg"
	"github.com/ohler55/ojg/sen"
	"github.com/ohler55/ojg/tt"
)

func TestStringJSON(t *testing.T) {
	type Data struct {
		src      string
		expect   string
		htmlSafe bool
	}
	for i, td := range []*Data{
		{src: "abc", expect: `"abc"`},
		{src: "a\tbc", expect: `"a\tbc"`},
		{src: "a<b>c", expect: `"a<b>c"`},
		{src: "a<b>c", expect: `"a\u003cb\u003ec"`, htmlSafe: true},
		{src: "a 𝄢 note", expect: `"a 𝄢 note"`},
		{src: "a\u001ec", expect: `"a\u001ec"`},
		{src: "a\u2028b\u2029c", expect: `"a\u2028b\u2029c"`},
		{src: "abc\ufffd", expect: `"abc\ufffd"`},
	} {
		var buf []byte
		buf = ojg.AppendJSONString(buf, td.src, td.htmlSafe)
		tt.Equal(t, td.expect, string(buf), i, ": ", td.src)
	}
}

func TestStringSEN(t *testing.T) {
	type Data struct {
		src      string
		expect   string
		htmlSafe bool
	}
	for i, td := range []*Data{
		{src: "abc", expect: `abc`},
		{src: "", expect: `""`},
		{src: "a\tbc", expect: "\"a\tbc\""},
		{src: "a\"bc", expect: `"a\"bc"`},
		{src: "a<b>c", expect: `a<b>c`},
		{src: "a<b>c", expect: `"a\u003cb\u003ec"`, htmlSafe: true},
		{src: "a 𝄢 note", expect: `"a 𝄢 note"`},
		{src: "a\u001ec", expect: `"a\u001ec"`},
		{src: "a\u2028b\u2029c", expect: `"a\u2028b\u2029c"`},
		{src: "abc\ufffd", expect: `"abc\ufffd"`},
		{src: "-1", expect: `"-1"`},
		{src: "-abc", expect: `"-abc"`},
		{src: "+abc", expect: `"+abc"`},
		{src: "-", expect: `"-"`},
		{src: "+", expect: `"+"`},
		{src: "null", expect: `"null"`},
		{src: "true", expect: `"true"`},
		{src: "false", expect: `"false"`},
		{src: "\ufeffx", expect: "\"\ufeffx\""},
		{src: "\uf8ffx", expect: "\"\uf8ffx\""},
		{src: "a-b", expect: `a-b`},
		{src: "a+b", expect: `a+b`},
		{src: "a`b", expect: "\"a`b\""},
		{src: "`abc", expect: "\"`abc\""},
	} {
		var buf []byte
		buf = ojg.AppendSENString(buf, td.src, td.htmlSafe)
		tt.Equal(t, td.expect, string(buf), i, ": ", td.src)
	}
}

func TestStringSENLoneSignRoundTrip(t *testing.T) {
	// A lone sign written as a value must be quoted, otherwise SEN writes an
	// operator where a value belongs and the document does not parse back.
	for _, want := range []string{"-", "+"} {
		out := sen.String(want)
		tt.Equal(t, `"`+want+`"`, out, want)
		got, err := sen.Parse([]byte(out))
		tt.Nil(t, err, out)
		tt.Equal(t, want, got, out)
	}
}

func TestKeyString(t *testing.T) {
	tt.Equal(t, "quux", ojg.KeyString(reflect.ValueOf("quux")))
	tt.Equal(t, "123", ojg.KeyString(reflect.ValueOf(123)))
}

type textKey string

func (k textKey) MarshalText() ([]byte, error) {
	return []byte("text " + string(k)), nil
}

func TestKeyStringTextMarshaler(t *testing.T) {
	when := time.Date(2026, time.January, 2, 3, 4, 5, 6, time.UTC)
	tt.Equal(t, "2026-01-02T03:04:05.000000006Z", ojg.KeyString(reflect.ValueOf(when)))
	tt.Equal(t, "2026-01-02T03:04:05.000000006Z", ojg.KeyString(reflect.ValueOf(&when)))
	tt.Equal(t, "<nil>", ojg.KeyString(reflect.ValueOf((*time.Time)(nil))))

	// The key type can be an interface.
	for key, expect := range map[any]string{
		when:              "2026-01-02T03:04:05.000000006Z",
		(*time.Time)(nil): "<nil>",
		textKey("abc"):    "abc",
	} {
		for _, kv := range reflect.ValueOf(map[any]bool{key: true}).MapKeys() {
			tt.Equal(t, expect, ojg.KeyString(kv))
		}
	}

	// MarshalText only supports years up to 9999.
	when = time.Date(10000, time.January, 2, 3, 4, 5, 0, time.UTC)
	tt.Equal(t, "10000-01-02 03:04:05 +0000 UTC", ojg.KeyString(reflect.ValueOf(when)))
}

func TestStringSENKey(t *testing.T) {
	type Data struct {
		src      string
		expect   string
		htmlSafe bool
	}
	for i, td := range []*Data{
		{src: "abc", expect: `abc`},
		{src: "null", expect: `null`},
		{src: "true", expect: `true`},
		{src: "false", expect: `false`},
		{src: "-1", expect: `"-1"`},
		{src: "\ufeffx", expect: "\ufeffx"},
	} {
		var buf []byte
		buf = ojg.AppendSENKey(buf, td.src, td.htmlSafe)
		tt.Equal(t, td.expect, string(buf), i, ": ", td.src)
	}
}
