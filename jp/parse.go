// Copyright (c) 2020, Peter Ohler, All rights reserved.

package jp

import (
	"bytes"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/ohler55/ojg"
)

const (
	//   0123456789abcdef0123456789abcdef
	tokenMap = "" +
		"................................" + // 0x00
		"...o.o..........oooooooooo.o...o" + // 0x20
		".oooooooooooooooooooooooooo...oo" + // 0x40
		".ooooooooooooooooooooooooooo.oo." + // 0x60
		"oooooooooooooooooooooooooooooooo" + // 0x80
		"oooooooooooooooooooooooooooooooo" + // 0xa0
		"oooooooooooooooooooooooooooooooo" + // 0xc0
		"oooooooooooooooooooooooooooooooo" //   0xe0

	// o for an operatio
	// v for a value start character
	//   0123456789abcdef0123456789abcdef
	eqMap = "" +
		"................................" + // 0x00
		".ov.v.ovv.oo.o.ovvvvvvvvvv..ooo." + // 0x20
		"v..............................." + // 0x40
		".....ov.oo....v.....v.......o.o." + // 0x60
		"................................" + // 0x80
		"................................" + // 0xa0
		"................................" + // 0xc0
		"................................" //   0xe0

	// s for a blank space character: space, tab, line feed, or carriage return
	//   0123456789abcdef0123456789abcdef
	spaceMap = "" +
		".........ss..s.................." + // 0x00
		"s..............................." + // 0x20
		"................................" + // 0x40
		"................................" + // 0x60
		"................................" + // 0x80
		"................................" + // 0xa0
		"................................" + // 0xc0
		"................................" //   0xe0
)

// Performance is less a concern with Expr parsing as it is usually done just
// once if performance is important. Alternatively, an Expr can be built using
// function calls or bare structs. Parsing is more for convenience. Using this
// approach over modes only adds 10% so a reasonable penalty for
// maintainability.
type parser struct {
	buf []byte
	pos int
}

// ParseString parses a string into an Expr.
func ParseString(s string) (x Expr, err error) {
	return Parse([]byte(s))
}

// MustParseString parses a string into an Expr and panics on error.
func MustParseString(s string) (x Expr) {
	return MustParse([]byte(s))
}

// Parse parses a []byte into an Expr.
func Parse(buf []byte) (x Expr, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = ojg.NewError(r)
		}
	}()
	x = MustParse(buf)

	return
}

// MustParse parses a []byte into an Expr and panics on error.
func MustParse(buf []byte) (x Expr) {
	p := parser{buf: buf}
	x = p.readExpr()
	if p.pos < len(buf) {
		p.raise("parse error")
	}
	return
}

func (p *parser) readExpr() (x Expr) {
	x = make(Expr, 0, 4)
	var f Frag
	first := true
	lastDescent := false
	for {
		if f = p.nextFrag(first, lastDescent); f == nil {
			return
		}
		first = false
		if _, ok := f.(Descent); ok {
			lastDescent = true
		} else {
			lastDescent = false
		}
		x = append(x, f)
	}
}

func (p *parser) nextFrag(first, lastDescent bool) (f Frag) {
	if p.pos < len(p.buf) {
		if !first && !lastDescent && spaceMap[p.buf[p.pos]] == 's' {
			// Blank space can come before a segment but not after the last one.
			start := p.pos
			if b := p.nextNonSpace(); b != '.' && b != '[' {
				p.pos = start
			}
		}
		b := p.buf[p.pos]
		p.pos++
		switch b {
		case '$':
			if first {
				f = Root('$')
			} else {
				// Not the start of a segment so leave it for the caller to
				// report as a parse error.
				p.pos--
			}
		case '@':
			if first {
				f = At('@')
			} else {
				p.pos--
			}
		case '.':
			f = p.afterDot()
		case '*':
			if first || lastDescent {
				return Wildcard('*')
			}
			// Not the start of a segment. In a filter it is a multiply.
			p.pos--
		case '[':
			f = p.afterBracket()
		case ']':
			p.pos--
			// done
		default:
			p.pos--
			if tokenMap[b] == 'o' {
				if first {
					f = p.afterDot()
				} else if lastDescent {
					f = p.afterDotDot()
				}
			}
		}
		// Any other character is the end of the Expr, figure out later if
		// that is an error.
	}
	return
}

