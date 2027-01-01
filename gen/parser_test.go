// Copyright (c) 2020, Peter Ohler, All rights reserved.

package gen_test

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/ohler55/ojg"
	"github.com/ohler55/ojg/gen"
	"github.com/ohler55/ojg/tt"
)

const callbackJSON = `
1
[2]
{"x":3}
true false 123`

func TestParseString(t *testing.T) {
	for i, d := range []data{
		{src: "null", value: nil},
		{src: "true", value: true},
		{src: "false", value: false},
		{src: "false \n ", value: false},
		{src: "123", value: 123},
		{src: "-321", value: -321},
		{src: "12.3", value: 12.3},
		{src: "0 ", value: 0},
		{src: "0\n", value: 0},
		{src: "-12.3 ", value: -12.3},
		{src: "-12.3\n", value: -12.3},
		{src: "-12.3e-5", value: -12.3e-5},
		{src: "12.3e+5 ", value: 12.3e+5},
		{src: "12.3e+5\n", value: 12.3e+5},
		{src: "1e5", value: 1e5},
		{src: "5E+3 ", value: 5e3},
		{src: "-5e-3\n", value: -5e-3},
		{src: "10e2", value: 1e3},
		{src: "0e5", value: 0.0},
		{src: "-0E-1 ", value: 0.0},
		{src: "0e+5\n", value: 0.0},
		{src: "1.5e3", value: 1.5e3},
		{src: "0.5e1", value: 5.0},
		{src: "12345678901234567890e1", value: gen.Big("12345678901234567890e1")},
		{src: `12345678901234567890`, value: gen.Big("12345678901234567890")},
		{src: `9223372036854775800`, value: 9223372036854775800},
		{src: `9223372036854775807`, value: 9223372036854775807},              // max int
		{src: `9223372036854775808`, value: gen.Big("9223372036854775808")},   // max int + 1
		{src: `-9223372036854775807`, value: -9223372036854775807},            // min int + 1
		{src: `-9223372036854775808`, value: -9223372036854775808},            // min int
		{src: `-9223372036854775809`, value: gen.Big("-9223372036854775809")}, // min int - 1
		{src: `-0.9223372036854775808`, value: gen.Big("-0.9223372036854775808")},
		{src: `0.9223372036854775808`, value: gen.Big("0.9223372036854775808")},
		{src: `123456789012345678901234567890`, value: gen.Big("123456789012345678901234567890")},
		{src: `0.123456789012345678901234567890`, value: gen.Big("0.123456789012345678901234567890")},
		{src: `[12345678901234567890,12345678901234567891]`,
			value: gen.Array{gen.Big("12345678901234567890"), gen.Big("12345678901234567891")}},
		{src: `0.1e20000`, value: gen.Big("0.1e20000")},
		{src: `1.2e1025`, value: gen.Big("1.2e1025")},
		{src: `-1.2e-1025`, value: gen.Big("-1.2e-1025")},
		{src: `12345678901234567890.321e66`, value: gen.Big("12345678901234567890.321e66")},
		{src: `321.12345678901234567890e66`, value: gen.Big("321.12345678901234567890e66")},
		{src: `321.12345678901234567890E-66`, value: gen.Big("321.12345678901234567890E-66")},
		{src: `321.123e2345`, value: gen.Big("321.123e2345")},
		{src: `1.7976931348623157e308`, value: 1.7976931348623157e308}, // max float64
		{src: `1.8e308`, value: gen.Big("1.8e308")},
		{src: `123e307`, value: gen.Big("123e307")},
		{src: `1e400`, value: gen.Big("1e400")},
		{src: `-1e400`, value: gen.Big("-1e400")},
		{src: `[1e400,1]`, value: gen.Array{gen.Big("1e400"), gen.Int(1)}},
		{src: `0.001e310`, value: 1e307},
		{src: `0e400`, value: 0.0},
		{src: `1e-400`, value: 0.0},

		{src: "\xef\xbb\xbf\"xyz\"", value: "xyz"},

		{src: "[]", value: []any{}},
		{src: "[0,\ntrue , false,null]", value: []any{0, true, false, nil}},
		{src: `[0.1e3,"x",-1,{}]`, value: []any{100.0, "x", -1, map[string]any{}}},
		{src: "[1.2,0]", value: []any{1.2, 0}},
		{src: "[1.2e2,0.1]", value: []any{1.2e2, 0.1}},
		{src: "[1.2e2,0]", value: []any{1.2e2, 0}},
		{src: "[1e5,2]", value: []any{1e5, 2}},
		{src: "[0e5,2]", value: []any{0.0, 2}},
		{src: "[true]", value: []any{true}},
		{src: "[true,false]", value: []any{true, false}},
		{src: "[[]]", value: []any{[]any{}}},
		{src: "[[true]]", value: []any{[]any{true}}},
		{src: `"x\t\n\"\b\f\r\u0041\\\/y"`, value: "x\t\n\"\b\f\r\u0041\\/y"},
		{src: `"x\u004a\u004Ay"`, value: "xJJy"},
		{src: `"x\uD83D\uDE00y"`, value: "x\U0001F600y"},
		{src: `"\ud83d\ude00\ud834\udd1e"`, value: "\U0001F600\U0001D11E"},
		{src: `{"\ud83d\ude00":1}`, value: map[string]any{"\U0001F600": 1}},
		{src: `"\ud83d\ud83d\ude00"`, value: "\uFFFD\U0001F600"},
		{src: `"\ud83d\ude00\ude00"`, value: "\U0001F600\uFFFD"},
		{src: `"\ud83d"`, value: "\uFFFD"},
		{src: `"\ude00"`, value: "\uFFFD"},
		{src: `"\ud83dA\ude00"`, value: "\uFFFDA\uFFFD"},
		{src: `"\ud83d\n\ude00"`, value: "\uFFFD\n\uFFFD"},
		{src: `"\ud83d\u0041"`, value: "\uFFFDA"},
		{src: `"\ude00\ud83d"`, value: "\uFFFD\uFFFD"},
		{src: `["\ud83d","abc\ude00"]`, value: []any{"\uFFFD", "abc\uFFFD"}},

		{src: `[1,"a\tb"]`, value: []any{1, "a\tb"}},
		{src: `{"a\tb":1}`, value: map[string]any{"a\tb": 1}},
		{src: `{"x":1,"a\tb":2}`, value: map[string]any{"x": 1, "a\tb": 2}},
		{src: "[0\n,3\n,5.0e2\n]", value: []any{0, 3, 500.0}},

		{src: "{}", value: map[string]any{}},
		{src: `{"abc":true}`, value: map[string]any{"abc": true}},
		{src: "{\"z\":0,\n\"z2\":0}", value: map[string]any{"z": 0, "z2": 0}},
		{src: `{"z":1.2,"z2":0}`, value: map[string]any{"z": 1.2, "z2": 0}},
		{src: `{"abc":{"def":3}}`, value: map[string]any{"abc": map[string]any{"def": 3}}},
		{src: `{"x":1.2e3,"y":true}`, value: map[string]any{"x": 1200.0, "y": true}},

		{src: `{"abc": [{"x": {"y": [{"b": true}]},"z": 7}]}`,
			value: map[string]any{
				"abc": []any{
					map[string]any{
						"x": map[string]any{
							"y": []any{
								map[string]any{
									"b": true,
								},
							},
						},
						"z": 7,
					},
				},
			}},

		{src: "{}}", expect: "extra characters after close, '}' at 1:3"},
		{src: "{}\n }", expect: "extra characters after close, '}' at 2:2"},
		{src: "{ \n", expect: "incomplete JSON at 2:1"},
		{src: "{]}", expect: "expected a string start or object close, not ']' at 1:2"},
		{src: "[}]", expect: "unexpected object close at 1:2"},
		{src: "{\"a\" \n : 1]}", expect: "unexpected array close at 2:5"},
		{src: `[1}]`, expect: "unexpected object close at 1:3"},
		{src: `1]`, expect: "unexpected array close at 1:2"},
		{src: `1}`, expect: "unexpected object close at 1:2"},
		{src: `]`, expect: "unexpected array close at 1:1"},
		{src: `x`, expect: "unexpected character 'x' at 1:1"},
		{src: `[1,]`, expect: "unexpected character ']' at 1:4"},
		{src: `[null x`, expect: "expected a comma or close, not 'x' at 1:7"},
		{src: "{\n\"x\":1 ]", expect: "unexpected array close at 2:7"},
		{src: `[1 }`, expect: "unexpected object close at 1:4"},
		{src: "{\n\"x\":1,}", expect: "expected a string start, not '}' at 2:7"},
		{src: `{"x"x}`, expect: "expected a colon, not 'x' at 1:5"},
		{src: `nuul`, expect: "expected null at 1:3"},
		{src: `nill`, expect: "expected null at 1:2"},
		{src: `fasle`, expect: "expected false at 1:3"},
		{src: `ture`, expect: "expected true at 1:2"},
		{src: `[0,nuul]`, expect: "expected null at 1:6"},
		{src: `[0,fail]`, expect: "expected false at 1:6"},
		{src: `[0,truk]`, expect: "expected true at 1:7"},
		{src: `-x`, expect: "invalid number at 1:2"},
		{src: `0]`, expect: "unexpected array close at 1:2"},
		{src: `0}`, expect: "unexpected object close at 1:2"},
		{src: `0x`, expect: "invalid number at 1:2"},
		{src: `1x`, expect: "invalid number at 1:2"},
		{src: `1.x`, expect: "invalid number at 1:3"},
		{src: `1.2x`, expect: "invalid number at 1:4"},
		{src: `1.2ex`, expect: "invalid number at 1:5"},
		{src: `1.2e+x`, expect: "invalid number at 1:6"},
		{src: `1ex`, expect: "invalid number at 1:3"},
		{src: `1e`, expect: "incomplete JSON at 1:3"},
		{src: `0ex`, expect: "invalid number at 1:3"},
		{src: `0e`, expect: "incomplete JSON at 1:3"},
		{src: "1.2\n]", expect: "extra characters after close, ']' at 2:1"},
		{src: `1.2]`, expect: "unexpected array close at 1:4"},
		{src: `1.2}`, expect: "unexpected object close at 1:4"},
		{src: `1.2e2]`, expect: "unexpected array close at 1:6"},
		{src: `1.2e2}`, expect: "unexpected object close at 1:6"},
		{src: `1.2e2x`, expect: "invalid number at 1:6"},
		{src: "\"x\ty\"", expect: "invalid JSON character 0x09 at 1:3"},
		{src: `"x\zy"`, expect: "invalid JSON escape character '\\z' at 1:4"},
		{src: `"x\u004z"`, expect: "invalid JSON unicode character 'z' at 1:8"},
		{src: `"\ud83d\uzzzz"`, expect: "invalid JSON unicode character 'z' at 1:10"},
		{src: "\xef\xbb[]", expect: "expected BOM at 1:3"},
		{src: "[ // a comment\n  true\n]", expect: "unexpected character '/' at 1:3"},
	} {
		if testing.Verbose() {
			fmt.Printf("... %s\n", d.src)
		}
		var err error
		var v any
		if d.onlyOne {
			p := gen.Parser{}
			v, err = p.Parse([]byte(d.src))
		} else {
			var p gen.Parser
			v, err = p.Parse([]byte(d.src))
		}
		if 0 < len(d.expect) {
			tt.NotNil(t, err, d.src)
			tt.Equal(t, d.expect, err.Error(), i, ": ", d.src)
		} else {
			tt.Nil(t, err, d.src)
			tt.Equal(t, d.value, v, ": ", d.src)
		}
	}
}

