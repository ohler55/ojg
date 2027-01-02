// Copyright (c) 2020, Peter Ohler, All rights reserved.

package jp

import (
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"regexp/syntax"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/ohler55/ojg"
	"github.com/ohler55/ojg/gen"
)

type nothing int

const userOpCode = 'U'

var (
	// Lower precedence is evaluated first.
	eq     = &op{prec: 3, code: '=', name: "==", cnt: 2}
	neq    = &op{prec: 3, code: 'n', name: "!=", cnt: 2}
	lt     = &op{prec: 3, code: '<', name: "<", cnt: 2}
	gt     = &op{prec: 3, code: '>', name: ">", cnt: 2}
	lte    = &op{prec: 3, code: 'l', name: "<=", cnt: 2}
	gte    = &op{prec: 3, code: 'g', name: ">=", cnt: 2}
	or     = &op{prec: 5, code: '|', name: "||", cnt: 2}
	and    = &op{prec: 4, code: '&', name: "&&", cnt: 2}
	not    = &op{prec: 0, code: '!', name: "!", cnt: 1}
	add    = &op{prec: 2, code: '+', name: "+", cnt: 2}
	sub    = &op{prec: 2, code: '-', name: "-", cnt: 2}
	mult   = &op{prec: 1, code: '*', name: "*", cnt: 2}
	divide = &op{prec: 1, code: '/', name: "/", cnt: 2}
	get    = &op{prec: 0, code: 'G', name: "get", cnt: 1}
	in     = &op{prec: 3, code: 'i', name: "in", cnt: 2}
	empty  = &op{prec: 3, code: 'e', name: "empty", cnt: 2}
	rx     = &op{prec: 3, code: '~', name: "~=", cnt: 2}
	rxa    = &op{prec: 3, code: '~', name: "=~", cnt: 2}
	has    = &op{prec: 3, code: 'h', name: "has", cnt: 2}
	exists = &op{prec: 3, code: 'x', name: "exists", cnt: 2}
	// functions
	length = &op{prec: 0, code: 'L', name: "length", cnt: 1}
	count  = &op{prec: 0, code: 'C', name: "count", cnt: 1, getLeft: true}
	value  = &op{prec: 0, code: 'V', name: "value", cnt: 1, getLeft: true}
	match  = &op{prec: 0, code: 'M', name: "match", cnt: 2}
	search = &op{prec: 0, code: 'S', name: "search", cnt: 2}

	// group is for an equation inside () so it represents the (). It should
	// not be in the opMap.
	group = &op{prec: 0, code: '(', name: "(", cnt: 1}

	opMap = map[string]*op{
		eq.name:     eq,
		neq.name:    neq,
		lt.name:     lt,
		gt.name:     gt,
		lte.name:    lte,
		gte.name:    gte,
		or.name:     or,
		and.name:    and,
		not.name:    not,
		add.name:    add,
		sub.name:    sub,
		mult.name:   mult,
		divide.name: divide,
		in.name:     in,
		empty.name:  empty,
		has.name:    has,
		exists.name: exists,
		rx.name:     rx,
		rxa.name:    rx,

		length.name: length,
		count.name:  count,
		value.name:  value,
		match.name:  match,
		search.name: search,
	}
	// Nothing can be used in scripts to indicate no value as in a script such
	// as [?(@.x == Nothing)] this indicates there was no value as @.x. It is
	// the same as [?(@.x has false)] or [?(@.x exists false)].
	Nothing = nothing(0)

	// PedanticRegex if true makes match() and search() read a ^ or $ outside
	// a bracket class as an ordinary character, as an I-Regexp pattern (RFC
	// 9485) does. By default they are anchors, as in a Go regexp.
	PedanticRegex = false

	// PedanticEscapes if true makes the parser accept only the escapes RFC
	// 9535 defines in a quoted string. A \x or \U escape is then an error and
	// so is an escaped quote that is not the delimiting quote, such as \' in a
	// double quoted string. By default those are accepted. AppendString also
	// leaves the quote that is not the delimiter unescaped when it is set.
	PedanticEscapes = false
)

type op struct {
	name     string
	uniFun   func(arg any) any
	duoFun   func(left, right any) any
	prec     byte
	cnt      byte
	code     byte
	getLeft  bool
	getRight bool
}

type precBuf struct {
	prec    byte
	negated bool
	buf     []byte
}

type multivalue []any

type got struct {
	value any
}

