// Copyright (c) 2024, Peter Ohler, All rights reserved.

package jp

import (
	"encoding/json"
	"sort"
)

// TargetRest is used by the MatchHandler to associate a Target and Rest of a
// match search.
type TargetRest struct {
	Target Expr
	// Rest is set when a Filter or an index or slice that is counted from the
	// end of an array is included in the initializing target. Since those can
	// only be evaluated when there is data for the evaluation the target is
	// split with the portion before the fragment and the rest starting with
	// the fragment.
	Rest Expr
}

// PathHandler is a TokenHandler compatible with both the oj.TokenHandler and
// the sen.TokenHandler. Fields are public to allow derived types to access
// those fields.
type MatchHandler struct {
	Targets []*TargetRest
	Path    Expr
	Stack   []any
	OnData  func(path Expr, data any)
}

// NewMatchHandler creates a new MatchHandler.
func NewMatchHandler(onData func(path Expr, data any), targets ...Expr) *MatchHandler {
	h := MatchHandler{
		Path:   R(),
		OnData: onData,
	}
	for _, target := range targets {
		tr := TargetRest{Target: target}
		for i, f := range target {
			if needsData(f) {
				if 0 < i {
					// The element a descent starts from is included in the
					// descent so it has to be collected too.
					if _, ok := target[i-1].(Descent); ok {
						i--
					}
				}
				tr.Rest = target[i:]
				tr.Target = target[:i]
				break
			}
		}
		h.Targets = append(h.Targets, &tr)
	}
	return &h
}

// Null is called when a JSON null is encountered.
func (h *MatchHandler) Null() {
	h.AddValue(nil)
}

// Bool is called when a JSON true or false is encountered.
func (h *MatchHandler) Bool(v bool) {
	h.AddValue(v)
}

// Int is called when a JSON integer is encountered.
func (h *MatchHandler) Int(v int64) {
	h.AddValue(v)
}

// Float is called when a JSON decimal is encountered that fits into a
// float64.
func (h *MatchHandler) Float(v float64) {
	h.AddValue(v)
}

// Number is called when a JSON number is encountered that does not fit
// into an int64 or float64.
func (h *MatchHandler) Number(num string) {
	h.AddValue(json.Number(num))
}

// String is called when a JSON string is encountered.
func (h *MatchHandler) String(v string) {
	h.AddValue(v)
}

// ObjectStart is called when a JSON object start '{' is encountered.
func (h *MatchHandler) ObjectStart() {
	h.objArrayStart(map[string]any{}, Child(""))
}

// ObjectEnd is called when a JSON object end '}' is encountered.
func (h *MatchHandler) ObjectEnd() {
	h.objArrayEnd()
}

// Key is called when a JSON object key is encountered.
func (h *MatchHandler) Key(k string) {
	h.Path[len(h.Path)-1] = Child(k)
}

// ArrayStart is called when a JSON array start '[' is encountered.
func (h *MatchHandler) ArrayStart() {
	h.objArrayStart([]any{}, Nth(0))
}

// ArrayEnd is called when a JSON array end ']' is encountered.
func (h *MatchHandler) ArrayEnd() {
	h.objArrayEnd()
}

// AddValue is called when a leaf value is encountered.
func (h *MatchHandler) AddValue(v any) {
	if 0 < len(h.Stack) {
		switch ts := h.Stack[len(h.Stack)-1].(type) {
		case map[string]any:
			ts[string(h.Path[len(h.Path)-1].(Child))] = v
		case []any:
			h.Stack[len(h.Stack)-1] = append(ts, v)
		}
	} else if h.pathMatch(true) {
		h.OnData(h.Path, v)
	}
	h.incNth()
}

func (h *MatchHandler) objArrayStart(v any, frag Frag) {
	if 0 < len(h.Stack) {
		switch ts := h.Stack[len(h.Stack)-1].(type) {
		case map[string]any:
			ts[string(h.Path[len(h.Path)-1].(Child))] = v
		case []any:
			h.Stack[len(h.Stack)-1] = append(ts, v)
		}
		h.Stack = append(h.Stack, v)
	} else if h.pathMatch(false) {
		h.Stack = append(h.Stack, v)
	}
	h.Path = append(h.Path, frag)
}

func (h *MatchHandler) objArrayEnd() {
	h.Path = h.Path[:len(h.Path)-1]
	if 0 < len(h.Stack) {
		if len(h.Stack) == 1 {
			h.checkRest(h.Stack[0])
		}
		v := h.Stack[len(h.Stack)-1]
		h.Stack = h.Stack[:len(h.Stack)-1]
		if 0 < len(h.Stack) {
			switch ts := h.Stack[len(h.Stack)-1].(type) {
			case map[string]any:
				ts[string(h.Path[len(h.Path)-1].(Child))] = v
			case []any:
				ts[h.Path[len(h.Path)-1].(Nth)] = v
			}
		}
	}
	h.incNth()
}

func (h *MatchHandler) incNth() {
	if last := len(h.Path) - 1; 0 <= last {
		if nth, ok := h.Path[last].(Nth); ok {
			h.Path[last] = nth + 1
		}
	}
}

// checkRest calls OnData for the collected value or for the elements in it that
// match a target. All the targets are checked since a value collected for one
// of them can include matches for the others.
func (h *MatchHandler) checkRest(v any) {
	var locs []Expr
	for _, tr := range h.Targets {
		if tr.Rest == nil && pathMatch(tr.Target, h.Path, true) {
			locs = append(locs, Expr{})
			continue
		}
		for _, x := range below(tr.Target, h.Path) {
			rest := make(Expr, 0, len(x)+len(tr.Rest))
			rest = append(rest, x...)
			rest = append(rest, tr.Rest...)
			locs = append(locs, rest.Locate(v, 0)...)
		}
	}
	if 1 < len(locs) {
		// Filters walk their candidates from the top of a stack, so Locate can
		// return them in reverse order. Callbacks follow document order.
		sort.Slice(locs, func(i, j int) bool { return locLess(locs[i], locs[j]) })
	}
	for i, loc := range locs {
		if 0 < i && !locLess(locs[i-1], loc) {
			// Already reported for another target.
			continue
		}
		if len(loc) == 0 {
			h.OnData(h.Path, v)
			continue
		}
		// Copy the path: h.Path is reused by the tokenizer and appending in
		// place would overwrite the path of an earlier callback.
		p := make(Expr, 0, len(h.Path)+len(loc))
		p = append(p, h.Path...)
		p = append(p, loc...)
		h.OnData(p, loc.First(v))
	}
}

// locLess returns true if the normalized path a comes before b.
func locLess(a, b Expr) bool {
	for i := 0; i < len(a) && i < len(b); i++ {
		switch ta := a[i].(type) {
		case Nth:
			if tb, ok := b[i].(Nth); ok && ta != tb {
				return ta < tb
			}
		case Child:
			if tb, ok := b[i].(Child); ok && ta != tb {
				return ta < tb
			}
		}
	}
	return len(a) < len(b)
}

func (h *MatchHandler) pathMatch(leaf bool) bool {
	for _, tr := range h.Targets {
		if pathMatch(tr.Target, h.Path, true) {
			if !leaf || tr.Rest == nil {
				return true
			}
		}
	}
	return false
}
