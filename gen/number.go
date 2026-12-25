// Copyright (c) 2020, Peter Ohler, All rights reserved.

package gen

import (
	"encoding/json"
	"math"
	"strconv"

	"github.com/ohler55/ojg"
)

const (
	// BigLimit is the limit before a number is converted into a Big
	// instance. (9223372036854775807 / 10 = 922337203685477580)
	BigLimit = math.MaxInt64 / 10

	// DivLimit is the divisor limit before a number is converted into a Big
	// instance. (nearest multiple of 10 below max int64)
	DivLimit = 1000000000000000000
)

// Number is used internally by parsers.
type Number struct {
	I          uint64
	Frac       uint64
	Div        uint64
	Exp        uint64
	Neg        bool
	NegExp     bool
	BigBuf     []byte
	Conv       ojg.NumConvMethod
	ForceFloat bool
}

// Reset the number.
func (n *Number) Reset() {
	n.I = 0
	n.Frac = 0
	n.Div = 1
	n.Exp = 0
	n.Neg = false
	n.NegExp = false
	if 0 < len(n.BigBuf) {
		n.BigBuf = n.BigBuf[:0]
	}
}

// AddDigit to a number.
func (n *Number) AddDigit(b byte) {
	switch {
	case 0 < len(n.BigBuf):
		n.BigBuf = append(n.BigBuf, b)
	case n.I <= BigLimit:
		n.I = n.I*10 + uint64(b-'0')
		// A negative number reaches one more than math.MaxInt64.
		if math.MaxInt64 < n.I && (!n.Neg || n.I != math.MaxInt64+1) {
			n.FillBig()
		}
	default:
		n.FillBig()
		n.BigBuf = append(n.BigBuf, b)
	}
}

// AddFrac adds a fractional digit.
func (n *Number) AddFrac(b byte) {
	switch {
	case 0 < len(n.BigBuf):
		n.BigBuf = append(n.BigBuf, b)
	case n.Frac <= BigLimit && n.Div <= DivLimit:
		n.Frac = n.Frac*10 + uint64(b-'0')
		n.Div *= 10.0
		if math.MaxInt64 < n.Frac || DivLimit <= n.Div {
			n.FillBig()
		}
	default: // big
		n.FillBig()
		n.BigBuf = append(n.BigBuf, b)
	}
}

// AddExp adds an exponent digit.
func (n *Number) AddExp(b byte) {
	switch {
	case 0 < len(n.BigBuf):
		// A '-' after the e only set NegExp, so add it before the first digit.
		if last := n.BigBuf[len(n.BigBuf)-1]; n.NegExp && (last == 'e' || last == 'E') {
			n.BigBuf = append(n.BigBuf, '-')
		}
		n.BigBuf = append(n.BigBuf, b)
	case n.Exp <= 102:
		n.Exp = n.Exp*10 + uint64(b-'0')
		if 1022 < n.Exp {
			n.FillBig()
		}
	default: // big
		n.FillBig()
		n.BigBuf = append(n.BigBuf, b)
	}
}

// FillBig fills the internal buffer with a big number.
func (n *Number) FillBig() {
	if n.Neg {
		n.BigBuf = append(n.BigBuf, '-')
	}
	n.BigBuf = append(n.BigBuf, strconv.FormatUint(n.I, 10)...)
	if 0 < n.Frac || DivLimit <= n.Div {
		n.BigBuf = append(n.BigBuf, '.')
		if DivLimit <= n.Frac {
			n.BigBuf = strconv.AppendUint(n.BigBuf, n.Frac, 10)
		} else {
			buf := strconv.AppendUint(nil, n.Frac+n.Div, 10)
			n.BigBuf = append(n.BigBuf, buf[1:]...)
		}
	}
	if 0 < n.Exp {
		n.BigBuf = append(n.BigBuf, 'e')
		if n.NegExp {
			n.BigBuf = append(n.BigBuf, '-')
		}
		n.BigBuf = strconv.AppendUint(n.BigBuf, n.Exp, 10)
	}
}

// AsNum returns the number as best fit.
func (n *Number) AsNum() (num any) {
	switch {
	case 0 < len(n.BigBuf):
		switch n.Conv {
		case ojg.NumConvFloat64:
			num, _ = json.Number(n.BigBuf).Float64()
		case ojg.NumConvString:
			num = json.Number(n.BigBuf).String()
		default:
			num = json.Number(n.BigBuf)
		}
	case n.Div == 1 && n.Exp == 0:
		i := int64(n.I)
		if n.Neg {
			i = -i
		}
		if n.ForceFloat {
			num = float64(i)
		} else {
			num = i
		}
	default:
		if f, ok := n.exactFloat(); ok {
			num = f
		} else {
			n.FillBig()
			f, err := strconv.ParseFloat(string(n.BigBuf), 64)
			if err != nil {
				// Too large for a float64. BigBuf is filled now so this
				// returns the big number.
				return n.AsNum()
			}
			num = f
		}
	}
	return
}

// AsNode returns the number as best fit.
func (n *Number) AsNode() (num Node) {
	switch {
	case 0 < len(n.BigBuf):
		num = Big(n.BigBuf)
	case n.Frac == 0 && n.Exp == 0:
		i := int64(n.I)
		if n.Neg {
			i = -i
		}
		num = Int(i)
	default:
		if f, ok := n.exactFloat(); ok {
			num = Float(f)
		} else {
			n.FillBig()
			f, err := strconv.ParseFloat(string(n.BigBuf), 64)
			if err != nil {
				return Big(n.BigBuf) // too large for a float64
			}
			num = Float(f)
		}
	}
	return
}

// exactFloat returns the number as a float64 when a single multiplication or
// division gives the correctly rounded result. That is the case when all the
// digits fit in 53 bits and the power of ten is at most 22, since both are
// then exact as float64 values. Other numbers need strconv.ParseFloat.
func (n *Number) exactFloat() (float64, bool) {
	x := int(n.Exp)
	if n.NegExp {
		x = -x
	}
	m := n.I
	for d := n.Div; 1 < d; d /= 10 {
		if 1<<53 < m {
			return 0, false
		}
		m *= 10
		x--
	}
	m += n.Frac
	if 1<<53 < m || x < -22 || 22 < x {
		return 0, false
	}
	f := float64(m)
	if x < 0 {
		f /= math.Pow10(-x)
	} else {
		f *= math.Pow10(x)
	}
	if n.Neg {
		f = -f
	}
	return f, true
}
