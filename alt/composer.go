// Copyright (c) 2020, Peter Ohler, All rights reserved.

package alt

import (
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
)

type composer struct {
	fun     RecomposeFunc
	any     RecomposeAnyFunc
	short   string
	full    string
	rtype   reflect.Type
	indexes map[string]reflect.StructField
}

// A creation key selects a composer by name. A typed destination selects it
// by reflect.Type since even the package and name can be the same for two
// types declared in different functions.
type composerTable map[any]*composer

// composerMap is a table of composers that can be used by more than one
// go routine. A Recomposer has a pointer to it so a copy of the Recomposer
// shares both the map and the lock.
type composerMap struct {
	// mu is held while composers are added.
	mu sync.Mutex
	// Both keys are published together. A stored table and its composers
	// are never changed, so reading does not need the lock.
	current atomic.Value
}

func (cm *composerMap) get(key any) *composer {
	if cm == nil {
		return nil
	}
	m, _ := cm.current.Load().(composerTable)

	return m[key]
}

// update calls fun with a copy of the table and then publishes the copy.
func (cm *composerMap) update(fun func(m composerTable)) {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	old, _ := cm.current.Load().(composerTable)
	m := make(composerTable, len(old)+3)
	for k, c := range old {
		m[k] = c
	}
	fun(m)
	cm.current.Store(m)
}

// replaceComposer replaces c with rep under the names c is still kept by.
func replaceComposer(m composerTable, c, rep *composer) {
	m[c.rtype] = rep
	if m[c.short] == c {
		m[c.short] = rep
	}
	if m[c.full] == c {
		m[c.full] = rep
	}
}

// Keyed by reflect.Type with the indexType() of that type as the value.
var indexMap sync.Map

// typeIndexes is the same as indexType() but only builds the indexes once.
func typeIndexes(rt reflect.Type) map[string]reflect.StructField {
	im, has := indexMap.Load(rt)
	if !has {
		im, _ = indexMap.LoadOrStore(rt, indexType(rt))
	}
	return im.(map[string]reflect.StructField)
}

func indexType(rt reflect.Type) (im map[string]reflect.StructField) {
	if rt.NumField() == 0 {
		return
	}
	cands := map[string][]reflect.StructField{}
	collectIndexes(rt, nil, cands)
	im = map[string]reflect.StructField{}
	for k, fa := range cands {
		if f, ok := dominantStructField(fa); ok {
			im[k] = f
		}
	}
	return
}

// collectIndexes adds every field of rt, including the fields of embedded
// structs, to cands under the key the field is matched with.
func collectIndexes(rt reflect.Type, index []int, cands map[string][]reflect.StructField) {
	for i := rt.NumField() - 1; 0 <= i; i-- {
		f := rt.Field(i)
		tag := f.Tag.Get("json")
		if tag == "-" {
			continue
		}
		flatten := !hasTagName(tag) || !f.IsExported()
		if skipField(&f, flatten) {
			continue
		}
		f.Index = append(append([]int{}, index...), i)
		if f.Anonymous && flatten && isEmbeddedStruct(f.Type) {
			ft := f.Type
			if ft.Kind() == reflect.Pointer {
				ft = ft.Elem()
			}
			collectIndexes(ft, f.Index, cands)
			continue
		}
		k := f.Name
		if tag, _ := f.Tag.Lookup("json"); 0 < len(tag) {
			parts := strings.Split(tag, ",")
			switch parts[0] {
			case "":
				k = strings.ToLower(f.Name)
			default:
				k = parts[0]
			}
		}
		cands[k] = append(cands[k], f)
	}
}

// dominantStructField picks the field used for a key that more than one
// field maps to, such as a field of the outer struct and a field of an
// embedded struct with the same name. The rules are the same as for
// encoding/json. The least nested field wins. If more than one field has
// that depth then the only one with a json tag name wins. Otherwise no field
// is used for the key.
func dominantStructField(fa []reflect.StructField) (dom reflect.StructField, ok bool) {
	depth := len(fa[0].Index)
	for _, f := range fa[1:] {
		if len(f.Index) < depth {
			depth = len(f.Index)
		}
	}
	var top []reflect.StructField
	for _, f := range fa {
		if len(f.Index) == depth {
			top = append(top, f)
		}
	}
	if len(top) == 1 {
		return top[0], true
	}
	for _, f := range top {
		if tag, _, _ := strings.Cut(f.Tag.Get("json"), ","); 0 < len(tag) {
			if ok {
				return dom, false
			}
			dom, ok = f, true
		}
	}
	return
}
