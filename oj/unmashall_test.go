// Copyright (c) 2021, Peter Ohler, All rights reserved.

package oj_test

import (
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"net"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/ohler55/ojg/alt"
	"github.com/ohler55/ojg/jp"
	"github.com/ohler55/ojg/oj"
	"github.com/ohler55/ojg/tt"
)

func TestUnmarshal(t *testing.T) {
	var obj map[string]any
	src := `{"x":3}`
	err := oj.Unmarshal([]byte(src), &obj)
	tt.Nil(t, err)
	tt.Equal(t, src, oj.JSON(obj))
	tt.Equal(t, 3.0, obj["x"])

	obj = nil
	p := oj.Parser{}
	err = p.Unmarshal([]byte(src), &obj)
	tt.Nil(t, err)
	tt.Equal(t, src, oj.JSON(obj))

	obj = nil
	err = p.Unmarshal([]byte(src), &obj, &alt.Recomposer{})
	tt.Nil(t, err)
	tt.Equal(t, src, oj.JSON(obj))
}

func TestUnmarshalError(t *testing.T) {
	type Query struct {
		Level  string
		Query  map[string]any
		Expand bool
		Limit  int
	}

	queryJSON := `{
	"Level": "Series",
	"Query": {},
	"Expand": false,
	"Limit": true
}`

	var query Query
	err := oj.Unmarshal([]byte(queryJSON), &query)
	tt.Equal(t, true, strings.Contains(err.Error(), "value of type bool cannot be converted to type int"))
}

type TagMap map[string]any

func (tm *TagMap) UnmarshalJSON(data []byte) error {
	*tm = map[string]any{}
	simple, err := oj.Parse(data)
	if err != nil {
		return err
	}
	for _, kv := range simple.([]any) {
		(*tm)[jp.C("key").First(kv).(string)] = jp.C("value").First(kv)
	}
	return nil
}

func TestUnmarshaler(t *testing.T) {
	var tags TagMap
	src := []byte(`[{"key": "k1", "value": 1}]`)
	err := oj.Unmarshal(src, &tags)
	tt.Nil(t, err)
	tt.Equal(t, 1, len(tags))
	tt.Equal(t, 1, tags["k1"])
}

type Triple [3]int

func TestUnmarshalArray(t *testing.T) {
	var tri Triple
	src := []byte(`[1.0, 2, 3]`)
	err := oj.Unmarshal(src, &tri)
	tt.Nil(t, err)
	tt.Equal(t, 1, tri[0])
	tt.Equal(t, 2, tri[1])
	tt.Equal(t, 3, tri[2])
}

// Gauge has pointer receivers for both functions.
type Gauge int

func (g *Gauge) MarshalText() ([]byte, error) {
	return []byte(fmt.Sprintf("G%d", int(*g))), nil
}

func (g *Gauge) UnmarshalText(b []byte) error {
	_, err := fmt.Sscanf(string(b), "G%d", (*int)(g))
	return err
}

type Label string

func (a Label) MarshalText() ([]byte, error) {
	return []byte("<" + string(a) + ">"), nil
}

func (a *Label) UnmarshalText(b []byte) error {
	*a = Label(strings.Trim(string(b), "<>"))
	return nil
}

type Limit bool

func (x Limit) MarshalJSON() ([]byte, error) {
	if x {
		return []byte(`"on"`), nil
	}
	return []byte(`"off"`), nil
}

func (x *Limit) UnmarshalJSON(b []byte) error {
	*x = string(b) == `"on"`
	return nil
}

