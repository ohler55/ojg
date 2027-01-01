// Copyright (c) 2020, Peter Ohler, All rights reserved.

package sen

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/ohler55/ojg"
	"github.com/ohler55/ojg/alt"
	"github.com/ohler55/ojg/gen"
	"github.com/ohler55/ojg/oj"
)

const (
	stackInitSize = 32 // for container stack { or [
	tmpInitSize   = 32 // for tokens and numbers
	mapInitSize   = 8
	readBufSize   = 4096
	emptyKey      = gen.Key("")
)

var (
	emptySlice = []any{}
)

// TokenFunc is a function that can be used to evaluate functions embedded in
// a SEN file.
type TokenFunc func(args ...any) any

// Parser is a reusable JSON parser. It can be reused for multiple parsings
// which allows buffer reuse for a performance advantage.
type Parser struct {
	tmp        []byte // used for numbers and strings
	runeBytes  []byte
	stack      []any
	starts     []int
	maps       []map[string]any
	cb         func(any)
	resultChan chan any
	line       int
	noff       int // Offset of last newline from start of buf. Can be negative when using a reader.
	ri         int // read index for null, false, and true
	mi         int
	num        gen.Number
	rn         rune
	hi         rune // high half of the last \u escape
	hiEnd      int  // len(tmp) just after that escape
	result     any
	mode       string
	// started is set once a top level value has been read. A buffer with
	// no value, such as an empty, whitespace only, or comment only buffer,
	// is not SEN.
	started    bool
	lastKey    gen.Key
	lastStrKey gen.Key
	tokenFuncs map[string]TokenFunc
	quoteDelim byte

	// Reuse maps. Previously returned maps will no longer be valid or rather
	// could be modified during parsing.
	Reuse bool

	// OnlyOne returns an error if more than one JSON is in the string or stream.
	OnlyOne bool

	plus bool
}

// AddTokenFunc add a token function that can appear in the data being
// parsed. As an example `[ISODate("2021-06-28T10:11:12Z")]` could be parsed
// to a time.Time.
func (p *Parser) AddTokenFunc(name string, tf TokenFunc) {
	if p.tokenFuncs == nil {
		p.tokenFuncs = map[string]TokenFunc{}
	}
	p.tokenFuncs[name] = tf
}

// Unmarshal parses the provided JSON and stores the result in the value
// pointed to by vp.
func (p *Parser) Unmarshal(data []byte, vp any, recomposer ...*alt.Recomposer) (err error) {
	var v any
	if v, err = p.Parse(data); err == nil {
		if 0 < len(recomposer) {
			_, err = recomposer[0].Recompose(v, vp)
		} else {
			// A string for a []byte is base64, the same as encoding/json.
			r := alt.DefaultRecomposer
			r.BytesAs = ojg.BytesAsBase64
			_, err = r.Recompose(v, vp)
		}
	}
	return
}

// MustParse a JSON string in to simple types. Panics on error.
func (p *Parser) MustParse(buf []byte, args ...any) any {
	val, err := p.Parse(buf, args...)
	if err != nil {
		panic(err)
	}
	return val
}

