// Copyright (c) 2021, Peter Ohler, All rights reserved.

package sen_test

import (
	"fmt"
	"io"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/ohler55/ojg/oj"
	"github.com/ohler55/ojg/sen"
	"github.com/ohler55/ojg/tt"
)

type testHandler struct {
	buf []byte
}

func (h *testHandler) Null() {
	h.buf = append(h.buf, "null "...)
}

func (h *testHandler) Bool(v bool) {
	h.buf = append(h.buf, fmt.Sprintf("%t ", v)...)
}

func (h *testHandler) Int(v int64) {
	h.buf = append(h.buf, fmt.Sprintf("%d ", v)...)
}

func (h *testHandler) Float(v float64) {
	h.buf = append(h.buf, fmt.Sprintf("%g ", v)...)
}

func (h *testHandler) Number(v string) {
	h.buf = append(h.buf, fmt.Sprintf("%s ", v)...)
}

func (h *testHandler) String(v string) {
	h.buf = append(h.buf, fmt.Sprintf("%s ", v)...)
}

func (h *testHandler) ObjectStart() {
	h.buf = append(h.buf, '{')
	h.buf = append(h.buf, ' ')
}

func (h *testHandler) ObjectEnd() {
	h.buf = append(h.buf, '}')
	h.buf = append(h.buf, ' ')
}

func (h *testHandler) Key(v string) {
	h.buf = append(h.buf, fmt.Sprintf("%s: ", v)...)
}

func (h *testHandler) ArrayStart() {
	h.buf = append(h.buf, '[')
	h.buf = append(h.buf, ' ')
}

func (h *testHandler) ArrayEnd() {
	h.buf = append(h.buf, ']')
	h.buf = append(h.buf, ' ')
}

type tokeTest struct {
	src    string
	expect string
	err    string
}

func TestTokenizerParseBasic(t *testing.T) {
	toker := sen.Tokenizer{}
	h := testHandler{}
	src := `[true,null,123,12.3]{x:12345678901234567890}`
	err := toker.Parse([]byte(src), &h)
	tt.Nil(t, err)
	tt.Equal(t, "[ true null 123 12.3 ] { x: 12345678901234567890 } ", string(h.buf))

	h.buf = h.buf[:0]
	err = sen.Tokenize([]byte(src), &h)
	tt.Nil(t, err)
	tt.Equal(t, "[ true null 123 12.3 ] { x: 12345678901234567890 } ", string(h.buf))

	h.buf = h.buf[:0]
	toker.OnlyOne = true
	err = toker.Parse([]byte("[1, 2, 3]  "), &h)
	tt.Nil(t, err)
	tt.Equal(t, "[ 1 2 3 ] ", string(h.buf))

	err = toker.Parse([]byte("[1, 2, 3]  4"), &h)
	tt.NotNil(t, err)
}

func TestTokenizerLoad(t *testing.T) {
	toker := sen.Tokenizer{}
	h := testHandler{}
	err := toker.Load(strings.NewReader("\xef\xbb\xbf"+`[true,null,123,12.3]{x:3}`), &h)
	tt.Nil(t, err)
	tt.Equal(t, "[ true null 123 12.3 ] { x: 3 } ", string(h.buf))
}

func TestTokenizerLoadErrRead(t *testing.T) {
	h := oj.ZeroHandler{}
	r := tt.ShortReader{Max: 5, Content: []byte("[1, 2, 3, true, false]")}
	err := sen.TokenizeLoad(&r, &h)
	tt.NotNil(t, err)

	r = tt.ShortReader{Max: 5000, Content: []byte("[ 123" + strings.Repeat(",  123", 120) + "]")}
	err = sen.TokenizeLoad(&r, &h)
	tt.NotNil(t, err)
}

type eofReader int

func (r eofReader) Read(b []byte) (int, error) {
	b[0] = '['
	return 1, io.EOF
}