// Script represents JSON Path script used in filters as well.
type Script struct {
	template []any
}

// NewScript parses the string argument and returns a script or an error.
func NewScript(str string) (s *Script, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = ojg.NewError(r)
		}
	}()
	s = MustNewScript(str)
	return
}

// MustNewScript parses the string argument and returns a script or an error.
func MustNewScript(str string) (s *Script) {
	return MustParseEquation(str).Script()
}

// Append a string representation of the fragment to the buffer and then
// return the expanded buffer.
func (s *Script) Append(buf []byte) []byte {
	buf = append(buf, '(')
	if 0 < len(s.template) {
		bstack := make([]any, len(s.template))
		copy(bstack, s.template)

		for i := len(bstack) - 1; 0 <= i; i-- {
			o, _ := bstack[i].(*op)
			if o == nil {
				if i == 0 {
					buf = s.appendValue(buf, bstack[i], 0)
				}
				continue
			}
			var (
				left  any
				right any
			)
			if 1 < len(bstack)-i {
				left = bstack[i+1]
			}
			if 2 < len(bstack)-i {
				right = bstack[i+2]
			}
			bstack[i] = s.appendOp(o, left, right)
			if i+int(o.cnt)+1 <= len(bstack) {
				copy(bstack[i+1:], bstack[i+int(o.cnt)+1:])
			}
		}
		if pb, _ := bstack[0].(*precBuf); pb != nil {
			buf = append(buf, pb.buf...)
		}
	}
	buf = append(buf, ')')

	return buf
}

// String representation of the script.
func (s *Script) String() string {
	return string(s.Append([]byte{}))
}

// Match returns true if the script returns true when evaluated against the
// data argument.
func (s *Script) Match(data any) bool {
	return s.matchWithRoot(data, data)
}

// matchWithRoot is the same as Match but evaluates $ against root.
func (s *Script) matchWithRoot(data, root any) bool {
	stack := []any{}
	if node, ok := data.(gen.Node); ok {
		ns, _ := s.evalWithRoot(stack, gen.Array{node}, root)
		stack, _ = ns.([]any)
	} else {
		ns, _ := s.evalWithRoot(stack, []any{data}, root)
		stack, _ = ns.([]any)
	}
	return 0 < len(stack)
}

// hasRoot returns true if the script refers to the root ($).
func (s *Script) hasRoot() bool {
	for _, v := range s.template {
		if x, ok := v.(Expr); ok && x.hasRoot() {
			return true
		}
	}
	return false
}

// hasRoot returns true if the expression or a filter in it refers to the root.
func (x Expr) hasRoot() bool {
	for _, f := range x {
		switch tf := f.(type) {
		case Root:
			return true
		case *Filter:
			if tf.hasRoot() {
				return true
			}
		case MixedUnion:
			if Expr(tf).hasRoot() {
				return true
			}
		}
	}
	return false
}

// Eval is primarily used by the Expr parser but is public for testing.
func (s *Script) Eval(stack, data any) any {
	ns, _ := s.evalWithRoot(stack, data, nil)
	return ns
}