func TestParserEndOfInputErrorColumn(t *testing.T) {
	// An input that ends with a newline has its end at column 1 of the
	// next line.
	for _, d := range []struct{ src, expect string }{
		{"{\n  \"a\":\n", "incomplete JSON at 3:1"},
		{"[\n    1,\n", "incomplete JSON at 3:1"},
		{"[\n  [\n", "incomplete JSON at 3:1"},
		{"[\"abc\",\n", "incomplete JSON at 2:1"},
		{"[\n 1\n", "incomplete JSON at 3:1"},
		// More than one read of the 4096 byte reader buffer.
		{"[" + strings.Repeat(" ", 5000) + "\n  [\n", "incomplete JSON at 3:1"},
		{"[\n" + strings.Repeat(" ", 5000) + "[\n    1", "incomplete JSON at 3:6"},
	} {
		var p gen.Parser
		_, err := p.Parse([]byte(d.src))
		if err == nil || err.Error() != d.expect {
			t.Errorf("Parse %q: expected %q, got %v", d.src, d.expect, err)
		}
		for _, r := range []io.Reader{
			strings.NewReader(d.src),
			iotest.OneByteReader(strings.NewReader(d.src)),
			iotest.DataErrReader(strings.NewReader(d.src)), // io.EOF comes with the last bytes
		} {
			_, err = p.ParseReader(r)
			if err == nil || err.Error() != d.expect {
				t.Errorf("ParseReader %q: expected %q, got %v", d.src, d.expect, err)
			}
		}
	}
}