func TestTokenizerLoadEOF(t *testing.T) {
	h := oj.ZeroHandler{}
	toker := sen.Tokenizer{}
	err := toker.Load(eofReader(0), &h)
	tt.NotNil(t, err)

	err = toker.Load(eofReader(0), &h)
	tt.NotNil(t, err)
}

func TestTokenizerLoadMany(t *testing.T) {
	h := oj.ZeroHandler{}
	for i, s := range []string{
		// The read buffer is 4096 so force a buffer read in the middle of
		// reading a token.
		strings.Repeat(" ", 4094) + "null ",
		strings.Repeat(" ", 4094) + "true ",
		strings.Repeat(" ", 4094) + "false ",
		strings.Repeat(" ", 4094) + `{x:1}`,
		strings.Repeat(" ", 4095) + `"x"`,
		strings.Repeat(" ", 4095) + "xyz",
		strings.Repeat(" ", 4094) + "[xyz]",
		strings.Repeat(" ", 4094) + "[xyz[]]",
		strings.Repeat(" ", 4094) + "[xyz{}]",
		strings.Repeat(" ", 4092) + "{x:abc}",
		strings.Repeat(" ", 4094) + "abc// comment\n",
		strings.Repeat(" ", 4094) + "[abc\n  def]",
	} {
		toker := sen.Tokenizer{}
		err := toker.Load(strings.NewReader(s), &h)
		tt.Nil(t, err, i)
	}
}

func TestTokenizerDelim(t *testing.T) {
	h := testHandler{}
	toker := sen.Tokenizer{}
	err := toker.Load(strings.NewReader("1\x1e2\x1e[3]\x1e4"), &h)
	tt.Nil(t, err)
	tt.Equal(t, "1 2 [ 3 ] 4 ", string(h.buf))

	err = toker.Load(strings.NewReader("[\x1e1,\x1e2]"), &h)
	tt.NotNil(t, err)
	err = toker.Load(strings.NewReader("[1\x1e]"), &h)
	tt.NotNil(t, err)
}

func TestTokenizerLoadErrorPosition(t *testing.T) {
	// The read buffer is 4096 bytes. The column of an error must also count
	// the bytes of earlier reads, as Parse does.
	pad := strings.Repeat(" ", 5000)
	for i, d := range []struct {
		src    string
		expect string
	}{
		{src: "[" + pad + "}", expect: "unexpected object close at 1:5002"},
		{src: "[\n" + pad + "}", expect: "unexpected object close at 2:5001"},
		{src: "[" + pad[:4000] + "\n" + pad[:200] + "}", expect: "unexpected object close at 2:201"},
		{src: "\xef\xbb\xbf[" + pad + "}", expect: "unexpected object close at 1:5002"},
		{src: "[" + pad + "1.x]", expect: "invalid number at 1:5004"},
		{src: "[" + pad, expect: "not closed at 1:5002"},
		{src: "[\n }", expect: "unexpected object close at 2:2"},
		// The first read ends after the "[f" or the "[1".
		{src: pad[:4093] + "\n[f(1)]", expect: "unexpected character '(' at 2:3"},
		{src: pad[:4093] + "\n[f)]", expect: "unexpected character ')' at 2:3"},
		{src: pad[:4093] + "\n[1)2]", expect: "invalid number at 2:3"},
		{src: pad[:4093] + "\n[f:1]", expect: "unexpected character ':' at 2:3"},
	} {
		for _, mode := range []string{"Parse", "Load", "Load one byte"} {
			var toker sen.Tokenizer
			var err error
			switch mode {
			case "Parse":
				err = toker.Parse([]byte(d.src), &oj.ZeroHandler{})
			case "Load":
				err = toker.Load(strings.NewReader(d.src), &oj.ZeroHandler{})
			default:
				err = toker.Load(iotest.OneByteReader(strings.NewReader(d.src)), &oj.ZeroHandler{})
			}
			if err == nil || err.Error() != d.expect {
				t.Errorf("%d %s: expected %q, got %v", i, mode, d.expect, err)
			}
		}
	}
}