func (s *Script) evalWithRoot(stack, data, root any) (any, Expr) {
	var (
		dlen    int
		locKeys Expr
		locs    Expr
	)
	switch td := data.(type) {
	case nil:
		return stack, locs
	case []any:
		dlen = len(td)
	case gen.Array:
		dlen = len(td)
	case map[string]any:
		dlen = len(td)
		da := make([]any, 0, dlen)
		for k, v := range td {
			da = append(da, v)
			locKeys = append(locKeys, Child(k))
		}
		data = da
	case Indexed:
		dlen = td.Size()
	case Keyed:
		keys := td.Keys()
		dlen = len(keys)
		da := make([]any, dlen)
		for i, k := range keys {
			da[i], _ = td.ValueForKey(k)
			locKeys = append(locKeys, Child(k))
		}
		data = da
	case gen.Object:
		dlen = len(td)
		da := make(gen.Array, 0, dlen)
		for k, v := range td {
			da = append(da, v)
			locKeys = append(locKeys, Child(k))
		}
		data = da
	default:
		rv := reflect.ValueOf(td)
		if rt := rv.Type(); rt.Kind() == reflect.Pointer {
			rv = rv.Elem()
		}
		var da []any
		switch rv.Kind() {
		case reflect.Slice, reflect.Array:
			dlen = rv.Len()
			da = make([]any, 0, dlen)
			for i := 0; i < dlen; i++ {
				da = append(da, rv.Index(i).Interface())
				locKeys = append(locKeys, Nth(i))
			}
		case reflect.Map:
			dlen = rv.Len()
			da = make([]any, 0, dlen)
			for _, k := range sortedMapKeys(rv) {
				da = append(da, rv.MapIndex(k).Interface())
				locKeys = append(locKeys, Child(k.String()))
			}
		default:
			return stack, locs
		}
		data = da
	}
	sstack := make([]any, len(s.template))
	var last scriptRegexp
	var v any

	for vi := dlen - 1; 0 <= vi; vi-- {
		switch td := data.(type) {
		case []any:
			v = td[vi]
		case Indexed:
			v = td.ValueAtIndex(vi)
		case gen.Array:
			v = td[vi]
		}
		// Eval script for each member of the list.
		copy(sstack, s.template)
		var (
			match bool
			multi bool
		)
		for i, ev := range sstack {
			if 0 < i {
				// Check for functions like 'count'.
				if o, ok := sstack[i-1].(*op); ok && o.getLeft {
					var x Expr
					if x, ok = ev.(Expr); ok {
						if _, ok = x[0].(Root); ok {
							ev = x.Get(root)
						} else {
							ev = x.getRoot(v, root)
						}
					} else {
						ev = nil
					}
					sstack[i] = ev
				}
				// TBD one more for getRight once function extensions are supported
			}
			if x, ok := ev.(Expr); ok {
				var has bool
				dv := v
				switch x[0].(type) {
				case At:
					// The most common pattern is [?(@.child == value)] where
					// the operation and value vary but the @.child is the
					// most widely used. For that reason an optimization is
					// included for that condition of a one level child lookup
					// path.
					if m, ok := v.(map[string]any); ok && len(x) == 2 {
						var c Child
						if c, ok = x[1].(Child); ok {
							if ev, has = m[string(c)]; has {
								sstack[i] = &got{value: normalize(ev)}
							} else {
								sstack[i] = Nothing
							}
							continue
						}
					}
				case Root:
					dv = root
				}
				if _, ok := x[0].(norm); ok {
					x = x[1:]
					if ev, has = x.FirstFound(dv); has {
						sstack[i] = &got{value: normalize(ev)}
					} else {
						sstack[i] = Nothing
					}
				} else {
					values := x.getRoot(dv, root)
					switch len(values) {
					case 0:
						sstack[i] = Nothing
					case 1:
						sstack[i] = &got{value: normalize(values[0])}
					default:
						multi = true
						mval := make(multivalue, len(values))
						for gi, gv := range values {
							mval[gi] = &got{value: normalize(gv)}
						}
						sstack[i] = mval
					}
				}
			}
		}
		if multi {
			max := 1
			for _, v := range sstack {
				if mv, ok := v.(multivalue); ok {
					max *= len(mv)
				}
			}
			for mi := 0; mi < max; mi++ {
				xstack := evalStack(expandStack(sstack, mi), &last)
				if _, match = xstack[0].(*got); !match {
					match, _ = xstack[0].(bool)
				}
				if match {
					break
				}
			}
		} else {
			sstack = evalStack(sstack, &last)
			if _, match = sstack[0].(*got); !match {
				match, _ = sstack[0].(bool)
			}
		}
		if match {
			switch tstack := stack.(type) {
			case []any:
				tstack = append(tstack, v)
				if 0 < len(locKeys) {
					locs = append(locs, locKeys[vi])
				} else {
					locs = append(locs, Nth(vi))
				}
				stack = tstack
			case []gen.Node:
				// A null member is nil, which is not a gen.Node to the assertion.
				if n, ok := v.(gen.Node); ok || v == nil {
					tstack = append(tstack, n)
					if 0 < len(locKeys) {
						locs = append(locs, locKeys[vi])
					} else {
						locs = append(locs, Nth(vi))
					}
					stack = tstack
				}
			}
		}
	}
	for i := range sstack {
		sstack[i] = nil
	}
	return stack, locs
}