func TestParseCallback(t *testing.T) {
	var results []byte
	cb := func(n gen.Node) {
		if 0 < len(results) {
			results = append(results, ' ')
		}
		results = append(results, n.String()...)
	}
	p := gen.Parser{Reuse: true}
	v, err := p.Parse([]byte(callbackJSON), cb)
	tt.Nil(t, err)
	tt.Nil(t, v)
	tt.Equal(t, `1 [2] {"x":3} true false 123`, string(results))

	_, _ = p.Parse([]byte("[1,[2,[3}]]")) // fail to leave stack not cleaned up

	results = results[:0]
	v, err = p.Parse([]byte(callbackJSON), cb)
	tt.Nil(t, err)
	tt.Nil(t, v)
	tt.Equal(t, `1 [2] {"x":3} true false 123`, string(results))
}

func TestParseCallbackAlt(t *testing.T) {
	var results []byte
	cb := func(n gen.Node) bool {
		if 0 < len(results) {
			results = append(results, ' ')
		}
		results = append(results, n.String()...)
		return false
	}
	p := gen.Parser{Reuse: true}
	v, err := p.Parse([]byte(callbackJSON), cb)
	tt.Nil(t, err)
	tt.Nil(t, v)
	tt.Equal(t, `1 [2] {"x":3} true false 123`, string(results))

	_, _ = p.Parse([]byte("[1,[2,[3}]]")) // fail to leave stack not cleaned up

	results = results[:0]
	v, err = p.Parse([]byte(callbackJSON), cb)
	tt.Nil(t, err)
	tt.Nil(t, v)
	tt.Equal(t, `1 [2] {"x":3} true false 123`, string(results))
}