func TestTokenizerBlockComment(t *testing.T) {
	for _, d := range []tokeTest{
		{src: "[1 /**/ 2\n]", expect: "[ 1 2 ]"},
		{src: "[abc/* x */1/* y */2.5/***/]", expect: "[ abc 1 2.5 ]"},
		{src: "{a:/* x ** y * / 'z' ] */1 /* b:2 */ c:3}", expect: "{ a: 1 c: 3 }"},
		{src: "/** x\n * y *\n **/\n{a:1}", expect: "{ a: 1 }"},
		{src: "1/* x */2 // y\n/* z */", expect: "1 2"},
		{src: "[1 /* x\n * y *\n */ #]", err: "unexpected character '#' at 3:5"},
		{src: "[1 /* x *\n/ y */ 2]", expect: "[ 1 2 ]"},
		{src: "{a/* x */1}", err: "expected a colon, not '/' at 1:3"},
		{src: "[1 /* x ]", err: "not closed at 1:10"},
		{src: "1 /* x", err: "incomplete JSON at 1:7"},
		{src: "1 /* x *", err: "incomplete JSON at 1:9"},
	} {
		for i := 0; i <= len(d.src); i++ {
			h := testHandler{}
			err := sen.TokenizeLoad(io.MultiReader(strings.NewReader(d.src[:i]), strings.NewReader(d.src[i:])), &h)
			if 0 < len(d.expect) {
				tt.Nil(t, err, d.src, i)
				tt.Equal(t, d.expect, strings.TrimSpace(string(h.buf)), i, ": ", d.src)
			} else {
				tt.NotNil(t, err, d.src, i)
				tt.Equal(t, d.err, err.Error(), i, ": ", d.src)
			}
		}
	}
}

func TestTokenizerReuseAfterError(t *testing.T) {
	for _, src := range []string{`{a:1 #}`, `{a:"x" + "y"}`} {
		toker := sen.Tokenizer{}
		h := testHandler{}
		tt.NotNil(t, toker.Parse([]byte(src), &oj.ZeroHandler{}), src)
		tt.Nil(t, toker.Parse([]byte("[1]"), &h), src)
		tt.NotNil(t, toker.Load(strings.NewReader(src), &oj.ZeroHandler{}), src)
		tt.Nil(t, toker.Load(strings.NewReader("[2]"), &h), src)
		tt.Equal(t, "[ 1 ] [ 2 ] ", string(h.buf), src)
	}
}