func TestUnmarshalMarshaledElement(t *testing.T) {
	type sample struct {
		Times    []time.Time
		TimePtrs []*time.Time
		TimeArr  [1]time.Time
		TimeMap  map[string]time.Time
		TimePtrM map[string]*time.Time
		Raw      map[string]json.RawMessage
		Bigs     []*big.Int
		BigArr   [1]big.Int
		IPs      []net.IP
		IPMap    map[string]net.IP
		Gauges   []Gauge
		GaugeArr [1]Gauge
		GaugePtr []*Gauge
		GaugeMap map[string]Gauge
		GaugePtM map[string]*Gauge
		Labels   []Label
		LabelMap map[string]Label
		Limits   []Limit
		LimitMap map[string]*Limit
	}
	when := time.Date(2026, 1, 2, 3, 4, 5, 6000, time.UTC)
	gauge := Gauge(3)
	label := Label("x")
	limit := Limit(true)
	in := sample{
		Times:    []time.Time{when},
		TimePtrs: []*time.Time{&when},
		TimeArr:  [1]time.Time{when},
		TimeMap:  map[string]time.Time{"a": when},
		TimePtrM: map[string]*time.Time{"a": &when},
		Raw:      map[string]json.RawMessage{"a": json.RawMessage(`{"x":[1767323045,true]}`)},
		Bigs:     []*big.Int{big.NewInt(1767323045)},
		BigArr:   [1]big.Int{*big.NewInt(12)},
		IPs:      []net.IP{net.IPv4(10, 0, 0, 1)},
		IPMap:    map[string]net.IP{"a": net.IPv4(10, 0, 0, 2)},
		Gauges:   []Gauge{gauge},
		GaugeArr: [1]Gauge{gauge},
		GaugePtr: []*Gauge{&gauge},
		GaugeMap: map[string]Gauge{"a": gauge},
		GaugePtM: map[string]*Gauge{"a": &gauge},
		Labels:   []Label{label},
		LabelMap: map[string]Label{"a": label},
		Limits:   []Limit{limit},
		LimitMap: map[string]*Limit{"a": &limit},
	}
	b, err := oj.Marshal(&in)
	tt.Nil(t, err)
	expect, err := json.Marshal(&in)
	tt.Nil(t, err)
	tt.Equal(t, true, reflect.DeepEqual(oj.MustParse(expect), oj.MustParse(b)), "%s", b)
	var out sample
	tt.Nil(t, oj.Unmarshal(b, &out))
	tt.Equal(t, true, reflect.DeepEqual(in, out), "%s", b)

	tt.NotNil(t, oj.Unmarshal([]byte(`{"gauges":["3"]}`), &out))
	tt.NotNil(t, oj.Unmarshal([]byte(`{"gaugePtr":["3"]}`), &out))
}

type Inch struct{ X int }

func (p *Inch) UnmarshalJSON(b []byte) error {
	type Alias Inch
	return oj.Unmarshal(b, (*Alias)(p))
}

type Mile struct{ Y int }

func (p *Mile) UnmarshalJSON(b []byte) error {
	type Alias Mile
	return oj.Unmarshal(b, (*Alias)(p))
}

func TestUnmarshalSameName(t *testing.T) {
	// The two Alias types have the same name but not the same fields.
	var out struct {
		A  Inch
		B  Mile
		AP *Inch
		BP *Mile
		AM map[string]Inch
		BM map[string]*Mile
	}
	err := oj.Unmarshal([]byte(`{
  "A": {"X": 1}, "B": {"Y": 2},
  "AP": {"X": 3}, "BP": {"Y": 4},
  "AM": {"k": {"X": 5}}, "BM": {"k": {"Y": 6}}
}`), &out)
	tt.Nil(t, err)
	tt.Equal(t, 1, out.A.X)
	tt.Equal(t, 2, out.B.Y)
	tt.Equal(t, 3, out.AP.X)
	tt.Equal(t, 4, out.BP.Y)
	tt.Equal(t, 5, out.AM["k"].X)
	tt.Equal(t, 6, out.BM["k"].Y)
}

// Account uses encoding/json to unmarshal, a common way to add defaults.
type Account struct {
	ID    int64   `json:"id"`
	Score float64 `json:"score"`
}

func (a *Account) UnmarshalJSON(b []byte) error {
	type alias Account
	return json.Unmarshal(b, (*alias)(a))
}

type AccountID int64

func (a *AccountID) UnmarshalJSON(b []byte) error {
	return json.Unmarshal(b, (*int64)(a))
}