// Parse a SEN string in to simple types. An error is returned if not valid SEN.
func (p *Parser) Parse(buf []byte, args ...any) (any, error) {
	p.cb = nil
	p.resultChan = nil
	p.OnlyOne = true
	p.num.Conv = ojg.DefaultNumConvMethod
	blankIsNil := false
	for _, a := range args {
		switch ta := a.(type) {
		case func(any) bool:
			p.cb = func(x any) { _ = ta(x) }
			p.OnlyOne = false
		case func(any):
			p.cb = ta
			p.OnlyOne = false
		case chan any:
			p.resultChan = ta
			p.OnlyOne = false
			p.Reuse = false
		case ojg.NumConvMethod:
			p.num.Conv = ta
		default:
			if a != ojg.BlankIsNil {
				return nil, fmt.Errorf("a %T is not a valid option type", a)
			}
			blankIsNil = true
		}
	}
	if p.stack == nil {
		p.stack = make([]any, 0, stackInitSize)
		p.tmp = make([]byte, 0, tmpInitSize)
		p.starts = make([]int, 0, 16)
		p.maps = make([]map[string]any, 0, 16)
	} else {
		p.stack = p.stack[:0]
		p.tmp = p.tmp[:0]
		p.starts = p.starts[:0]
	}
	p.hi = 0
	p.result = nil
	p.noff = -1
	p.line = 1
	p.mode = valueMap
	p.started = false
	p.mi = 0
	p.plus = false
	var err error
	// Skip BOM if present.
	if 3 < len(buf) && buf[0] == 0xEF {
		if buf[1] == 0xBB && buf[2] == 0xBF {
			err = p.parseBuffer(buf[3:], true)
		} else {
			return nil, fmt.Errorf("expected BOM at 1:3")
		}
	} else {
		err = p.parseBuffer(buf, true)
	}
	p.stack = p.stack[:cap(p.stack)]
	for i := len(p.stack) - 1; 0 <= i; i-- {
		p.stack[i] = nil
	}
	p.stack = p.stack[:0]

	if err != nil && blankIsNil && isBlank(bytes.TrimPrefix(buf, []byte("\xef\xbb\xbf"))) {
		err = nil
	}

	return p.result, err
}

// MustParseReader a JSON io.Reader. Panics on error.
func (p *Parser) MustParseReader(r io.Reader, args ...any) (data any) {
	var err error
	if data, err = p.ParseReader(r, args...); err != nil {
		panic(err)
	}
	return
}

// ParseReader a SEN io.Reader. An error is returned if not valid SEN.
func (p *Parser) ParseReader(r io.Reader, args ...any) (data any, err error) {
	p.cb = nil
	p.resultChan = nil
	p.OnlyOne = true
	p.num.Conv = ojg.DefaultNumConvMethod
	blankIsNil := false
	for _, a := range args {
		switch ta := a.(type) {
		case func(any) bool:
			p.cb = func(x any) { _ = ta(x) }
			p.OnlyOne = false
		case func(any):
			p.cb = ta
			p.OnlyOne = false
		case chan any:
			p.resultChan = ta
			p.OnlyOne = false
			p.Reuse = false
		case ojg.NumConvMethod:
			p.num.Conv = ta
		default:
			if a != ojg.BlankIsNil {
				return nil, fmt.Errorf("a %T is not a valid option type", a)
			}
			blankIsNil = true
		}
	}
	if p.stack == nil {
		p.stack = make([]any, 0, stackInitSize)
		p.tmp = make([]byte, 0, tmpInitSize)
		p.starts = make([]int, 0, 16)
		p.maps = make([]map[string]any, 0, 16)
	} else {
		p.stack = p.stack[:0]
		p.tmp = p.tmp[:0]
		p.starts = p.starts[:0]
	}
	p.hi = 0
	p.result = nil
	p.noff = -1
	p.line = 1
	p.started = false
	p.mi = 0
	p.plus = false
	buf := make([]byte, readBufSize)
	eof := false
	var cnt int
	cnt, err = ojg.ReadBOMStart(r, buf)
	buf = buf[:cnt]
	p.mode = valueMap
	if err != nil {
		if !errors.Is(err, io.EOF) {
			return
		}
		eof = true
	}
	var skip int
	// Skip BOM if present.
	if 3 <= len(buf) && buf[0] == 0xEF && buf[1] == 0xBB && buf[2] == 0xBF {
		skip = 3
	}
	// blank stays true while all that has been read is blank.
	blank := blankIsNil
	for {
		if 0 < skip {
			err = p.parseBuffer(buf[skip:], eof)
		} else {
			err = p.parseBuffer(buf, eof)
		}
		if err != nil {
			p.stack = p.stack[:cap(p.stack)]
			for i := len(p.stack) - 1; 0 <= i; i-- {
				p.stack[i] = nil
			}
			p.stack = p.stack[:0]

			// Blank input only fails once the end is reached.
			if eof && blank && isBlank(buf[skip:]) {
				err = nil
			}

			return
		}
		blank = blank && isBlank(buf[skip:])
		p.noff -= len(buf) - skip
		skip = 0
		if eof {
			break
		}
		buf = buf[:cap(buf)]
		cnt, err = r.Read(buf)
		buf = buf[:cnt]
		if err != nil {
			if !errors.Is(err, io.EOF) {
				return
			}
			eof = true
		}
	}
	data = p.result

	return
}

