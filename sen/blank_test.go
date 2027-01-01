// Copyright (c) 2027, Peter Ohler, All rights reserved.

package sen_test

import (
	"io"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/ohler55/ojg"
	"github.com/ohler55/ojg/sen"
	"github.com/ohler55/ojg/tt"
)

func TestBlankIsNil(t *testing.T) {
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
func TestBlankIsNilNull(t *testing.T) {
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

func TestBlankIsNilStillFails(t *testing.T) {
	long := strings.Repeat(" ", 5000)
	p := sen.Parser{}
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
func TestBlankIsNilNotKept(t *testing.T) {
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

func TestBlankIsNilFuncs(t *testing.T) {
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
