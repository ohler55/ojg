// Copyright (c) 2020, Peter Ohler, All rights reserved.

package sen_test

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/ohler55/ojg"
	"github.com/ohler55/ojg/oj"
	"github.com/ohler55/ojg/sen"
	"github.com/ohler55/ojg/tt"
)

const callbackSEN = `
1
[2]
{x:3}
true false 123`

const tokenSEN = `
abc
def`

type rdata struct {
	src    string
	expect string
	value  any
}

func TestParserParseString(t *testing.T) {
	for i, d := range []rdata{
		{src: "null", value: nil},
		{src: "true", value: true},
		{src: "false", value: false},
		{src: "false \n ", value: false},
		{src: "hello", value: "hello"},
		{src: "hello ", value: "hello"},
		{src: `"hello"`, value: "hello"},
		{src: `'ab"cd'`, value: `ab"cd`},
		{src: `"ab'cd"`, value: `ab'cd`},
		{src: `'ab\'cd'`, value: `ab'cd`},
		{src: "[one two]", value: []any{"one", "two"}},
		{src: "123", value: 123},
		{src: "-12.3", value: -12.3},
		{src: "2e-7", value: 2e-7},
		{src: "0e5", value: 0.0},
		{src: "-0E-1 ", value: 0.0},
		{src: "0e+5\n", value: 0.0},
		{src: "-12.5e-2", value: -0.125},
		{src: "0", value: 0},
		{src: "0\n ", value: 0},
		{src: "-12.3 ", value: -12.3},
		{src: "-12.3\n", value: -12.3},
		{src: "-12.3e-5", value: -12.3e-5},
		{src: "12.3e+5 ", value: 12.3e+5},
		{src: "12.3e+5\n ", value: 12.3e+5},
		{src: "12.3e+05\n ", value: 12.3e+5},
		{src: "12.3e-05\n ", value: 12.3e-5},
		{src: `12345678901234567890`, value: "12345678901234567890"},
		{src: `9223372036854775800`, value: 9223372036854775800},
		{src: `9223372036854775807`, value: 9223372036854775807},     // max int
		{src: `9223372036854775808`, value: "9223372036854775808"},   // max int + 1
		{src: `-9223372036854775807`, value: -9223372036854775807},   // min int + 1
		{src: `-9223372036854775808`, value: -9223372036854775808},   // min int
		{src: `-9223372036854775809`, value: "-9223372036854775809"}, // min int - 1
		{src: `0.9223372036854775808`, value: "0.9223372036854775808"},
		{src: `-0.9223372036854775808`, value: "-0.9223372036854775808"},
		{src: `1.2e1025`, value: "1.2e1025"},
		{src: `-1.2e-1025`, value: "-1.2e-1025"},
		{src: `12345678901234567890.321e66`, value: "12345678901234567890.321e66"},
		{src: `321.12345678901234567890e66`, value: "321.12345678901234567890e66"},
		{src: `12345678901234567890e-5`, value: "12345678901234567890e-5"},
		{src: `321.12345678901234567890E-66`, value: "321.12345678901234567890E-66"},
		{src: `12345678901234567890e-0`, value: "12345678901234567890e-0"},
		{src: `321.123e2345`, value: "321.123e2345"},
		{src: `1.7976931348623157e308`, value: 1.7976931348623157e308}, // max float64
		{src: `1.8e308`, value: "1.8e308"},
		{src: `123e307`, value: "123e307"},
		{src: `1e400`, value: "1e400"},
		{src: `-1e400`, value: "-1e400"},
		{src: `[1e400,1]`, value: []any{"1e400", 1}},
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
		{src: `"x\ry"`, value: "x\ry"},

		{src: "{}", value: map[string]any{}},
		{src: `{"a\tbc":true}`, value: map[string]any{"a\tbc": true}},
		{src: `{x:null}`, value: map[string]any{"x": nil}},
		{src: `{x:true}`, value: map[string]any{"x": true}},
		{src: `{x:false}`, value: map[string]any{"x": false}},
		{src: "{\"z\":0,\n\"z2\":0}", value: map[string]any{"z": 0, "z2": 0}},
		{src: `{"z":1.2,"z2":0}`, value: map[string]any{"z": 1.2, "z2": 0}},
		{src: `{"abc":{"def" :3}}`, value: map[string]any{"abc": map[string]any{"def": 3}}},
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
		{src: "{ \n", expect: "not closed at 2:1"},
		{src: "{}\n }", expect: "extra characters after close, '}' at 2:2"},
		{src: "{]}", expect: "unexpected array close at 1:2"},
		{src: "[}]", expect: "unexpected object close at 1:2"},
		{src: `{"a":}`, expect: "unexpected object close at 1:6"},
		{src: `{"a": }`, expect: "unexpected object close at 1:7"},
		{src: `{"a":1,"b":}`, expect: "unexpected object close at 1:12"},
		{src: `[{"a":}]`, expect: "unexpected object close at 1:7"},
		{src: `[{"a":},2]`, expect: "unexpected object close at 1:7"},
		{src: `{a:}`, expect: "unexpected object close at 1:4"},
		{src: `{a:1 b:}`, expect: "unexpected object close at 1:8"},
		{src: "{\"a\" \n : 1]}", expect: "unexpected array close at 2:5"},
		{src: `[1}]`, expect: "unexpected object close at 1:3"},
		{src: `1]`, expect: "unexpected array close at 1:2"},
		{src: `1}`, expect: "unexpected object close at 1:2"},
		{src: `]`, expect: "unexpected array close at 1:1"},
		{src: `[null x`, expect: "not closed at 1:8"},
		{src: "{\n\"x\":1 ]", expect: "unexpected array close at 2:7"},
		{src: `[1 }`, expect: "unexpected object close at 1:4"},
		{src: `{"x"x}`, expect: "expected a colon, not 'x' at 1:5"},
		{src: `-x`, expect: "invalid number at 1:2"},
		{src: `0]`, expect: "unexpected array close at 1:2"},
		{src: `0\n $`, expect: "invalid number at 1:2"},
		{src: `0}`, expect: "unexpected object close at 1:2"},
		{src: `0x`, expect: "invalid number at 1:2"},
		{src: `1x`, expect: "invalid number at 1:2"},
		{src: `1.x`, expect: "invalid number at 1:3"},
		{src: `1.2x`, expect: "invalid number at 1:4"},
		{src: `1.2ex`, expect: "invalid number at 1:5"},
		{src: `1.2e+x`, expect: "invalid number at 1:6"},
		{src: `0ex`, expect: "invalid number at 1:3"},
		{src: `0e`, expect: "incomplete JSON at 1:3"},
		{src: `1.`, expect: "incomplete JSON at 1:3"},
		{src: `1.e5`, expect: "invalid number at 1:3"},
		{src: `[1.E5]`, expect: "invalid number at 1:4"},
		{src: `1.2e`, expect: "incomplete JSON at 1:5"},
		{src: "1.2\n]", expect: "extra characters after close, ']' at 2:1"},
		{src: `1.2]`, expect: "unexpected array close at 1:4"},
		{src: `1.2}`, expect: "unexpected object close at 1:4"},
		{src: `1.2e2]`, expect: "unexpected array close at 1:6"},
		{src: `1.2e2}`, expect: "unexpected object close at 1:6"},
		{src: `1.2e2x`, expect: "invalid number at 1:6"},
		{src: "\"x\fy\"", expect: "invalid JSON character 0x0c at 1:3"},
		{src: `"x\zy"`, expect: "invalid JSON escape character '\\z' at 1:4"},
		{src: `"x\u004z"`, expect: "invalid JSON unicode character 'z' at 1:8"},
		{src: `"\ud83d\uzzzz"`, expect: "invalid JSON unicode character 'z' at 1:10"},
		{src: "\xef\xbb[]", expect: "expected BOM at 1:3"},
		{src: "#x", expect: "unexpected character '#' at 1:1"},
		{src: "x]", expect: "extra characters after close, ']' at 1:2"},
		{src: "x}", expect: "extra characters after close, '}' at 1:2"},
		{src: "x#", expect: "extra characters after close, '#' at 1:2"},
		{src: "{x#:1}", expect: "expected a colon, not '#' at 1:3"},
		{src: `{123}`, expect: "expected a key at 1:5"},
		{src: `{123 }`, expect: "expected a key at 1:5"},
		{src: `{123[}`, expect: "expected a key at 1:5"},
		{src: `{{}}`, expect: "expected a key at 1:3"},
		{src: `{123`, expect: "not closed at 1:5"},
		{src: "{123\n", expect: "expected a key at 1:5"},
		{src: `{123// comment`, expect: "expected a key at 1:5"},
		{src: `{123{}}`, expect: "expected a key at 1:5"},
		{src: `{[]]}`, expect: "expected a key at 1:3"},
		{src: `{f(1)}`, expect: "expected a key at 1:5"},
		{src: `{a:1 f(2) b:3}`, expect: "expected a key at 1:9"},
		{src: `{a:f(1) b:[f(2)]}`, value: map[string]any{"a": 1, "b": []any{2}}},
		{src: `f(1]`, expect: "unexpected array close at 1:4"},
		{src: `[f(1]`, expect: "unexpected array close at 1:5"},
		{src: `f([1])`, value: []any{1}},

		{src: "[0 1,2]", value: []any{0, 1, 2}},
		{src: "[0[1[2]]]", value: []any{0, []any{1, []any{2}}}},
		{src: `{aaa:0 "bbb":"one" , c:2}`, value: map[string]any{"aaa": 0, "bbb": "one", "c": 2}},
		{src: "{aaa\n:one b:\ntwo}", value: map[string]any{"aaa": "one", "b": "two"}},
		{src: "[abc[x]]", value: []any{"abc", []any{"x"}}},
		{src: "[abc{x:1}]", value: []any{"abc", map[string]any{"x": 1}}},
		{src: `{aaa:"bbb" "bbb":"one" , c:2}`, value: map[string]any{"aaa": "bbb", "bbb": "one", "c": 2}},
		{src: `{aaa:"b\tb" x:2}`, value: map[string]any{"aaa": "b\tb", "x": 2}},

		{src: "[0{x:1}]", value: []any{0, map[string]any{"x": 1}}},
		{src: "[1{x:1}]", value: []any{1, map[string]any{"x": 1}}},
		{src: "[1.5{x:1}]", value: []any{1.5, map[string]any{"x": 1}}},
		{src: "[1.5[1]]", value: []any{1.5, []any{1}}},
		{src: "[1.5e2{x:1}]", value: []any{150., map[string]any{"x": 1}}},
		{src: "[1.5e2[1]]", value: []any{150.0, []any{1}}},

		{src: "[abc// a comment\n]", value: []any{"abc"}},
		{src: "[123// a comment\n]", value: []any{123}},
		{src: "[ // a comment\n  true\n]", value: []any{true}},
		{src: "[\n  null // a comment\n  true\n]", value: []any{nil, true}},
		{src: "[\n  null / a comment\n  true\n]", expect: "unexpected character ' ' at 2:9"},
		{src: "// a comment\ntrue", value: true},
		{src: "/* a comment */\ntrue", value: true},
	} {
		if testing.Verbose() {
			fmt.Printf("... %d: %q\n", i, d.src)
		}
		v, err := sen.Parse([]byte(d.src))
		if 0 < len(d.expect) {
			tt.NotNil(t, err, d.src)
			tt.Equal(t, d.expect, err.Error(), i, ": ", d.src)
		} else {
			tt.Nil(t, err, d.src)
			tt.Equal(t, d.value, v, i, ": '", d.src, "'")
		}
	}
}