func (p *parser) afterDot() Frag {
	if len(p.buf) <= p.pos {
		p.raise("not terminated")
	}
	start := p.pos
	b := p.buf[p.pos]
	p.pos++
	switch b {
	case '*':
		return Wildcard('*')
	case '.':
		return Descent('.')
	default:
		if tokenMap[b] == '.' {
			p.raise("an expression fragment can not start with a '%c'", b)
		}
	}
	for p.pos < len(p.buf) {
		if tokenMap[p.buf[p.pos]] == '.' {
			break
		}
		p.pos++
	}
	return Child(p.buf[start:p.pos])
}

func (p *parser) afterDotDot() Frag {
	start := p.pos
	p.pos++
	for p.pos < len(p.buf) {
		if tokenMap[p.buf[p.pos]] == '.' {
			break
		}
		p.pos++
	}
	return Child(p.buf[start:p.pos])
}

func (p *parser) afterBracket() Frag {
	if len(p.buf) <= p.pos {
		p.raise("not terminated")
	}
	b := p.skipSpace()
	switch b {
	case '*':
		// expect ] or a list
		b := p.skipSpace()
		switch b {
		case ']':
			return Wildcard('#')
		case ',':
			return p.readUnion(Wildcard('#'), b)
		}
		p.raise("not terminated")
	case '.':
		// [..] is the bracket form of a descent, emitted by
		// Expr.BracketString. Without it the expression cannot be read back.
		if len(p.buf) <= p.pos || p.buf[p.pos] != '.' {
			p.raise("invalid bracket fragment")
		}
		p.pos++
		if b = p.skipSpace(); b != ']' {
			p.raise("not terminated")
		}
		return Descent('.')
	case '\'', '"':
		s := p.readStr(b)
		b = p.skipSpace()
		switch b {
		case ']':
			return Child(s)
		case ',':
			return p.readUnion(Child(s), b)
		default:
			p.raise("invalid bracket fragment")
		}
	case ':':
		return p.readSlice(SliceNotSet)
	case '?':
		f, b := p.readFilter()
		if b == ',' {
			return p.readUnion(f, b)
		}
		return f
	case '(':
		return p.readProc()
	case '-', '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
		var i int
		i, b = p.readInt(b)
	Next:
		switch b {
		case ' ', '\t', '\n', '\r':
			b = p.skipSpace()
			goto Next
		case ']':
			return Nth(i)
		case ',':
			return p.readUnion(Nth(i), b)
		case ':':
			return p.readSlice(i)
		default:
			p.raise("invalid bracket fragment")
		}
	}
	p.pos--
	// Kind of ugly but needed to attain full cod coverage as the cover tool
	// and the compilier don't know about panics in functions so get the
	// return and raise on the same line.
	return func() Frag { p.raise("parse error"); return nil }()
}

func (p *parser) readInt(b byte) (int, byte) {
	// Allow numbers to begin with a zero.
	/*
		if b == '0' {
			if p.pos < len(p.buf) {
				b = p.buf[p.pos]
				p.pos++
			}
			return 0, b, nil
		}
	*/
	neg := b == '-'
	if neg {
		if len(p.buf) <= p.pos {
			p.raise("expected a number")
		}
		b = p.buf[p.pos]
		p.pos++
	}
	// RFC 9535 limits an index to the I-JSON range of -(2^53)+1 to (2^53)-1.
	// The mask keeps the limit within an int on 32 bit platforms.
	const limit = (1<<53 - 1) & math.MaxInt
	start := p.pos
	zero := b == '0'
	var u uint
	digits := 0
	for '0' <= b && b <= '9' {
		d := uint(b - '0')
		digits++
		if (limit-d)/10 < u {
			p.raise("number out of range")
		}
		u = u*10 + d
		if len(p.buf) <= p.pos {
			break
		}
		b = p.buf[p.pos]
		p.pos++
	}
	if p.pos == start {
		p.raise("expected a number")
	}
	// RFC 9535 does not allow an index with a leading zero or a negative zero.
	if zero && 1 < digits {
		p.raise("a number can not have a leading zero")
	}
	if neg && zero {
		p.raise("a number can not be a negative zero")
	}
	i := int(u)
	if neg {
		i = -i
	}
	return i, b
}

