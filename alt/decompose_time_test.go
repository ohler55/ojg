package alt_test

import (
	"testing"
	"time"

	"github.com/ohler55/ojg"
	"github.com/ohler55/ojg/alt"
	"github.com/ohler55/ojg/tt"
)

func TestDecomposeTimePointer(t *testing.T) {
	when := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	type Sample struct{ M *time.Time }
	opt := &ojg.Options{TimeFormat: time.RFC3339}

	simple, _ := alt.Decompose(&Sample{M: &when}, opt).(map[string]any)
	tt.Equal(t, "2026-01-02T03:04:05Z", simple["m"])
	tt.Equal(t, "2026-01-02T03:04:05Z", alt.Decompose(&when, opt))

	list, _ := alt.Decompose([]*time.Time{&when, nil}, opt).([]any)
	tt.Equal(t, 2, len(list))
	tt.Equal(t, "2026-01-02T03:04:05Z", list[0])
}