func TestParserParseReader(t *testing.T) {
	for i, d := range []rdata{
		{src: "null", value: nil},
		// The read buffer is 4096 so force a buffer read in the middle of
		// reading a token.
		{src: strings.Repeat(" ", 4094) + "null ", value: nil},
		{src: strings.Repeat(" ", 4094) + "true ", value: true},
		{src: strings.Repeat(" ", 4094) + "false ", value: false},
		{src: strings.Repeat(" ", 4094) + "hello\n  ", value: "hello"},
		{src: strings.Repeat(" ", 4092) + "{x:null} ", value: map[string]any{"x": nil}},
		{src: strings.Repeat(" ", 4092) + "{x:true} ", value: map[string]any{"x": true}},
		{src: strings.Repeat(" ", 4092) + "{x:false} ", value: map[string]any{"x": false}},
		{src: strings.Repeat(" ", 4090) + "{abc:def} ", value: map[string]any{"abc": "def"}},
		{src: strings.Repeat(" ", 4093) + "{abc:def} ", value: map[string]any{"abc": "def"}},
		{src: strings.Repeat(" ", 4093) + "[abc[def]]", value: []any{"abc", []any{"def"}}},
		{src: strings.Repeat(" ", 4093) + "[abc]", value: []any{"abc"}},
		{src: strings.Repeat(" ", 4093) + "[abc// comment\n]", value: []any{"abc"}},
		{src: strings.Repeat(" ", 4093) + "[abc{x:1}]", value: []any{"abc", map[string]any{"x": 1}}},

		{src: strings.Repeat(" ", 4094) + "abc#", expect: "unexpected character '#' at 1:4098"},
		{src: strings.Repeat(" ", 4094) + "hello\n #", expect: "extra characters after close, '#' at 2:2"},
		{src: strings.Repeat(" ", 4094) + "hello]", expect: "unexpected array close at 1:4100"},
		{src: strings.Repeat(" ", 4094) + "hello}", expect: "unexpected object close at 1:4100"},
		{src: strings.Repeat(" ", 4095) + `"x"`, value: "x"},
		{src: strings.Repeat(" ", 4089) + `"\ud83d\ude00"`, value: "\U0001F600"},
		{src: strings.Repeat(" ", 4086) + `"\ud83d\ude00"`, value: "\U0001F600"},
	} {
		if testing.Verbose() {
			fmt.Printf("... %d: %q\n", i, d.src)
		}
		var err error
		var v any
		var p sen.Parser
		v, err = p.ParseReader(strings.NewReader(d.src))

		if 0 < len(d.expect) {
			tt.NotNil(t, err, d.src)
			tt.Equal(t, d.expect, err.Error(), i, ": ", d.src)
		} else {
			tt.Nil(t, err, d.src)
			tt.Equal(t, d.value, v, i, ": ", d.src)
		}
	}
}