func normalize(v any) any {
	// handle special values
	if v == Nothing {
		return v
	}

	if v == nil {
		return nil
	}

Start:
	switch tv := v.(type) {
	// optimize for already normalized values
	case bool, int64, float64, string, []any, map[string]any:
	// handle inter-convertible values
	case int:
		v = int64(tv)
	case int8:
		v = int64(tv)
	case int16:
		v = int64(tv)
	case int32:
		v = int64(tv)
	case uint:
		v = int64(tv)
	case uint8:
		v = int64(tv)
	case uint16:
		v = int64(tv)
	case uint32:
		v = int64(tv)
	case uint64:
		v = int64(tv)
	case float32:
		v = ojg.WidenFloat32(tv)
	case gen.Bool:
		v = bool(tv)
	case gen.String:
		v = string(tv)
	case gen.Int:
		v = int64(tv)
	case gen.Float:
		v = float64(tv)
	case json.Number:
		v = normalizeNumber(string(tv))
	case gen.Big:
		v = normalizeNumber(string(tv))
	default:
		switch rv := reflect.ValueOf(v); rv.Kind() {
		// recursively handle pointers
		case reflect.Pointer:
			if !rv.IsNil() {
				v = rv.Elem().Interface()
				goto Start
			}

		// handle named types that implement common types
		case reflect.Bool:
			v = rv.Bool()
		case reflect.Int:
			v = rv.Int()
		case reflect.Int8:
			v = rv.Int()
		case reflect.Int16:
			v = rv.Int()
		case reflect.Int32:
			v = rv.Int()
		case reflect.Int64:
			v = rv.Int()
		case reflect.Uint:
			v = int64(rv.Uint())
		case reflect.Uint8:
			v = int64(rv.Uint())
		case reflect.Uint16:
			v = int64(rv.Uint())
		case reflect.Uint32:
			v = int64(rv.Uint())
		case reflect.Uint64:
			v = int64(rv.Uint())
		case reflect.Float32:
			v = ojg.WidenFloat32(float32(rv.Float()))
		case reflect.Float64:
			v = rv.Float()
		case reflect.String:
			v = rv.String()
		}
	}
	return v
}

// normalizeNumber converts the text of a json.Number or gen.Big to an int64,
// or to a float64 when it does not fit, so that filters compare it as a
// number. Text that neither can hold is left as a string.
func normalizeNumber(s string) any {
	if i, err := strconv.ParseInt(s, 10, 64); err == nil {
		return i
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return f
	}
	return s
}

func expandStack(stack []any, mi int) []any {
	nstack := make([]any, len(stack))
	for i, v := range stack {
		if mv, ok := v.(multivalue); ok {
			nstack[i] = mv[mi%len(mv)]
			mi /= len(mv)
		} else {
			nstack[i] = v
		}
	}
	return nstack
}

// scriptEqual compares two filter operands. Numbers compare by value across
// int64 and float64, and arrays and objects compare element by element as
// RFC 9535 section 2.3.5.2.2 requires. Values of other types that Go cannot
// compare with == (slices or maps of other types) fall back to
// reflect.DeepEqual instead of panicking.
func scriptEqual(left, right any) bool {
	left = normalize(left)
	right = normalize(right)
	switch tl := left.(type) {
	case int64:
		switch tr := right.(type) {
		case int64:
			return tl == tr
		case float64:
			return float64(tl) == tr
		}
		return false
	case float64:
		switch tr := right.(type) {
		case float64:
			return tl == tr
		case int64:
			return tl == float64(tr)
		}
		return false
	case []any:
		tr, ok := right.([]any)
		if !ok || len(tl) != len(tr) {
			return false
		}
		for i, v := range tl {
			if !scriptEqual(v, tr[i]) {
				return false
			}
		}
		return true
	case map[string]any:
		tr, ok := right.(map[string]any)
		if !ok || len(tl) != len(tr) {
			return false
		}
		for k, v := range tl {
			if rv, has := tr[k]; !has || !scriptEqual(v, rv) {
				return false
			}
		}
		return true
	}
	if left != nil && !reflect.TypeOf(left).Comparable() ||
		right != nil && !reflect.TypeOf(right).Comparable() {
		return reflect.DeepEqual(left, right)
	}
	return left == right
}

// dotNotCR returns pattern with every dot outside a bracket class changed to
// [^\n\r]. RFC 9485 sections 5.3 and 5.4 map an I-Regexp dot that way for Go,
// where a dot leaves out only a line feed. Only a value with a carriage return
// can tell the two apart, so any other value keeps the pattern as written, as
// does a pattern holding a form that the scan below does not follow.
func dotNotCR(pattern, value string) string {
	if strings.IndexByte(value, '\r') < 0 {
		return pattern
	}
	for _, form := range []string{"(?", `\Q`, "[:", "[]", "[^]"} {
		if strings.Contains(pattern, form) {
			return pattern
		}
	}
	buf := make([]byte, 0, len(pattern)+16)
	class := false
	for i := 0; i < len(pattern); i++ {
		switch c := pattern[i]; {
		case c == '.' && !class:
			buf = append(buf, `[^\n\r]`...)
			continue
		case c == '\\' && i+1 < len(pattern):
			buf = append(buf, c)
			i++
		case c == '[' || c == ']':
			class = c == '['
		}
		buf = append(buf, pattern[i])
	}
	return string(buf)
}