func (p *Parser) parseBuffer(buf []byte, last bool) (err error) {
	var b byte
	var i int
	var off int
	depth := len(p.starts)
	for off = 0; off < len(buf); off++ {
		b = buf[off]
		switch p.mode[b] {
		case skipNewline:
			p.line++
			p.noff = off
			for i, b = range buf[off+1:] {
				if spaceMap[b] != skipChar {
					break
				}
			}
			off += i
			continue
		case cskipNewline:
			p.line++
			p.noff = off
			for i, b = range buf[off+1:] {
				if spaceMap[b] != skipChar {
					break
				}
			}
			off += i
			p.mode = ccommentMap
			continue

		case tokenStart:
			start := off
			for i, b = range buf[off:] {
				if tokenMap[b] != tokenOk {
					break
				}
			}
			off += i
			if tokenMap[b] == tokenOk { // end of buf reached
				p.tmp = p.tmp[:0]
				p.tmp = append(p.tmp, buf[start:off+1]...)
				p.mode = tokenMap
				continue
			}
			if b == '(' {
				tf := TokenFunc(defaultTokenFunc)
				if p.tokenFuncs != nil {
					if f := p.tokenFuncs[string(buf[start:off])]; f != nil {
						tf = f
					}
				}
				p.starts = append(p.starts, len(p.stack))
				p.stack = append(p.stack, tf)
				depth++
				p.mode = valueMap
				continue
			}
			p.addTokenWith(string(buf[start:off]), off)
			off--
		case strOk:
			p.tmp = append(p.tmp, b)
		case colonColon:
			p.mode = valueMap
			continue
		case skipChar: // skip and continue
			continue
		case cskipChar: // skip and back to ccomment
			p.mode = ccommentMap
			continue
		case openObject:
			if 256 < len(p.mode) {
				switch p.mode[256] {
				case 'n':
					if err = p.add(p.num.AsNum(), off); err != nil {
						return
					}
				case 't':
					p.addToken(off)
				}
				if depth == 0 && 0 < len(p.stack) {
					// Hand over the top level value first, then read b again.
					off--
					break
				}
			}
			p.starts = append(p.starts, -1)
			var m map[string]any
			if p.Reuse {
				if p.mi < len(p.maps) {
					m = p.maps[p.mi]
					for k := range m {
						delete(m, k)
					}
				} else {
					m = make(map[string]any, mapInitSize)
					p.maps = append(p.maps, m)
				}
				p.mi++
			} else {
				m = make(map[string]any, mapInitSize)
			}
			p.stack = append(p.stack, m)
			depth++
			continue
		case closeObject:
			depth--
			if depth < 0 || 0 <= p.starts[depth] {
				return p.newError(off, "unexpected object close")
			}
			if 256 < len(p.mode) {
				switch p.mode[256] {
				case 'n':
					if err = p.add(p.num.AsNum(), off); err != nil {
						return
					}
				case 't':
					p.addToken(off)
				}
			}
			// A key still on the stack has no value.
			if _, ok := p.stack[len(p.stack)-1].(gen.Key); ok {
				return p.newError(off, "unexpected object close")
			}
			p.starts = p.starts[0:depth]
			n := p.stack[len(p.stack)-1]
			p.stack = p.stack[:len(p.stack)-1]
			// TBD maybe separarte add function or check here for time options
			if err = p.add(n, off); err != nil {
				return
			}
		case valDigit:
			p.num.Reset()
			p.mode = digitMap
			p.num.I = uint64(b - '0')
			for i, b = range buf[off+1:] {
				if digitMap[b] != numDigit {
					break
				}
				if gen.BigLimit <= p.num.I {
					p.num.AddDigit(b)
					break
				}
				p.num.I = p.num.I*10 + uint64(b-'0')
			}
			if digitMap[b] == numDigit {
				off++
			}
			off += i
		case valQuote:
			p.quoteDelim = b
			start := off + 1
			if len(buf) <= start {
				p.tmp = p.tmp[:0]
				p.mode = stringMap
				continue
			}
			for i, b = range buf[off+1:] {
				if stringMap[b] != strOk {
					break
				}
			}
			off += i
			if b == p.quoteDelim {
				off++
				p.addString(string(buf[start:off]), off)
			} else {
				p.tmp = p.tmp[:0]
				p.tmp = append(p.tmp, buf[start:off+1]...)
				p.mode = stringMap
				continue
			}
		case numSpc:
			if err = p.add(p.num.AsNum(), off); err != nil {
				return
			}
		case numLow:
			// Ends a number that is not in an array or object else error.
			if 0 < depth {
				return p.byteError(off, p.mode, b, bytes.Runes(buf[off:])[0])
			}
			_ = p.add(p.num.AsNum(), off) // only fails in an object
		case strSlash:
			p.mode = escMap
			continue
		case escOk:
			p.tmp = append(p.tmp, escByteMap[b])
			p.mode = stringMap
			continue
		case val0:
			p.mode = zeroMap
			p.num.Reset()
		case valNeg:
			p.mode = negMap
			p.num.Reset()
			p.num.Neg = true
			continue
		case escU:
			p.mode = uMap
			p.rn = 0
			p.ri = 0
			continue
		case openArray:
			if 256 < len(p.mode) {
				switch p.mode[256] {
				case 'n':
					if err = p.add(p.num.AsNum(), off); err != nil {
						return
					}
				case 't':
					p.addToken(off)
				}
				if depth == 0 && 0 < len(p.stack) {
					// Hand over the top level value first, then read b again.
					off--
					break
				}
			}
			p.starts = append(p.starts, len(p.stack))
			p.stack = append(p.stack, emptySlice)
			p.mode = valueMap
			depth++
			continue
		case closeArray:
			depth--
			if depth < 0 || p.starts[depth] < 0 {
				return p.newError(off, "unexpected array close")
			}
			// Only modes with a close array are value, token, and numbers
			// which are all over 256 long.
			switch p.mode[256] {
			case 'n':
				// can not fail appending to an array
				_ = p.add(p.num.AsNum(), off)
			case 't':
				p.addToken(off)
			}
			start := p.starts[len(p.starts)-1] + 1
			p.starts = p.starts[:len(p.starts)-1]
			if _, ok := p.stack[start-1].(TokenFunc); ok {
				return p.newError(off, "unexpected array close")
			}
			size := len(p.stack) - start
			n := make([]any, size)
			copy(n, p.stack[start:len(p.stack)])
			p.stack = p.stack[0 : start-1]
			if err = p.add(n, off); err != nil {
				return
			}
			p.mode = valueMap
		case numDot:
			if 0 < len(p.num.BigBuf) {
				p.num.BigBuf = append(p.num.BigBuf, b)
				p.mode = dotMap
				continue
			}
			// A decimal point must be followed by at least one digit (the JSON
			// grammar requires a fraction). "1." and "1.e5" are rejected by
			// Validate and by encoding/json, so Parse must reject them too.
			if off+1 >= len(buf) {
				if !last {
					// The digit is in the next buffer.
					p.mode = dotMap
					continue
				}
				return p.newError(off+1, "incomplete JSON")
			}
			if buf[off+1] == 'e' || buf[off+1] == 'E' {
				return p.newError(off+1, "invalid number")
			}
			if digitMap[buf[off+1]] != numDigit {
				return p.newError(off+1, "invalid number")
			}
			for i, b = range buf[off+1:] {
				if digitMap[b] != numDigit {
					break
				}
				p.num.Frac = p.num.Frac*10 + uint64(b-'0')
				p.num.Div *= 10.0
				if gen.DivLimit <= p.num.Div {
					p.num.FillBig()
					break
				}
			}
			off += i
			if digitMap[b] == numDigit {
				off++
			}
			p.mode = fracMap
		case numFrac:
			p.num.AddFrac(b)
			p.mode = fracMap
		case fracE:
			if 0 < len(p.num.BigBuf) {
				p.num.BigBuf = append(p.num.BigBuf, b)
			}
			p.mode = expSignMap
			continue
		case tokenOk:
			p.tmp = append(p.tmp, b)
		case tokenSpc:
			p.addToken(off)
		case tokenColon:
			// Read the colon again, it is only expected after a key.
			p.addToken(off)
			off--
		case tokenNlColon:
			p.addToken(off)
			p.line++
			p.noff = off
			for i, b = range buf[off+1:] {
				if spaceMap[b] != skipChar {
					break
				}
			}
			off += i
		case valPlus:
			// Concatenation with '+' requires a preceding string operand.
			// Reject malformed input such as a leading '+' or a '+' after a
			// non-string value here instead of panicking later in addString().
			if !p.concatOperandOK() {
				return p.newError(off, "unexpected character '%c'", b)
			}
			p.mode = plusMap
			// Store additional state (plus) to be used later in addString()
			// instead of creating another set of modes for this semi-rare
			// case (mongo or javascript only).
			p.plus = true
			p.lastStrKey = p.lastKey
		case strQuote:
			if b == p.quoteDelim {
				p.hi = 0
				p.addString(string(p.tmp), off)
			} else {
				p.tmp = append(p.tmp, b)
			}
		case numZero:
			p.mode = zeroMap
		case numDigit:
			p.num.AddDigit(b)
		case negDigit:
			p.num.AddDigit(b)
			p.mode = digitMap
		case numNewline:
			if err = p.add(p.num.AsNum(), off); err != nil {
				return
			}
			p.line++
			p.noff = off
			p.mode = valueMap
			for i, b = range buf[off+1:] {
				if spaceMap[b] != skipChar {
					break
				}
			}
			off += i
		case expSign:
			p.mode = expZeroMap
			if b == '-' {
				p.num.NegExp = true
			}
			continue
		case expDigit:
			p.num.AddExp(b)
			p.mode = expMap
		case uOk:
			p.ri++
			switch b {
			case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
				p.rn = p.rn<<4 | rune(b-'0')
			case 'a', 'b', 'c', 'd', 'e', 'f':
				p.rn = p.rn<<4 | rune(b-'a'+10)
			case 'A', 'B', 'C', 'D', 'E', 'F':
				p.rn = p.rn<<4 | rune(b-'A'+10)
			}
			if p.ri == 4 {
				if len(p.runeBytes) < 6 {
					p.runeBytes = make([]byte, 6)
				}
				// A low surrogate escape right after a high one is the second
				// half of a pair. Replace the U+FFFD written for the high half.
				if p.hiEnd == len(p.tmp) {
					if r := utf16.DecodeRune(p.hi, p.rn); r != utf8.RuneError {
						p.tmp = p.tmp[:len(p.tmp)-3]
						p.rn = r
					}
				}
				n := utf8.EncodeRune(p.runeBytes, p.rn)
				p.tmp = append(p.tmp, p.runeBytes[:n]...)
				p.hi = p.rn
				p.hiEnd = len(p.tmp)
				p.mode = stringMap
			}
			continue
		case valSlash:
			if 256 < len(p.mode) {
				switch p.mode[256] {
				case 'n':
					if err = p.add(p.num.AsNum(), off); err != nil {
						return
					}
				case 't':
					p.addToken(off)
				}
				if depth == 0 && 0 < len(p.stack) {
					// Hand over the top level value first, then read b again.
					off--
					break
				}
			}
			p.mode = commentStartMap
		case commentStart:
			p.mode = commentMap
		case commentEnd:
			p.mode = valueMap
			continue
		case ccommentStart:
			p.mode = ccommentMap
		case ccommentEnd:
			p.mode = ccommentEndMap
		case openParen:
			tf := TokenFunc(defaultTokenFunc)
			if p.tokenFuncs != nil {
				if f := p.tokenFuncs[string(p.tmp)]; f != nil {
					tf = f
				}
			}
			p.starts = append(p.starts, len(p.stack))
			p.stack = append(p.stack, tf)
			p.mode = valueMap
			depth++
			continue
		case closeParen:
			depth--
			if depth < 0 || p.starts[depth] < 0 {
				return p.newError(off, "unexpected function close")
			}
			// Only modes with a close paren are value, token, and numbers
			// which are all over 256 long.
			switch p.mode[256] {
			case 'n':
				// can not fail appending to a function argument set
				_ = p.add(p.num.AsNum(), off)
			case 't':
				p.addToken(off)
			}
			start := p.starts[len(p.starts)-1] + 1
			p.starts = p.starts[:len(p.starts)-1]
			tf, _ := p.stack[start-1].(TokenFunc)
			if tf == nil {
				return p.newError(off, "unexpected character '%c'", b)
			}
			v := tf(p.stack[start:]...)
			p.stack = p.stack[0 : start-1]
			if err = p.add(v, off); err != nil {
				return
			}
			p.mode = valueMap
		case lowByte:
			// Okay if between JSON/SEN elements else error.
			if 0 < depth {
				return p.byteError(off, p.mode, b, bytes.Runes(buf[off:])[0])
			}
			continue
		case charErr:
			return p.byteError(off, p.mode, b, bytes.Runes(buf[off:])[0])
		}
		if depth == 0 && 256 < len(p.mode) && p.mode[256] == 'v' {
			p.started = true
			if p.cb == nil && p.resultChan == nil {
				p.result = p.stack[0]
			} else {
				if p.cb != nil {
					p.cb(p.stack[0])
				}
				if p.resultChan != nil {
					p.resultChan <- p.stack[0]
				}
			}
			p.stack = p.stack[:0]
			p.mi = 0
			if p.OnlyOne {
				p.mode = spaceMap
			} else {
				p.mode = valueMap
			}
		}
	}
	if last {
		if 0 < len(p.starts) {
			return p.newError(len(buf), "not closed")
		}
		if len(p.mode) == 256 { // valid finishing maps are one byte longer
			return p.newError(len(buf), "incomplete JSON")
		}
		switch p.mode[256] {
		case 'n': // number
			p.started = true
			_ = p.add(p.num.AsNum(), off)
			if p.cb == nil && p.resultChan == nil {
				p.result = p.stack[0]
			} else {
				if p.cb != nil {
					p.cb(p.stack[0])
				}
				if p.resultChan != nil {
					p.resultChan <- p.stack[0]
				}
			}
		case 't': // token
			p.started = true
			p.addToken(off)
			if p.cb == nil && p.resultChan == nil {
				p.result = p.stack[0]
			} else {
				if p.cb != nil {
					p.cb(p.stack[0])
				}
				if p.resultChan != nil {
					p.resultChan <- p.stack[0]
				}
			}
		}
		if !p.started {
			return p.newError(len(buf), "incomplete JSON")
		}
	}
	return nil
}

