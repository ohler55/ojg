// Copyright (c) 2021, Peter Ohler, All rights reserved.

package ojg

import (
	"math"
	"strconv"
	"time"
)

// Converter types are used to convert data element to alternate
// values. Common uses are to match a pattern such as strings representing
// dates to time.Time.
type Converter struct {
	// Int are a slice of functions to match and convert Ints.
	Int []func(val int64) (any, bool)

	// Float are a slice of functions to match and convert Floats.
	Float []func(val float64) (any, bool)

	// String are a slice of functions to match and convert Strings.
	String []func(val string) (any, bool)

	// Map are a slice of functions to match and convert Maps.
	Map []func(val map[string]any) (any, bool)

	// Array are a slice of functions to match and convert Arrays.
	Array []func(val []any) (any, bool)
}

var (
	// TimeRFC3339Converter converts strings matching time.RFC3339Nano,
	// time.RFC3339, or 2006-01-02 to time.Time.
	TimeRFC3339Converter = Converter{
		String: []func(val string) (any, bool){
			func(val string) (any, bool) {
				if 20 <= len(val) && len(val) <= 35 {
					for _, layout := range []string{time.RFC3339Nano, time.RFC3339} {
						if t, err := time.ParseInLocation(layout, val, time.UTC); err == nil {
							return t, true
						}
					}
				} else if len(val) == 10 {
					if t, err := time.ParseInLocation("2006-01-02", val, time.UTC); err == nil {
						return t, true
					}
				}
				return val, false
			},
		},
	}

	// TimeNanoConverter converts large integers, 946684800000000000
	// (2000-01-01) and above to time.Time.
	TimeNanoConverter = Converter{
		Int: []func(val int64) (any, bool){
			func(val int64) (any, bool) {
				if 946684800000000000 <= val { // 2000-01-01
					return time.Unix(0, val), true
				}
				return val, false
			},
		},
	}

	// MongoConverter convert maps with one member when the member key is
	// $numberLong, $date, $numberDecimal, or $oid and the value and the
	// member value is a string. These patterns are found in mongodb JSON
	// exports.
	MongoConverter = Converter{
		Map: []func(val map[string]any) (any, bool){
			func(val map[string]any) (any, bool) {
				if len(val) != 1 {
					return val, false
				}
				for k, v := range val {
					s, ok := v.(string)
					if !ok {
						break
					}
					switch k {
					case "$numberLong":
						if i, err := strconv.ParseInt(s, 10, 64); err == nil {
							return i, true
						}
					case "$date":
						if t, err := time.ParseInLocation("2006-01-02T15:04:05.999Z07:00", s, time.UTC); err == nil {
							return t, true
						}
					case "$numberDecimal":
						if f, err := strconv.ParseFloat(s, 64); err == nil {
							return f, true
						}
					case "$oid":
						return s, true
					}
				}
				return val, false
			},
		},
	}
)

// Convert a value according to the conversion functions of the converter. If
// the value is a map or slice and not converted itself the provided value
// will remain the same but will be modified if any of it's members are
// converted.
// Unsigned values are converted to int64 before the Int functions are
// called, so a uint or uint64 value above the largest int64 wraps around
// to a negative int64 that an Int function can match on.
func (c *Converter) Convert(v any) any {
	v, _ = c.convert(v)
	return v
}

func (c *Converter) convert(v any) (any, bool) {
retry:
	switch tv := v.(type) {
	case int64:
		for _, fun := range c.Int {
			if cv, ok := fun(tv); ok {
				return cv, true
			}
		}
	case float64:
		for _, fun := range c.Float {
			if cv, ok := fun(tv); ok {
				return cv, true
			}
		}
	case string:
		for _, fun := range c.String {
			if cv, ok := fun(tv); ok {
				return cv, true
			}
		}
	case []any:
		for _, fun := range c.Array {
			if cv, ok := fun(tv); ok {
				return cv, true
			}
		}
		for i, m := range tv {
			if cv, ok := c.convert(m); ok {
				tv[i] = cv
			}
		}
	case map[string]any:
		for _, fun := range c.Map {
			if cv, ok := fun(tv); ok {
				return cv, true
			}
		}
		for k, m := range tv {
			if cv, ok := c.convert(m); ok {
				tv[k] = cv
			}
		}

	case int:
		v = int64(tv)
		goto retry
	case int8:
		v = int64(tv)
		goto retry
	case int16:
		v = int64(tv)
		goto retry
	case int32:
		v = int64(tv)
		goto retry
	case uint:
		v = int64(tv)
		goto retry
	case uint8:
		v = int64(tv)
		goto retry
	case uint16:
		v = int64(tv)
		goto retry
	case uint32:
		v = int64(tv)
		goto retry
	case uint64:
		v = int64(tv)
		goto retry
	case float32:
		v = WidenFloat32(tv)
		goto retry
	}
	return v, false
}

// Convert a value according to the conversion functions provided. If the
// value is a map or slice and not converted itself the provided value will
// remain the same but will be modified if any of it's members are converted.
// Unsigned values are converted to int64 before the Int functions are
// called, so a uint or uint64 value above the largest int64 wraps around
// to a negative int64 that an Int function can match on.
func Convert(v any, funcs ...any) any {
	c := Converter{}
	for _, fun := range funcs {
		switch tf := fun.(type) {
		case func(val int64) (any, bool):
			c.Int = append(c.Int, tf)
		case func(val float64) (any, bool):
			c.Float = append(c.Float, tf)
		case func(val string) (any, bool):
			c.String = append(c.String, tf)
		case func(val map[string]any) (any, bool):
			c.Map = append(c.Map, tf)
		case func(val []any) (any, bool):
			c.Array = append(c.Array, tf)
		}
	}
	v, _ = c.convert(v)

	return v
}

// powersOf10 are the scales used by WidenFloat32.
var powersOf10 = [...]float64{1, 1e1, 1e2, 1e3, 1e4, 1e5, 1e6, 1e7, 1e8, 1e9, 1e10, 1e11, 1e12}

// WidenFloat32 converts a float32 to a float64 that converts back to the same
// float32. A value with a fraction gets the digits the float32 is displayed
// with, so 0.1 becomes 0.1 and not 0.10000000149011612 (only 7.038531e-26 is
// left as it is). A whole number is never changed.
func WidenFloat32(v float32) float64 {
	f := float64(v)
	if f == math.Trunc(f) {
		return f
	}
	// Start with the decimal places that make up to 6 digits, enough for most
	// values, and then try the 7 to 9 digits other values need. The product is
	// exact up to the largest scale. A multiplication by 1233 / 4096 is close
	// enough to log10(2) to get the decimal exponent from the binary one.
	exp := int(math.Float32bits(v)>>23&0xff) - 126
	i := 5 - (exp*1233)>>12
	if i < 1 {
		i = 1
	}
	for ; i < len(powersOf10); i++ {
		if r := math.RoundToEven(f*powersOf10[i]) / powersOf10[i]; float32(r) == v {
			return r
		}
	}
	// Parsing the shortest float32 form as a float64 rounds twice and misses
	// for 7.038531e-26.
	if r, err := strconv.ParseFloat(strconv.FormatFloat(f, 'g', -1, 32), 64); err == nil && float32(r) == v {
		return r
	}
	return f
}