// literalAnchors returns pattern with every ^ and $ outside a bracket class
// escaped when PedanticRegex is set. I-Regexp (RFC 9485) has no anchors, so
// there a ^ or $ stands for itself, while Go would read it as the start or end
// of the text. A pattern holding a form that the scan below does not follow is
// returned as written, as in dotNotCR.
func literalAnchors(pattern string) string {
	if !PedanticRegex || !strings.ContainsAny(pattern, "^$") {
		return pattern
	}
	for _, form := range []string{"(?", `\Q`, "[:", "[]", "[^]"} {
		if strings.Contains(pattern, form) {
			return pattern
		}
	}
	buf := make([]byte, 0, len(pattern)+8)
	class := false
	for i := 0; i < len(pattern); i++ {
		switch c := pattern[i]; {
		case (c == '^' || c == '$') && !class:
			buf = append(buf, '\\')
		case c == '\\' && i+1 < len(pattern):
			buf = append(buf, c)
			i++
		case c == '[' || c == ']':
			class = c == '['
		}
		buf = append(buf, pattern[i])
	}
	return string(buf)
}

// Keep only the last pattern for this evaluation. Patterns can come from
// the data, so retaining every distinct pattern could grow with the input.
type scriptRegexp struct {
	pattern string
	full    bool
	re      *regexp.Regexp
}

func (last *scriptRegexp) compile(pattern string, full bool) *regexp.Regexp {
	if last.re != nil && last.pattern == pattern && last.full == full {
		return last.re
	}
	src := pattern
	if full {
		// A pattern such as "a)(b" is only valid once wrapped in the group.
		if _, err := syntax.Parse(pattern, syntax.Perl); err != nil {
			return nil
		}
		src = "^(?:" + pattern + ")$"
	}
	re, err := regexp.Compile(src)
	if err != nil {
		return nil
	}
	*last = scriptRegexp{pattern: pattern, full: full, re: re}
	return re
}