// only for non-string
func (p *Parser) add(n any, off int) error {
	p.mode = valueMap
	if 0 < len(p.starts) {
		if p.starts[len(p.starts)-1] == -1 { // object
			if k, ok := p.stack[len(p.stack)-1].(gen.Key); ok {
				obj, _ := p.stack[len(p.stack)-2].(map[string]any)
				obj[string(k)] = n
				p.lastKey = k
				p.stack = p.stack[0 : len(p.stack)-1]
			} else {
				return p.newError(off, "expected a key")
			}
		} else { // array
			p.stack = append(p.stack, n)
		}
	} else {
		p.stack = append(p.stack, n)
	}
	return nil
}

func (p *Parser) addToken(off int) {
	s := string(p.tmp)
	p.mode = valueMap
	if 0 < len(p.starts) {
		if p.starts[len(p.starts)-1] == -1 { // object
			if k, ok := p.stack[len(p.stack)-1].(gen.Key); ok {
				obj, _ := p.stack[len(p.stack)-2].(map[string]any)
				switch s {
				case "null":
					obj[string(k)] = nil
				case "true":
					obj[string(k)] = true
				case "false":
					obj[string(k)] = false
				default:
					obj[string(k)] = s
				}
				p.lastKey = k
				p.stack = p.stack[0 : len(p.stack)-1]
			} else {
				p.stack = append(p.stack, gen.Key(s))
				p.mode = colonMap
			}
			return
		}
	}
	// Array or just a value
	switch s {
	case "null":
		p.stack = append(p.stack, nil)
	case "true":
		p.stack = append(p.stack, true)
	case "false":
		p.stack = append(p.stack, false)
	default:
		p.stack = append(p.stack, s)
	}
}