func TestParseReaderCallback(t *testing.T) {
	var results []byte
	cb := func(n gen.Node) {
		if 0 < len(results) {
			results = append(results, ' ')
		}
		results = append(results, n.String()...)
	}
	var p gen.Parser
	v, err := p.ParseReader(strings.NewReader("\xef\xbb\xbf"+callbackJSON), cb)
	tt.Nil(t, err)
	tt.Nil(t, v)
	tt.Equal(t, `1 [2] {"x":3} true false 123`, string(results))

	results = results[:0]
	v, err = p.ParseReader(strings.NewReader(callbackJSON), cb)
	tt.Nil(t, err)
	tt.Nil(t, v)
	tt.Equal(t, `1 [2] {"x":3} true false 123`, string(results))
}

func TestParseReaderCallbackAlt(t *testing.T) {
	var results []byte
	cb := func(n gen.Node) bool {
		if 0 < len(results) {
			results = append(results, ' ')
		}
		results = append(results, n.String()...)
		return false
	}
	var p gen.Parser
	v, err := p.ParseReader(strings.NewReader("\xef\xbb\xbf"+callbackJSON), cb)
	tt.Nil(t, err)
	tt.Nil(t, v)
	tt.Equal(t, `1 [2] {"x":3} true false 123`, string(results))

	results = results[:0]
	v, err = p.ParseReader(strings.NewReader(callbackJSON), cb)
	tt.Nil(t, err)
	tt.Nil(t, v)
	tt.Equal(t, `1 [2] {"x":3} true false 123`, string(results))
}

func TestParserLowByte(t *testing.T) {
	var results []byte
	cb := func(n gen.Node) bool {
		if 0 < len(results) {
			results = append(results, ' ')
		}
		results = append(results, fmt.Sprintf("%v", n)...)
		return false
	}
	var p gen.Parser
	v, err := p.ParseReader(strings.NewReader("[1]\x1e[2]\x1e[3]"), cb)
	tt.Nil(t, err)
	tt.Nil(t, v)
	tt.Equal(t, `[1] [2] [3]`, string(results))

	_, err = p.ParseReader(strings.NewReader("[\x1e 1]"), cb)
	tt.NotNil(t, err)
}

func TestParserLowByteNumber(t *testing.T) {
	for src, expect := range map[string]string{
		"1\x1e2\x1e3":    "[1 2 3]",
		"0\x1e5":         "[0 5]",
		"1.5\x1e25":      "[1.5 25]",
		"1e2\x1e3\x1e":   "[100 3]",
		"-7\f\n8\x00[9]": "[-7 8 [9]]",
	} {
		results := []any{}
		var p gen.Parser
		_, err := p.Parse([]byte(src), func(n gen.Node) { results = append(results, n) })
		tt.Nil(t, err, src)
		tt.Equal(t, expect, fmt.Sprintf("%v", results), src)

		_, err = p.Parse([]byte("[" + src + "]"))
		tt.NotNil(t, err, src)
	}
	var p gen.Parser
	_, err := p.Parse([]byte("1\x1e2"))
	tt.NotNil(t, err)
}

func TestParseBadArg(t *testing.T) {
	var p gen.Parser
	_, err := p.Parse([]byte(callbackJSON), "bad")
	tt.NotNil(t, err)

	_, err = p.ParseReader(strings.NewReader(callbackJSON), "bad")
	tt.NotNil(t, err)
}

func TestNumberReset(t *testing.T) {
	var p gen.Parser
	_, err := p.Parse([]byte("123456789012345678901234567890 1234567890"), func(gen.Node) bool { return false })
	tt.Nil(t, err)
}

