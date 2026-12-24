package alt_test

import (
	"net/netip"
	"testing"

	"github.com/ohler55/ojg/alt"
	"github.com/ohler55/ojg/oj"
	"github.com/ohler55/ojg/tt"
)

type RKey string

func (k RKey) String() string { return "STRINGER-" + string(k) }

type rsample struct {
	Val int
}

// alt.Decompose keys any map with ojg.KeyString, so Recompose has to read back
// what Decompose writes. A struct target and a map target take different arms.
func TestRecomposeNonStringKeyedMap(t *testing.T) {
	t.Run("struct target, defined string key", func(t *testing.T) {
		v, err := alt.Recompose(map[RKey]any{"val": 3}, &rsample{})
		if err != nil {
			t.Fatalf("Recompose: %v", err)
		}
		if s, _ := v.(*rsample); s == nil || s.Val != 3 {
			t.Errorf("got %v, want &{3}", v)
		}
	})
	t.Run("struct target, int key", func(t *testing.T) {
		if _, err := alt.Recompose(map[int]any{7: 3}, &rsample{}); err != nil {
			t.Errorf("Recompose: %v", err)
		}
	})
	t.Run("map target, defined string key", func(t *testing.T) {
		v, err := alt.Recompose(map[RKey]any{"val": 3}, map[string]int{})
		if err != nil {
			t.Fatalf("Recompose: %v", err)
		}
		m, _ := v.(map[string]int)
		if m == nil || m["val"] != 3 {
			t.Errorf("got %v, want map[val:3]", v)
		}
	})
	t.Run("map target, int key", func(t *testing.T) {
		v, err := alt.Recompose(map[int]any{7: 3}, map[string]int{})
		if err != nil {
			t.Fatalf("Recompose: %v", err)
		}
		m, _ := v.(map[string]int)
		if m == nil || m["7"] != 3 {
			t.Errorf("got %v, want map[7:3]", v)
		}
	})
	t.Run("plain map[string]any is unchanged", func(t *testing.T) {
		v, err := alt.Recompose(map[string]any{"val": 3}, &rsample{})
		if err != nil {
			t.Fatalf("Recompose: %v", err)
		}
		if s, _ := v.(*rsample); s == nil || s.Val != 3 {
			t.Errorf("got %v, want &{3}", v)
		}
	})
	// The writers already key these the same way.
	t.Logf("oj.JSON(map[RKey]any) = %s", oj.JSON(map[RKey]any{"val": 3}))
	t.Logf("oj.JSON(map[int]any)  = %s", oj.JSON(map[int]any{7: 3}))
}

func TestRecomposeMapKeyType(t *testing.T) {
	type Wrap struct {
		S map[RKey]int
		B map[bool]int
		I map[int]string
		J map[int8]*int
		U map[uint16]any
		P map[uintptr]int
		F map[float64]int
		G map[float32]int
		A map[any]int
		T map[netip.Addr]int
	}
	three := 3
	src := Wrap{
		S: map[RKey]int{"a": 1, "": 2},
		B: map[bool]int{true: 1, false: 2},
		I: map[int]string{-1: "x", 20: "y"},
		J: map[int8]*int{-128: &three},
		U: map[uint16]any{65535: true},
		P: map[uintptr]int{5: 1},
		F: map[float64]int{1.5: 1, 1e100: 2},
		G: map[float32]int{0.1: 1},
		A: map[any]int{"a": 1},
		T: map[netip.Addr]int{netip.MustParseAddr("10.0.0.1"): 1},
	}
	var wrap Wrap
	tt.Nil(t, oj.Unmarshal([]byte(oj.JSON(&src)), &wrap))
	tt.Equal(t, 2, len(wrap.S))
	tt.Equal(t, 1, wrap.S["a"])
	tt.Equal(t, 2, wrap.S[""])
	tt.Equal(t, 1, wrap.B[true])
	tt.Equal(t, 2, wrap.B[false])
	tt.Equal(t, "x", wrap.I[-1])
	tt.Equal(t, "y", wrap.I[20])
	tt.Equal(t, 3, *wrap.J[-128])
	tt.Equal(t, true, wrap.U[65535])
	tt.Equal(t, 1, wrap.P[5])
	tt.Equal(t, 1, wrap.F[1.5])
	tt.Equal(t, 2, wrap.F[1e100])
	tt.Equal(t, 1, wrap.G[0.1])
	tt.Equal(t, 1, wrap.A["a"])
	tt.Equal(t, 1, wrap.T[netip.MustParseAddr("10.0.0.1")])

	v, err := alt.Recompose(map[int]any{7: 3}, map[int]int{})
	tt.Nil(t, err)
	tt.Equal(t, 3, v.(map[int]int)[7])
}

func TestRecomposeMapKeyTypeError(t *testing.T) {
	for _, target := range []any{
		map[bool]int{},
		map[int]int{},
		map[int8]int{},
		map[uint]int{},
		map[float64]int{},
		map[netip.Addr]int{},
		map[struct{}]int{},
	} {
		for _, k := range []string{"x", "1x"} {
			_, err := alt.Recompose(map[string]any{k: 1}, target)
			tt.NotNil(t, err, "%q as a key of a %T", k, target)
		}
	}
	_, err := alt.Recompose(map[string]any{"": 1}, map[int]int{})
	tt.NotNil(t, err)
	_, err = alt.Recompose(map[string]any{"128": 1}, map[int8]int{})
	tt.NotNil(t, err)
	_, err = alt.Recompose(map[string]any{"-1": 1}, map[uint]int{})
	tt.NotNil(t, err)
	tt.Equal(t, `can not convert the map key "-1" to a uint: strconv.ParseUint: parsing "-1": invalid syntax`, err.Error())
}
