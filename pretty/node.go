// Copyright (c) 2021, Peter Ohler, All rights reserved.

package pretty

import (
	"sort"
)

const (
	strNode   = 's'
	numNode   = 'n'
	arrayNode = 'a'
	mapNode   = 'm'
)

type node struct {
	key     []byte
	members []*node
	buf     []byte
	size    int
	depth   int
	kind    byte
	skip    bool
}

type table struct {
	key     any // string or int
	size    int
	kind    byte // arrayNode or mapNode once columns are added
	columns []*table
}

func (n *node) subKind() (kind byte) {
	for _, m := range n.members {
		if kind != m.kind {
			if kind != 0 {
				return 0
			}
			kind = m.kind
		}
	}
	return
}

// genTables returns nil if the members can not be aligned.
func (n *node) genTables(lazy bool) *table {
	switch n.subKind() {
	case arrayNode, mapNode:
		t := table{}
		for _, m := range n.members {
			if !m.updateTable(&t, lazy) {
				return nil
			}
		}
		return &t
	default:
		return nil
	}
}

// updateTable adds the node to the table. It returns false if a column has an
// array in one row and a map in another since those do not share columns.
func (n *node) updateTable(t *table, lazy bool) bool {
	switch n.kind {
	case arrayNode, mapNode:
		if t.kind != 0 && t.kind != n.kind {
			return false
		}
		t.kind = n.kind
		if n.kind == arrayNode {
			return n.updateArrayTable(t, lazy)
		}
		return n.updateMapTable(t, lazy)
	default:
		if t.size < n.size {
			t.size = n.size
		}
	}
	return true
}

func (n *node) updateArrayTable(t *table, lazy bool) bool {
	for i, m := range n.members {
		var col *table
		for _, s := range t.columns {
			if s.key == i {
				col = s
			}
		}
		if col == nil {
			col = &table{key: i}
			t.columns = append(t.columns, col)
		}
		if !m.updateTable(col, lazy) {
			return false
		}
	}
	sort.Slice(t.columns, func(i, j int) bool {
		ki, _ := t.columns[i].key.(int)
		kj, _ := t.columns[j].key.(int)
		return ki < kj
	})
	t.size = 0
	for _, col := range t.columns {
		t.size += col.size
	}
	if lazy {
		t.size += len(t.columns) + 1
	} else {
		t.size += len(t.columns) * 2
	}
	return true
}

func (n *node) updateMapTable(t *table, lazy bool) bool {
	for _, m := range n.members {
		k := string(m.key)
		var col *table
		for _, s := range t.columns {
			if s.key == k {
				col = s
			}
		}
		if col == nil {
			col = &table{key: k}
			t.columns = append(t.columns, col)
		}
		if !m.updateTable(col, lazy) {
			return false
		}
	}
	sort.Slice(t.columns, func(i, j int) bool {
		ki, _ := t.columns[i].key.(string)
		kj, _ := t.columns[j].key.(string)
		return ki < kj
	})
	t.size = 0
	for _, col := range t.columns {
		k, _ := col.key.(string)
		t.size += col.size + len(k)
	}
	if lazy {
		t.size += len(t.columns)*2 + 1
	} else {
		t.size += len(t.columns) * 4
	}
	return true
}