func TestParserParseReaderErrorPosition(t *testing.T) {
	// The read buffer is 4096 bytes. The column of an error must also count
	// the bytes of earlier reads, as Parse does.
	pad := strings.Repeat(" ", 5000)
	for i, d := range []rdata{
		{src: "[" + pad + "}", expect: "unexpected object close at 1:5002"},
		{src: "[\n" + pad + "}", expect: "unexpected object close at 2:5001"},
		{src: "[" + pad[:4000] + "\n" + pad[:200] + "}", expect: "unexpected object close at 2:201"},
		{src: "\xef\xbb\xbf[" + pad + "}", expect: "unexpected object close at 1:5002"},
		{src: "[" + pad + "1.x]", expect: "invalid number at 1:5004"},
		{src: "[" + pad, expect: "not closed at 1:5002"},
		{src: "[\n }", expect: "unexpected object close at 2:2"},
		// The first read ends just before the colon.
		{src: pad[:4093] + "\n[f:1]", expect: "unexpected character ':' at 2:3"},
		{src: pad[:4091] + "\n{a:b:1}", expect: "unexpected character ':' at 2:5"},
	} {
		for _, mode := range []string{"Parse", "ParseReader", "ParseReader one byte"} {
			var p sen.Parser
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

func TestParserParseCallback(t *testing.T) {
	var results []byte
	cb := func(n any) {
		if 0 < len(results) {
			results = append(results, ' ')
		}
		results = append(results, fmt.Sprintf("%v", n)...)
	}
	p := sen.Parser{Reuse: true}
	v, err := p.Parse([]byte(callbackSEN), cb)
	tt.Nil(t, err)
	tt.Nil(t, v)
	tt.Equal(t, `1 [2] map[x:3] true false 123`, string(results))

	_, _ = p.Parse([]byte("[1,[2,[3}]]")) // fail to leave stack not cleaned up

	results = results[:0]
	v, err = p.Parse([]byte(callbackSEN), cb)
	tt.Nil(t, err)
	tt.Nil(t, v)
	tt.Equal(t, `1 [2] map[x:3] true false 123`, string(results))

	results = results[:0]
	v, err = p.Parse([]byte("123"), cb)
	tt.Nil(t, err)
	tt.Nil(t, v)
	tt.Equal(t, `123`, string(results))

	results = results[:0]
	v, err = p.Parse([]byte("abc"), cb)
	tt.Nil(t, err)
	tt.Nil(t, v)
	tt.Equal(t, "abc", string(results))
}

func TestParserParseCallbackAlt(t *testing.T) {
	var results []byte
	cb := func(n any) bool {
		if 0 < len(results) {
			results = append(results, ' ')
		}
		results = append(results, fmt.Sprintf("%v", n)...)
		return false
	}
	p := sen.Parser{Reuse: true}
	v, err := p.Parse([]byte(callbackSEN), cb)
	tt.Nil(t, err)
	tt.Nil(t, v)
	tt.Equal(t, `1 [2] map[x:3] true false 123`, string(results))

	_, _ = p.Parse([]byte("[1,[2,[3}]]")) // fail to leave stack not cleaned up

	results = results[:0]
	v, err = p.Parse([]byte(callbackSEN), cb)
	tt.Nil(t, err)
	tt.Nil(t, v)
	tt.Equal(t, `1 [2] map[x:3] true false 123`, string(results))

	results = results[:0]
	v, err = p.Parse([]byte("123"), cb)
	tt.Nil(t, err)
	tt.Nil(t, v)
	tt.Equal(t, `123`, string(results))

	results = results[:0]
	v, err = p.Parse([]byte("abc"), cb)
	tt.Nil(t, err)
	tt.Nil(t, v)
	tt.Equal(t, "abc", string(results))
}

func TestParserParseCallbackAdjacent(t *testing.T) {
	for _, d := range []struct {
		src    string
		expect string
	}{
		{src: "1// a\n2// b\n3", expect: "1 2 3"},
		{src: "1// a\n", expect: "1"},
		{src: "0/* a */-1.5/* b */2e3/* c */4", expect: "0 -1.5 2000 4"},
		{src: "1{a:2}3{b:4}", expect: "1 map[a:2] 3 map[b:4]"},
		{src: "1[2]3[4]", expect: "1 [2] 3 [4]"},
		{src: "abc// a\ntrue{b:1}null[2]x", expect: "abc true map[b:1] <nil> [2] x"},
	} {
		var results []string
		cb := func(v any) { results = append(results, fmt.Sprintf("%v", v)) }
		var p sen.Parser
		_, err := p.Parse([]byte(d.src), cb)
		tt.Nil(t, err, d.src)
		tt.Equal(t, d.expect, strings.Join(results, " "), d.src)

		// A read can also end inside a token.
		results = results[:0]
		_, err = p.ParseReader(iotest.OneByteReader(strings.NewReader(d.src)), cb)
		tt.Nil(t, err, d.src)
		tt.Equal(t, d.expect, strings.Join(results, " "), d.src)
	}
	// Without a callback only one value is allowed.
	for _, src := range []string{"1// a\n2", "1{a:2}", "1[2]"} {
		_, err := sen.Parse([]byte(src))
		tt.NotNil(t, err, src)
	}
}

func TestParserParseReaderCallback(t *testing.T) {
	var results []byte
	cb := func(n any) {
		if 0 < len(results) {
			results = append(results, ' ')
		}
		results = append(results, fmt.Sprintf("%v", n)...)
	}
	var p sen.Parser
	v, err := p.ParseReader(strings.NewReader("\xef\xbb\xbf"+callbackSEN), cb)
	tt.Nil(t, err)
	tt.Nil(t, v)
	tt.Equal(t, `1 [2] map[x:3] true false 123`, string(results))

	results = results[:0]
	v, err = p.ParseReader(strings.NewReader(callbackSEN), cb)
	tt.Nil(t, err)
	tt.Nil(t, v)
	tt.Equal(t, `1 [2] map[x:3] true false 123`, string(results))
}

func TestParserParseReaderCallbackAlt(t *testing.T) {
	var results []byte
	cb := func(n any) bool {
		if 0 < len(results) {
			results = append(results, ' ')
		}
		results = append(results, fmt.Sprintf("%v", n)...)
		return false
	}
	var p sen.Parser
	v, err := p.ParseReader(strings.NewReader("\xef\xbb\xbf"+callbackSEN), cb)
	tt.Nil(t, err)
	tt.Nil(t, v)
	tt.Equal(t, `1 [2] map[x:3] true false 123`, string(results))

	results = results[:0]
	v, err = p.ParseReader(strings.NewReader(callbackSEN), cb)
	tt.Nil(t, err)
	tt.Nil(t, v)
	tt.Equal(t, `1 [2] map[x:3] true false 123`, string(results))
}

func TestParserLowByte(t *testing.T) {
	var results []byte
	cb := func(n any) bool {
		if 0 < len(results) {
			results = append(results, ' ')
		}
		results = append(results, fmt.Sprintf("%v", n)...)
		return false
	}
	var p sen.Parser
	v, err := p.ParseReader(strings.NewReader("[1]\x1e[2]\x1e[3]"), cb)
	tt.Nil(t, err)
	tt.Nil(t, v)
	tt.Equal(t, `[1] [2] [3]`, string(results))

	_, err = p.ParseReader(strings.NewReader("[1 \x1e 2]"), cb)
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
		var p sen.Parser
		_, err := p.Parse([]byte(src), func(n any) { results = append(results, n) })
		tt.Nil(t, err, src)
		tt.Equal(t, expect, fmt.Sprintf("%v", results), src)

		_, err = p.Parse([]byte("[" + src + "]"))
		tt.NotNil(t, err, src)
	}
	var p sen.Parser
	_, err := p.Parse([]byte("1\x1e2"))
	tt.NotNil(t, err)
}

func TestParseBadArg(t *testing.T) {
	var p sen.Parser
	_, err := p.Parse([]byte(callbackSEN), "bad")
	tt.NotNil(t, err)

	_, err = p.ParseReader(strings.NewReader(callbackSEN), "bad")
	tt.NotNil(t, err)
}

func TestParserParseReaderErrRead(t *testing.T) {
	var p sen.Parser
	r := tt.ShortReader{Max: 20, Content: []byte(callbackSEN)}
	_, err := p.ParseReader(&r)
	tt.NotNil(t, err)
}

func TestParserParseReaderEOF(t *testing.T) {
	var p sen.Parser
	_, err := p.ParseReader(iotest.DataErrReader(strings.NewReader("[1 2]")))
	tt.Nil(t, err)
}

func TestParserParseReaderSplitBOM(t *testing.T) {
	var p sen.Parser
	v, err := p.ParseReader(iotest.OneByteReader(strings.NewReader("\xef\xbb\xbf[true]")))
	tt.Nil(t, err)
	tt.Equal(t, []any{true}, v)
}

func TestParserParseReaderSplitDecimal(t *testing.T) {
	// A short read can end right after the decimal point.
	for _, d := range []struct {
		src    string
		expect any
	}{
		{src: "1.5", expect: 1.5},
		{src: "[0.5 ]", expect: []any{0.5}},
		{src: "[1.25,-2.5e2]", expect: []any{1.25, -250.0}},
		{src: `{"a":1.5}`, expect: map[string]any{"a": 1.5}},
	} {
		var p sen.Parser
		v, err := p.ParseReader(iotest.OneByteReader(strings.NewReader(d.src)))
		tt.Nil(t, err, d.src)
		tt.Equal(t, d.expect, v, d.src)
	}
	var p sen.Parser
	_, err := p.ParseReader(iotest.OneByteReader(strings.NewReader("[1.]")))
	tt.NotNil(t, err)
	_, err = p.ParseReader(iotest.OneByteReader(strings.NewReader("1.")))
	tt.NotNil(t, err)
}

func TestParserParseReaderErr(t *testing.T) {
	var p sen.Parser
	_, err := p.ParseReader(iotest.DataErrReader(strings.NewReader("[1 2}")))
	tt.NotNil(t, err)

	r := tt.ShortReader{Max: 5000, Content: []byte("[ 123" + strings.Repeat(",  123", 120) + "]")}
	_, err = p.ParseReader(&r)
	tt.NotNil(t, err)
}

func TestParserEndOfInputErrorColumn(t *testing.T) {
	// An input that ends with a newline has its end at column 1 of the
	// next line.
	for _, d := range []struct{ src, expect string }{
		{"{\n  \"a\":\n", "not closed at 3:1"},
		{"[\n    1,\n", "not closed at 3:1"},
		{"[\n  [\n", "not closed at 3:1"},
		{"[\"abc\",\n", "not closed at 2:1"},
		{"[\n 1\n", "not closed at 3:1"},
		// More than one read of the 4096 byte reader buffer.
		{"[" + strings.Repeat(" ", 5000) + "\n  [\n", "not closed at 3:1"},
		{"[\n" + strings.Repeat(" ", 5000) + "[\n    1", "not closed at 3:6"},
	} {
		var p sen.Parser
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
		var toker sen.Tokenizer
		err = toker.Parse([]byte(d.src), &oj.ZeroHandler{})
		if err == nil || err.Error() != d.expect {
			t.Errorf("Tokenizer %q: expected %q, got %v", d.src, d.expect, err)
		}
		for _, r := range []io.Reader{
			strings.NewReader(d.src),
			iotest.OneByteReader(strings.NewReader(d.src)),
			iotest.DataErrReader(strings.NewReader(d.src)), // io.EOF comes with the last bytes
		} {
			err = toker.Load(r, &oj.ZeroHandler{})
			if err == nil || err.Error() != d.expect {
				t.Errorf("Load %q: expected %q, got %v", d.src, d.expect, err)
			}
		}
	}
}

func TestParserParseChan(t *testing.T) {
	var results []byte
	rc := make(chan any, 10)
	var p sen.Parser
	_, err := p.Parse([]byte(callbackSEN), rc)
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
		results = append(results, fmt.Sprintf("%v", n)...)
	}
	tt.Equal(t, `1 [2] map[x:3] true false 123`, string(results))

	results = results[:0]
	_, err = p.Parse([]byte(tokenSEN), rc)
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
		results = append(results, fmt.Sprintf("%v", n)...)
	}
	tt.Equal(t, `abc def`, string(results))
}

