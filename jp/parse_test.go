// Copyright (c) 2020, Peter Ohler, All rights reserved.

package jp_test

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/ohler55/ojg/jp"
	"github.com/ohler55/ojg/tt"
)

type xdata struct {
	src    string
	expect string
	err    string
}

func TestParse(t *testing.T) {
	jp.CompileScript = nil
	for i, d := range []xdata{
		{src: "@", expect: "@"},
		{src: "$", expect: "$"},
		{src: "@.abc", expect: "@.abc"},
		{src: "@.a.b.c", expect: "@.a.b.c"},
		{src: "$.abc", expect: "$.abc"},
		{src: "$.a.b.c", expect: "$.a.b.c"},
		{src: "abc", expect: "abc"},
		{src: "abc.def", expect: "abc.def"},
		{src: "abc.*.def", expect: "abc.*.def"},
		{src: "@..", expect: "@.."},
		{src: "@..x.y", expect: "@..x.y"},
		{src: "@.*", expect: "@.*"},
		{src: "@['x']", expect: "@.x"},
		{src: "@['@x']", expect: "@['@x']"},
		{src: "[?@['@type'] == 'something']", expect: "[?(@['@type'] == 'something')]"},
		{src: "[1,2]", expect: "[1,2]"},
		{src: "abc..def", expect: "abc..def"},
		{src: "$..[1]", expect: "$..[1]"},
		{src: "$..[-1].x", expect: "$..[-1].x"},
		{src: "$..['x y']", expect: "$..['x y']"},
		{src: "@..[*]", expect: "@..[*]"},
		{src: "..[1:3]", expect: "..[1:3]"},
		{src: "$.a..['b','c']", expect: "$.a..['b','c']"},
		{src: "$..[?(@.x)]", expect: "$..[?(@.x)]"},
		{src: "abc[*].def", expect: "abc[*].def"},
		{src: "abc[0].def", expect: "abc[0].def"},
		{src: "abc[-1].def", expect: "abc[-1].def"},
		{src: "abc[2].def", expect: "abc[2].def"},
		{src: "abc[ -2 ].def", expect: "abc[-2].def"},
		{src: "abc[\t-2\t].def", expect: "abc[-2].def"},
		{src: "abc[\n-2\n].def", expect: "abc[-2].def"},
		{src: "abc[\r-2\r].def", expect: "abc[-2].def"},
		{src: "abc[1:3]", expect: "abc[1:3]"},
		{src: "abc[1:]", expect: "abc[1:]"},
		{src: "abc[0:]", expect: "abc[0:]"},
		{src: "abc[:]", expect: "abc[:]"},
		{src: "abc[:3]", expect: "abc[:3]"},
		{src: "a[:].b", expect: "a[:].b"},
		{src: "abc[::2]", expect: "abc[::2]"},
		{src: "abc[1:5:2]", expect: "abc[1:5:2]"},
		{src: "abc[:-1]", expect: "abc[:-1]"},
		{src: "$['abc']", expect: "$.abc"},
		{src: "$['cognito:username']", expect: "$['cognito:username']"},
		{src: "$['a:b:c']", expect: "$['a:b:c']"},
		{src: "$[':']", expect: "$[':']"},
		{src: "$[':start']", expect: "$[':start']"},
		{src: "$['end:']", expect: "$['end:']"},
		{src: "$['a::b']", expect: "$['a::b']"},
		{src: "$['a b']", expect: "$['a b']"},
		{src: "$['ぴーたー']", expect: "$.ぴーたー"},
		{src: "$[1,2]", expect: "$[1,2]"},
		{src: "$[1,2,3]", expect: "$[1,2,3]"},
		{src: "$['a','b']", expect: "$['a','b']"},
		{src: "$[1,'a']", expect: "$[1,'a']"},
		{src: "$[1,'a',2,'b']", expect: "$[1,'a',2,'b']"},
		{src: "$[ 1, 'a' , 2 ,'b' ]", expect: "$[1,'a',2,'b']"},
		{src: "$[\t1,\n'a'\r,\t2\n,\r'b'\t]", expect: "$[1,'a',2,'b']"},
		{src: "$[1\n:\t5]", expect: "$[1:5]"},
		{src: "$[1:5 :2]", expect: "$[1:5:2]"},
		{src: "$[1:5:\t2]", expect: "$[1:5:2]"},
		{src: "$[1::\n2]", expect: "$[1::2]"},
		{src: "$[::2\r]", expect: "$[::2]"},
		{src: "$[1: ]", expect: "$[1:]"},
		{src: "$[: \n]", expect: "$[:]"},
		{src: "$ .a", expect: "$.a"},
		{src: "$.a\n[0]\r.b", expect: "$.a[0].b"},
		{src: "$ ..a", expect: "$..a"},
		{src: "$[?(@.x == true)]", expect: "$[?(@.x == true)]"},
		{src: "$[?(@.x == false)]", expect: "$[?(@.x == false)]"},
		{src: "$[?(@.x == Nothing)]", expect: "$[?(@.x == Nothing)]"},
		{src: "$[?(@.x == null)]", expect: "$[?(@.x == null)]"},
		{src: "$[?(@.x == 'abc')]", expect: "$[?(@.x == 'abc')]"},
		{src: "$[?(1==1)]", expect: "$[?(1 == 1)]"},
		{src: "$[?@.x==-1]", expect: "$[?(@.x == -1)]"},
		{src: "$[?@.x==-0]", expect: "$[?(@.x == 0)]"},
		{src: "$[?@.x==0.5]", expect: "$[?(@.x == 0.5)]"},
		{src: "$[?@.x==-0.5]", expect: "$[?(@.x == -0.5)]"},
		{src: "$[?@.x!=-1]", expect: "$[?(@.x != -1)]"},
		{src: "$[?@.x<-1]", expect: "$[?(@.x < -1)]"},
		{src: "$[?@.x<=-1]", expect: "$[?(@.x <= -1)]"},
		{src: "$[?@.x>-9]", expect: "$[?(@.x > -9)]"},
		{src: "$[?@.x>=-1.5]", expect: "$[?(@.x >= -1.5)]"},
		{src: "$[?(@.x+-1 == 0)]", expect: "$[?(@.x + -1 == 0)]"},
		{src: "$[?(@.x--1 == 0)]", expect: "$[?(@.x - -1 == 0)]"},
		{src: "$[?(2*-1 == @.x)]", expect: "$[?(2 * -1 == @.x)]"},
		{src: "$[?(@.x*2 == 4)]", expect: "$[?(@.x * 2 == 4)]"},
		{src: "$[?(@['x']*@[0] == 4)]", expect: "$[?(@.x * @[0] == 4)]"},
		{src: "$[?(@*2 == 4)]", expect: "$[?(@ * 2 == 4)]"},
		{src: "$[?(@.**2 == 4)]", expect: "$[?(@.* * 2 == 4)]"},
		{src: "$[?(@.x/-1 == 0)]", expect: "$[?(@.x / -1 == 0)]"},
		{src: "$[?(@.x)]", expect: "$[?(@.x)]"},
		{src: "$[?@.x]", expect: "$[?(@.x)]"},
		{src: "$[?\t@.x\t==\t1\t]", expect: "$[?(@.x == 1)]"},
		{src: "$[?\n@.x\n==\n1\n]", expect: "$[?(@.x == 1)]"},
		{src: "$[?\r@.x\r==\r1\r]", expect: "$[?(@.x == 1)]"},
		{src: "$[?@.x [0]\t==\t1]", expect: "$[?(@.x[0] == 1)]"},
		{src: "$[?length(@ .a .b) == 3]", expect: "$[?(length(@.a.b) == 3)]"},
		{src: "$[?length(@)==length($ [0] .a)]", expect: "$[?(length(@) == length($[0].a))]"},
		{src: "$[?!match(@.a, 'a.*') && count(@.*) > 1]", expect: "$[?(!match(@.a, 'a.*') && count(@.*) > 1)]"},
		{src: "$[?match(@.a, 'a' + 'b')]", expect: "$[?(match(@.a, ('a' + 'b')))]"},
		{src: "$[?search(@.a, @.b + '.*') && @.c]", expect: "$[?(search(@.a, (@.b + '.*')) && @.c)]"},
		{src: "$[?true == @.a || @.b]", expect: "$[?(true == @.a || @.b)]"},
		{src: `['a\\b']`, expect: `['a\\b']`},
		{src: `$["\/"]`, expect: `$['/']`},
		{src: `$['\ud83d\ude00']`, expect: "$.😀"},
		{src: `[:]`, expect: `[:]`},
		{src: `[::]`, expect: `[:]`},
		{src: `[1:2:]`, expect: `[1:2]`},
		{src: `[1:2:2]`, expect: `[1:2:2]`},
		{src: "[9007199254740991]", expect: "[9007199254740991]"},
		{src: "[-9007199254740991]", expect: "[-9007199254740991]"},
		{src: "[0]", expect: "[0]"},
		{src: "[-1:0]", expect: "[-1:0]"},
		{src: "[?@.x == 'abc']", expect: "[?(@.x == 'abc')]"},
		{src: "$[?@.a||@.b]", expect: "$[?(@.a || @.b)]"},
		{src: "$[?@.a|| @.b]", expect: "$[?(@.a || @.b)]"},
		{src: "$[?@.a||\t@.b]", expect: "$[?(@.a || @.b)]"},
		{src: "$[?@.a||\n@.b]", expect: "$[?(@.a || @.b)]"},
		{src: "$[?!@.a||@.b]", expect: "$[?(!@.a || @.b)]"},
		{src: "$[?@.a||(@.b)]", expect: "$[?(@.a || @.b)]"},
		{src: "$['a|b']", expect: "$['a|b']"},
		{src: "$[?@.a&&!@.b]", expect: "$[?(@.a && !@.b)]"},
		{src: "$[?@.a||!@.b]", expect: "$[?(@.a || !@.b)]"},
		{src: "$[?@.a &&!@.b]", expect: "$[?(@.a && !@.b)]"},
		{src: "$[?!@.a&&!@.b]", expect: "$[?(!@.a && !@.b)]"},
		{src: "$[?@.a==1&&!@.b]", expect: "$[?(@.a == 1 && !@.b)]"},
		{src: "$[?@.a&&!(@.b)]", expect: "$[?(@.a && !@.b)]"},

		{src: "$[1,'a']  ", err: "parse error at 9 in $[1,'a']  "},
		{src: "$.cognito:username", err: "parse error at 10 in $.cognito:username"},
		{src: "abc..cognito:username", err: "parse error at 13 in abc..cognito:username"},
		{src: "$.a|b", err: "parse error at 4 in $.a|b"},
		{src: "abc..a|b", err: "parse error at 7 in abc..a|b"},
		{src: "$.:foo", err: "an expression fragment can not start with a ':' at 4 in $.:foo"},
		{src: "$.\ta", err: "an expression fragment can not start with a '\t' at 4 in $.\ta"},
		{src: "$. a", err: "an expression fragment can not start with a ' ' at 4 in $. a"},
		{src: "$.a. b", err: "an expression fragment can not start with a ' ' at 6 in $.a. b"},
		{src: "$.. a", err: "parse error at 4 in $.. a"},
		{src: "$.. [0]", err: "parse error at 4 in $.. [0]"},
		{src: "$ *", err: "parse error at 2 in $ *"},
		{src: "$.a*", err: "parse error at 4 in $.a*"},
		{src: " [0]", err: "parse error at 1 in  [0]"},
		{src: "$.a b", err: "parse error at 4 in $.a b"},
		{src: "$$", err: "parse error at 2 in $$"},
		{src: "$@", err: "parse error at 2 in $@"},
		{src: "@@", err: "parse error at 2 in @@"},
		{src: "$.a$", err: "parse error at 4 in $.a$"},
		{src: "$[?@.a==$$]", err: "'' is not a valid operation at 10 in $[?@.a==$$]"},
		{src: "$[1:5 3]", err: "invalid slice syntax at 8 in $[1:5 3]"},
		{src: "$[1:5:- 2]", err: "expected a number at 9 in $[1:5:- 2]"},
		{src: "$[\f'a']", err: "parse error at 3 in $[\f'a']"},
		{src: "$.a:b.c", err: "parse error at 4 in $.a:b.c"},
		{src: "abc.", err: "not terminated at 5 in abc."},
		{src: "abc.+", err: "an expression fragment can not start with a '+' at 6 in abc.+"},
		{src: "abc..+", err: "parse error at 6 in abc..+"},
		{src: `['\z']`, err: "0x7a (z) is not a valid escaped character"},
		{src: `['\xx']`, err: "0x78 (x) is not a valid hexadecimal character"},
		{src: `['\x1`, err: "0x31 (1) is not a valid escaped character"},
		{src: `['\x`, err: "0x78 (x) is not a valid escaped character"},
		{src: `['\u0a`, err: "0x61 (a) is not a valid escaped character"},
		{src: `['\ud83d\u12`, err: `unpaired surrogate 0xd83d at 9 in ['\ud83d\u12`},
		{src: `['\ud83d\uzzzz']`, err: "0x7a (z) is not a valid hexadecimal character"},
		{src: `$["\uD800"]`, err: `unpaired surrogate 0xd800 at 10 in $["\uD800"]`},
		{src: `$["\uDC00"]`, err: `unpaired surrogate 0xdc00 at 10 in $["\uDC00"]`},
		{src: `$['a\uDC00']`, err: `unpaired surrogate 0xdc00 at 11 in $['a\uDC00']`},
		{src: `$["\ud83d\u0041"]`, err: `unpaired surrogate 0xd83d at 10 in $["\ud83d\u0041"]`},
		{src: `$["\ud83d\ud83d\ude00"]`, err: `unpaired surrogate 0xd83d at 10 in $["\ud83d\ud83d\ude00"]`},
		{src: `$["\ud83dxuDE00"]`, err: `unpaired surrogate 0xd83d at 10 in $["\ud83dxuDE00"]`},
		{src: `$["\ud83d\nDE00"]`, err: `unpaired surrogate 0xd83d at 10 in $["\ud83d\nDE00"]`},
		{src: `$["\ude00\ud83d"]`, err: `unpaired surrogate 0xde00 at 10 in $["\ude00\ud83d"]`},
		{src: `$[?@.a=='\ud83d']`, err: `unpaired surrogate 0xd83d at 16 in $[?@.a=='\ud83d']`},
		{src: "$['a\x01']", err: "control character 0x01 must be escaped at 6 in $['a\x01']"},
		{src: "$[\"a\x1f\"]", err: "control character 0x1f must be escaped at 6 in $[\"a\x1f\"]"},
		{src: "$['a','b\tc']", err: "control character 0x09 must be escaped at 10 in $['a','b\tc']"},
		{src: "$['\\n\x00']", err: "control character 0x00 must be escaped at 7 in $['\\n\x00']"},
		{src: "$[?@.a=='x\ny']", err: "control character 0x0a must be escaped at 12 in $[?@.a=='x\ny']"},
		{src: "['", err: "not terminated at 3 in ['"},
		{src: `$["`, err: `not terminated at 4 in $["`},
		{src: "$['a", err: "not terminated at 5 in $['a"},
		{src: "$['a','", err: "not terminated at 8 in $['a','"},
		{src: `$['\`, err: `not terminated at 5 in $['\`},
		{src: `$['\n`, err: `not terminated at 6 in $['\n`},
		{src: "$[?@.a=='", err: "not terminated at 10 in $[?@.a=='"},
		{src: "$[?@.a =~ /", err: "not terminated at 12 in $[?@.a =~ /"},
		{src: "[", err: "not terminated at 2 in ["},
		{src: "]", err: "parse error at 1 in ]"},
		{src: "[]", err: "parse error at 2 in []"},
		{src: "[**", err: "not terminated at 4 in [**"},
		{src: "['x'z]", err: "invalid bracket fragment at 6 in ['x'z]"},
		{src: "[.x]", err: "invalid bracket fragment at 3 in [.x]"},
		{src: "[..x]", err: "not terminated at 5 in [..x]"},
		{src: "[(x)]", err: "jp.CompileScript has not been set"},
		{src: "[(x)", err: "not terminated at 3 in [(x)"},
		{src: "$[?(@.a)][(x)]", err: "jp.CompileScript has not been set"},
		{src: "$['a)]'][(x)]", err: "jp.CompileScript has not been set"},
		{src: "$[?(@.a)][(x)", err: "not terminated at 12 in $[?(@.a)][(x)"},
		{src: "[-x]", err: "expected a number at 4 in [-x]"},
		{src: "[0x]", err: "invalid bracket fragment at 4 in [0x]"},
		{src: "[x]", err: "parse error at 2 in [x]"},
		{src: "[?(@.x == 1.2e", err: "expected a number at 15 in [?(@.x == 1.2e"},
		{src: "[?(@.x == 1e", err: "expected a number at 13 in [?(@.x == 1e"},
		{src: "[?(@.x == 1e+", err: "expected a number at 14 in [?(@.x == 1e+"},
		{src: "$[?@.a==1.]", err: "expected a number at 11 in $[?@.a==1.]"},
		{src: "$[?@.a==1.e1]", err: "expected a number at 11 in $[?@.a==1.e1]"},
		{src: "$[?@.a==1.-1]", err: "expected a number at 11 in $[?@.a==1.-1]"},
		{src: "$[?@.a==1e]", err: "expected a number at 11 in $[?@.a==1e]"},
		{src: "$[?@.a==1e-]", err: "expected a number at 12 in $[?@.a==1e-]"},
		{src: "$[?@.a==1e+-1]", err: "expected a number at 12 in $[?@.a==1e+-1]"},
		{src: "$[?@.a==1.5e]", err: "expected a number at 13 in $[?@.a==1.5e]"},
		{src: "$[?@.a==00]", err: "a number can not have a leading zero at 11 in $[?@.a==00]"},
		{src: "$[?@.a==01]", err: "a number can not have a leading zero at 11 in $[?@.a==01]"},
		{src: "$[?@.a==-01]", err: "a number can not have a leading zero at 12 in $[?@.a==-01]"},
		{src: "$[?@.a==01.5]", err: "a number can not have a leading zero at 11 in $[?@.a==01.5]"},
		{src: "$[?@.a==01e1]", err: "a number can not have a leading zero at 11 in $[?@.a==01e1]"},
		{src: "$[01]", err: "a number can not have a leading zero at 6 in $[01]"},
		{src: "$[-01]", err: "a number can not have a leading zero at 7 in $[-01]"},
		{src: "$[-0]", err: "a number can not be a negative zero at 6 in $[-0]"},
		{src: "$[01:]", err: "a number can not have a leading zero at 6 in $[01:]"},
		{src: "$[:-0]", err: "a number can not be a negative zero at 7 in $[:-0]"},
		{src: "$[::01]", err: "a number can not have a leading zero at 8 in $[::01]"},
		{src: "$[::-0]", err: "a number can not be a negative zero at 8 in $[::-0]"},
		{src: "[-", err: "expected a number at 3 in [-"},
		{src: "[1", err: "expected a number at 3 in [1"},
		{src: "[1,", err: "not terminated at 4 in [1,"},
		{src: "[:", err: "not terminated at 3 in [:"},
		{src: "[::", err: "not terminated at 4 in [::"},
		{src: "[:-x", err: "expected a number at 5 in [:-x"},
		{src: "[1:-x", err: "expected a number at 6 in [1:-x"},
		{src: "[1::-x", err: "expected a number at 7 in [1::-x"},
		{src: "[1:2:", err: "not terminated at 6 in [1:2:"},
		{src: "[1:2:-x", err: "expected a number at 8 in [1:2:-x"},
		{src: "[2,3:", err: "not terminated at 6 in [2,3:"},
		{src: "[2,3x", err: "invalid union syntax at 6 in [2,3x"},
		{src: "[2,-", err: "expected a number at 5 in [2,-"},
		{src: "[2,x", err: "invalid union syntax at 5 in [2,x"},
		{src: "[9007199254740992]", err: "number out of range at 18 in [9007199254740992]"},
		{src: "[-9007199254740992]", err: "number out of range at 19 in [-9007199254740992]"},
		{src: "[18446744073709551615]", err: "number out of range at 19 in [18446744073709551615]"},
		{src: "[18446744073709551616]", err: "number out of range at 19 in [18446744073709551616]"},
		{src: "[99999999999999999999]", err: "number out of range at 18 in [99999999999999999999]"},
		{src: "[18446744073709551615,0]", err: "number out of range at 19 in [18446744073709551615,0]"},
		{src: "[0,18446744073709551615]", err: "number out of range at 21 in [0,18446744073709551615]"},
		{src: "[18446744073709551615:]", err: "number out of range at 19 in [18446744073709551615:]"},
		{src: "[:18446744073709551615]", err: "number out of range at 20 in [:18446744073709551615]"},
		{src: "[::18446744073709551615]", err: "number out of range at 21 in [::18446744073709551615]"},
		{src: "[1:2:18446744073709551615]", err: "number out of range at 23 in [1:2:18446744073709551615]"},
		{src: "[0,9007199254740992]", err: "number out of range at 20 in [0,9007199254740992]"},
		{src: "[9007199254740992:]", err: "number out of range at 18 in [9007199254740992:]"},
		{src: "[:-9007199254740992]", err: "number out of range at 20 in [:-9007199254740992]"},
		{src: "[::9007199254740992]", err: "number out of range at 20 in [::9007199254740992]"},
		{src: "[?", err: "not terminated at 3 in [?"},
		{src: "[?(", err: "'' is not a value or function at 4 in [?("},
		{src: "[?x", err: "'x' is not a value or function at 3 in [?x"},
		{src: "[?(@.x == 3)", err: "not terminated at 13 in [?(@.x == 3)"},
		{src: "[?(!(@.x == -x)", err: `strconv.ParseInt: parsing "-": invalid syntax at 14 in [?(!(@.x == -x)`},
		{src: "[?(!(@.x == 1)]", err: "not terminated at 15 in [?(!(@.x == 1)]"},
		{src: "[?(- == 1)]", err: `strconv.ParseInt: parsing "-": invalid syntax at 5 in [?(- == 1)]`},
		{src: "[?(2 ++ 1)]", err: "'++' is not a valid operation at 8 in [?(2 ++ 1)]"},
		{src: "[?(2 + -)]", err: `strconv.ParseInt: parsing "-": invalid syntax at 9 in [?(2 + -)]`},
		{src: "[?(2 + 1 ++)]", err: `'++' is not a valid operation at 12 in [?(2 + 1 ++)]`},
		{src: "[?(2 + 1 + -)]", err: `strconv.ParseInt: parsing "-": invalid syntax at 13 in [?(2 + 1 + -)]`},
		{src: "[?(2 + 1 * -)]", err: `strconv.ParseInt: parsing "-": invalid syntax at 13 in [?(2 + 1 * -)]`},
		{src: "[?(@.x == trux)]", err: "'trux' is not a value or function at 11 in [?(@.x == trux)]"},
		{src: "[?(@.x == fx)]", err: "'fx' is not a value or function at 11 in [?(@.x == fx)]"},
		{src: "[?(@.x == nulx)]", err: "'nulx' is not a value or function at 11 in [?(@.x == nulx)]"},
		{src: "[?(@.x == x)]", err: "'x' is not a value or function at 11 in [?(@.x == x)]"},
		{src: "[?(@.x -- x)]", err: "'--' is not a valid operation at 9 in [?(@.x -- x)]"},
		{src: "[?(@.x==- 1)]", err: "'==-' is not a valid operation at 9 in [?(@.x==- 1)]"},
		{src: "[?(@.x==-.1)]", err: "'==-' is not a valid operation at 9 in [?(@.x==-.1)]"},
		{src: "[?(@.x==-", err: "'==-' is not a valid operation at 9 in [?(@.x==-"},
		{src: "[?(@.x=-1)]", err: "'=-' is not a valid operation at 8 in [?(@.x=-1)]"},
		{src: "[?(@.x =", err: "equation not terminated at 9 in [?(@.x ="},
		{src: "[?(@.x in [1 2])]", err: "'' is not a valid operation at 14 in [?(@.x in [1 2])]"},
		{src: "$[?(@.x == North)]", err: "expected Nothing at 14 in $[?(@.x == North)]"},
		{src: "[?length]", err: "expected a length function at 9 in [?length]"},
		{src: "[?length", err: "expected a length function at 9 in [?length"},
		{src: "$[?count", err: "expected a count function at 9 in $[?count"},
		{src: "$[?match", err: "expected a match function at 9 in $[?match"},
		{src: "$[?count(@.a,@.b)==1]", err: "too many arguments to count at 13 in $[?count(@.a,@.b)==1]"},
		{src: "$[?length(@.a,@.b)==1]", err: "too many arguments to length at 14 in $[?length(@.a,@.b)==1]"},
		{src: "$[?match(@.a)==1]", err: "not enough arguments to match at 13 in $[?match(@.a)==1]"},
		{src: "$[?search(@.a)]", err: "not enough arguments to search at 14 in $[?search(@.a)]"},
		{src: "$[?count(1)>2]", err: "expected a query argument to count at 11 in $[?count(1)>2]"},
		{src: "$[?count('a')>2]", err: "expected a query argument to count at 13 in $[?count('a')>2]"},
		{src: "$[?count(true)>2]", err: "expected a query argument to count at 14 in $[?count(true)>2]"},
		{src: "$[?count(null)>2]", err: "expected a query argument to count at 14 in $[?count(null)>2]"},
		{src: "$[?length(@.*)<3]", err: "expected a singular query argument to length at 14 in $[?length(@.*)<3]"},
		{src: "$[?length(@[1, 2])<3]", err: "expected a singular query argument to length at 18 in $[?length(@[1, 2])<3]"},
		{src: "$[?length(@['a', 'b'])<3]", err: "expected a singular query argument to length at 22 in $[?length(@['a', 'b'])<3]"},
		{src: "$[?length($..a)<3]", err: "expected a singular query argument to length at 15 in $[?length($..a)<3]"},
		{src: "$[?match(@[0:2], 'a.*')]", err: "expected a singular query argument to match at 16 in $[?match(@[0:2], 'a.*')]"},
		{src: "$[?search(@.a, $[?@.b])]", err: "expected a singular query argument to search at 23 in $[?search(@.a, $[?@.b])]"},
		{src: "$[?length(@.a)]", err: "length must be used in a comparison at 15 in $[?length(@.a)]"},
		{src: "$[?count(@..*)]", err: "count must be used in a comparison at 15 in $[?count(@..*)]"},
		{src: "$[?value(@..*)]", err: "value must be used in a comparison at 15 in $[?value(@..*)]"},
		{src: "$[?value('a')=='a']", err: "expected a query argument to value at 13 in $[?value('a')=='a']"},
		{src: "$[?value(@.a,@.b)==1]", err: "too many arguments to value at 13 in $[?value(@.a,@.b)==1]"},
		{src: "$[?@.b && !length(@.a)]", err: "length must be used in a comparison at 23 in $[?@.b && !length(@.a)]"},
		{src: "$[?match(@.a, 'a.*')==true]", err: "match can not be used in a comparison at 27 in $[?match(@.a, 'a.*')==true]"},
		{src: "$[?search(@.a, 'a.*')==true]", err: "search can not be used in a comparison at 28 in $[?search(@.a, 'a.*')==true]"},
		{src: "$[?false!=match(@.a, 'a.*')]", err: "match can not be used in a comparison at 28 in $[?false!=match(@.a, 'a.*')]"},
		{src: "$[?(@.a)==1]", err: "a parenthesized query or literal can not be used in a comparison at 12 in $[?(@.a)==1]"},
		{src: "$[?1==(@.a)]", err: "a parenthesized query or literal can not be used in a comparison at 12 in $[?1==(@.a)]"},
		{src: "$[?@.a!=(1)]", err: "a parenthesized query or literal can not be used in a comparison at 12 in $[?@.a!=(1)]"},
		{src: "$[?true]", err: "a literal must be used in a comparison at 8 in $[?true]"},
		{src: "$[?'abc']", err: "a literal must be used in a comparison at 9 in $[?'abc']"},
		{src: "$[?2]", err: "a literal must be used in a comparison at 5 in $[?2]"},
		{src: "$[?null]", err: "a literal must be used in a comparison at 8 in $[?null]"},
		{src: "$[?@.a && false]", err: "a literal must be used in a comparison at 16 in $[?@.a && false]"},
		{src: "$[?!(1)]", err: "a literal must be used in a comparison at 8 in $[?!(1)]"},
	} {
		if testing.Verbose() {
			fmt.Printf("... %s\n", d.src)
		}
		x, err := jp.ParseString(d.src)
		if 0 < len(d.err) {
			tt.NotNil(t, err, d.src)
			tt.Equal(t, d.err, err.Error(), i, ": ", d.src)
		} else {
			tt.Nil(t, err, d.src)
			tt.NotNil(t, x)
			tt.Equal(t, d.expect, x.String(), i, ": ", d.src)
			y, err := jp.ParseString(x.String())
			tt.Nil(t, err, "reparse ", d.src)
			tt.Equal(t, d.expect, y.String(), "reparse ", d.src)
		}
	}
}

func BenchmarkParse(b *testing.B) {
	b.ReportAllocs()
	for n := 0; n < b.N; n++ {
		_ = jp.MustParse([]byte("@.abc.*[2,3]..xyz[2]"))
	}
}

func TestParseFloatOverflow(t *testing.T) {
	for _, literal := range []string{
		"1e309", "-1e309", "1.5e309", "-1.5e309",
		"1.7976931348623159e308", "-1.7976931348623159e308",
		strings.Repeat("9", 310) + ".0", "-" + strings.Repeat("9", 310) + ".0",
	} {
		t.Run(literal, func(t *testing.T) {
			expr := "@.a == " + literal
			for _, api := range []struct {
				name  string
				parse func() error
			}{
				{"ParseString", func() error { _, err := jp.ParseString("$[?" + expr + "]"); return err }},
				{"NewFilter", func() error { _, err := jp.NewFilter("[?" + expr + "]"); return err }},
				{"NewScript", func() error { _, err := jp.NewScript(expr); return err }},
			} {
				t.Run(api.name, func(t *testing.T) {
					err := api.parse()
					if err == nil || !strings.Contains(err.Error(), "value out of range") {
						t.Errorf("expected floating-point range error, got %v", err)
					}
				})
			}
		})
	}
}

func TestParseFloatFinite(t *testing.T) {
	for _, tc := range []struct {
		literal string
		value   float64
	}{
		{"1.5", 1.5}, {"-1.5", -1.5},
		{"1e308", 1e308}, {"-1e308", -1e308},
		{"1.7976931348623157e308", math.MaxFloat64},
		{"-1.7976931348623157e308", -math.MaxFloat64},
		{"5e-324", math.SmallestNonzeroFloat64}, {"1e-400", 0},
	} {
		t.Run(tc.literal, func(t *testing.T) {
			x, err := jp.ParseString("$[?@.a == " + tc.literal + "]")
			tt.Nil(t, err)
			doc := []any{map[string]any{"a": tc.value}}
			tt.Equal(t, doc, x.Get(doc))
			parsed, err := jp.ParseString(x.String())
			tt.Nil(t, err)
			tt.Equal(t, x.String(), parsed.String())
			tt.Equal(t, x.Get(doc), parsed.Get(doc))
		})
	}
}

func TestParsePedanticEscapes(t *testing.T) {
	jp.PedanticEscapes = true
	defer func() { jp.PedanticEscapes = false }()

	for i, d := range []xdata{
		{src: `$['\u0041']`, expect: `$.A`},
		{src: `$['\uD83D\uDE00']`, expect: `$.😀`},
		{src: `$['\'']`, expect: `$['\'']`},
		{src: `$["\""]`, expect: `$['"']`},
		{src: `$['"']`, expect: `$['"']`},
		{src: `$["a'b"]`, expect: `$['a\'b']`},
		{src: `$['\\', "\/"]`, expect: `$['\\','/']`},
		{src: `$[?@.a=="\""]`, expect: `$[?(@.a == '"')]`},
		{src: `['\xx']`, err: "0x78 (x) is not a valid escaped character"},
		{src: `$["\x12"]`, err: "0x78 (x) is not a valid escaped character"},
		{src: `['\x`, err: "0x78 (x) is not a valid escaped character"},
		{src: `$["\U1234"]`, err: "0x55 (U) is not a valid escaped character"},
		{src: `$["\U0010FFFF"]`, err: "0x55 (U) is not a valid escaped character"},
		{src: `$["\ud83d\U0000de00"]`, err: "unpaired surrogate 0xd83d at 10 in $[\"\\ud83d\\U0000de00\"]"},
		{src: `$["\'"]`, err: "0x27 (') is not a valid escaped character"},
		{src: `$['\"']`, err: "0x22 (\") is not a valid escaped character"},
		{src: `$[?@.a=="\'"]`, err: "0x27 (') is not a valid escaped character"},
		{src: `$[?@.a=='\"']`, err: "0x22 (\") is not a valid escaped character"},
		{src: `$['a', "\'"]`, err: "0x27 (') is not a valid escaped character"},
	} {
		x, err := jp.ParseString(d.src)
		if 0 < len(d.err) {
			tt.NotNil(t, err, d.src)
			tt.Equal(t, d.err, err.Error(), i, ": ", d.src)
		} else {
			tt.Nil(t, err, d.src)
			tt.Equal(t, d.expect, x.String(), i, ": ", d.src)
		}
	}
}

func TestParsePedanticEscapesDefault(t *testing.T) {
	// Without the option the lenient escapes are still accepted.
	for _, d := range []xdata{
		{src: `$['\x41']`, expect: `$.A`},
		{src: `$['\U0041']`, expect: `$.A`},
		{src: `$["\'"]`, expect: `$['\'']`},
		{src: `$['\"']`, expect: `$['\"']`},
	} {
		x, err := jp.ParseString(d.src)
		tt.Nil(t, err, d.src)
		tt.Equal(t, d.expect, x.String(), d.src)
	}
}

func TestPedanticEscapesRoundTrip(t *testing.T) {
	jp.PedanticEscapes = true
	defer func() { jp.PedanticEscapes = false }()

	for _, key := range []string{`a"b`, `a'b`, `a"b'c`, `a\"b`} {
		x := jp.R().Child(key)
		back, err := jp.ParseString(x.String())
		tt.Nil(t, err, key)
		tt.Equal(t, x.String(), back.String(), key)
		tt.Equal(t, key, string(back[1].(jp.Child)), key)
	}
	tt.Equal(t, `$['a"b']`, jp.R().Child(`a"b`).String())
	tt.Equal(t, `"a'b"`, string(jp.AppendString(nil, "a'b", '"')))
}

func TestScriptEmptyAndUnclosedList(t *testing.T) {
	data := []any{
		map[string]any{"a": []any{}},
		map[string]any{"a": []any{int64(1)}},
	}

	x, err := jp.ParseString("$[?@.a == []]")
	tt.Nil(t, err)
	tt.Equal(t, 1, len(x.Get(data)))

	x, err = jp.ParseString("$[?@.a == [ ]]")
	tt.Nil(t, err)
	tt.Equal(t, 1, len(x.Get(data)))

	x, err = jp.ParseString("$[?@.a in []]")
	tt.Nil(t, err)
	tt.Equal(t, 0, len(x.Get(data)))

	for _, bad := range []string{
		"@.a in [",
		"@.a in [1,",
		"@.a in [1, ",
		"@.a in [1,]",
		"@.a in [1",
	} {
		_, err = jp.NewScript(bad)
		tt.NotNil(t, err, bad)
	}
}
