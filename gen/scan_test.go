// Copyright (c) 2027, Peter Ohler, All rights reserved.

package gen_test

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/ohler55/ojg"
	"github.com/ohler55/ojg/gen"
	"github.com/ohler55/ojg/pretty"
	"github.com/ohler55/ojg/tt"
)

func TestScanCallback(t *testing.T) {
	var results []byte
	var wg sync.WaitGroup
	wg.Add(3)
	cb := func(n gen.Node) {
		if 0 < len(results) {
			results = append(results, ' ')
		}
		results = append(results, fmt.Sprintf("%v", n)...)
		wg.Done()
	}
	gen.Scan(strings.NewReader("[1]\x1e[2]\x1e[3]"), 0, '\x1e', cb, ojg.NumConvString)
	wg.Wait()
	tt.Equal(t, "[1] [2] [3]", string(results))
}

func TestScanOverMax(t *testing.T) {
	var (
		results []byte
		mu      sync.Mutex
		wg      sync.WaitGroup
	)
	wg.Add(3)
	cb := func(n gen.Node) bool {
		mu.Lock()
		if 0 < len(results) {
			results = append(results, ' ')
		}
		results = append(results, fmt.Sprintf("%v", n)...)
		mu.Unlock()
		wg.Done()

		return true
	}
	gen.Scan(strings.NewReader("1\x1e2\x1e3"), 21, '\x1e', cb)
	wg.Wait()

	tt.Equal(t, "/[1-3] [1-3] [1-3]/", string(results))
}

func TestScanChan(t *testing.T) {
	var (
		results []int
		mu      sync.Mutex
		wg      sync.WaitGroup
	)
	rc := make(chan gen.Node, 10)
	go func() {
		for {
			if v, active := <-rc; active {
				i := v.(gen.Int)
				mu.Lock()
				results = append(results, int(i))
				mu.Unlock()
				wg.Done()
			} else {
				break
			}
		}
	}()
	wg.Add(3)
	gen.Scan(strings.NewReader("1\x1e2\x1e3"), 2, '\x1e', rc)
	wg.Wait()
	close(rc)
	sort.Ints(results)
	tt.Equal(t, "[1 2 3]", pretty.SEN(results))
}

func TestScanChanRecycle(t *testing.T) {
	var (
		wg    sync.WaitGroup
		count int64
	)
	rc := make(chan gen.Node, 100)
	wg.Add(1)
	go func() {
		for {
			if _, active := <-rc; active {
				atomic.AddInt64(&count, 1)
			} else {
				break
			}
		}
		wg.Done()
	}()
	gen.Scan(strings.NewReader(strings.Repeat("true\x1e", 1000)), 2, '\x1e', rc, ojg.BlankIsNil)
	close(rc)
	wg.Wait()

	tt.Equal(t, 1000, atomic.LoadInt64(&count))
}

func TestScanCallbackErr(t *testing.T) {
	var (
		results []int
		err     gen.Node
		mu      sync.Mutex
		wg      sync.WaitGroup
	)
	cb := func(v gen.Node) {
		mu.Lock()
		switch tv := v.(type) {
		case gen.Int:
			results = append(results, int(tv))
		case gen.String:
			err = tv
		}
		mu.Unlock()
		wg.Done()
	}
	wg.Add(3)
	gen.Scan(strings.NewReader("1\x1e2.2.2\x1e3"), 2, '\x1e', cb)
	wg.Wait()
	sort.Ints(results)
	tt.Equal(t, "[1 3]", pretty.SEN(results))
	tt.NotNil(t, err)
}

func TestScanChanErr(t *testing.T) {
	var (
		results []int
		err     gen.Node
		mu      sync.Mutex
		wg      sync.WaitGroup
	)
	rc := make(chan gen.Node, 10)
	go func() {
		for {
			if v, active := <-rc; active {
				mu.Lock()
				switch tv := v.(type) {
				case gen.Int:
					results = append(results, int(tv))
				case gen.String:
					err = tv
				}
				mu.Unlock()
				wg.Done()
			} else {
				break
			}
		}
	}()
	wg.Add(3)
	gen.Scan(strings.NewReader("1\x1e2.2.2\x1e3"), 2, '\x1e', rc)
	wg.Wait()
	close(rc)
	sort.Ints(results)
	tt.Equal(t, "[1 3]", pretty.SEN(results))
	tt.NotNil(t, err)
}

func TestScanBadOption(t *testing.T) {
	tt.Panic(t, func() { gen.Scan(strings.NewReader("1\x1e2\x1e3"), 21, '\x1e', "x") })
}

type badReader int

func (r badReader) Read([]byte) (int, error) {
	return 0, fmt.Errorf("oops")
}

func TestScanReadErr(t *testing.T) {
	tt.Panic(t, func() { gen.Scan(badReader(0), 1, '\x1e', func(gen.Node) {}) })
}

func TestScanBlankIsNil(t *testing.T) {
	for _, d := range []struct {
		src    string
		delim  byte
		expect string
	}{
		{src: "1\n2\n", delim: '\n', expect: "[1 2]"},
		{src: "1\r\n\r\n \t\r\n2\r\n\r\n", delim: '\n', expect: "[1 2]"},
		{src: "\x1e1\n\x1e2\n", delim: '\x1e', expect: "[1 2]"},
		{src: "\xef\xbb\xbf{\"a\":1}\n2\n", delim: '\n', expect: `[{"a":1} 2]`},
		{src: "\xef\xbb\xbf\x1e1", delim: '\x1e', expect: "[1]"},
		{src: "\n\n", delim: '\n', expect: "[]"},
		// A null is a document, a block of control characters is not.
		{src: "null\n\x1e\f \nnull\n", delim: '\n', expect: "[<nil> <nil>]"},
		{src: "\x1e\f \n\x1enull\n", delim: '\x1e', expect: "[<nil>]"},
		{src: "", delim: '\n', expect: "[]"},
	} {
		results := []any{}
		gen.Scan(strings.NewReader(d.src), 1, d.delim, func(v gen.Node) {
			results = append(results, v)
		}, ojg.BlankIsNil)
		tt.Equal(t, d.expect, fmt.Sprintf("%v", results), d.src)
	}
}

func TestScanBlankIsNilChan(t *testing.T) {
	rc := make(chan gen.Node, 10)
	gen.Scan(strings.NewReader("1\n\n"), 1, '\n', rc, ojg.BlankIsNil)
	tt.Equal(t, 1, len(rc))
}

func TestScanBlankIsNilTruncated(t *testing.T) {
	results := []any{}
	gen.Scan(strings.NewReader("[1,\n"), 1, '\n', func(v gen.Node) {
		results = append(results, v)
	}, ojg.BlankIsNil)
	tt.Equal(t, 1, len(results))
	tt.Equal(t, true, strings.Contains(fmt.Sprintf("%v", results[0]), "incomplete JSON"))
}

// Without BlankIsNil the empty document after the last delimiter is an error.
func TestScanBlankDefault(t *testing.T) {
	results := []any{}
	gen.Scan(strings.NewReader("1\n"), 1, '\n', func(v gen.Node) {
		results = append(results, v)
	})
	tt.Equal(t, 2, len(results))
	tt.Equal(t, true, strings.Contains(fmt.Sprintf("%v", results[1]), "incomplete JSON"))
}

func TestScanByteOrderMark(t *testing.T) {
	results := []any{}
	gen.Scan(strings.NewReader("\xef\xbb\xbf1"), 1, '\n', func(v gen.Node) {
		results = append(results, v)
	})
	tt.Equal(t, "[1]", fmt.Sprintf("%v", results))
}