func TestParserParseReaderChan(t *testing.T) {
	var results []byte
	rc := make(chan any, 10)
	_, err := sen.ParseReader(strings.NewReader(callbackSEN), rc)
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
		results = append(results, fmt.Sprintf("%v", n)...)
	}
	tt.Equal(t, `1 [2] map[x:3] true false 123`, string(results))
}

func TestMustParsePanic(t *testing.T) {
	tt.Panic(t, func() { _ = sen.MustParse([]byte("[1 2}")) })
}

func TestMustParseReaderPanic(t *testing.T) {
	tt.Panic(t, func() { _ = sen.MustParseReader(strings.NewReader("[1 2}")) })
}

func TestParserMustParsePanic(t *testing.T) {
	var p sen.Parser
	tt.Panic(t, func() { _ = p.MustParse([]byte("[1 2}")) })
}

func TestParserMustParseReader(t *testing.T) {
	var p sen.Parser
	tt.Panic(t, func() { _ = p.MustParseReader(iotest.DataErrReader(strings.NewReader("[1 2}"))) })
}

func TestParserPlus(t *testing.T) {
	src := `['abc' + "def" + 'ghi']`
	v := sen.MustParse([]byte(src))
	tt.Equal(t, []any{"abcdefghi"}, v)

	src = `{a: abc + "def" + 'ghi'}`
	v = sen.MustParse([]byte(src))
	tt.Equal(t, map[string]any{"a": "abcdefghi"}, v)
}