func evalStack(sstack []any, last *scriptRegexp) []any {
	for i := len(sstack) - 1; 0 <= i; i-- {
		o, _ := sstack[i].(*op)
		if o == nil {
			// a value, not an op
			continue
		}
		var (
			left   any
			right  any
			gleft  bool
			gright bool
		)
		if 1 < len(sstack)-i {
			left = sstack[i+1]
			if g, ok := left.(*got); ok {
				left = g.value
				gleft = true
			}
		}
		if 2 < len(sstack)-i {
			right = sstack[i+2]
			if g, ok := right.(*got); ok {
				right = g.value
				gright = true
			}
		}
		switch o.code {
		case group.code:
			sstack[i] = left
			if gleft {
				// Keep the got so (@.x) stays an existence check, as @.x is.
				sstack[i] = &got{value: left}
			}
		case eq.code:
			sstack[i] = scriptEqual(left, right)
		case neq.code:
			sstack[i] = !scriptEqual(left, right)
		case lt.code:
			sstack[i] = false
			switch tl := left.(type) {
			case int64:
				switch tr := right.(type) {
				case int64:
					sstack[i] = tl < tr
				case float64:
					sstack[i] = float64(tl) < tr
				}
			case float64:
				switch tr := right.(type) {
				case int64:
					sstack[i] = tl < float64(tr)
				case float64:
					sstack[i] = tl < tr
				}
			case string:
				tr, ok := right.(string)
				sstack[i] = ok && tl < tr
			}
		case gt.code:
			sstack[i] = false
			switch tl := left.(type) {
			case int64:
				switch tr := right.(type) {
				case int64:
					sstack[i] = tl > tr
				case float64:
					sstack[i] = float64(tl) > tr
				}
			case float64:
				switch tr := right.(type) {
				case int64:
					sstack[i] = tl > float64(tr)
				case float64:
					sstack[i] = tl > tr
				}
			case string:
				tr, ok := right.(string)
				sstack[i] = ok && tl > tr
			}
		case lte.code:
			// Equal operands of any type satisfy <=; numbers and strings can also be less.
			sstack[i] = scriptEqual(left, right)
			switch tl := left.(type) {
			case int64:
				switch tr := right.(type) {
				case int64:
					sstack[i] = tl <= tr
				case float64:
					sstack[i] = float64(tl) <= tr
				}
			case float64:
				switch tr := right.(type) {
				case int64:
					sstack[i] = tl <= float64(tr)
				case float64:
					sstack[i] = tl <= tr
				}
			case string:
				tr, ok := right.(string)
				sstack[i] = ok && tl <= tr
			}
		case gte.code:
			// Equal operands of any type satisfy >=; numbers and strings can also be greater.
			sstack[i] = scriptEqual(left, right)
			switch tl := left.(type) {
			case int64:
				switch tr := right.(type) {
				case int64:
					sstack[i] = tl >= tr
				case float64:
					sstack[i] = float64(tl) >= tr
				}
			case float64:
				switch tr := right.(type) {
				case int64:
					sstack[i] = tl >= float64(tr)
				case float64:
					sstack[i] = tl >= tr
				}
			case string:
				tr, ok := right.(string)
				sstack[i] = ok && tl >= tr
			}
		case or.code:
			// If one is a boolean true then true.
			lb := gleft
			if !lb {
				lb, _ = left.(bool)
			}
			rb := gright
			if !rb {
				rb, _ = right.(bool)
			}
			sstack[i] = lb || rb
		case and.code:
			// If both are a boolean true then true else false.
			lb := gleft
			if !lb {
				lb, _ = left.(bool)
			}
			rb := gright
			if !rb {
				rb, _ = right.(bool)
			}
			sstack[i] = lb && rb
		case not.code:
			lb := gleft
			if !lb {
				lb, _ = left.(bool)
			}
			sstack[i] = !lb
		case add.code:
			sstack[i] = Nothing
			switch tl := left.(type) {
			case int64:
				switch tr := right.(type) {
				case int64:
					sstack[i] = tl + tr
				case float64:
					sstack[i] = float64(tl) + tr
				}
			case float64:
				switch tr := right.(type) {
				case int64:
					sstack[i] = tl + float64(tr)
				case float64:
					sstack[i] = tl + tr
				}
			case string:
				if tr, ok := right.(string); ok {
					sstack[i] = tl + tr
				}
			}
		case sub.code:
			sstack[i] = Nothing
			switch tl := left.(type) {
			case int64:
				switch tr := right.(type) {
				case int64:
					sstack[i] = tl - tr
				case float64:
					sstack[i] = float64(tl) - tr
				}
			case float64:
				switch tr := right.(type) {
				case int64:
					sstack[i] = tl - float64(tr)
				case float64:
					sstack[i] = tl - tr
				}
			}
		case mult.code:
			sstack[i] = Nothing
			switch tl := left.(type) {
			case int64:
				switch tr := right.(type) {
				case int64:
					sstack[i] = tl * tr
				case float64:
					sstack[i] = float64(tl) * tr
				}
			case float64:
				switch tr := right.(type) {
				case int64:
					sstack[i] = tl * float64(tr)
				case float64:
					sstack[i] = tl * tr
				}
			}
		case divide.code:
			sstack[i] = Nothing
			switch tl := left.(type) {
			case int64:
				switch tr := right.(type) {
				case int64:
					if tr != 0 {
						sstack[i] = tl / tr
					}
				case float64:
					if tr != 0.0 {
						sstack[i] = float64(tl) / tr
					}
				}
			case float64:
				switch tr := right.(type) {
				case int64:
					if tr != 0 {
						sstack[i] = tl / float64(tr)
					}
				case float64:
					if tr != 0.0 {
						sstack[i] = tl / tr
					}
				}
			}
		case in.code:
			sstack[i] = false
			switch list := right.(type) {
			case []any:
				for _, ev := range list {
					if scriptEqual(left, ev) {
						sstack[i] = true
						break
					}
				}
			case gen.Array:
				for _, ev := range list {
					if scriptEqual(left, ev) {
						sstack[i] = true
						break
					}
				}
			default:
				switch rv := reflect.ValueOf(right); rv.Kind() {
				case reflect.Slice, reflect.Array:
					for j := 0; j < rv.Len(); j++ {
						if scriptEqual(left, rv.Index(j).Interface()) {
							sstack[i] = true
							break
						}
					}
				}
			}
		case empty.code:
			sstack[i] = false
			if boo, ok := right.(bool); ok {
				switch tl := left.(type) {
				case string:
					sstack[i] = boo == (len(tl) == 0)
				case []any:
					sstack[i] = boo == (len(tl) == 0)
				case gen.Array:
					sstack[i] = boo == (len(tl) == 0)
				case map[string]any:
					sstack[i] = boo == (len(tl) == 0)
				case gen.Object:
					sstack[i] = boo == (len(tl) == 0)
				default:
					switch rv := reflect.ValueOf(left); rv.Kind() {
					case reflect.Slice, reflect.Array, reflect.Map:
						sstack[i] = boo == (rv.Len() == 0)
					}
				}
			}
		case has.code, exists.code:
			sstack[i] = false
			if boo, ok := right.(bool); ok {
				sstack[i] = boo == (left != Nothing)
			}
		case rx.code:
			sstack[i] = false
			ls, ok := left.(string)
			if !ok {
				break
			}
			switch tr := right.(type) {
			case string:
				if rx := last.compile(tr, false); rx != nil {
					sstack[i] = rx.MatchString(ls)
				}
			case *regexp.Regexp:
				sstack[i] = tr.MatchString(ls)
			}
		case length.code:
			sstack[i] = Nothing
			switch tl := left.(type) {
			case string:
				sstack[i] = int64(utf8.RuneCountInString(tl))
			case []any:
				sstack[i] = int64(len(tl))
			case gen.Array:
				sstack[i] = int64(len(tl))
			case map[string]any:
				sstack[i] = int64(len(tl))
			case gen.Object:
				sstack[i] = int64(len(tl))
			default:
				switch rv := reflect.ValueOf(left); rv.Kind() {
				case reflect.Slice, reflect.Array, reflect.Map:
					sstack[i] = int64(rv.Len())
				}
			}
		case count.code:
			sstack[i] = Nothing
			if nl, ok := left.([]any); ok {
				sstack[i] = int64(len(nl))
			}
		case value.code:
			// The value of a node list with exactly one node, otherwise
			// Nothing (RFC 9535 section 2.4.8).
			sstack[i] = Nothing
			if nl, ok := left.([]any); ok && len(nl) == 1 {
				sstack[i] = &got{value: normalize(nl[0])}
			}
		case match.code, search.code:
			sstack[i] = Nothing
			if ls, ok := left.(string); ok {
				if rs, ok := right.(string); ok {
					rs = dotNotCR(literalAnchors(rs), ls)
					if rx := last.compile(rs, o.code == match.code); rx != nil {
						sstack[i] = rx.MatchString(ls)
					}
				}
			}
		default:
			if o.uniFun != nil {
				sstack[i] = o.uniFun(left)
			} else if o.duoFun != nil {
				sstack[i] = o.duoFun(left, right)
			}
		}
		if i+int(o.cnt)+1 <= len(sstack) {
			copy(sstack[i+1:], sstack[i+int(o.cnt)+1:])
		}
	}
	return sstack
}