func TestTokenizerMany(t *testing.T) {
	for i, d := range []tokeTest{
		{src: "null", expect: "null"},
		{src: "true", expect: "true"},
		{src: "false", expect: "false"},
		{src: "false \n ", expect: "false"},
		{src: "hello", expect: "hello"},
		{src: "hello ", expect: "hello"},
		{src: `"hello"`, expect: "hello"},
		{src: "[one two]", expect: "[ one two ]"},
		{src: "123", expect: "123"},
		{src: "-12.3", expect: "-12.3"},
		{src: "2e-7", expect: "2e-07"},
		{src: "0e5", expect: "0"},
		{src: "-0E-1 ", expect: "-0"},
		{src: "0e+5\n", expect: "0"},
		{src: "-12.5e-2", expect: "-0.125"},
		{src: "0", expect: "0"},
		{src: "0\n ", expect: "0"},
		{src: "-12.3 ", expect: "-12.3"},
		{src: "-12.3\n", expect: "-12.3"},
		{src: "-12.3e-5", expect: "-0.000123"},
		{src: "12.3e+5 ", expect: "1.23e+06"},
		{src: "12.3e+5\n ", expect: "1.23e+06"},
		{src: "12.3e+05\n ", expect: "1.23e+06"},
		{src: "12.3e-05\n ", expect: "0.000123"},
		{src: `12345678901234567890`, expect: "12345678901234567890"},
		{src: `9223372036854775807`, expect: "9223372036854775807"},
		{src: `9223372036854775808`, expect: "9223372036854775808"},
		{src: `-9223372036854775807`, expect: "-9223372036854775807"},
		{src: `-9223372036854775808`, expect: "-9223372036854775808"},
		{src: `18446744073709551615`, expect: "18446744073709551615"},
		{src: `18446744073709551616`, expect: "18446744073709551616"},
		{src: `19000000000000000000`, expect: "19000000000000000000"},
		{src: `1844674407370955161600000`, expect: "1844674407370955161600000"},
		{src: `[19000000000000000000,7]`, expect: "[ 19000000000000000000 7 ]"},
		{src: `{"a":19000000000000000000}`, expect: "{ a: 19000000000000000000 }"},
		{src: `19000000000000000000e9`, expect: "19000000000000000000e9"},
		{src: `18446744073709551616.5`, expect: "18446744073709551616.5"},
		{src: `0.9223372036854775808`, expect: "0.9223372036854775808"},
		{src: `-0.9223372036854775808`, expect: "-0.9223372036854775808"},
		{src: `1.2e1025`, expect: "1.2e1025"},
		{src: `-1.2e-1025`, expect: "-1.2e-1025"},
		{src: `12345678901234567890.321e66`, expect: "12345678901234567890.321e66"},
		{src: `321.12345678901234567890e66`, expect: "321.12345678901234567890e66"},
		{src: `12345678901234567890e-5`, expect: "12345678901234567890e-5"},
		{src: `321.12345678901234567890E-66`, expect: "321.12345678901234567890E-66"},
		{src: `12345678901234567890e-0`, expect: "12345678901234567890e-0"},
		{src: `321.123e2345`, expect: "321.123e2345"},
		{src: `1.7976931348623157e308`, expect: "1.7976931348623157e+308"},
		{src: `1e400`, expect: "1e400"},
		{src: `-1e400`, expect: "-1e400"},

		{src: "\xef\xbb\xbf\"xyz\"", expect: "xyz"},

		{src: "[]", expect: "[ ]"},
		{src: "[0,\ntrue , false,null]", expect: "[ 0 true false null ]"},
		{src: `[0.1e3,"x",-1,{}]`, expect: "[ 100 x -1 { } ]"},
		{src: "[1.2,0]", expect: "[ 1.2 0 ]"},
		{src: "[1.2e2,0.1]", expect: "[ 120 0.1 ]"},
		{src: "[1.2e2,0]", expect: "[ 120 0 ]"},
		{src: "[true]", expect: "[ true ]"},
		{src: "[true,false]", expect: "[ true false ]"},
		{src: "[[]]", expect: "[ [ ] ]"},
		{src: "[[true]]", expect: "[ [ true ] ]"},
		{src: `"x\t\n\"\b\f\r\u0041\\\/y"`, expect: "x\t\n\"\b\f\r\u0041\\/y"},
		{src: `"x\u004a\u004Ay"`, expect: "xJJy"},
		{src: `"x\uD83D\uDE00y"`, expect: "x\U0001F600y"},
		{src: `"\ud83d\ude00\ud834\udd1e"`, expect: "\U0001F600\U0001D11E"},
		{src: `{"\ud83d\ude00":1}`, expect: "{ \U0001F600: 1 }"},
		{src: `"\ud83d\ud83d\ude00"`, expect: "\uFFFD\U0001F600"},
		{src: `"\ud83d\ude00\ude00"`, expect: "\U0001F600\uFFFD"},
		{src: `"\ud83d"`, expect: "\uFFFD"},
		{src: `"\ude00"`, expect: "\uFFFD"},
		{src: `"\ud83dA\ude00"`, expect: "\uFFFDA\uFFFD"},
		{src: `"\ud83d\n\ude00"`, expect: "\uFFFD\n\uFFFD"},
		{src: `"\ud83d\u0041"`, expect: "\uFFFDA"},
		{src: `"\ude00\ud83d"`, expect: "\uFFFD\uFFFD"},
		{src: `["\ud83d","abc\ude00"]`, expect: "[ \uFFFD abc\uFFFD ]"},
		{src: `"x\ry"`, expect: "x\ry"},

		{src: "{}", expect: "{ }"},
		{src: `{"a\tbc":true}`, expect: "{ a\tbc: true }"},
		{src: `{x:null}`, expect: "{ x: null }"},
		{src: `{x:true}`, expect: "{ x: true }"},
		{src: `{x:false}`, expect: "{ x: false }"},
		{src: "{\"z\":0,\n\"z2\":0}", expect: "{ z: 0 z2: 0 }"},
		{src: `{"z":1.2,"z2":0}`, expect: "{ z: 1.2 z2: 0 }"},
		{src: `{"abc":{"def" :3}}`, expect: "{ abc: { def: 3 } }"},
		{src: `{"x":1.2e3,"y":true}`, expect: "{ x: 1200 y: true }"},
		{src: `{"abc": [{"x": {"y": [{"b": true}]},"z": 7}]}`, expect: "{ abc: [ { x: { y: [ { b: true } ] } z: 7 } ] }"},

		{src: "{}}", err: "unexpected object close at 1:3"},
		{src: "{ \n", err: "not closed at 2:1"},
		{src: "{}\n }", err: "unexpected object close at 2:2"},
		{src: "{]}", err: "unexpected array close at 1:2"},
		{src: "[}]", err: "unexpected object close at 1:2"},
		{src: "{\"a\" \n : 1]}", err: "unexpected array close at 2:5"},
		{src: `[1}]`, err: "unexpected object close at 1:3"},
		{src: `1]`, err: "unexpected array close at 1:2"},
		{src: `1}`, err: "unexpected object close at 1:2"},
		{src: `]`, err: "unexpected array close at 1:1"},
		{src: `[null x`, err: "not closed at 1:8"},
		{src: "{\n\"x\":1 ]", err: "unexpected array close at 2:7"},
		{src: `[1 }`, err: "unexpected object close at 1:4"},
		{src: `{"x"x}`, err: "expected a colon, not 'x' at 1:5"},
		{src: `-x`, err: "invalid number at 1:2"},
		{src: `0]`, err: "unexpected array close at 1:2"},
		{src: `0\n $`, err: "invalid number at 1:2"},
		{src: `0}`, err: "unexpected object close at 1:2"},
		{src: `0x`, err: "invalid number at 1:2"},
		{src: `1x`, err: "invalid number at 1:2"},
		{src: `1.x`, err: "invalid number at 1:3"},
		{src: `1.2x`, err: "invalid number at 1:4"},
		{src: `1.2ex`, err: "invalid number at 1:5"},
		{src: `1.2e+x`, err: "invalid number at 1:6"},
		{src: `0ex`, err: "invalid number at 1:3"},
		{src: `1.2e`, err: "incomplete JSON at 1:5"},
		{src: "1.2\n]", err: "unexpected array close at 2:1"},
		{src: `1.2]`, err: "unexpected array close at 1:4"},
		{src: `1.2}`, err: "unexpected object close at 1:4"},
		{src: `1.2e2]`, err: "unexpected array close at 1:6"},
		{src: `1.2e2}`, err: "unexpected object close at 1:6"},
		{src: `1.2e2x`, err: "invalid number at 1:6"},
		{src: "\"x\fy\"", err: "invalid JSON character 0x0c at 1:3"},
		{src: `"x\zy"`, err: "invalid JSON escape character '\\z' at 1:4"},
		{src: `"x\u004z"`, err: "invalid JSON unicode character 'z' at 1:8"},
		{src: `"\ud83d\uzzzz"`, err: "invalid JSON unicode character 'z' at 1:10"},
		{src: "\xef\xbb[]", err: "expected BOM at 1:3"},
		{src: "#x", err: "unexpected character '#' at 1:1"},
		{src: "x]", err: "unexpected array close at 1:2"},
		{src: "x}", err: "unexpected object close at 1:2"},
		{src: "x#", err: "unexpected character '#' at 1:2"},
		{src: "{x#:1}", err: "expected a colon, not '#' at 1:3"},
		{src: `{123}`, err: "expected a key at 1:5"},
		{src: `{123 }`, err: "expected a key at 1:5"},
		{src: `{123[}`, err: "expected a key at 1:5"},
		{src: `{{}}`, err: "expected a key at 1:2"},
		{src: `{123`, err: "not closed at 1:5"},
		{src: "{123\n", err: "expected a key at 1:5"},
		{src: `{123// comment`, err: "expected a key at 1:5"},
		{src: `{123{}}`, err: "expected a key at 1:5"},
		{src: `{[]]}`, err: "expected a key at 1:2"},
		{src: `[)]`, err: "unexpected character ')' at 1:2"},
		{src: `[0)1]`, err: "invalid number at 1:3"},
		{src: `[1.5)2]`, err: "invalid number at 1:5"},
		{src: `[1e2)3]`, err: "invalid number at 1:5"},
		{src: `["a" + "b"]`, err: "unexpected character '+' at 1:6"},

		{src: "[0 1,2]", expect: "[ 0 1 2 ]"},
		{src: "[0[1[2]]]", expect: "[ 0 [ 1 [ 2 ] ] ]"},

		{src: `{aaa:0 "bbb":"one" , c:2}`, expect: "{ aaa: 0 bbb: one c: 2 }"},
		{src: "{aaa\n:one b:\ntwo}", expect: "{ aaa: one b: two }"},
		{src: "[abc[x]]", expect: "[ abc [ x ] ]"},
		{src: "[abc{x:1}]", expect: "[ abc { x: 1 } ]"},
		{src: `{aaa:"bbb" "bbb":"one" , c:2}`, expect: "{ aaa: bbb bbb: one c: 2 }"},
		{src: `{aaa:"b\tb" x:2}`, expect: "{ aaa: b\tb x: 2 }"},
		{src: `{"it's":"it's"}`, expect: "{ it's: it's }"},
		{src: `['say "hi" now' 1]`, expect: `[ say "hi" now 1 ]`},

		{src: "[0{x:1}]", expect: "[ 0 { x: 1 } ]"},
		{src: "[1{x:1}]", expect: "[ 1 { x: 1 } ]"},
		{src: "[1.5{x:1}]", expect: "[ 1.5 { x: 1 } ]"},
		{src: "[1.5[1]]", expect: "[ 1.5 [ 1 ] ]"},
		{src: "[1.5e2{x:1}]", expect: "[ 150 { x: 1 } ]"},
		{src: "[1.5e2[1]]", expect: "[ 150 [ 1 ] ]"},

		{src: "[abc// a comment\n]", expect: "[ abc ]"},
		{src: "[123// a comment\n]", expect: "[ 123 ]"},
		{src: "[ // a comment\n  true\n]", expect: "[ true ]"},
		{src: "[\n  null // a comment\n  true\n]", expect: "[ null true ]"},
		{src: "[\n  null / a comment\n  true\n]", err: "unexpected character ' ' at 2:9"},
	} {
		if testing.Verbose() {
			fmt.Printf("... %d: %q\n", i, d.src)
		}
		h := testHandler{}
		err := sen.TokenizeString(d.src, &h)
		if 0 < len(d.expect) {
			tt.Nil(t, err, d.src)
			tt.Equal(t, d.expect, strings.TrimSpace(string(h.buf)), i, ": ", d.src)
		} else {
			tt.NotNil(t, err, d.src)
			tt.Equal(t, d.err, err.Error(), i, ": ", d.src)
		}
	}
}