func TestParserTokenFunc(t *testing.T) {
	v := sen.MustParse([]byte("fun(123)"))
	tt.Equal(t, 123, v)

	v = sen.MustParse([]byte(`[fun("xyz")]`))
	tt.Equal(t, []any{"xyz"}, v)

	p := sen.Parser{}
	p.AddTokenFunc("fun", func(args ...any) any {
		var sum int64
		for _, a := range args {
			i, _ := a.(int64)
			sum += i
		}
		return sum
	})
	v = p.MustParse([]byte("fun(1,2,3)"))
	tt.Equal(t, 6, v)

	_, err := sen.Parse([]byte("[1,2,3)"))
	tt.NotNil(t, err)

	_, err = sen.Parse([]byte("3)"))
	tt.NotNil(t, err)

	src := strings.Repeat(" ", 4094) + "fun(1,3,5)"
	v = p.MustParseReader(strings.NewReader(src))
	tt.Equal(t, 9, v)

	src = strings.Repeat(" ", 4090) + "fun(abc)"
	v = sen.MustParseReader(strings.NewReader(src))
	tt.Equal(t, "abc", v)
}

func TestParserNumConv(t *testing.T) {
	v := sen.MustParse([]byte("0.1234567890123456789"))
	tt.Equal(t, json.Number("0.1234567890123456789"), v)

	v = sen.MustParse([]byte("0.1234567890123456789"), ojg.NumConvFloat64)
	tt.Equal(t, 0.123456789012345678, v)

	v = sen.MustParse([]byte("0.1234567890123456789"), ojg.NumConvString)
	tt.Equal(t, "0.1234567890123456789", v)

	v = sen.MustParse([]byte("12345678901234567890e-1"), ojg.NumConvFloat64)
	tt.Equal(t, 1234567890123456789.0, v)

	v = sen.MustParseReader(strings.NewReader("0.1234567890123456789"), ojg.NumConvFloat64)
	tt.Equal(t, 0.123456789012345678, v)
}

