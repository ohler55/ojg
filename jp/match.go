// Copyright (c) 2024, Peter Ohler, All rights reserved.

package jp

// PathMatch returns true if the provided path would match the target
// expression. The path argument is expected to be a normalized path with only
// elements of Root ($), At (@), Child (string), or Nth (int). A Filter
// fragment in the target expression will match any value in path since it
// requires data from a JSON document to be evaluated. Slice fragments always
// return true as long as the path element is an Nth.
func PathMatch(target, path Expr) bool {
	return pathMatch(target, path, false)
}

// pathMatch is PathMatch with the option to be exact about a Slice, which
// then only matches an Nth that is within the slice. An exact Slice must be
// forward() since the size of the array is not known.
func pathMatch(target, path Expr, exact bool) bool {
	if 0 < len(target) {
		switch target[0].(type) {
		case Root, At:
			target = target[1:]
		}
	}
	if 0 < len(path) {
		switch path[0].(type) {
		case Root, At:
			path = path[1:]
		}
	}
	for i, f := range target {
		if len(path) == 0 {
			return false
		}
		switch path[0].(type) {
		case Child, Nth:
		default:
			return false
		}
		switch tf := f.(type) {
		case Child, Nth:
			if tf != path[0] {
				return false
			}
			path = path[1:]
		case Bracket:
			// ignore and don't advance path
		case Wildcard:
			path = path[1:]
		case Union:
			var ok bool
			for _, u := range tf {
			check:
				switch tu := u.(type) {
				case string:
					if Child(tu) == path[0] {
						ok = true
						break check
					}
				case int64:
					if Nth(tu) == path[0] {
						ok = true
						break check
					}
				}
			}
			if !ok {
				return false
			}
			path = path[1:]
		case Slice:
			n, ok := path[0].(Nth)
			if !ok || (exact && !tf.includes(int(n))) {
				return false
			}
			path = path[1:]
		case MixedUnion:
			var ok bool
			for _, m := range tf {
				switch tm := m.(type) {
				case Child, Nth:
					ok = tm == path[0]
				case Slice:
					var n Nth
					n, ok = path[0].(Nth)
					ok = ok && (!exact || tm.includes(int(n)))
				case Wildcard, *Filter:
					ok = true
				}
				if ok {
					break
				}
			}
			if !ok {
				return false
			}
			path = path[1:]
		case *Filter:
			// Assume a match since there is no data for comparison.
			path = path[1:]
		case Descent:
			rest := target[i+1:]
			for 0 < len(path) {
				if pathMatch(rest, path, exact) {
					return true
				}
				path = path[1:]
			}
			return false
		default:
			return false
		}
	}
	return true
}

// needsData returns true if a path alone is not enough to tell whether the
// fragment matches. A Filter needs the element and anything counted from the
// end of an array needs the whole array.
func needsData(f Frag) bool {
	switch tf := f.(type) {
	case *Filter:
		return true
	case Nth:
		return tf < 0
	case Slice:
		return !tf.forward()
	case Union:
		for _, u := range tf {
			if n, ok := u.(int64); ok && n < 0 {
				return true
			}
		}
	case MixedUnion:
		for _, m := range tf {
			if needsData(m) {
				return true
			}
		}
	}
	return false
}

// below returns what is left of the target for the element at the path. It is
// empty if the target matches that element. A Descent can match any number of
// path elements so there can be more than one.
func below(target, path Expr) (rests []Expr) {
	if 0 < len(path) {
		switch path[0].(type) {
		case Root, At:
			path = path[1:]
		}
	}
	for i, f := range target {
		switch f.(type) {
		case Root, At, Bracket:
			continue
		}
		if len(path) == 0 {
			return []Expr{target[i:]}
		}
		if _, ok := f.(Descent); ok {
			rests = append(rests, target[i:])
			for ; 0 < len(path); path = path[1:] {
				rests = append(rests, below(target[i+1:], path)...)
			}
			return
		}
		if !pathMatch(target[i:i+1], path, true) {
			return nil
		}
		path = path[1:]
	}
	if len(path) == 0 {
		rests = []Expr{{}}
	}
	return
}