func TestParserParseReaderErrRead(t *testing.T) {
	var p gen.Parser
	r := tt.ShortReader{Max: 20, Content: []byte(callbackJSON)}
	_, err := p.ParseReader(&r)
	tt.NotNil(t, err)
}

func TestParserParseReaderEOF(t *testing.T) {
	var p gen.Parser
	_, err := p.ParseReader(iotest.DataErrReader(strings.NewReader("[1,2]")))
	tt.Nil(t, err)
}

func TestParserParseReaderErr(t *testing.T) {
	var p gen.Parser
	_, err := p.ParseReader(iotest.DataErrReader(strings.NewReader("[1,2}")))
	tt.NotNil(t, err)

	r := tt.ShortReader{Max: 5000, Content: []byte("[ 123" + strings.Repeat(",  123", 120) + "]")}
	_, err = p.ParseReader(&r)
	tt.NotNil(t, err)
}

func TestParserParseReaderMany(t *testing.T) {
	for i, d := range []data{
		{src: "null", value: nil},
		// The read buffer is 4096 so force a buffer read in the middle of
		// reading a token.
		{src: strings.Repeat(" ", 4094) + "null ", value: nil},
		{src: strings.Repeat(" ", 4094) + "true ", value: gen.True},
		{src: strings.Repeat(" ", 4094) + "false ", value: gen.False},
		{src: strings.Repeat(" ", 4094) + `{"x":1}`, value: gen.Object{"x": gen.Int(1)}},
		{src: strings.Repeat(" ", 4095) + `"x"`, value: gen.String("x")},
		{src: strings.Repeat(" ", 4089) + `"\ud83d\ude00"`, value: gen.String("\U0001F600")},
		{src: strings.Repeat(" ", 4086) + `"\ud83d\ude00"`, value: gen.String("\U0001F600")},
	} {
		p := gen.Parser{}
		r := strings.NewReader(d.src)
		v, err := p.ParseReader(r)
		tt.Nil(t, err, i, ": ", d.src)
		tt.Equal(t, d.value, v, i, ": ", d.src)
	}
}

func TestParserParseReaderErrorPosition(t *testing.T) {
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
		for _, mode := range []string{"Parse", "ParseReader", "ParseReader one byte"} {
			var p gen.Parser
			var err error
			switch mode {
			case "Parse":
				_, err = p.Parse([]byte(d.src))
			case "ParseReader":
				_, err = p.ParseReader(strings.NewReader(d.src))
			default:
				_, err = p.ParseReader(iotest.OneByteReader(strings.NewReader(d.src)))
			}
			if err == nil || err.Error() != d.expect {
				t.Errorf("%d %s: expected %q, got %v", i, mode, d.expect, err)
			}
		}
	}
}

func TestParserParseChan(t *testing.T) {
	var results []byte
	rc := make(chan gen.Node, 10)
	var p gen.Parser
	_, err := p.Parse([]byte(callbackJSON), rc)
	tt.Nil(t, err)
	rc <- nil
	for {
		n := <-rc
		if n == nil {
			break
		}
		if 0 < len(results) {
			results = append(results, ' ')
		}
		results = append(results, n.String()...)
	}
	tt.Equal(t, `1 [2] {"x":3} true false 123`, string(results))
}

func TestParserParseReaderChan(t *testing.T) {
	var results []byte
	rc := make(chan gen.Node, 10)
	var p gen.Parser
	_, err := p.ParseReader(strings.NewReader(callbackJSON), rc)
	tt.Nil(t, err)
	rc <- nil
	for {
		n := <-rc
		if n == nil {
			break
		}
		if 0 < len(results) {
			results = append(results, ' ')
		}
		results = append(results, n.String()...)
	}
	tt.Equal(t, `1 [2] {"x":3} true false 123`, string(results))
}

func TestParseExponentPastExactPow10(t *testing.T) {
	for _, src := range []string{"1.5e22", "1.5e-22", "1.5e23", "1.5e-23"} {
		var p gen.Parser
		v, err := p.Parse([]byte(src))
		tt.Nil(t, err, src)
		want, werr := strconv.ParseFloat(src, 64)
		tt.Nil(t, werr, src)
		tt.Equal(t, want, v, src)
	}
}

func TestParseExponentRounding(t *testing.T) {
	// A fraction scaled by a power of ten must round the same as
	// strconv.ParseFloat.
	for _, src := range []string{"1.1e5", "8.977e-4", "73.674e18", "-23.275e-16", "93664e-11", "310.859e5"} {
		var p gen.Parser
		v, err := p.Parse([]byte(src))
		tt.Nil(t, err, src)
		want, werr := strconv.ParseFloat(src, 64)
		tt.Nil(t, werr, src)
		tt.Equal(t, gen.Float(want), v, src)
	}
}