func (p *parser) readNum(b byte) any {
	var num []byte

	num = append(num, b)
	// Read digits first
	for p.pos < len(p.buf) {
		b = p.buf[p.pos]
		if b < '0' || '9' < b {
			break
		}
		num = append(num, b)
		p.pos++
	}
	digits := num
	if digits[0] == '-' {
		digits = digits[1:]
	}
	if 1 < len(digits) && digits[0] == '0' {
		p.raise("a number can not have a leading zero")
	}
	switch b {
	case '.':
		num = append(num, b)
		p.pos++
		start := len(num)
		for p.pos < len(p.buf) {
			b = p.buf[p.pos]
			if b < '0' || '9' < b {
				break
			}
			num = append(num, b)
			p.pos++
		}
		if len(num) == start {
			p.raise("expected a number")
		}
		if b == 'e' || b == 'E' {
			p.pos++
			num = append(num, b)
			if len(p.buf) <= p.pos {
				p.raise("expected a number")
			}
			b = p.buf[p.pos]
		} else {
			f, err := strconv.ParseFloat(string(num), 64)
			if err != nil {
				p.raise("%s", err)
			}
			return f
		}
	case 'e', 'E':
		p.pos++
		if len(p.buf) <= p.pos {
			p.raise("expected a number")
		}
		num = append(num, b)
		b = p.buf[p.pos]
	default:
		i, err := strconv.ParseInt(string(num), 10, 64)
		if err != nil {
			p.raise("%s", err)
		}
		return i
	}
	if b == '+' || b == '-' {
		num = append(num, b)
		p.pos++
		if len(p.buf) <= p.pos {
			p.raise("expected a number")
		}
	}
	start := len(num)
	for p.pos < len(p.buf) {
		b = p.buf[p.pos]
		if b < '0' || '9' < b {
			break
		}
		num = append(num, b)
		p.pos++
	}
	if len(num) == start {
		p.raise("expected a number")
	}
	f, err := strconv.ParseFloat(string(num), 64)
	if err != nil {
		p.raise("%s", err)
	}
	return f
}

func (p *parser) readSlice(i int) Frag {
	f, b := p.readSliceMember(i)
	if b == ',' {
		return p.readUnion(f, b)
	}
	return f
}

// readSliceMember reads the rest of a slice after the start and returns the
// slice along with the ']' or ',' that ends it.
func (p *parser) readSliceMember(i int) (Slice, byte) {
	if len(p.buf) <= p.pos {
		p.raise("not terminated")
	}
	f := Slice{i, SliceNotSet, SliceNotSet}
	b := p.buf[p.pos]
	if b == ']' || b == ',' {
		p.pos++
		return f, b
	}
	b = p.skipSpace()
	// read the end
	if b == ':' {
		if len(p.buf) <= p.pos {
			p.raise("not terminated")
		}
		b = p.skipSpace()
		if b != ']' && b != ',' {
			f[2], b = p.readInt(b)
		}
	} else if b != ']' && b != ',' {
		f[1], b = p.readInt(b)
		if spaceMap[b] == 's' {
			b = p.skipSpace()
		}
		if b == ':' {
			if len(p.buf) <= p.pos {
				p.raise("not terminated")
			}
			b = p.skipSpace()
			if b != ']' && b != ',' {
				f[2], b = p.readInt(b)
			}
		}
	}
	if spaceMap[b] == 's' {
		b = p.skipSpace()
	}
	if b != ']' && b != ',' {
		p.raise("invalid slice syntax")
	}
	return f, b
}

// readUnion reads the members of a bracketed list after the first member. A
// list of only names and indexes is returned as a Union. A list that also has
// a slice, a wildcard, or a filter is returned as a MixedUnion (RFC 9535
// section 2.5.1).
func (p *parser) readUnion(first Frag, b byte) Frag {
	if len(p.buf) <= p.pos {
		p.raise("not terminated")
	}
	list := []Frag{first}
	for {
		switch b {
		case ',':
			// next union member
		case ']':
			return unionOf(list)
		default:
			p.raise("invalid union syntax")
		}
		b = p.skipSpace()
		switch b {
		case '\'', '"':
			list = append(list, Child(p.readStr(b)))
			b = p.skipSpace()
		case '-', '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
			var i int
			i, b = p.readInt(b)
			if spaceMap[b] == 's' {
				b = p.skipSpace()
			}
			if b == ':' {
				var s Slice
				s, b = p.readSliceMember(i)
				list = append(list, s)
			} else {
				list = append(list, Nth(i))
			}
		case ':':
			var s Slice
			s, b = p.readSliceMember(SliceNotSet)
			list = append(list, s)
		case '*':
			list = append(list, Wildcard('#'))
			b = p.skipSpace()
		case '?':
			var f *Filter
			f, b = p.readFilter()
			list = append(list, f)
		default:
			p.raise("invalid union syntax")
		}
	}
}