// Inspect the script.
func (s *Script) Inspect() *Form {
	f, _ := nextForm(s.template)

	return f.(*Form)
}

func nextForm(st []any) (any, []any) {
	var v any
	if 0 < len(st) {
		v = st[0]
		st = st[1:]
		if ov, ok := v.(*op); ok {
			f := Form{Op: ov.name}
			f.Left, st = nextForm(st)
			if 1 < ov.cnt {
				f.Right, st = nextForm(st)
			}
			v = &f
		}
	}
	return v, st
}

func (s *Script) appendOp(o *op, left, right any) (pb *precBuf) {
	pb = &precBuf{prec: o.prec, negated: o.code == not.code}
	switch o.code {
	case not.code:
		pb.buf = append(pb.buf, o.name...)
		pb.buf = s.appendValue(pb.buf, left, o.prec)
	case group.code:
		pb.buf = s.appendValue(pb.buf, left, o.prec)
	case length.code, count.code, value.code:
		pb.buf = append(pb.buf, o.name...)
		pb.buf = append(pb.buf, '(')
		pb.buf = s.appendValue(pb.buf, left, o.prec)
		pb.buf = append(pb.buf, ')')
	case match.code, search.code:
		pb.buf = append(pb.buf, o.name...)
		pb.buf = append(pb.buf, '(')
		pb.buf = s.appendValue(pb.buf, left, o.prec)
		pb.buf = append(pb.buf, ',', ' ')
		pb.buf = s.appendValue(pb.buf, right, o.prec)
		pb.buf = append(pb.buf, ')')
	case userOpCode:
		pb.buf = append(pb.buf, o.name...)
		pb.buf = append(pb.buf, '(')
		pb.buf = s.appendValue(pb.buf, left, o.prec)
		if 1 < o.cnt {
			pb.buf = append(pb.buf, ',', ' ')
			pb.buf = s.appendValue(pb.buf, right, o.prec)
		}
		pb.buf = append(pb.buf, ')')
	default:
		pb.buf = s.appendOperand(pb.buf, o, left)
		pb.buf = append(pb.buf, ' ')
		pb.buf = append(pb.buf, o.name...)
		pb.buf = append(pb.buf, ' ')
		pb.buf = s.appendOperand(pb.buf, o, right)
	}
	return
}