func TestParserSurrogateReuse(t *testing.T) {
	// A high half left pending by an aborted parse must not pair with a low
	// half in the next one.
	var p gen.Parser
	_, err := p.Parse([]byte(`"\ud83d`))
	tt.NotNil(t, err)
	v, err := p.Parse([]byte(`"abc\ude00"`))
	tt.Nil(t, err)
	tt.Equal(t, gen.String("abc\uFFFD"), v)

	_, err = p.ParseReader(strings.NewReader(`"\ud83d`))
	tt.NotNil(t, err)
	v, err = p.ParseReader(strings.NewReader(`"abc\ude00"`))
	tt.Nil(t, err)
	tt.Equal(t, gen.String("abc\uFFFD"), v)
}

func TestParserParseReaderSplitBOM(t *testing.T) {
	var p gen.Parser
	v, err := p.ParseReader(iotest.OneByteReader(strings.NewReader("\xef\xbb\xbf[true]")))
	tt.Nil(t, err)
	tt.Equal(t, gen.Array{gen.True}, v)
}

func TestParserUnclosedContainer(t *testing.T) {
	for _, src := range []string{"[", "[1,2", "[[]", `{"a":1`, `{"a":{}`, `{"a":[1,{"b":2}`} {
		var p gen.Parser
		v, err := p.Parse([]byte(src))
		tt.NotNil(t, err, src)
		tt.Equal(t, true, strings.HasPrefix(err.Error(), "incomplete JSON"), src)
		tt.Nil(t, v, src)

		v, err = p.ParseReader(iotest.OneByteReader(strings.NewReader(src)))
		tt.NotNil(t, err, src)
		tt.Nil(t, v, src)
	}
}

func TestParserDecimalPointValidation(t *testing.T) {
	for _, src := range []string{"1.", "-0.", "[1.]", "[1.e5]", "[1.E+2]", `{"a":1.}`} {
		var p gen.Parser
		_, err := p.Parse([]byte(src))
		tt.NotNil(t, err, src)

		_, err = p.ParseReader(iotest.OneByteReader(strings.NewReader(src)))
		tt.NotNil(t, err, src)
	}
	var p gen.Parser
	v, err := p.ParseReader(iotest.OneByteReader(strings.NewReader("[1.5, -0.25, 3.14e2]")))
	tt.Nil(t, err)
	tt.Equal(t, gen.Array{gen.Float(1.5), gen.Float(-0.25), gen.Float(314)}, v)

	// Force the decimal point onto the last byte of the 4096-byte read buffer.
	padded := strings.Repeat(" ", 4094) + "1.5"
	v, err = p.ParseReader(strings.NewReader(padded))
	tt.Nil(t, err)
	tt.Equal(t, gen.Float(1.5), v)

	for _, suffix := range []string{"1.", "1.e5"} {
		_, err = p.ParseReader(strings.NewReader(strings.Repeat(" ", 4094) + suffix))
		tt.NotNil(t, err, suffix)
	}
}

func TestParserTruncatedLiteralOrMissingColon(t *testing.T) {
	// A truncated null, true or false and a key with no colon are errors, as
	// they are in the oj parser. A truncated literal used to be dropped, and
	// in an object either one crashed the parser.
	for _, src := range []string{
		"nul,1",
		"[n,1]",
		"[tru,2]",
		"[fals,3]",
		`{"k":nul,"a":1}`,
		`{"k":tru,"a":1}`,
		`{"k":fals,"a":1}`,
		`{"a":{"k":nul,"b":1}}`,
		`{"a" "b":1}`,
		`{"x":1,"a""b":2}`,
	} {
		for _, reader := range []bool{false, true} {
			func() {
				defer func() {
					if r := recover(); r != nil {
						t.Errorf("%q (reader %t): panic %v", src, reader, r)
					}
				}()
				var p gen.Parser
				var err error
				if reader {
					_, err = p.ParseReader(iotest.OneByteReader(strings.NewReader(src)))
				} else {
					_, err = p.Parse([]byte(src))
				}
				if err == nil {
					t.Errorf("%q (reader %t) did not return an error", src, reader)
				}
			}()
		}
	}
}

