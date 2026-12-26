package alt_test

import (
	"encoding/csv"
	"fmt"
	"net"
	"strings"
	"sync"
	"testing"

	"github.com/ohler55/ojg/alt"
	"github.com/ohler55/ojg/tt"
)

type concurrentInner struct {
	Data []int
}

type concurrentOuter struct {
	X    concurrentInner
	List []concurrentInner
	Anon struct{ Y int }
}

// together calls each function in a separate go routine, all started at about
// the same time, and checks what they return.
func together(t *testing.T, funs ...func() string) {
	start := make(chan struct{})
	results := make([]string, len(funs))
	var wg sync.WaitGroup
	for i := range funs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			results[i] = funs[i]()
		}(i)
	}
	close(start)
	wg.Wait()
	for _, result := range results {
		tt.Equal(t, "ok", result)
	}
}

// recomposeCheck returns "ok" if src is recomposed into out as expected.
func recomposeCheck(rec *alt.Recomposer, src, out any, expect string) string {
	if _, err := rec.Recompose(src, out); err != nil {
		return err.Error()
	}
	if actual := fmt.Sprintf("%+v", out); actual != expect {
		return actual
	}
	return "ok"
}

func TestRecomposeConcurrentFirstUse(t *testing.T) {
	src := map[string]any{
		"x":    map[string]any{"data": []any{1}},
		"list": []any{map[string]any{"data": []any{2, 3}}},
		"anon": map[string]any{"y": 4},
	}
	for i := 0; i < 500; i++ {
		rec := alt.MustNewRecomposer("", nil)
		var funs []func() string
		for j := 0; j < 8; j++ {
			funs = append(funs, func() string {
				// Use a copy, the same as oj.Unmarshal() and sen.Unmarshal() do.
				r := *rec
				return recomposeCheck(&r, src, &concurrentOuter{}, "&{X:{Data:[1]} List:[{Data:[2 3]}] Anon:{Y:4}}")
			})
		}
		together(t, funs...)
	}
}

// Structs without a type name are all kept by the same name.
func TestRecomposeConcurrentSameName(t *testing.T) {
	for i := 0; i < 500; i++ {
		rec := alt.MustNewRecomposer("", nil)
		var funs []func() string
		for j := 0; j < 4; j++ {
			funs = append(funs,
				func() string {
					return recomposeCheck(rec, map[string]any{"a": 1}, &struct{ A int }{}, "&{A:1}")
				},
				func() string {
					return recomposeCheck(rec, map[string]any{"b": 2, "c": 3}, &struct{ B, C int }{}, "&{B:2 C:3}")
				},
			)
		}
		together(t, funs...)
	}
}

func TestRecomposeConcurrentRegister(t *testing.T) {
	fun := func(map[string]any) (any, error) { return &concurrentInner{Data: []int{5}}, nil }
	anyFun := func(any) (any, error) { return &concurrentInner{Data: []int{6}}, nil }

	for i := 0; i < 500; i++ {
		rec := alt.MustNewRecomposer("", nil)
		recompose := func() string {
			// The function is used or not depending on which one is first.
			return recomposeCheck(rec, map[string]any{"data": []any{5}}, &concurrentInner{}, "&{Data:[5]}")
		}
		register := func() string {
			if err := rec.RegisterComposer(&concurrentInner{}, fun); err != nil {
				return err.Error()
			}
			return "ok"
		}
		registerAny := func() string {
			if err := rec.RegisterAnyComposer(&concurrentInner{}, anyFun); err != nil {
				return err.Error()
			}
			return "ok"
		}
		recomposeAny := func() string {
			// This is an error if it is before registerAny.
			_, _ = rec.Recompose("x", &concurrentInner{})
			return "ok"
		}
		together(t, recompose, recomposeAny, register, registerAny, recompose, recomposeAny)

		// Neither function is lost.
		tt.Equal(t, "ok", recomposeCheck(rec, map[string]any{}, &concurrentInner{}, "&{Data:[5]}"))
		tt.Equal(t, "ok", recomposeCheck(rec, "x", &concurrentInner{}, "&{Data:[6]}"))
	}
}

func TestRegisterComposerSameShortName(t *testing.T) {
	rec := alt.MustNewRecomposer("^", nil)
	tt.Nil(t, rec.RegisterComposer(&csv.Reader{}, nil))
	tt.Nil(t, rec.RegisterComposer(&strings.Reader{}, nil))
	// A function for the first type must not replace the second type.
	tt.Nil(t, rec.RegisterComposer(&csv.Reader{}, func(map[string]any) (any, error) { return "csv", nil }))

	_, ok := rec.MustRecompose(map[string]any{"^": "Reader"}).(*strings.Reader)
	tt.Equal(t, true, ok)
	tt.Equal(t, "csv", rec.MustRecompose(map[string]any{"^": "encoding/csv/Reader"}))
}

func TestRecomposeZeroRecomposer(t *testing.T) {
	rec := alt.Recomposer{}
	out, err := rec.Recompose(map[string]any{"x": []any{"10.0.0.1"}}, map[string][]net.IP{})
	tt.Nil(t, err)
	tt.Equal(t, "map[x:[10.0.0.1]]", fmt.Sprintf("%v", out))

	// There is no place to keep a composer.
	_, err = rec.Recompose(map[string]any{"x": 1}, &struct{ X int }{})
	tt.NotNil(t, err)
}