// appendOperand appends an operand of a binary operator. A not applies to all
// that follows it up to the next && or || so it has to be in parentheses when it
// is an operand of any other operator.
func (s *Script) appendOperand(buf []byte, o *op, v any) []byte {
	if pb, _ := v.(*precBuf); pb != nil && pb.negated && o.code != and.code && o.code != or.code {
		buf = append(buf, '(')
		buf = append(buf, pb.buf...)
		return append(buf, ')')
	}
	return s.appendValue(buf, v, o.prec)
}

func (s *Script) appendValue(buf []byte, v any, prec byte) []byte {
	switch tv := v.(type) {
	case nil:
		buf = append(buf, "null"...)
	case nothing:
		buf = append(buf, "Nothing"...)
	case string:
		buf = AppendString(buf, tv, '\'')
	case int64:
		buf = append(buf, strconv.FormatInt(tv, 10)...)
	case float64:
		buf = append(buf, strconv.FormatFloat(tv, 'g', -1, 64)...)
	case bool:
		if tv {
			buf = append(buf, "true"...)
		} else {
			buf = append(buf, "false"...)
		}
	case []any:
		buf = append(buf, '[')
		for i, v := range tv {
			if 0 < i {
				buf = append(buf, ',')
			}
			buf = s.appendValue(buf, v, prec)
		}
		buf = append(buf, ']')
	case Expr:
		buf = tv.Append(buf)
	case *regexp.Regexp:
		buf = AppendString(buf, tv.String(), '/')
	case *precBuf:
		if prec < tv.prec {
			buf = append(buf, '(')
			buf = append(buf, tv.buf...)
			buf = append(buf, ')')
		} else {
			buf = append(buf, tv.buf...)
		}
	}
	return buf
}

var builtInNames = map[string]bool{
	"==":     true,
	"!=":     true,
	"<":      true,
	">":      true,
	"<=":     true,
	">=":     true,
	"||":     true,
	"&&":     true,
	"!":      true,
	"+":      true,
	"-":      true,
	"*":      true,
	"/":      true,
	"get":    true,
	"in":     true,
	"empty":  true,
	"~=":     true,
	"=~":     true,
	"has":    true,
	"exists": true,
	"length": true,
	"count":  true,
	"value":  true,
	"match":  true,
	"search": true,
	"true":   true,
	"false":  true,
	"null":   true,
}

// RegisterUnaryFunction registers a unary function for scripts. The 'get'
// argument if true indicates a get operation to provide the argument to the
// provided function otherwise the first match is used. Names must be alpha
// characters only.
func RegisterUnaryFunction(name string, get bool, f func(arg any) any) {
	name = strings.ToLower(name)
	if builtInNames[name] {
		panic(fmt.Errorf("operation %s can not be replaced", name))
	}
	opMap[name] = &op{
		name:    name,
		uniFun:  f,
		code:    userOpCode,
		cnt:     1,
		getLeft: get,
	}
}

// RegisterBinaryFunction registers a function that takes two argument for
// scripts. The 'getLeft' and 'getRight' arguments if true indicates a get
// operation to provide the argument to the provided function otherwise the
// first match is used. Names must be alpha characters only.
func RegisterBinaryFunction(name string, getLeft, getRight bool, f func(left, right any) any) {
	name = strings.ToLower(name)
	if builtInNames[name] {
		panic(fmt.Errorf("operation %s can not be replaced", name))
	}
	opMap[name] = &op{
		name:     name,
		duoFun:   f,
		code:     userOpCode,
		cnt:      2,
		getLeft:  getLeft,
		getRight: getRight,
	}
}