func TestParserCloseWhereValueExpected(t *testing.T) {
	// A value is expected after a colon, so an object close there is an
	// error, as it is in the oj parser. The key used to be dropped with no
	// error, and in an array the next value was taken as its value.
	for _, d := range []data{
		{src: `{"a":}`, expect: "unexpected object close at 1:6"},
		{src: `{"a": }`, expect: "unexpected object close at 1:7"},
		{src: `{"a":{"b":}}`, expect: "unexpected object close at 1:11"},
		{src: `[{"a":}]`, expect: "unexpected object close at 1:7"},
		{src: `[{"a":},2]`, expect: "unexpected object close at 1:7"},
		{src: `{"a":1,"b":}`, expect: "unexpected object close at 1:12"},
		{src: `{"a":{}}`, value: map[string]any{"a": map[string]any{}}},
		{src: `{"a":[]}`, value: map[string]any{"a": []any{}}},
		{src: `[1,2]`, value: []any{1, 2}},
		{src: `{"a":1,"b":2}`, value: map[string]any{"a": 1, "b": 2}},
	} {
		for _, reader := range []bool{false, true} {
			var p gen.Parser
			var v gen.Node
			var err error
			if reader {
				v, err = p.ParseReader(iotest.OneByteReader(strings.NewReader(d.src)))
			} else {
				v, err = p.Parse([]byte(d.src))
			}
			switch {
			case 0 < len(d.expect):
				if err == nil {
					t.Errorf("%q (reader %t): expected an error, got %v", d.src, reader, v)
					continue
				}
				if v != nil {
					t.Errorf("%q (reader %t): expected a nil value with the error, got %v", d.src, reader, v)
				}
				if d.expect != err.Error() {
					t.Errorf("%q (reader %t): expected %q, got %q", d.src, reader, d.expect, err.Error())
				}
			case err != nil:
				t.Errorf("%q (reader %t): unexpected error %q", d.src, reader, err.Error())
			default:
				tt.Equal(t, d.value, v, "%s (reader %t)", d.src, reader)
			}
		}
	}
}

func TestParserCommaAfterTopLevelValue(t *testing.T) {
	// A comma right after a top level number was taken as the start of
	// another value. The first value was returned and the rest was dropped
	// with no error.
	parsers := []struct {
		name  string
		parse func(p *gen.Parser, src string) (gen.Node, error)
	}{
		{"Parse", func(p *gen.Parser, src string) (gen.Node, error) {
			return p.Parse([]byte(src))
		}},
		{"ParseReader", func(p *gen.Parser, src string) (gen.Node, error) {
			return p.ParseReader(iotest.OneByteReader(strings.NewReader(src)))
		}},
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
		{src: `[1,2]`, value: []any{1, 2}},
		{src: `{"a":1,"b":2}`, value: map[string]any{"a": 1, "b": 2}},
		{src: `1`, value: 1},
		{src: `{"a":[1,{"b":2},3]}`, value: map[string]any{"a": []any{1, map[string]any{"b": 2}, 3}}},
	} {
		for _, pf := range parsers {
			var p gen.Parser
			v, err := pf.parse(&p, d.src)
			switch {
			case 0 < len(d.expect):
				switch {
				case err == nil:
					t.Errorf("%q (%s): expected an error, got %v", d.src, pf.name, v)
				case v != nil:
					t.Errorf("%q (%s): expected a nil value with the error, got %v", d.src, pf.name, v)
				}
				// The column of an error from a reader is relative to its
				// last read, so for a reader only the message is checked.
				switch {
				case err != nil && pf.name == "ParseReader":
					if !strings.HasPrefix(err.Error(), "unexpected comma") {
						t.Errorf("%q (%s): unexpected error %q", d.src, pf.name, err.Error())
					}
				case err != nil && d.expect != err.Error():
					t.Errorf("%q (%s): expected %q, got %q", d.src, pf.name, d.expect, err.Error())
				}
			case err != nil:
				t.Errorf("%q (%s): unexpected error %q", d.src, pf.name, err.Error())
			default:
				tt.Equal(t, d.value, v, "%s (%s)", d.src, pf.name)
			}
		}
	}
	// With a callback every value is passed to the callback, so a comma
	// between two top level values is an error there as well. The values
	// after the comma used to be dropped.
	for _, d := range []struct {
		src    string
		expect string
		value  []string
	}{
		{src: `1,2`, expect: "unexpected comma"},
		{src: `1,{"a":2} 3`, expect: "unexpected comma"},
		{src: `1 2`, value: []string{"1", "2"}},
		{src: `[1,2] [3]`, value: []string{"[1,2]", "[3]"}},
	} {
		var got []string
		var p gen.Parser
		_, err := p.Parse([]byte(d.src), func(n gen.Node) { got = append(got, n.String()) })
		switch {
		case 0 < len(d.expect):
			switch {
			case err == nil:
				t.Errorf("%q (callback): expected an error, got %v", d.src, got)
			case !strings.HasPrefix(err.Error(), d.expect):
				t.Errorf("%q (callback): expected %q, got %q", d.src, d.expect, err.Error())
			}
		case err != nil:
			t.Errorf("%q (callback): unexpected error %q", d.src, err.Error())
		default:
			tt.Equal(t, d.value, got, "%s (callback)", d.src)
		}
	}
}