func TestUnmarshalerNumber(t *testing.T) {
	for _, id := range []int64{
		0, -7, 999999, 1000000, 1767323045, -1767323045, 1 << 60, math.MaxInt64, math.MinInt64,
	} {
		src := fmt.Sprintf(`{"id":%d,"score":1767323045.5}`, id)
		var a Account
		tt.Nil(t, oj.Unmarshal([]byte(src), &a), src)
		tt.Equal(t, id, a.ID)
		tt.Equal(t, 1767323045.5, a.Score)

		var list []Account
		tt.Nil(t, oj.Unmarshal([]byte("["+src+"]"), &list), src)
		tt.Equal(t, id, list[0].ID)

		var raw struct{ R json.RawMessage }
		tt.Nil(t, oj.Unmarshal([]byte(fmt.Sprintf(`{"r":[%d]}`, id)), &raw))
		tt.Equal(t, fmt.Sprintf("[%d]", id), string(raw.R))

		// The same for all of the elements that have an UnmarshalJSON().
		var wrap struct {
			L []*Account
			M map[string]Account
			N map[string]*Account
			I []AccountID
			J map[string]AccountID
			R map[string]json.RawMessage
		}
		src = fmt.Sprintf(`{"l":[%[1]s],"m":{"k":%[1]s},"n":{"k":%[1]s},"i":[%[2]d],"j":{"k":%[2]d},"r":{"k":[%[2]d]}}`, src, id)
		tt.Nil(t, oj.Unmarshal([]byte(src), &wrap), src)
		tt.Equal(t, id, wrap.L[0].ID)
		tt.Equal(t, id, wrap.M["k"].ID)
		tt.Equal(t, id, wrap.N["k"].ID)
		tt.Equal(t, id, int64(wrap.I[0]))
		tt.Equal(t, id, int64(wrap.J["k"]))
		tt.Equal(t, fmt.Sprintf("[%d]", id), string(wrap.R["k"]))
	}
	// Only whole numbers in the range of an integer change.
	var raw json.RawMessage
	tt.Nil(t, oj.Unmarshal([]byte(`[1.5,1e300]`), &raw))
	tt.Equal(t, "[1.5,1e+300]", string(raw))
	tt.Equal(t, "[1e+06]", oj.JSON([]any{1000000.0}))

	// An integer that encoding/json reads as a float64.
	for _, id := range []int64{1000000, math.MaxInt64} {
		var a Account
		_, err := alt.Recompose(map[string]any{"id": float64(id), "score": 1.5}, &a)
		tt.Nil(t, err)
		tt.Equal(t, id, a.ID)
		tt.Equal(t, 1.5, a.Score)
	}
}

func TestUnmarshalNull(t *testing.T) {
	var obj map[string]any
	err := oj.Unmarshal([]byte(`{"a":null,"b":1}`), &obj)
	tt.Nil(t, err)
	tt.Equal(t, 2, len(obj))
	tt.Equal(t, map[string]any{"a": nil, "b": 1.0}, obj)

	var list []any
	err = oj.Unmarshal([]byte(`[null,1]`), &list)
	tt.Nil(t, err)
	tt.Equal(t, []any{nil, 1.0}, list)
}

type point struct{ x, y int }

func (p point) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf(`{"at":[%d,%d]}`, p.x, p.y)), nil
}

func (p *point) UnmarshalJSON(b []byte) error {
	var v struct{ At [2]int }
	err := json.Unmarshal(b, &v)
	p.x, p.y = v.At[0], v.At[1]
	return err
}

type onOff bool

func (o onOff) MarshalText() ([]byte, error) {
	if o {
		return []byte("on"), nil
	}
	return []byte("off"), nil
}

func (o *onOff) UnmarshalText(b []byte) error {
	*o = string(b) == "on"
	return nil
}

func TestUnmarshalMarshaledField(t *testing.T) {
	type sample struct {
		Time   *time.Time
		Nil    *time.Time
		Big    *big.Int
		IP     *net.IP
		Point  *point
		Switch onOff
		SwPtr  *onOff
	}
	when := time.Date(2026, time.January, 2, 3, 4, 5, 6000, time.UTC)
	ip := net.IPv4(1, 2, 3, 4)
	on := onOff(true)
	src := sample{
		Time: &when, Big: big.NewInt(1234567), IP: &ip, Point: &point{x: 1, y: 2}, Switch: on, SwPtr: &on,
	}
	for _, marshal := range []func(any) ([]byte, error){
		json.Marshal,
		func(v any) ([]byte, error) { return oj.Marshal(v) },
	} {
		b, err := marshal(&src)
		tt.Nil(t, err)
		var dest sample
		tt.Nil(t, oj.Unmarshal(b, &dest), string(b))
		tt.Equal(t, true, reflect.DeepEqual(src, dest), string(b))
	}
	var dest sample
	tt.NotNil(t, oj.Unmarshal([]byte(`{"Time":"yesterday"}`), &dest))
	tt.NotNil(t, oj.Unmarshal([]byte(`{"Point":{"at":"here"}}`), &dest))
}

