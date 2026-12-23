// Copyright (c) 2020, Peter Ohler, All rights reserved.

package gen_test

import (
	"encoding/json"
	"fmt"
	"math"
	"testing"

	"github.com/ohler55/ojg"
	"github.com/ohler55/ojg/gen"
	"github.com/ohler55/ojg/tt"
)

func TestNumber(t *testing.T) {
	for i, d := range []data{
		{src: "123", value: 123},
		{src: "-123", value: -123},
		{src: "1.25", value: 1.25},
		{src: "1.250", value: 1.25},
		{src: "-1.25", value: -1.25},
		{src: "1.25e3", value: 1.25e3},
		{src: "-1.25e-1", value: -1.25e-1},
		{src: "12345678901234567890", value: json.Number("12345678901234567890")},
		{src: "9223372036854775808", value: json.Number("9223372036854775808")},
		{src: "-9223372036854775808", value: -9223372036854775808},
		{src: "0.12345678901234567890", value: "0.12345678901234567890"},
		{src: "0.9223372036854775808", value: "0.9223372036854775808"},
		// Power of ten beyond 22 is not exact so strconv.ParseFloat is used.
		{src: "1.5e30", value: 1.5e30},
		// Integer digits above 2^53 with a fraction are not exact either.
		{src: "9007199254740993.5", value: 9007199254740993.5},
		// The largest float64 fits and anything that rounds past it is big.
		{src: "1.7976931348623157e308", value: math.MaxFloat64},
		{src: "1.7976931348623159e308", value: json.Number("1.7976931348623159e308")},
		{src: "-1.5e400", value: json.Number("-1.5e400")},
	} {
		if testing.Verbose() {
			fmt.Printf("... %d: %s\n", i, d.src)
		}
		var v any
		var n gen.Number
		n.Reset()
		frac := false
		exp := false
		for _, b := range []byte(d.src) {
			switch b {
			case '.':
				frac = true
			case '-':
				if exp {
					n.NegExp = true
				} else {
					n.Neg = true
				}
			case 'e':
				exp = true
			default:
				if frac {
					if exp {
						n.AddExp(b)
					} else {
						n.AddFrac(b)
					}
				} else {
					n.AddDigit(b)
				}
			}
		}
		v = n.AsNum()
		tt.Equal(t, d.value, v, ": ", d.src)
	}
}

func TestNumberForceFloat(t *testing.T) {
	var n gen.Number
	n.Reset()
	n.ForceFloat = true
	for _, b := range []byte("123") {
		n.AddDigit(b)
	}
	v := n.AsNum()
	tt.Equal(t, 123.0, v)
}

func TestNumberNumConv(t *testing.T) {
	n := gen.Number{Conv: ojg.NumConvFloat64}
	n.Reset()
	n.AddDigit('0')
	for _, b := range []byte("12345678901234567890123") {
		n.AddFrac(b)
	}
	v := n.AsNum()
	tt.Equal(t, 0.12345678901234568, v)

	n.Conv = ojg.NumConvString
	v = n.AsNum()
	tt.Equal(t, "0.12345678901234567890123", v)
}

func TestNumberNumConvOverflow(t *testing.T) {
	for _, d := range []struct {
		conv   ojg.NumConvMethod
		expect any
	}{
		{conv: ojg.NumConvNone, expect: json.Number("1e400")},
		{conv: ojg.NumConvFloat64, expect: math.Inf(1)},
		{conv: ojg.NumConvString, expect: "1e400"},
	} {
		n := gen.Number{Conv: d.conv}
		n.Reset()
		n.AddDigit('1')
		for _, b := range []byte("400") {
			n.AddExp(b)
		}
		v := n.AsNum()
		tt.SameType(t, d.expect, v)
		tt.Equal(t, d.expect, v)
	}
}

func TestNumberOverBigLimit(t *testing.T) {
	var n gen.Number
	n.Reset()
	n.Frac = gen.BigLimit + 1
	n.AddFrac('1')
	v := n.AsNum()
	tt.Equal(t, "0.223372036854775821", v)
}

func TestNumberDivLimit(t *testing.T) {
	var n gen.Number
	n.Reset()
	n.Frac = gen.DivLimit + 1
	n.Div = 1000
	n.FillBig() // no panic
}
