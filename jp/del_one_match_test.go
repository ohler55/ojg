package jp_test

import (
	"fmt"
	"testing"

	"github.com/ohler55/ojg/gen"
	"github.com/ohler55/ojg/jp"
)

func TestDelOneExistingMatch(t *testing.T) {
	t.Run("union", func(t *testing.T) {
		data := map[string]any{"present": 1}
		if err := jp.MustParseString("$['absent','present']").DelOne(data); err != nil {
			t.Fatal(err)
		}
		if len(data) != 0 {
			t.Fatalf("first existing match remains: %v", data)
		}
	})
	t.Run("heterogeneousChild", func(t *testing.T) {
		first := map[string]any{"secret": 1}
		later := map[string]any{"secret": 2}
		data := []any{map[string]any{"keep": 0}, first, later}
		if err := jp.MustParseString("$[*].secret").DelOne(data); err != nil {
			t.Fatal(err)
		}
		if len(first) != 0 || later["secret"] != 2 {
			t.Fatalf("first=%v later=%v", first, later)
		}
	})
}

// matchKeyed records mutations so an absent key cannot silently consume One.
type matchKeyed struct {
	values  map[string]any
	removed []string
}

func (k *matchKeyed) ValueForKey(key string) (any, bool)   { v, ok := k.values[key]; return v, ok }
func (k *matchKeyed) SetValueForKey(key string, value any) { k.values[key] = value }
func (k *matchKeyed) RemoveValueForKey(key string) {
	k.removed = append(k.removed, key)
	delete(k.values, key)
}
func (k *matchKeyed) Keys() []string {
	keys := make([]string, 0, len(k.values))
	for key := range k.values {
		keys = append(keys, key)
	}
	return keys
}

func matchObject(kind string, values map[string]any) any {
	switch kind {
	case "gen":
		if values == nil {
			return gen.Object(nil)
		}
		obj := gen.Object{}
		for key, value := range values {
			if value == nil {
				obj[key] = nil
			} else {
				obj[key] = gen.Int(value.(int))
			}
		}
		return obj
	case "keyed":
		return &matchKeyed{values: values}
	default:
		return values
	}
}

func hasMatchKey(data any, key string) bool {
	switch obj := data.(type) {
	case map[string]any:
		_, ok := obj[key]
		return ok
	case gen.Object:
		_, ok := obj[key]
		return ok
	case *matchKeyed:
		_, ok := obj.ValueForKey(key)
		return ok
	}
	return false
}

func TestDelOneUnionMatches(t *testing.T) {
	cases := []struct {
		name, path, deleted string
		null                bool
	}{
		{name: "absentFirst", path: "$['missing','present']", deleted: "present"},
		{name: "multipleMissing", path: "$['missing','absent','present','later']", deleted: "present"},
		{name: "allMissing", path: "$['missing','absent']"},
		{name: "presentFirst", path: "$['present','later']", deleted: "present"},
		{name: "presentNil", path: "$['missing','present','later']", deleted: "present", null: true},
		{name: "duplicate", path: "$['missing','present','present','later']", deleted: "present"},
	}
	for _, kind := range []string{"native", "gen", "keyed"} {
		for _, must := range []bool{false, true} {
			for _, tc := range cases {
				t.Run(fmt.Sprintf("%s/%t/%s", kind, must, tc.name), func(t *testing.T) {
					values := map[string]any{"present": 1, "later": 2}
					if tc.null {
						values["present"] = nil
					}
					data := matchObject(kind, values)
					expr := jp.MustParseString(tc.path)
					if must {
						expr.MustDelOne(data)
					} else if err := expr.DelOne(data); err != nil {
						t.Fatal(err)
					}
					if hasMatchKey(data, "present") != (tc.deleted != "present") || !hasMatchKey(data, "later") {
						t.Fatalf("unexpected keys in %v", data)
					}
					if kind == "native" {
						if _, ok := values["present"]; ok != (tc.deleted != "present") {
							t.Fatal("alias did not see deletion")
						}
					}
					if k, ok := data.(*matchKeyed); ok {
						want := 0
						if tc.deleted != "" {
							want = 1
						}
						if len(k.removed) != want {
							t.Fatalf("removals=%v", k.removed)
						}
					}
				})
			}
		}
	}
}

