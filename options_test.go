// Copyright (c) 2021, Peter Ohler, All rights reserved.

package ojg_test

import (
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/ohler55/ojg"
	"github.com/ohler55/ojg/tt"
)

func TestOptionsAppendTimeMap(t *testing.T) {
	when := time.Date(2021, time.May, 21, 10, 11, 12, 123456789, time.UTC)
	var buf []byte
	o := ojg.Options{TimeMap: true, CreateKey: "^", FullTypePath: true, TimeFormat: "", TimeWrap: ""}

	buf = o.AppendTime(buf, when, false)
	tt.Equal(t, `{"^":"time/Time","value":1621591872123456789}`, string(buf))

	buf = buf[:0]
	buf = o.AppendTime(buf, when, true)
	tt.Equal(t, `{^:"time/Time" value:1621591872123456789}`, string(buf))

	buf = buf[:0]
	o.FullTypePath = false
	buf = o.AppendTime(buf, when, false)
	tt.Equal(t, `{"^":"Time","value":1621591872123456789}`, string(buf))

	buf = buf[:0]
	buf = o.AppendTime(buf, when, true)
	tt.Equal(t, `{^:Time value:1621591872123456789}`, string(buf))
}

func TestOptionsAppendTimeWrap(t *testing.T) {
	when := time.Date(2021, time.May, 21, 10, 11, 12, 123456789, time.UTC)
	var buf []byte
	o := ojg.Options{TimeFormat: time.RFC3339Nano, TimeWrap: "@"}

	buf = o.AppendTime(buf, when, false)
	tt.Equal(t, `{"@":"2021-05-21T10:11:12.123456789Z"}`, string(buf))

	buf = buf[:0]
	buf = o.AppendTime(buf, when, true)
	tt.Equal(t, `{@:"2021-05-21T10:11:12.123456789Z"}`, string(buf))

	o.TimeFormat = "second"
	buf = buf[:0]
	buf = o.AppendTime(buf, when, false)
	tt.Equal(t, `{"@":1621591872.123456789}`, string(buf))

	buf = buf[:0]
	buf = o.AppendTime(buf, when, true)
	tt.Equal(t, `{@:1621591872.123456789}`, string(buf))
}

func TestOptionsAppendTimeSecond(t *testing.T) {
	when := time.Date(2021, time.May, 21, 10, 11, 12, 123456789, time.UTC)
	var buf []byte
	o := ojg.Options{TimeFormat: "second"}

	buf = o.AppendTime(buf, when, false)
	tt.Equal(t, `1621591872.123456789`, string(buf))

	buf = buf[:0]
	when = time.Date(1954, time.May, 21, 10, 11, 12, 123456789, time.UTC)
	buf = o.AppendTime(buf, when, true)
	tt.Equal(t, `-492788927.876543211`, string(buf))
}

func TestTimeDecimalSeconds(t *testing.T) {
	opts := ojg.Options{TimeFormat: "second"}
	for _, test := range []struct {
		when time.Time
		want string
	}{
		{time.Unix(-1, 750000000), "-0.250000000"},
		{time.Unix(-1, 999999999), "-0.000000001"},
		{time.Unix(-1, 0), "-1.000000000"},
		{time.Unix(0, 0), "0.000000000"},
		{time.Unix(0, 1), "0.000000001"},
		{time.Time{}, "-62135596800.000000000"},
		{time.Date(1600, 1, 1, 0, 0, 0, 0, time.UTC), "-11676096000.000000000"},
		{time.Date(2500, 1, 1, 0, 0, 0, 123456789, time.UTC), "16725225600.123456789"},
	} {
		got := string(opts.AppendTime(nil, test.when, false))
		tt.Equal(t, test.want, got)
		want, err := strconv.ParseFloat(test.want, 64)
		tt.Nil(t, err)
		tt.Equal(t, want, opts.DecomposeTime(test.when), test.when)
	}
}

func TestOptionsDecomposeTime(t *testing.T) {
	when := time.Date(2021, time.May, 21, 10, 11, 12, 123456789, time.UTC)
	o := ojg.Options{TimeFormat: "time"}
	v := o.DecomposeTime(when)
	_, ok := v.(time.Time)
	tt.Equal(t, true, ok, fmt.Sprintf("%T", v))

	o.TimeFormat = "nano"
	v = o.DecomposeTime(when)
	i, _ := v.(int64)
	tt.Equal(t, int64(1621591872123456789), i)

	o.TimeFormat = "second"
	v = o.DecomposeTime(when)
	f, _ := v.(float64)
	tt.Equal(t, float64(1621591872123456789)/float64(time.Second), f)

	o.TimeFormat = time.RFC3339Nano
	v = o.DecomposeTime(when)
	s, _ := v.(string)
	tt.Equal(t, "2021-05-21T10:11:12.123456789Z", s)

	o.TimeMap = true
	o.CreateKey = "^"
	v = o.DecomposeTime(when)
	m, _ := v.(map[string]any)
	tt.Equal(t, map[string]any{"^": "Time", "value": "2021-05-21T10:11:12.123456789Z"}, m)

	o.FullTypePath = true
	v = o.DecomposeTime(when)
	m, _ = v.(map[string]any)
	tt.Equal(t, map[string]any{"^": "time/Time", "value": "2021-05-21T10:11:12.123456789Z"}, m)

	o.TimeMap = false
	o.TimeWrap = "@"
	v = o.DecomposeTime(when)
	m, _ = v.(map[string]any)
	tt.Equal(t, map[string]any{"@": "2021-05-21T10:11:12.123456789Z"}, m)

}