// kindHandler shows whether a number was an int or a number.
type kindHandler struct {
	testHandler
}

func (h *kindHandler) Int(v int64) {
	h.buf = append(h.buf, fmt.Sprintf("int %d ", v)...)
}

func (h *kindHandler) Number(v string) {
	h.buf = append(h.buf, fmt.Sprintf("number %s ", v)...)
}

func TestTokenizerIntLimit(t *testing.T) {
	for _, d := range []tokeTest{
		{src: `9223372036854775807`, expect: "int 9223372036854775807"},
		{src: `9223372036854775808`, expect: "number 9223372036854775808"},
		{src: `-9223372036854775808`, expect: "int -9223372036854775808"},
		{src: `18446744073709551616`, expect: "number 18446744073709551616"},
		{src: `19000000000000000000`, expect: "number 19000000000000000000"},
		{src: `[9223372036854775807,19000000000000000000]`, expect: "[ int 9223372036854775807 number 19000000000000000000 ]"},
	} {
		h := kindHandler{}
		err := sen.TokenizeString(d.src, &h)
		tt.Nil(t, err, d.src)
		tt.Equal(t, d.expect, strings.TrimSpace(string(h.buf)), d.src)

		h = kindHandler{}
		err = sen.TokenizeLoad(iotest.OneByteReader(strings.NewReader(d.src)), &h)
		tt.Nil(t, err, d.src)
		tt.Equal(t, d.expect, strings.TrimSpace(string(h.buf)), d.src)
	}
}