func (p *Parser) addTokenWith(s string, off int) {
	p.mode = valueMap
	if 0 < len(p.starts) {
		if p.starts[len(p.starts)-1] == -1 { // object
			if k, ok := p.stack[len(p.stack)-1].(gen.Key); ok {
				obj, _ := p.stack[len(p.stack)-2].(map[string]any)
				switch s {
				case "null":
					obj[string(k)] = nil
				case "true":
					obj[string(k)] = true
				case "false":
					obj[string(k)] = false
				default:
					obj[string(k)] = s
				}
				p.lastKey = k
				p.stack = p.stack[0 : len(p.stack)-1]
			} else {
				p.stack = append(p.stack, gen.Key(s))
				p.mode = colonMap
			}
			return
		}
	}
	// Array or just a value
	switch s {
	case "null":
		p.stack = append(p.stack, nil)
	case "true":
		p.stack = append(p.stack, true)
	case "false":
		p.stack = append(p.stack, false)
	default:
		p.stack = append(p.stack, s)
	}
}

// concatOperandOK reports whether the value that a '+' concatenation would
// extend is present and is a string. It guards against malformed input (a
// leading '+' with nothing on the stack, or a '+' following a non-string
// value) that would otherwise panic in addString().
func (p *Parser) concatOperandOK() bool {
	if 0 < len(p.stack) {
		if 0 < len(p.starts) && p.starts[len(p.starts)-1] == -1 { // object value
			if obj, ok := p.stack[len(p.stack)-1].(map[string]any); ok {
				_, ok = obj[string(p.lastKey)].(string)
				return ok
			}
		} else {
			_, ok := p.stack[len(p.stack)-1].(string)
			return ok
		}
	}
	return false
}

