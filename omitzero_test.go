// Copyright (c) 2026, Peter Ohler, All rights reserved.

package ojg_test

import (
	"fmt"
	"math"
	"reflect"
	"testing"

	"github.com/ohler55/ojg"
	"github.com/ohler55/ojg/tt"
)

type zeroValue struct {
	N int
}

func (z zeroValue) IsZero() bool {
	return z.N == -1
}

type zeroPointer struct {
	N int
}

func (z *zeroPointer) IsZero() bool {
	return z.N == -1
}

type zeroer interface {
	IsZero() bool
}

func TestZeroFuncs(t *testing.T) {
	type inner struct {
		N int
		S string
	}
	neg := math.Copysign(0, -1)
	for _, d := range []struct {
		value  any // a pointer to the value to check
		expect bool
	}{
		{value: new(bool), expect: true},
		{value: &[]bool{true}[0], expect: false},
		{value: new(int), expect: true},
		{value: &[]int{256}[0], expect: false},
		{value: &[]string{"abc"[:0]}[0], expect: true},
		{value: &[]string{"x"}[0], expect: false},
		{value: &[]float32{float32(neg)}[0], expect: true},
		{value: &[]float32{0.5}[0], expect: false},
		{value: &[]float64{neg}[0], expect: true},
		{value: &[]float64{0.5}[0], expect: false},
		{value: &[]complex64{complex(float32(neg), 0)}[0], expect: true},
		{value: &[]complex64{1}[0], expect: false},
		{value: &[]complex128{complex(0, neg)}[0], expect: true},
		{value: &[]complex128{1}[0], expect: false},
		{value: new([]int), expect: true},
		{value: &[]int{}, expect: false},
		{value: new(any), expect: true},
		{value: &[]any{0}[0], expect: false},
		{value: new(map[string]int), expect: true},
		{value: &map[string]int{}, expect: false},
		{value: new(*int), expect: true},
		{value: &[]*int{new(int)}[0], expect: false},
		{value: &inner{}, expect: true},
		{value: &inner{S: "x"}, expect: false},
		{value: &[2]int{}, expect: true},
		{value: &[2]int{0, 1}, expect: false},
		{value: &[2]string{}, expect: true},
		{value: &[2]string{"", "x"}, expect: false},

		{value: &zeroValue{N: -1}, expect: true},
		{value: &zeroValue{}, expect: false},
		{value: &zeroPointer{N: -1}, expect: true},
		{value: &zeroPointer{}, expect: false},
		{value: new(*zeroPointer), expect: true},
		{value: &[]*zeroPointer{{N: -1}}[0], expect: true},
		{value: &[]*zeroPointer{{}}[0], expect: false},
		{value: new(zeroer), expect: true},
		{value: &[]zeroer{(*zeroPointer)(nil)}[0], expect: true},
		{value: &[]zeroer{zeroValue{N: -1}}[0], expect: true},
		{value: &[]zeroer{&zeroPointer{}}[0], expect: false},
	} {
		rv := reflect.ValueOf(d.value)
		label := fmt.Sprintf("%s %v", rv.Type().Elem(), rv.Elem())
		at, of := ojg.ZeroFuncs(rv.Type().Elem())
		tt.Equal(t, d.expect, at(rv.UnsafePointer()), label, " by address")
		tt.Equal(t, d.expect, of(rv.Elem()), label, " by value")
	}
}