func TestTokenizerFracLimit(t *testing.T) {
	for _, d := range []tokeTest{
		{src: `0.1234567890123456`, expect: "0.1234567890123456"},
		{src: `-0.012345678901234568`, expect: "-0.012345678901234568"},
		{src: `0.0012345678901234567`, expect: "0.0012345678901234567"},
		{src: `0.9223372036854775807`, expect: "0.9223372036854776"},
		{src: `0.00001234567890123456`, expect: "number 0.00001234567890123456"},
		{src: `0.23456789012345678901`, expect: "number 0.23456789012345678901"},
		{src: `-7.02345678901234567890e-5`, expect: "number -7.02345678901234567890e-5"},
		{src: `0.99999999999999999999`, expect: "number 0.99999999999999999999"},
		{src: `0.00000000000000000001`, expect: "number 0.00000000000000000001"},
		{src: `[3.000000000000000000000000000000000000000000000000000000000000000001,7]`,
			expect: "[ number 3.000000000000000000000000000000000000000000000000000000000000000001 int 7 ]"},
	} {
		h := kindHandler{}
		err := sen.TokenizeString(d.src, &h)
		tt.Nil(t, err, d.src)
		tt.Equal(t, d.expect, strings.TrimSpace(string(h.buf)), d.src)

		if !strings.Contains(d.expect, "number") {
			continue
		}
		// The number is the same wherever a read ends.
		for i := 1; i < len(d.src); i++ {
			h = kindHandler{}
			err = sen.TokenizeLoad(io.MultiReader(strings.NewReader(d.src[:i]), strings.NewReader(d.src[i:])), &h)
			tt.Nil(t, err, d.src, i)
			tt.Equal(t, d.expect, strings.TrimSpace(string(h.buf)), d.src, i)
		}
	}
}

