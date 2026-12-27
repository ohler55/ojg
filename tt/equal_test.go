// Copyright (c) 2026, Peter Ohler, All rights reserved.

package tt_test

import (
	"testing"

	"github.com/ohler55/ojg/gen"
	"github.com/ohler55/ojg/tt"
)

func TestEqualMap(t *testing.T) {
	// The order of the keys is random, so compare more than once.
	for i := 0; i < 100; i++ {
		tt.Equal(t, map[string]any{"a": 1, "b": 2}, map[string]any{"a": 1, "b": 2})
		tt.NotEqual(t, map[string]any{"a": 1, "b": 2}, map[string]any{"a": 1, "b": 3})
		tt.NotEqual(t, map[string]any{"a": 1, "b": 2}, gen.Object{"a": gen.Int(1), "b": gen.Int(3)})
		tt.NotEqual(t, map[string]any{"a": 1, "b": 2}, map[string]any{"a": 1, "c": 2})
		tt.NotEqual(t, map[string]any{"a": 1}, map[string]any{"a": 1, "b": 2})
	}
}

func TestEqualObject(t *testing.T) {
	// The order of the keys is random, so compare more than once.
	for i := 0; i < 100; i++ {
		tt.Equal(t, gen.Object{"a": gen.Int(1), "b": gen.Int(2)}, gen.Object{"a": gen.Int(1), "b": gen.Int(2)})
		tt.NotEqual(t, gen.Object{"a": gen.Int(1), "b": gen.Int(2)}, gen.Object{"a": gen.Int(1), "b": gen.Int(3)})
		tt.NotEqual(t, gen.Object{"a": gen.Int(1)}, gen.Object{"a": gen.Int(1), "b": gen.Int(2)})
	}
}