func TestDelOneChildMatches(t *testing.T) {
	for _, kind := range []string{"native", "gen", "keyed"} {
		for _, must := range []bool{false, true} {
			for _, null := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%t/nil=%t", kind, must, null), func(t *testing.T) {
					var value any = 1
					if null {
						value = nil
					}
					missing := matchObject(kind, nil)
					empty := matchObject(kind, map[string]any{})
					first := matchObject(kind, map[string]any{"secret": value})
					later := matchObject(kind, map[string]any{"secret": 2})
					parents := []any{missing, empty, first, later}
					expr := jp.MustParseString("$[*].secret")
					if must {
						expr.MustDelOne(parents)
					} else if err := expr.DelOne(parents); err != nil {
						t.Fatal(err)
					}
					if hasMatchKey(first, "secret") || !hasMatchKey(later, "secret") {
						t.Fatal("did not delete exactly first match")
					}
					if kind == "keyed" {
						for i, obj := range parents {
							want := 0
							if i == 2 {
								want = 1
							}
							if len(obj.(*matchKeyed).removed) != want {
								t.Fatalf("parent %d callbacks=%v", i, obj.(*matchKeyed).removed)
							}
						}
					}
				})
			}
		}
	}
}

func TestDelMatchCompatibility(t *testing.T) {
	for _, kind := range []string{"native", "gen", "keyed"} {
		t.Run(kind, func(t *testing.T) {
			for _, must := range []bool{false, true} {
				obj := matchObject(kind, map[string]any{"present": nil, "later": 2})
				expr := jp.MustParseString("$['missing','present','later']")
				if must {
					expr.MustDel(obj)
				} else if err := expr.Del(obj); err != nil {
					t.Fatal(err)
				}
				if hasMatchKey(obj, "present") || hasMatchKey(obj, "later") {
					t.Fatal("bulk delete missed keys")
				}
				for _, one := range []bool{false, true} {
					obj = matchObject(kind, map[string]any{"later": 2})
					if must {
						if one {
							expr.MustSetOne(obj, gen.Int(3))
						} else {
							expr.MustSet(obj, gen.Int(3))
						}
					} else {
						var err error
						if one {
							err = expr.SetOne(obj, gen.Int(3))
						} else {
							err = expr.Set(obj, gen.Int(3))
						}
						if err != nil {
							t.Fatal(err)
						}
					}
					if !hasMatchKey(obj, "missing") || hasMatchKey(obj, "present") == one {
						t.Fatal("set creation changed")
					}
				}
			}
			parents := []any{matchObject(kind, nil), matchObject(kind, map[string]any{})}
			if err := jp.MustParseString("$[*].secret").DelOne(parents); err != nil {
				t.Fatal(err)
			}
			for _, obj := range parents {
				if hasMatchKey(obj, "secret") {
					t.Fatal("created absent key")
				}
			}
		})
	}
}

func TestDelMatchArrayControls(t *testing.T) {
	for _, path := range []string{"$[-1]", "$[2]"} {
		data := []any{1, 2, 3}
		alias := data
		if err := jp.MustParseString(path).DelOne(data); err != nil {
			t.Fatal(err)
		}
		if len(data) != 3 || alias[2] != nil || alias[0] != 1 || alias[1] != 2 {
			t.Fatalf("Del compacted or changed alias: %v", data)
		}
	}
	data := []any{1, 2, 3}
	result, err := jp.MustParseString("$[1]").RemoveOne(data)
	if err != nil {
		t.Fatal(err)
	}
	if got := result.([]any); len(got) != 2 || got[0] != 1 || got[1] != 3 {
		t.Fatalf("Remove did not compact: %v", result)
	}
	for _, kind := range []string{"native", "gen", "keyed"} {
		for _, path := range []string{"$['missing','absent']", "$.missing"} {
			obj := matchObject(kind, nil)
			if err := jp.MustParseString(path).DelOne(obj); err != nil {
				t.Fatal(err)
			}
			jp.MustParseString(path).MustDelOne(obj)
			if k, ok := obj.(*matchKeyed); ok && len(k.removed) != 0 {
				t.Fatal("missing-only One called removal")
			}
		}
	}
}