func TestTokenizerSurrogatePairSplit(t *testing.T) {
	// The read buffer is 4096 so force a buffer read between the two escapes
	// and inside the second one.
	for _, pad := range []int{4089, 4086} {
		h := testHandler{}
		err := sen.TokenizeLoad(strings.NewReader(strings.Repeat(" ", pad)+`"\ud83d\ude00"`), &h)
		tt.Nil(t, err, pad)
		tt.Equal(t, "\U0001F600", strings.TrimSpace(string(h.buf)), pad)
	}
}

func TestTokenizerSurrogateReuse(t *testing.T) {
	// A high half left pending by an aborted tokenize must not pair with a
	// low half in the next one.
	toker := sen.Tokenizer{}
	h := testHandler{}
	err := toker.Parse([]byte(`"\ud83d`), &h)
	tt.NotNil(t, err)
	h = testHandler{}
	err = toker.Parse([]byte(`"abc\ude00"`), &h)
	tt.Nil(t, err)
	tt.Equal(t, "abc\uFFFD", strings.TrimSpace(string(h.buf)))

	err = toker.Load(strings.NewReader(`"\ud83d`), &h)
	tt.NotNil(t, err)
	h = testHandler{}
	err = toker.Load(strings.NewReader(`"abc\ude00"`), &h)
	tt.Nil(t, err)
	tt.Equal(t, "abc\uFFFD", strings.TrimSpace(string(h.buf)))
}