func (p *Parser) addString(s string, off int) {
	p.mode = valueMap
	if 0 < len(p.starts) && p.starts[len(p.starts)-1] == -1 { // object
		if p.plus {
			obj, _ := p.stack[len(p.stack)-1].(map[string]any)
			prev := obj[string(p.lastStrKey)].(string)
			obj[string(p.lastStrKey)] = prev + s
			p.lastStrKey = emptyKey
			p.plus = false
			return
		}
		if k, ok := p.stack[len(p.stack)-1].(gen.Key); ok {
			obj, _ := p.stack[len(p.stack)-2].(map[string]any)
			obj[string(k)] = s
			p.lastKey = k
			p.stack = p.stack[0 : len(p.stack)-1]
			return
		}
		p.stack = append(p.stack, gen.Key(s))
		p.mode = colonMap

		return
	}
	if p.plus {
		if 0 < len(p.stack) {
			prev := p.stack[len(p.stack)-1].(string)
			p.stack[len(p.stack)-1] = prev + s
		}
		p.plus = false
		return
	}
	// TBD if time option for @ and length is over a certain size try as time

	// Array or just a value
	p.stack = append(p.stack, s)
}

func (p *Parser) newError(off int, format string, args ...any) error {
	return &oj.ParseError{
		Message: fmt.Sprintf(format, args...),
		Line:    p.line,
		Column:  off - p.noff,
	}
}

func (p *Parser) byteError(off int, mode string, b byte, r rune) error {
	err := &oj.ParseError{
		Line:   p.line,
		Column: off - p.noff,
	}
	switch mode {
	case colonMap:
		err.Message = fmt.Sprintf("expected a colon, not '%c'", r)
	case negMap, zeroMap, digitMap, dotMap, fracMap, expSignMap, expZeroMap, expMap:
		err.Message = "invalid number"
	case stringMap:
		err.Message = fmt.Sprintf("invalid JSON character 0x%02x", b)
	case escMap:
		err.Message = fmt.Sprintf("invalid JSON escape character '\\%c'", r)
	case uMap:
		err.Message = fmt.Sprintf("invalid JSON unicode character '%c'", r)
	case spaceMap:
		err.Message = fmt.Sprintf("extra characters after close, '%c'", r)
	default:
		err.Message = fmt.Sprintf("unexpected character '%c'", r)
	}
	return err
}

func defaultTokenFunc(args ...any) (result any) {
	if 0 < len(args) {
		result = args[0]
	}
	return
}

// isBlank returns true if buf holds only white space and control characters.
func isBlank(buf []byte) bool {
	for _, b := range buf {
		if ' ' < b {
			return false
		}
	}
	return true
}
