package timeconv_test

import (
	"math"
	"testing"
	"time"

	"github.com/ohler55/ojg/internal/timeconv"
)

func TestUnixSeconds(t *testing.T) {
	for _, test := range []struct {
		when time.Time
		want float64
	}{
		{time.Unix(0, math.MinInt64).Add(-time.Nanosecond), -9223372036.854775809},
		{time.Unix(0, math.MaxInt64).Add(time.Nanosecond), 9223372036.854775808},
		{time.Unix(-2, 999999999), -1.000000001},
	} {
		if got := timeconv.UnixSeconds(test.when); got != test.want {
			t.Errorf("UnixSeconds(%v) = %g, want %g", test.when.UTC(), got, test.want)
		}
	}
}