func TestParserCComment(t *testing.T) {
	src := `[abc /* def */ ghi]`
	v := sen.MustParse([]byte(src))
	tt.Equal(t, []any{"abc", "ghi"}, v)

	src = `[abc /* def * xyz */ ghi]`
	v = sen.MustParse([]byte(src))
	tt.Equal(t, []any{"abc", "ghi"}, v)

	src = `
[abc ghi]
`
	v = sen.MustParse([]byte(src))
	tt.Equal(t, []any{"abc", "ghi"}, v)

	src = `// A comment at the start.
[abc ghi]
`
	v = sen.MustParse([]byte(src))
	tt.Equal(t, []any{"abc", "ghi"}, v)

	src = `/* Some old JSON files start
 * with a comment.
 */
[abc ghi]
`
	v = sen.MustParse([]byte(src))
	tt.Equal(t, []any{"abc", "ghi"}, v)
	src = `
/* Some old JSON files start *
 * with a comment.
 */
[abc ghi]
`
	v = sen.MustParse([]byte(src))
	tt.Equal(t, []any{"abc", "ghi"}, v)
}

func TestParserCCommentStars(t *testing.T) {
	for _, src := range []string{
		"[abc /** def **/ ghi]",
		"[abc /***/ ghi]",
		"[abc /* def ** xyz ***/ ghi]",
		"/** A comment at the start. **/\n[abc ghi]",
		"/**\n * A comment at the start.\n **/\n[abc ghi]",
	} {
		t.Run(src, func(t *testing.T) {
			v, err := sen.Parse([]byte(src))
			tt.Nil(t, err)
			tt.Equal(t, []any{"abc", "ghi"}, v)

			v, err = sen.ParseReader(iotest.OneByteReader(strings.NewReader(src)))
			tt.Nil(t, err)
			tt.Equal(t, []any{"abc", "ghi"}, v)
		})
	}
}