// unionOf returns a Union if all the members of the list are a Child or an
// Nth and a MixedUnion otherwise.
func unionOf(list []Frag) Frag {
	u := make(Union, 0, len(list))
	for _, f := range list {
		switch tf := f.(type) {
		case Child:
			u = append(u, string(tf))
		case Nth:
			u = append(u, int64(tf))
		default:
			return MixedUnion(list)
		}
	}
	return u
}

func (p *parser) readHex(b byte) (i byte) {
	switch b {
	case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
		i = b - '0'
	case 'a', 'b', 'c', 'd', 'e', 'f':
		i = b - 'a' + 10
	case 'A', 'B', 'C', 'D', 'E', 'F':
		i = b - 'A' + 10
	default:
		panic(fmt.Sprintf("0x%02x (%c) is not a valid hexadecimal character", b, b))
	}
	return
}

func (p *parser) readEscStr(start int, term byte) string {
	buf := make([]byte, 0, p.pos-start+16)
	p.pos--
	buf = append(buf, p.buf[start:p.pos]...)
	var b byte
top:
	for {
		if len(p.buf) <= p.pos {
			p.raise("not terminated")
		}
		b = p.buf[p.pos]
		p.pos++
		switch b {
		case '\\':
			if len(p.buf) <= p.pos {
				p.raise("not terminated")
			}
			b = p.buf[p.pos]
			p.pos++
			switch b {
			case 'b':
				buf = append(buf, '\b')
			case 't':
				buf = append(buf, '\t')
			case 'n':
				buf = append(buf, '\n')
			case 'f':
				buf = append(buf, '\f')
			case 'r':
				buf = append(buf, '\r')
			case '"', '\'':
				// RFC 9535 section 2.3.1.1, only the escape for the
				// delimiting quote is valid.
				if PedanticEscapes && b != term {
					goto fail
				}
				buf = append(buf, b)
			case '\\':
				buf = append(buf, '\\')
			case '/':
				buf = append(buf, '/')
			case 'x':
				if PedanticEscapes {
					goto fail
				}
				if len(p.buf) <= p.pos {
					goto fail
				}
				b = p.buf[p.pos]
				p.pos++
				if len(p.buf) <= p.pos {
					goto fail
				}
				i := p.readHex(b)
				b = p.buf[p.pos]
				p.pos++
				i = (i << 4) | p.readHex(b)
				buf = append(buf, i)
			case 'u', 'U':
				if b == 'U' && PedanticEscapes {
					goto fail
				}
				var r rune
				for i := 4; 0 < i; i-- {
					if len(p.buf) <= p.pos {
						goto fail
					}
					b = p.buf[p.pos]
					p.pos++
					r = (r << 4) | rune(p.readHex(b))
				}
				// A high surrogate escape followed by a low surrogate escape is one rune.
				if utf16.IsSurrogate(r) && p.pos+6 <= len(p.buf) && p.buf[p.pos] == '\\' && (p.buf[p.pos+1] == 'u' || (p.buf[p.pos+1] == 'U' && !PedanticEscapes)) {
					var r2 rune
					for _, c := range p.buf[p.pos+2 : p.pos+6] {
						r2 = (r2 << 4) | rune(p.readHex(c))
					}
					if d := utf16.DecodeRune(r, r2); d != utf8.RuneError {
						r = d
						p.pos += 6
					}
				}
				if utf16.IsSurrogate(r) {
					p.raise("unpaired surrogate 0x%04x", r)
				}
				buf = utf8.AppendRune(buf, r)
			default:
				goto fail
			}
		case term:
			break top
		default:
			if b < 0x20 {
				p.raise("control character 0x%02x must be escaped", b)
			}
			buf = append(buf, b)
		}
	}
	return string(buf)
fail:
	panic(fmt.Sprintf("0x%02x (%c) is not a valid escaped character", b, b))
}

