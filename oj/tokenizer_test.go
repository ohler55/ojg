// Copyright (c) 2021, Peter Ohler, All rights reserved.

package oj_test

import (
	"fmt"
	"io"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/ohler55/ojg/jp"
	"github.com/ohler55/ojg/oj"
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

func TestTokenizerParseBasic(t *testing.T) {
	toker := oj.Tokenizer{}
	h := testHandler{}
	src := `[true,null,123,12.3]{"x":12345678901234567890}`
	err := toker.Parse([]byte(src), &h)
	tt.Nil(t, err)
	tt.Equal(t, "[ true null 123 12.3 ] { x: 12345678901234567890 } ", string(h.buf))

	h.buf = h.buf[:0]
	err = toker.Parse([]byte(src), &h)
	tt.Nil(t, err)
	tt.Equal(t, "[ true null 123 12.3 ] { x: 12345678901234567890 } ", string(h.buf))

	h.buf = h.buf[:0]
	toker.OnlyOne = true
	err = toker.Parse([]byte("[1, 2, 3]  "), &h)
	tt.Nil(t, err)
	tt.Equal(t, "[ 1 2 3 ] ", string(h.buf))

}

func TestTokenizerLoad(t *testing.T) {
	toker := oj.Tokenizer{}
	h := testHandler{}
	err := toker.Load(strings.NewReader("\xef\xbb\xbf"+`[true,null,123,12.3]{"x":3}`), &h)
	tt.Nil(t, err)
	tt.Equal(t, "[ true null 123 12.3 ] { x: 3 } ", string(h.buf))
}

func TestTokenizerLoadSplitBOM(t *testing.T) {
	toker := oj.Tokenizer{}
	h := testHandler{}
	err := toker.Load(iotest.OneByteReader(strings.NewReader("\xef\xbb\xbf[true]")), &h)
	tt.Nil(t, err)
	tt.Equal(t, "[ true ] ", string(h.buf))
}

func TestZeroHandler(t *testing.T) {
	h := oj.ZeroHandler{}
	src := `[true,null,123,12.3]{"x":12345678901234567890}`
	err := oj.TokenizeString(src, &h)
	tt.Nil(t, err)

	err = oj.Tokenize([]byte(src), &h)
	tt.Nil(t, err)

	err = oj.TokenizeLoad(strings.NewReader(src), &h)
	tt.Nil(t, err)
}

func TestTokenizerLoadErrRead(t *testing.T) {
	h := oj.ZeroHandler{}
	r := tt.ShortReader{Max: 5, Content: []byte("[1, 2, 3, true, false]")}
	err := oj.TokenizeLoad(&r, &h)
	tt.NotNil(t, err)

	r = tt.ShortReader{Max: 5000, Content: []byte("[ 123" + strings.Repeat(",  123", 120) + "]")}
	err = oj.TokenizeLoad(&r, &h)
	tt.NotNil(t, err)
}

type eofReader int

func (r eofReader) Read(b []byte) (int, error) {
	b[0] = 'X'
	return 1, io.EOF
}

func TestTokenizerLoadEOF(t *testing.T) {
	h := oj.ZeroHandler{}
	toker := oj.Tokenizer{}
	err := toker.Load(eofReader(0), &h)
	tt.NotNil(t, err)

	err = toker.Load(eofReader(0), &h)
	tt.NotNil(t, err)
}

func TestTokenizerDelim(t *testing.T) {
	h := testHandler{}
	toker := oj.Tokenizer{}
	err := toker.Load(strings.NewReader("1\x1e2\x1e[3]\x1e4"), &h)
	tt.Nil(t, err)
	tt.Equal(t, "1 2 [ 3 ] 4 ", string(h.buf))

	err = toker.Load(strings.NewReader("[\x1e1,\x1e2]"), &h)
	tt.NotNil(t, err)
	err = toker.Load(strings.NewReader("[1\x1e]"), &h)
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
		strings.Repeat(" ", 4094) + `{"x":1}`,
		strings.Repeat(" ", 4095) + `"x"`,
	} {
		toker := oj.Tokenizer{}
		err := toker.Load(strings.NewReader(s), &h)
		tt.Nil(t, err, i)
	}
}