func TestTokenizerLoadSplitBOM(t *testing.T) {
	toker := sen.Tokenizer{}
	h := testHandler{}
	err := toker.Load(iotest.OneByteReader(strings.NewReader("\xef\xbb\xbf[true]")), &h)
	tt.Nil(t, err)
	tt.Equal(t, "[ true ] ", string(h.buf))
}

func TestTokenizerDecimalPointValidation(t *testing.T) {
	for _, src := range []string{"1.", "-0.", "[1.]", "[1.e5]", "[1.E+2]", `{a: 1.}`} {
		var h oj.ZeroHandler
		err := sen.Tokenize([]byte(src), &h)
		tt.NotNil(t, err, src)

		err = sen.TokenizeLoad(iotest.OneByteReader(strings.NewReader(src)), &h)
		tt.NotNil(t, err, src)
	}
	var h testHandler
	err := sen.TokenizeLoad(iotest.OneByteReader(strings.NewReader("[1.5, -0.25, 3.14e2]")), &h)
	tt.Nil(t, err)
	tt.Equal(t, "[ 1.5 -0.25 314 ] ", string(h.buf))

	// Force the decimal point onto the last byte of the 4096-byte read buffer.
	h = testHandler{}
	padded := strings.Repeat(" ", 4094) + "1.5"
	err = sen.TokenizeLoad(strings.NewReader(padded), &h)
	tt.Nil(t, err)
	tt.Equal(t, "1.5 ", string(h.buf))

	for _, suffix := range []string{"1.", "1.e5"} {
		var zh oj.ZeroHandler
		err = sen.TokenizeLoad(strings.NewReader(strings.Repeat(" ", 4094)+suffix), &zh)
		tt.NotNil(t, err, suffix)
	}
}

type testTokenHandler struct{}

func (testTokenHandler) Null()         {}
func (testTokenHandler) Bool(bool)     {}
func (testTokenHandler) Int(int64)     {}
func (testTokenHandler) Float(float64) {}
func (testTokenHandler) Number(string) {}
func (testTokenHandler) String(string) {}
func (testTokenHandler) ObjectStart()  {}
func (testTokenHandler) ObjectEnd()    {}
func (testTokenHandler) Key(string)    {}
func (testTokenHandler) ArrayStart()   {}
func (testTokenHandler) ArrayEnd()     {}

func TestTokenizerMissingObjectValue(t *testing.T) {
	var h testTokenHandler
	for _, src := range []string{"{a:}", "{a: }", "{a: 1, b:}", "{a: {b:}}"} {
		if err := sen.TokenizeString(src, h); err == nil {
			t.Errorf("TokenizeString(%q) succeeded, want error", src)
		}
	}
	if err := sen.TokenizeLoad(iotest.OneByteReader(strings.NewReader("{a}")), h); err == nil {
		t.Errorf("TokenizeLoad(%q) succeeded, want error", "{a}")
	}
	for _, src := range []string{"{}", "{a:1}", "{a:foo}", `{a:"x"}`, "{a:{}}", "{a:[]}"} {
		if err := sen.TokenizeString(src, h); err != nil {
			t.Errorf("TokenizeString(%q) unexpected error: %v", src, err)
		}
	}
}
