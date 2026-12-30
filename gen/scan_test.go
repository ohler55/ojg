// Copyright (c) 2027, Peter Ohler, All rights reserved.

package gen_test

import (
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/ohler55/ojg/gen"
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
	gen.Scan(strings.NewReader("[1]\x1e[2]\x1e[3]"), 1, '\x1e', cb)
	wg.Wait()
	tt.Equal(t, "[1] [2] [3]", string(results))
}