func TestTokenizerLoadErrorPosition(t *testing.T) {
	// The read buffer is 4096 bytes. The column of an error must also count
	// the bytes of earlier reads, as Parse does.
	pad := strings.Repeat(" ", 5000)
	for i, d := range []data{
		{src: "[" + pad + "}", expect: "unexpected object close at 1:5002"},
		{src: "[\n" + pad + "}", expect: "unexpected object close at 2:5001"},
		{src: "[" + pad[:4000] + "\n" + pad[:200] + "}", expect: "unexpected object close at 2:201"},
		{src: "\xef\xbb\xbf[" + pad + "}", expect: "unexpected object close at 1:5002"},
		{src: "[" + pad + "1.x]", expect: "invalid number at 1:5004"},
		{src: "[" + pad, expect: "incomplete JSON at 1:5002"},
		{src: "[\n }", expect: "unexpected object close at 2:2"},
	} {
		for _, mode := range []string{"Parse", "Load", "Load one byte"} {
			var toker oj.Tokenizer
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

type tokeTest struct {
	src    string
	expect string
	err    string
}

func TestTokenizerMany(t *testing.T) {
	for i, d := range []tokeTest{
		{src: "null", expect: "null"},
		{src: "true", expect: "true"},
		{src: "false", expect: "false"},
		{src: "false \n ", expect: "false"},
		{src: "123", expect: "123"},
		{src: "-321", expect: "-321"},
		{src: "12.3", expect: "12.3"},
		{src: "0 ", expect: "0"},
		{src: "0\n", expect: "0"},
		{src: "2e-7 ", expect: "2e-07"},
		{src: "0e5", expect: "0"},
		{src: "-0E-1 ", expect: "-0"},
		{src: "0e+5\n", expect: "0"},
		{src: "-12.3 ", expect: "-12.3"},
		{src: "-12.3\n", expect: "-12.3"},
		{src: "-12.3e-5", expect: "-0.000123"},
		{src: "12.3e+5", expect: "1.23e+06"},
		{src: "12.3e5", expect: "1.23e+06"},
		{src: "12.3e05", expect: "1.23e+06"},
		{src: "12.3e-05", expect: "0.000123"},
		{src: "12.3e+5\n", expect: "1.23e+06"},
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
		{src: "8.26e-05", expect: "8.26e-05"},

		{src: "\xef\xbb\xbf\"xyz\"", expect: "xyz"},
		{src: `"Bénédicte"`, expect: "Bénédicte"},

		{src: "[]", expect: "[ ]"},
		{src: "[0,\ntrue , false,null]", expect: "[ 0 true false null ]"},
		{src: `[0.1e3,"x",-1,{}]`, expect: "[ 100 x -1 { } ]"},
		{src: "[1.2,0]", expect: "[ 1.2 0 ]"},
		{src: "[1.2e2,0.1]", expect: "[ 120 0.1 ]"},
		{src: "[1.2e2,0]", expect: "[ 120 0 ]"},
		{src: "[true]", expect: "[ true ]"},
		{src: "[true,false]", expect: "[ true false ]"},
		{src: "[[]]", expect: "[ [ ] ]"},
		{src: "[true,[]]", expect: "[ true [ ] ]"},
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
		{src: `[1,"a\tb"]`, expect: "[ 1 a\tb ]"},
		{src: `{"a\tb":1}`, expect: "{ a\tb: 1 }"},
		{src: `{"x":1,"a\tb":2}`, expect: "{ x: 1 a\tb: 2 }"},
		{src: "[0\n,3\n,5.0e2\n]", expect: "[ 0 3 500 ]"},

		{src: "{}", expect: "{ }"},
		{src: `{"abc":true}`, expect: "{ abc: true }"},
		{src: "{\"z\":0,\n\"z2\":0}", expect: "{ z: 0 z2: 0 }"},
		{src: `{"z":1.2,"z2":0}`, expect: "{ z: 1.2 z2: 0 }"},
		{src: `{"abc":{"def":3}}`, expect: "{ abc: { def: 3 } }"},
		{src: `{"x":1.2e3,"y":true}`, expect: "{ x: 1200 y: true }"},
		{src: `{"abc": [{"x": {"y": [{"b": true}]},"z": 7}]}`,
			expect: "{ abc: [ { x: { y: [ { b: true } ] } z: 7 } ] }"},

		{src: "{}}", err: "unexpected object close at 1:3"},
		{src: "{}\n }", err: "unexpected object close at 2:2"},
		{src: "{ \n", err: "incomplete JSON at 2:1"},
		{src: "{]}", err: "expected a string start or object close, not ']' at 1:2"},
		{src: "[}]", err: "unexpected object close at 1:2"},
		{src: `{"a":}`, err: "unexpected object close at 1:6"},
		{src: `{"a": }`, err: "unexpected object close at 1:7"},
		{src: `{"a":1,"b":}`, err: "unexpected object close at 1:12"},
		{src: `[{"a":}]`, err: "unexpected object close at 1:7"},
		{src: `[{"a":},2]`, err: "unexpected object close at 1:7"},
		{src: "{\"a\" \n : 1]}", err: "unexpected array close at 2:5"},
		{src: `[1}]`, err: "unexpected object close at 1:3"},
		{src: `1]`, err: "unexpected array close at 1:2"},
		{src: `1}`, err: "unexpected object close at 1:2"},
		{src: `]`, err: "unexpected array close at 1:1"},
		{src: `x`, err: "unexpected character 'x' at 1:1"},
		{src: `[1,]`, err: "unexpected character ']' at 1:4"},
		{src: `[null x`, err: "expected a comma or close, not 'x' at 1:7"},
		{src: "{\n\"x\":1 ]", err: "unexpected array close at 2:7"},
		{src: `[1 }`, err: "unexpected object close at 1:4"},
		{src: "{\n\"x\":1,}", err: "expected a string start, not '}' at 2:7"},
		{src: `{"x"x}`, err: "expected a colon, not 'x' at 1:5"},
		{src: `nuul`, err: "expected null at 1:3"},
		{src: `fasle`, err: "expected false at 1:3"},
		{src: `ture`, err: "expected true at 1:2"},
		{src: `[0,nuul]`, err: "expected null at 1:6"},
		{src: `[0,fail]`, err: "expected false at 1:6"},
		{src: `[0,truk]`, err: "expected true at 1:7"},
		{src: `-x`, err: "invalid number at 1:2"},
		{src: `0]`, err: "unexpected array close at 1:2"},
		{src: `0}`, err: "unexpected object close at 1:2"},
		{src: `0x`, err: "invalid number at 1:2"},
		{src: `1x`, err: "invalid number at 1:2"},
		{src: `1.x`, err: "invalid number at 1:3"},
		{src: `1.2x`, err: "invalid number at 1:4"},
		{src: `1.2ex`, err: "invalid number at 1:5"},
		{src: `1.2e+x`, err: "invalid number at 1:6"},
		{src: `0ex`, err: "invalid number at 1:3"},
		{src: "1.2\n]", err: "unexpected array close at 2:1"},
		{src: `1.2]`, err: "unexpected array close at 1:4"},
		{src: `1.2}`, err: "unexpected object close at 1:4"},
		{src: `1.2e2]`, err: "unexpected array close at 1:6"},
		{src: `1.2e2}`, err: "unexpected object close at 1:6"},
		{src: `1.2e2x`, err: "invalid number at 1:6"},
		{src: "\"x\ty\"", err: "invalid JSON character 0x09 at 1:3"},
		{src: `"x\zy"`, err: "invalid JSON escape character '\\z' at 1:4"},
		{src: `"x\u004z"`, err: "invalid JSON unicode character 'z' at 1:8"},
		{src: `"\ud83d\uzzzz"`, err: "invalid JSON unicode character 'z' at 1:10"},
		{src: "\xef\xbb[]", err: "expected BOM at 1:3"},
		{src: "[ // a comment\n  true\n]", err: "unexpected character '/' at 1:3"},
	} {
		if testing.Verbose() {
			fmt.Printf("... %d: %s\n", i, d.src)
		}
		h := testHandler{}
		err := oj.TokenizeString(d.src, &h)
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
		err := oj.TokenizeString(d.src, &h)
		tt.Nil(t, err, d.src)
		tt.Equal(t, d.expect, strings.TrimSpace(string(h.buf)), d.src)

		h = kindHandler{}
		err = oj.TokenizeLoad(iotest.OneByteReader(strings.NewReader(d.src)), &h)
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
		err := oj.TokenizeString(d.src, &h)
		tt.Nil(t, err, d.src)
		tt.Equal(t, d.expect, strings.TrimSpace(string(h.buf)), d.src)

		if !strings.Contains(d.expect, "number") {
			continue
		}
		// The number is the same wherever a read ends.
		for i := 1; i < len(d.src); i++ {
			h = kindHandler{}
			err = oj.TokenizeLoad(io.MultiReader(strings.NewReader(d.src[:i]), strings.NewReader(d.src[i:])), &h)
			tt.Nil(t, err, d.src, i)
			tt.Equal(t, d.expect, strings.TrimSpace(string(h.buf)), d.src, i)
		}
	}
}

func TestTokenizerNesting(t *testing.T) {
	var h testHandler
	err := oj.TokenizeString(`[{"a":[1, 2]}]`, &h)
	tt.Nil(t, err)
	tt.Equal(t, "[ { a: [ 1 2 ] } ] ", string(h.buf))
}

func TestTokenizerSurrogatePairSplit(t *testing.T) {
	// The read buffer is 4096 so force a buffer read between the two escapes
	// and inside the second one.
	for _, pad := range []int{4089, 4086} {
		h := testHandler{}
		err := oj.TokenizeLoad(strings.NewReader(strings.Repeat(" ", pad)+`"\ud83d\ude00"`), &h)
		tt.Nil(t, err, pad)
		tt.Equal(t, "\U0001F600", strings.TrimSpace(string(h.buf)), pad)
	}
}

func TestTokenizerSurrogateReuse(t *testing.T) {
	// A high half left pending by an aborted tokenize must not pair with a
	// low half in the next one.
	toker := oj.Tokenizer{}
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

func TestTokenizerDecimalPointValidation(t *testing.T) {
	for _, src := range []string{"1.", "-0.", "[1.]", "[1.e5]", "[1.E+2]", `{"a":1.}`} {
		var h oj.ZeroHandler
		err := oj.Tokenize([]byte(src), &h)
		tt.NotNil(t, err, src)

		err = oj.TokenizeLoad(iotest.OneByteReader(strings.NewReader(src)), &h)
		tt.NotNil(t, err, src)
	}
	var h testHandler
	err := oj.TokenizeLoad(iotest.OneByteReader(strings.NewReader("[1.5, -0.25, 3.14e2]")), &h)
	tt.Nil(t, err)
	tt.Equal(t, "[ 1.5 -0.25 314 ] ", string(h.buf))

	// Force the decimal point onto the last byte of the 4096-byte read buffer.
	h = testHandler{}
	padded := strings.Repeat(" ", 4094) + "1.5"
	err = oj.TokenizeLoad(strings.NewReader(padded), &h)
	tt.Nil(t, err)
	tt.Equal(t, "1.5 ", string(h.buf))

	for _, suffix := range []string{"1.", "1.e5"} {
		var zh oj.ZeroHandler
		err = oj.TokenizeLoad(strings.NewReader(strings.Repeat(" ", 4094)+suffix), &zh)
		tt.NotNil(t, err, suffix)
	}
}

func TestTokenizerUnclosedContainer(t *testing.T) {
	for _, src := range []string{"[", "[1,2", "[[]", `{"a":1`, `{"a":{}`, `{"a":[1,{"b":2}`} {
		var h oj.ZeroHandler
		err := oj.TokenizeString(src, &h)
		tt.NotNil(t, err, src)
		tt.Equal(t, true, strings.HasPrefix(err.Error(), "incomplete JSON"), src)

		err = oj.TokenizeLoad(iotest.OneByteReader(strings.NewReader(src)), &h)
		tt.NotNil(t, err, src)
	}
}

func TestTokenizerCommaAfterTopLevelValue(t *testing.T) {
	// A comma right after a top level number started another value, so
	// with OnlyOne set two values were tokenized with no error.
	parsers := []struct {
		name  string
		parse func(t *oj.Tokenizer, src string, h *testHandler) error
	}{
		{"Parse", func(t *oj.Tokenizer, src string, h *testHandler) error {
			return t.Parse([]byte(src), h)
		}},
		{"Load", func(t *oj.Tokenizer, src string, h *testHandler) error {
			return t.Load(iotest.OneByteReader(strings.NewReader(src)), h)
		}},
	}
	type data struct {
		src    string
		expect string
		value  string
	}
	check := func(onlyOne bool, d data) {
		for _, pf := range parsers {
			var toker oj.Tokenizer
			toker.OnlyOne = onlyOne
			h := testHandler{}
			err := pf.parse(&toker, d.src, &h)
			switch {
			case 0 < len(d.expect):
				if err == nil {
					t.Errorf("%q (%s): expected an error, got %q", d.src, pf.name, string(h.buf))
				}
				// The column of an error from a reader is relative to its
				// last read, so for a reader only the message is checked.
				switch {
				case err != nil && pf.name == "Load":
					if strings.SplitN(err.Error(), " at ", 2)[0] != strings.SplitN(d.expect, " at ", 2)[0] {
						t.Errorf("%q (%s): unexpected error %q", d.src, pf.name, err.Error())
					}
				case err != nil && d.expect != err.Error():
					t.Errorf("%q (%s): expected %q, got %q", d.src, pf.name, d.expect, err.Error())
				}
			default:
				tt.Nil(t, err, "%s (%s)", d.src, pf.name)
				tt.Equal(t, d.value, string(h.buf), "%s (%s)", d.src, pf.name)
			}
		}
	}
	for _, d := range []data{
		{src: `1,2`, expect: "unexpected comma at 1:2"},
		{src: `0,1`, expect: "unexpected comma at 1:2"},
		{src: `-1,2`, expect: "unexpected comma at 1:3"},
		{src: `1.5,2`, expect: "unexpected comma at 1:4"},
		{src: `1e2,3`, expect: "unexpected comma at 1:4"},
		{src: `1,"a"`, expect: "unexpected comma at 1:2"},
		{src: `1,true`, expect: "unexpected comma at 1:2"},
		{src: `1,null`, expect: "unexpected comma at 1:2"},
		{src: `1,[]`, expect: "unexpected comma at 1:2"},
		{src: `1,{}`, expect: "unexpected comma at 1:2"},
		{src: `0,`, expect: "unexpected comma at 1:2"},
		{src: `1,`, expect: "unexpected comma at 1:2"},
		{src: `[1,2]`, value: "[ 1 2 ] "},
		{src: `{"a":1,"b":2}`, value: "{ a: 1 b: 2 } "},
		{src: `1`, value: "1 "},
		{src: `{"a":[1,{"b":2},3]}`, value: "{ a: [ 1 { b: 2 } 3 ] } "},
	} {
		check(true, d)
	}
	// Without OnlyOne the tokenizer parses a stream of values, as do
	// Tokenize, TokenizeString, TokenizeLoad and the Match helpers. A stream
	// has no separator, so a comma after a top level value is an error. The
	// comma only got through after a number, which ends at the comma. After
	// a space it ends as well, and after any other value the comma was
	// already an error.
	for _, d := range []data{
		{src: `1 2`, value: "1 2 "},
		{src: "1\n2", value: "1 2 "},
		{src: `[1,2]`, value: "[ 1 2 ] "},
		{src: `{"a":1,"b":2}`, value: "{ a: 1 b: 2 } "},
		{src: `[1,2] [3]`, value: "[ 1 2 ] [ 3 ] "},
		{src: `1,2`, expect: "unexpected comma at 1:2"},
		{src: `1, 2`, expect: "unexpected comma at 1:2"},
		{src: `1,`, expect: "unexpected comma at 1:2"},
		{src: `1.5,2`, expect: "unexpected comma at 1:4"},
		{src: `-0,`, expect: "unexpected comma at 1:3"},
		{src: `1e5,2`, expect: "unexpected comma at 1:4"},
		{src: `1 ,2`, expect: "unexpected character ',' at 1:3"},
		{src: `true,false`, expect: "unexpected character ',' at 1:5"},
		{src: `"a","b"`, expect: "unexpected character ',' at 1:4"},
		{src: `,1`, expect: "unexpected character ',' at 1:1"},
	} {
		check(false, d)
	}
}

func TestTokenizeCommaAfterTopLevelValue(t *testing.T) {
	// Tokenize, TokenizeString, TokenizeLoad and the Match helpers never set
	// OnlyOne, so a comma after a top level value is an error for all of
	// them. The value before the comma is passed to the handler first.
	var h testHandler
	err := oj.Tokenize([]byte("1,2"), &h)
	tt.NotNil(t, err)
	if err != nil {
		tt.Equal(t, "unexpected comma at 1:2", err.Error())
	}
	tt.Equal(t, "1 ", string(h.buf))

	h = testHandler{}
	err = oj.TokenizeString("1,2", &h)
	tt.NotNil(t, err)
	if err != nil {
		tt.Equal(t, "unexpected comma at 1:2", err.Error())
	}
	tt.Equal(t, "1 ", string(h.buf))

	h = testHandler{}
	err = oj.TokenizeLoad(iotest.OneByteReader(strings.NewReader("1,2")), &h)
	tt.NotNil(t, err)
	if err != nil {
		tt.Equal(t, true, strings.HasPrefix(err.Error(), "unexpected comma"), err.Error())
	}
	tt.Equal(t, "1 ", string(h.buf))

	var n int
	err = oj.MatchString("1,2", func(jp.Expr, any) { n++ }, jp.A())
	tt.NotNil(t, err)
	if err != nil {
		tt.Equal(t, "unexpected comma at 1:2", err.Error())
	}
	tt.Equal(t, 1, n)

	// A stream without a comma is still tokenized.
	for _, f := range []struct {
		name string
		call func(h *testHandler) error
	}{
		{"Tokenize", func(h *testHandler) error { return oj.Tokenize([]byte("1 2"), h) }},
		{"TokenizeString", func(h *testHandler) error { return oj.TokenizeString("1 2", h) }},
		{"TokenizeLoad", func(h *testHandler) error {
			return oj.TokenizeLoad(iotest.OneByteReader(strings.NewReader("1 2")), h)
		}},
	} {
		h = testHandler{}
		err = f.call(&h)
		tt.Nil(t, err, f.name)
		tt.Equal(t, "1 2 ", string(h.buf), f.name)
	}
	n = 0
	err = oj.MatchString("1 2", func(jp.Expr, any) { n++ }, jp.A())
	tt.Nil(t, err, "MatchString")
	tt.Equal(t, 2, n, "MatchString")
}