// TestParserParseConcat exercises the '+' string-concatenation operator,
// including malformed uses that must return an error rather than panic.
func TestParserParseConcat(t *testing.T) {
	// Valid concatenations.
	for _, d := range []rdata{
		{src: `["a" + "b"]`, value: []any{"ab"}},
		{src: `["a" + "b" + "c"]`, value: []any{"abc"}},
		{src: `[abc + "d"]`, value: []any{"abcd"}},
		{src: `{x:"a" + "b"}`, value: map[string]any{"x": "ab"}},
		{src: `{x:"a" + "b" + "c"}`, value: map[string]any{"x": "abc"}},
	} {
		var p sen.Parser
		v, err := p.Parse([]byte(d.src))
		tt.Nil(t, err, d.src)
		tt.Equal(t, d.value, v, d.src)
	}

	// Malformed uses of '+' must error, not panic. A leading '+' has no
	// operand and a '+' after a non-string value has no string to extend.
	for _, src := range []string{
		`+`,
		`+""`,
		`+"x"`,
		`"x"+`,
		`[1 +"x"]`,
		`[true +"x"]`,
		`[null +"x"]`,
		`{x:1 +"y"}`,
	} {
		var p sen.Parser
		_, err := p.Parse([]byte(src))
		tt.NotNil(t, err, src)
	}
}