func TestUnmarshalOverflow(t *testing.T) {
	var i8 int8
	tt.NotNil(t, oj.Unmarshal([]byte(`1000`), &i8))
	tt.NotNil(t, oj.Unmarshal([]byte(`128`), &i8))
	tt.NotNil(t, oj.Unmarshal([]byte(`-129`), &i8))
	tt.Nil(t, oj.Unmarshal([]byte(`127`), &i8))
	tt.Equal(t, int8(127), i8)
	tt.Nil(t, oj.Unmarshal([]byte(`-128`), &i8))
	tt.Equal(t, int8(-128), i8)

	var u8 uint8
	tt.NotNil(t, oj.Unmarshal([]byte(`-1`), &u8))
	tt.NotNil(t, oj.Unmarshal([]byte(`256`), &u8))
	tt.Nil(t, oj.Unmarshal([]byte(`255`), &u8))
	tt.Equal(t, uint8(255), u8)

	// Unmarshal parses numbers as float64, so the largest exact integer
	// that can be checked here is bounded by float64 precision.
	var i64 int64
	tt.Nil(t, oj.Unmarshal([]byte(`9007199254740992`), &i64))
	tt.Equal(t, int64(9007199254740992), i64)
	tt.NotNil(t, oj.Unmarshal([]byte(`9223372036854775808`), &i64))

	var u64 uint64
	tt.NotNil(t, oj.Unmarshal([]byte(`-1`), &u64))
	tt.NotNil(t, oj.Unmarshal([]byte(`18446744073709551616`), &u64))

	var f32 float32
	tt.NotNil(t, oj.Unmarshal([]byte(`1e40`), &f32))
	tt.NotNil(t, oj.Unmarshal([]byte(`1e400`), &f32))

	var f64 float64
	tt.NotNil(t, oj.Unmarshal([]byte(`1e400`), &f64))
	tt.NotNil(t, oj.Unmarshal([]byte(`-1e400`), &f64))
	tt.Nil(t, oj.Unmarshal([]byte(`1.7976931348623157e308`), &f64))
	tt.Equal(t, 1.7976931348623157e308, f64)

	// MaxInt64 arrives as float64 1<<63 and must be accepted, while
	// the first integer above it arrives as json.Number and errors.
	i64 = 0
	tt.Nil(t, oj.Unmarshal([]byte(`9223372036854775807`), &i64))
	tt.Equal(t, int64(9223372036854775807), i64)

	// The largest float32 as json.Marshal writes it must round-trip.
	tt.Nil(t, oj.Unmarshal([]byte(`3.4028235e+38`), &f32))
	tt.Equal(t, float32(3.4028234663852886e+38), f32)

	type Small struct {
		A int8 `json:"a"`
		B int8 `json:"b,string"`
	}
	var small Small
	tt.NotNil(t, oj.Unmarshal([]byte(`{"a":1000}`), &small))
	tt.NotNil(t, oj.Unmarshal([]byte(`{"b":"1000"}`), &small))
	tt.Nil(t, oj.Unmarshal([]byte(`{"a":100,"b":"100"}`), &small))
	tt.Equal(t, int8(100), small.A)
	tt.Equal(t, int8(100), small.B)

	var list []int8
	tt.NotNil(t, oj.Unmarshal([]byte(`[1000]`), &list))
}

func TestUnmarshalBytes(t *testing.T) {
	type Bytey struct {
		Data []byte `json:"data"`
	}
	src := []byte(`{"data":"aGk="}`)
	var b Bytey
	tt.Nil(t, oj.Unmarshal(src, &b))
	tt.Equal(t, "hi", string(b.Data))

	tt.NotNil(t, oj.Unmarshal([]byte(`{"data":"not base64"}`), &b))

	p := oj.Parser{}
	tt.Nil(t, p.Unmarshal(src, &b))
	tt.Equal(t, "hi", string(b.Data))
	// The shared recomposer is not changed.
	tt.Equal(t, 0, alt.DefaultRecomposer.BytesAs)
}

func TestUnmarshalQuotedUint64(t *testing.T) {
	type Post struct {
		ID uint64 `json:"id,string"`
	}
	b, err := oj.Marshal(&Post{ID: math.MaxUint64})
	tt.Nil(t, err)
	tt.Equal(t, `{"id":"18446744073709551615"}`, string(b))

	var p Post
	err = oj.Unmarshal(b, &p)
	tt.Nil(t, err)
	tt.Equal(t, true, uint64(math.MaxUint64) == p.ID)
}

func TestUnmarshalQuotedPointer(t *testing.T) {
	type Post struct {
		ID *uint64 `json:"id,string"`
	}
	id := uint64(math.MaxUint64)
	b, err := json.Marshal(&Post{ID: &id})
	tt.Nil(t, err)
	tt.Equal(t, `{"id":"18446744073709551615"}`, string(b))

	var p Post
	err = oj.Unmarshal(b, &p)
	tt.Nil(t, err)
	tt.Equal(t, true, id == *p.ID)
}