func TestParserEmpty(t *testing.T) {
	for _, src := range []string{"", " ", "\n"} {
		var p gen.Parser
		_, err := p.Parse([]byte(src))
		tt.NotNil(t, err, src)

		_, err = p.ParseReader(strings.NewReader(src))
		tt.NotNil(t, err, src)
	}

	// null is a value, and a reused parser does not keep the empty state.
	var p gen.Parser
	_, err := p.Parse([]byte(""))
	tt.NotNil(t, err)
	v, err := p.Parse([]byte("null"))
	tt.Nil(t, err)
	tt.Nil(t, v)
}

func TestParserBlankIsNil(t *testing.T) {
	long := strings.Repeat(" \n", 5000)
	p := gen.Parser{}
	for _, src := range []string{
		"",
		" \t\r\n",
		"\x00\x0c\x1e",
		"\xef\xbb\xbf",
		"\xef\xbb\xbf\n",
		long,
		long + "\x01" + long,
		"\x01" + long,
	} {
		v, err := p.Parse([]byte(src), ojg.BlankIsNil)
		tt.Nil(t, err, src)
		tt.Nil(t, v, src)

		for _, r := range []io.Reader{strings.NewReader(src), iotest.DataErrReader(strings.NewReader(src))} {
			v, err = p.ParseReader(r, ojg.BlankIsNil)
			tt.Nil(t, err, src)
			tt.Nil(t, v, src)
		}
		calls := 0
		_, err = p.Parse([]byte(src), func(gen.Node) { calls++ }, ojg.BlankIsNil)
		tt.Nil(t, err, src)
		_, err = p.ParseReader(strings.NewReader(src), func(gen.Node) bool { calls++; return false }, ojg.BlankIsNil)
		tt.Nil(t, err, src)
		tt.Equal(t, 0, calls, src)

		rc := make(chan gen.Node, 10)
		_, err = p.Parse([]byte(src), rc, ojg.BlankIsNil)
		tt.Nil(t, err, src)
		_, err = p.ParseReader(strings.NewReader(src), rc, ojg.BlankIsNil)
		tt.Nil(t, err, src)
		tt.Equal(t, 0, len(rc), src)
	}
}

// A null is a document so there is a call for it.
func TestParserBlankIsNilNull(t *testing.T) {
	p := gen.Parser{}
	calls := 0
	cb := func(gen.Node) { calls++ }
	_, err := p.Parse([]byte("null"), cb, ojg.BlankIsNil)
	tt.Nil(t, err)
	tt.Equal(t, 1, calls)
	_, err = p.Parse([]byte("\x1e\f \n"), cb, ojg.BlankIsNil)
	tt.Nil(t, err)
	tt.Equal(t, 1, calls)

	// Every byte up to a space is blank, none of them is read as a value.
	for b := 0; b <= ' '; b++ {
		v, err := p.Parse([]byte{byte(b)}, cb, ojg.BlankIsNil)
		tt.Nil(t, err, b)
		tt.Nil(t, v, b)
		tt.Equal(t, 1, calls, b)
	}
}

func TestParserBlankIsNilStillFails(t *testing.T) {
	long := strings.Repeat(" ", 5000)
	p := gen.Parser{}
	for _, src := range []string{"[1,", "{", "\"", long + "[1,", "[1," + long, "\x01" + long + "[1,", "// comment"} {
		_, err := p.Parse([]byte(src), ojg.BlankIsNil)
		tt.NotNil(t, err, src)
		_, err = p.ParseReader(strings.NewReader(src), ojg.BlankIsNil)
		tt.NotNil(t, err, src)
	}
	// A read error is not the end of blank input.
	_, err := p.ParseReader(iotest.TimeoutReader(strings.NewReader("\x01"+long+long)), ojg.BlankIsNil)
	tt.NotNil(t, err)
}

// The option applies only to the call it is given to.
func TestParserBlankIsNilNotKept(t *testing.T) {
	p := gen.Parser{}
	_, err := p.Parse([]byte(" "), ojg.BlankIsNil)
	tt.Nil(t, err)
	_, err = p.Parse([]byte(" "))
	tt.NotNil(t, err)
	_, err = p.ParseReader(strings.NewReader(" "), ojg.BlankIsNil)
	tt.Nil(t, err)
	_, err = p.ParseReader(strings.NewReader(" "))
	tt.NotNil(t, err)
	_, err = p.Parse([]byte(" "), struct{}{})
	tt.NotNil(t, err)
	tt.Panic(t, func() { gen.Scan(strings.NewReader(" "), 1, '\n', struct{}{}) })
}