func (p *parser) readStr(term byte) string {
	start := p.pos
	for {
		if len(p.buf) <= p.pos {
			p.raise("not terminated")
		}
		b := p.buf[p.pos]
		p.pos++
		if b == term {
			break
		}
		if b == '\\' {
			return p.readEscStr(start, term)
		}
		if b < 0x20 {
			p.raise("control character 0x%02x must be escaped", b)
		}
	}
	return string(p.buf[start : p.pos-1])
}

func (p *parser) readRegex() *regexp.Regexp {
	start := p.pos
out:
	for {
		if len(p.buf) <= p.pos {
			p.raise("not terminated")
		}
		b := p.buf[p.pos]
		p.pos++
		switch b {
		case '/':
			break out
		case '\\':
			p.pos++ // skip and then continue
		}
	}
	rx, err := regexp.Compile(string(p.buf[start : p.pos-1]))
	if err != nil {
		p.raise("%s", err)
	}
	return rx
}

// readFilter reads a filter and returns it along with the ']' or ',' that
// ends it.
func (p *parser) readFilter() (*Filter, byte) {
	if len(p.buf) <= p.pos {
		p.raise("not terminated")
	}
	eq := precedentCorrect(p.readEq())
	eq = reduceGroups(eq, nil)
	b := p.nextNonSpace()
	if len(p.buf) <= p.pos || (b != ']' && b != ',') {
		p.raise("not terminated")
	}
	p.checkTest(eq)
	p.pos++

	return eq.Filter(), b
}

// checkTest raises an error if a literal, or length or count which return a
// value, is used as a test instead of in a comparison, or if match or search,
// which return a logical result, is compared, or if a parenthesized query or
// literal is compared (RFC 9535 sections 2.3.5.1 and 2.4.3).
func (p *parser) checkTest(e *Equation) {
	switch e.o {
	case nil:
		if _, ok := e.result.(Expr); !ok {
			p.raise("a literal must be used in a comparison")
		}
	case and, or:
		p.checkTest(e.left)
		p.checkTest(e.right)
	case not, group:
		p.checkTest(e.left)
	case length, count, value:
		p.raise("%s must be used in a comparison", e.o.name)
	case eq, neq, lt, gt, lte, gte:
		for _, side := range [2]*Equation{e.left, e.right} {
			if side.o == match || side.o == search {
				p.raise("%s can not be used in a comparison", side.o.name)
			}
			if side.o == group && side.left != nil && side.left.o == nil {
				p.raise("a parenthesized query or literal can not be used in a comparison")
			}
		}
	}
}

func (p *parser) readProc() *Proc {
	end := bytes.Index(p.buf[p.pos:], []byte{')', ']'})
	if end < 0 {
		p.raise("not terminated")
	}
	end += p.pos + 1
	code := p.buf[p.pos-1 : end]
	p.pos = end + 1

	return MustNewProc(code)

}

// Reads an equation by reading the left value first and then seeing if there
// is an operation after that. If so it reads the next equation and decides
// based on precedent which is contained in the other.
func (p *parser) readEq() (eq *Equation) {
	b := p.nextNonSpace()
	switch b {
	case '!':
		p.pos++
		eq = &Equation{o: not, left: p.readEq()}
	case '-', '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
		p.pos++
		eq = &Equation{result: p.readNum(b)}
	case '\'', '"':
		p.pos++
		s := p.readStr(b)
		eq = &Equation{result: s}
	case '@', '$':
		x := p.readExpr()
		eq = &Equation{result: x}
	case '(':
		p.pos++
		eq = &Equation{left: p.readEq(), o: group}
		b = p.nextNonSpace()
		if b != ')' {
			p.raise("not terminated")
		}
		p.pos++
	case '[':
		eq = &Equation{result: p.readEqList()}
	case '/':
		p.pos++
		eq = &Equation{result: p.readRegex()}
	case 'N':
		p.readEqToken([]byte("Nothing"))
		eq = &Equation{result: Nothing}
	default:
		before := p.pos
		token := p.readToken()
		switch {
		case bytes.Equal([]byte("true"), token):
			eq = &Equation{result: true}
		case bytes.Equal([]byte("false"), token):
			eq = &Equation{result: false}
		case bytes.Equal([]byte("null"), token):
			eq = &Equation{result: nil}
		default:
			if o := opMap[string(token)]; o != nil {
				eq = p.readOpArgs(o)
			} else {
				p.pos = before
				p.raise("'%s' is not a value or function", token)
			}
		}
	}
	for p.pos < len(p.buf) {
		b := p.nextNonSpace()
		switch b {
		case ',': // probably reading array elements or function arguments
			return
		case ')':
			return
		case ']', 0:
			return
		}
		eq = &Equation{left: eq, o: p.readEqOp(), right: p.readEq()}
	}
	return
}