// TestParserParseConcatReuse verifies that a parser reused after a failed
// parse that ended mid-concatenation does not carry the concatenation state
// into the next parse (which previously caused an index-out-of-range panic).
func TestParserParseConcatReuse(t *testing.T) {
	var p sen.Parser
	_, err := p.Parse([]byte(`["a" +`)) // incomplete, leaves concat pending
	tt.NotNil(t, err)
	v, err := p.Parse([]byte(`""`))
	tt.Nil(t, err)
	tt.Equal(t, "", v)
}

func TestParserSurrogateReuse(t *testing.T) {
	// A high half left pending by an aborted parse must not pair with a low
	// half in the next one.
	var p sen.Parser
	_, err := p.Parse([]byte(`"\ud83d`))
	tt.NotNil(t, err)
	v, err := p.Parse([]byte(`"abc\ude00"`))
	tt.Nil(t, err)
	tt.Equal(t, "abc\uFFFD", v)

	_, err = p.ParseReader(strings.NewReader(`"\ud83d`))
	tt.NotNil(t, err)
	v, err = p.ParseReader(strings.NewReader(`"abc\ude00"`))
	tt.Nil(t, err)
	tt.Equal(t, "abc\uFFFD", v)
}

func TestParserEmpty(t *testing.T) {
	for _, src := range []string{"", " ", "\n", "// hi\n", "/* hi */"} {
		_, err := sen.Parse([]byte(src))
		tt.NotNil(t, err, src)

		_, err = sen.ParseReader(strings.NewReader(src))
		tt.NotNil(t, err, src)
	}

	// null is a value, and a reused parser does not keep the empty state.
	var p sen.Parser
	_, err := p.Parse([]byte(""))
	tt.NotNil(t, err)
	v, err := p.Parse([]byte("null"))
	tt.Nil(t, err)
	tt.Nil(t, v)
}

func TestParserBlankIsNil(t *testing.T) {
	long := strings.Repeat(" \n", 5000)
	p := sen.Parser{}
	for _, src := range []string{
		"",
		" \t\r\n",
		"\x00\x0c\x1e",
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
		_, err = p.Parse([]byte(src), func(any) { calls++ }, ojg.BlankIsNil)
		tt.Nil(t, err, src)
		_, err = p.ParseReader(strings.NewReader(src), func(any) bool { calls++; return false }, ojg.BlankIsNil)
		tt.Nil(t, err, src)
		tt.Equal(t, 0, calls, src)

		rc := make(chan any, 10)
		_, err = p.Parse([]byte(src), rc, ojg.BlankIsNil)
		tt.Nil(t, err, src)
		_, err = p.ParseReader(strings.NewReader(src), rc, ojg.BlankIsNil)
		tt.Nil(t, err, src)
		tt.Equal(t, 0, len(rc), src)
	}
}

// A null is a document so there is a call for it.
func TestParserBlankIsNilNull(t *testing.T) {
	p := sen.Parser{}
	calls := 0
	cb := func(any) { calls++ }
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
	p := sen.Parser{}
	for _, src := range []string{"[1,", "{", "\"", long + "[1,", "[1," + long, "\x01" + long + "[1,"} {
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
	p := sen.Parser{}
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
	tt.Panic(t, func() { sen.Scan(strings.NewReader(" "), 1, '\n', struct{}{}) })
}

func TestParserBlankIsNilFuncs(t *testing.T) {
	for _, f := range []func() (any, error){
		func() (any, error) { return sen.Parse([]byte("\n"), ojg.BlankIsNil) },
		func() (any, error) { return sen.MustParse([]byte("\n"), ojg.BlankIsNil), nil },
		func() (any, error) { return sen.ParseReader(strings.NewReader("\n"), ojg.BlankIsNil) },
		func() (any, error) { return sen.MustParseReader(strings.NewReader("\n"), ojg.BlankIsNil), nil },
		func() (any, error) { return (&sen.Parser{}).MustParse([]byte("\n"), ojg.BlankIsNil), nil },
		func() (any, error) {
			return (&sen.Parser{}).MustParseReader(strings.NewReader("\n"), ojg.BlankIsNil), nil
		},
	} {
		v, err := f()
		tt.Nil(t, err)
		tt.Nil(t, v)
	}
}