type attrs map[string]any

func (a attrs) SetAttr(attr string, val any) error {
	a[attr] = val
	return nil
}

type attrStruct struct {
	attrs
}

func TestUnmarshalLargeInt(t *testing.T) {
	type Rec struct {
		I  int64
		U  uint64
		P  *int64
		S  []uint64
		M  map[string]int64
		B  *big.Int
		F  float64
		F4 float32
		A  any
		L  []any
	}
	// More digits than fit in a float64.
	for _, src := range []string{
		"9007199254740991", "9007199254740993", "132221902503816337", "9223372036854775807",
	} {
		b := []byte(fmt.Sprintf(`{"I":-%[1]s,"U":%[1]s,"P":%[1]s,"S":[%[1]s],"M":{"k":%[1]s},"B":%[1]s,`+
			`"F":%[1]s,"F4":%[1]s,"A":{"x":[%[1]s]},"L":[%[1]s]}`, src))
		var expect Rec
		tt.Nil(t, json.Unmarshal(b, &expect), src)

		var p oj.Parser
		for _, fun := range []func(b []byte, vp any) error{
			func(b []byte, vp any) error { return oj.Unmarshal(b, vp) },
			func(b []byte, vp any) error { return oj.Unmarshal(b, vp, &alt.DefaultRecomposer) },
			func(b []byte, vp any) error { return p.Unmarshal(b, vp) },
		} {
			var rec Rec
			tt.Nil(t, fun(b, &rec), src)
			tt.Equal(t, true, reflect.DeepEqual(expect, rec), src)
		}
	}
	// A nil recomposer is the same as none.
	var rec struct{ ID int64 }
	tt.Nil(t, oj.Unmarshal([]byte(`{"ID":9007199254740993}`), &rec, nil))
	tt.Equal(t, int64(9007199254740993), rec.ID)

	// An integer is not the code of a character.
	var str struct{ S string }
	tt.NotNil(t, oj.Unmarshal([]byte(`{"S":65}`), &str))
	var list map[string]string
	tt.NotNil(t, oj.Unmarshal([]byte(`{"S":65}`), &list))
}

func TestUnmarshalComposeFunc(t *testing.T) {
	type Point struct{ X float64 }
	type Any struct{ X float64 }
	r := alt.MustNewRecomposer("^", nil)
	tt.Nil(t, r.RegisterComposer(&Point{}, func(m map[string]any) (any, error) {
		return &Point{X: m["x"].([]any)[0].(map[string]any)["y"].(float64)}, nil
	}))
	tt.Nil(t, r.RegisterAnyComposer(&Any{}, func(v any) (any, error) {
		return &Any{X: v.([]any)[0].(float64)}, nil
	}))
	// A compose function still gets a float64 for an integer.
	var out struct {
		P  Point
		A  Any
		I  int64
		Up any
	}
	tt.Nil(t, oj.Unmarshal([]byte(
		`{"P":{"x":[{"y":3}]},"A":[4],"I":9007199254740993,"Up":{"^":"Point","x":[{"y":5}]}}`), &out, r))
	tt.Equal(t, 3.0, out.P.X)
	tt.Equal(t, 4.0, out.A.X)
	tt.Equal(t, int64(9007199254740993), out.I)
	tt.Equal(t, 5.0, out.Up.(*Point).X)

	// The same for an AttrSetter.
	as := attrStruct{attrs: attrs{}}
	tt.Nil(t, oj.Unmarshal([]byte(`{"x":3,"y":"z"}`), &as, r))
	tt.Equal(t, true, reflect.DeepEqual(attrs{"x": 3.0, "y": "z"}, as.attrs))

	// The recomposer that was passed is not changed.
	after := r.MustRecompose(int64(3))
	tt.Equal(t, true, reflect.DeepEqual(int64(3), after))
}

func TestUnmarshalNumberIntoJSONNumber(t *testing.T) {
	type Sample struct{ Y json.Number }

	for input, expected := range map[string]json.Number{
		`{"y":5}`:    "5",
		`{"y":-7}`:   "-7",
		`{"y":12.5}`: "12.5",
		`{"y":"8"}`:  "8",
	} {
		var sample Sample
		tt.Nil(t, oj.Unmarshal([]byte(input), &sample), input)
		tt.Equal(t, expected, sample.Y, input)
	}
}