// reads just lower case alpha characters (a-z)
func (p *parser) readToken() []byte {
	start := p.pos
	for ; p.pos < len(p.buf); p.pos++ {
		b := p.buf[p.pos]
		if b < 'a' || 'z' < b {
			break
		}
	}
	return p.buf[start:p.pos]
}

func (p *parser) readOpArgs(o *op) (eq *Equation) {
	if len(p.buf) <= p.pos || p.buf[p.pos] != '(' {
		p.raise("expected a %s function", o.name)
	}
	eq = &Equation{o: o}
	p.pos++
	eq.left = p.readEq()
	switch o {
	case count, value:
		if _, ok := eq.left.result.(Expr); !ok {
			p.raise("expected a query argument to %s", o.name)
		}
	case length, match, search:
		if x, ok := eq.left.result.(Expr); ok && !x.Normal() {
			p.raise("expected a singular query argument to %s", o.name)
		}
	}
	b := p.nextNonSpace()
	if b == ',' {
		if o.cnt < 2 {
			p.raise("too many arguments to %s", o.name)
		}
		p.pos++
		eq.right = p.readEq()
		if x, ok := eq.right.result.(Expr); ok && (o == match || o == search) && !x.Normal() {
			p.raise("expected a singular query argument to %s", o.name)
		}
		b = p.nextNonSpace()
	} else if 1 < o.cnt {
		p.raise("not enough arguments to %s", o.name)
	}
	if b != ')' {
		p.raise("not terminated")
	}
	p.pos++
	return
}

func (p *parser) readEqToken(token []byte) {
	for _, t := range token {
		if len(p.buf) <= p.pos || p.buf[p.pos] != t {
			p.raise("expected %s", token)
		}
		p.pos++
	}
}

func (p *parser) readEqList() (list []any) {
	list = []any{}
	p.pos++
	if p.nextNonSpace() == ']' {
		p.pos++
		return
	}
	for p.pos < len(p.buf) {
		eq := p.readEq()
		list = append(list, eq.result)
		b := p.skipSpace()
		switch b {
		case ',':
		case ']':
			return
		default:
			p.raise("expected a comma or an array close")
		}
	}
	p.raise("array not terminated")
	return
}

func partialOp(token []byte, b byte) bool {
	for k := range opMap {
		if len(token) < len(k) && bytes.HasPrefix([]byte(k), token) && b == k[len(token)] {
			return true
		}
	}
	return false
}

func (p *parser) readEqOp() (o *op) {
	var token []byte
	b := p.nextNonSpace()
	for {
		if eqMap[b] != 'o' {
			if len(token) == 0 || !partialOp(token, b) {
				break
			}
		} else if b == '-' && opMap[string(token)] != nil && p.pos+1 < len(p.buf) && '0' <= p.buf[p.pos+1] && p.buf[p.pos+1] <= '9' {
			// A minus directly after an operator and before a digit starts a negative number.
			break
		}
		if b == '!' && (string(token) == and.name || string(token) == or.name) {
			// A '!' directly after && or || negates the right side.
			break
		}
		token = append(token, b)
		if b == '-' && 1 < len(token) {
			p.raise("'%s' is not a valid operation", token)
			return
		}
		p.pos++
		if len(p.buf) <= p.pos {
			p.raise("equation not terminated")
		}
		b = p.buf[p.pos]
	}
	o = opMap[string(token)]
	if o == nil {
		p.raise("'%s' is not a valid operation", token)
	}
	return
}

func (p *parser) skipSpace() (b byte) {
	for p.pos < len(p.buf) {
		b = p.buf[p.pos]
		p.pos++
		if spaceMap[b] != 's' {
			break
		}
	}
	return
}

func (p *parser) nextNonSpace() (b byte) {
	for p.pos < len(p.buf) {
		b2 := p.buf[p.pos]
		if spaceMap[b2] != 's' {
			b = b2
			break
		}
		p.pos++
	}
	return
}

func (p *parser) raise(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	panic(fmt.Errorf("%s at %d in %s", msg, p.pos+1, p.buf))
}
