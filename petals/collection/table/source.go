// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package table

import (
	"slices"
	"strings"

	"bloomfx.dev/petals/collection"
	"github.com/charmbracelet/x/ansi"
)

// sep goes between a row's values in its text for the filter, so a query
// without one matches within a value.
const sep = "\t"

// measured is how many rows a column's natural width is measured from, by
// default (see [Model.Measure]).
const measured = 2000

// entry is a row of the table as shown: an index into the rows given, and
// its group, or for the heading of a group, -1, and the group's name and
// size.
type entry struct {
	row   int
	group string
	size  int
}

// groupPrefix starts the key of a group's heading, which no row's key can.
const groupPrefix = "\x00group\x00"

// groupKey is the key of the heading of group g.
func groupKey(g string) string { return groupPrefix + g }

// groupOf is the group whose heading has key k, and whether k is one.
func groupOf(k string) (string, bool) { return strings.CutPrefix(k, groupPrefix) }

// rowKeys is ks without the keys of groups' headings.
func rowKeys(ks []string) []string {
	return slices.DeleteFunc(ks, func(k string) bool { _, ok := groupOf(k); return ok })
}

// measure works out how wide each column's widest value is, or its footer,
// of the rows sampled, or 0 for one whose width is fixed.
func (m *Model[T]) measure() {
	m.natural = slices.Grow(m.natural[:0], len(m.cols))[:len(m.cols)]
	n := len(m.data)
	if m.sample > 0 {
		n = min(n, m.sample)
	}
	for c := range m.cols {
		col := &m.cols[c]
		w := 0
		if col.width == 0 {
			for i := range n {
				w = max(w, ansi.StringWidth(col.value(m.data[i])))
			}
			if col.footer != nil {
				w = max(w, ansi.StringWidth(col.footer(m.data[:n])))
			}
		}
		m.natural[c] = w
	}
}

// arrange puts the rows in the order shown, sorted, and in groups, and
// gives them to the collection.
func (m *Model[T]) arrange() {
	order := make([]int, len(m.data))
	for i := range order {
		order[i] = i
	}
	if m.sortCol >= 0 && m.sortCol < len(m.cols) {
		if compare := m.cols[m.sortCol].compare; compare != nil {
			slices.SortStableFunc(order, func(a, b int) int {
				if m.desc {
					return compare(m.data[b], m.data[a])
				}
				return compare(m.data[a], m.data[b])
			})
		}
	}
	m.view, m.heads = m.view[:0], m.heads[:0]
	if m.group == nil {
		for _, i := range order {
			m.view = append(m.view, entry{row: i})
		}
	} else {
		// The groups in the order each first appears in the rows given,
		// so they stay put as the rows are sorted, each sorted within.
		var names []string
		members := map[string][]int{}
		groups := make([]string, len(m.data))
		for i := range m.data {
			groups[i] = m.group(m.data[i])
			if _, ok := members[groups[i]]; !ok {
				names = append(names, groups[i])
				members[groups[i]] = nil
			}
		}
		for _, i := range order {
			members[groups[i]] = append(members[groups[i]], i)
		}
		for _, g := range names {
			m.heads = append(m.heads, len(m.view))
			m.view = append(m.view, entry{row: -1, group: g, size: len(members[g])})
			for _, i := range members[g] {
				m.view = append(m.view, entry{row: i, group: g})
			}
		}
	}
	// A cell being edited whose row is gone stops being edited.
	if m.edit != nil && !slices.ContainsFunc(m.view, func(e entry) bool {
		return e.row >= 0 && m.keyOf(e.row) == m.edit.key
	}) {
		m.CancelEdit()
	}
	m.texts = slices.Grow(m.texts[:0], len(m.data))[:len(m.data)]
	clear(m.texts)
	m.foot = footCache[T]{}
	if m.group == nil {
		m.rows.SetSource(source[T]{m})
	} else {
		// The groups not folded are open before the rows are read again, so
		// the cursor stays on its row, in a group new to them.
		open := make([]string, 0, len(m.heads))
		for _, h := range m.heads {
			if g := m.view[h].group; !m.folded[g] {
				open = append(open, groupKey(g))
			}
		}
		m.rows.SetExpandedKeys(true, open...)
		m.rows.SetSource(groups[T]{m})
	}
	m.sh.Counted()
}

// entryOf is the entry of item i of src, a source the table gave the
// collection.
func (m *Model[T]) entryOf(src collection.Source, i int) (entry, bool) {
	switch s := src.(type) {
	case members[T]:
		i += s.start
	case groups[T]:
		if i < 0 || i >= len(m.heads) {
			return entry{}, false
		}
		i = m.heads[i]
	case source[T]:
	default:
		return entry{}, false
	}
	if i < 0 || i >= len(m.view) {
		return entry{}, false
	}
	return m.view[i], true
}

// entryAt is the entry of the row with key k, looked for first under the
// cursor, and whether there is one.
func (m *Model[T]) entryAt(k string) (entry, bool) {
	if e, at, ok := m.cursorEntry(); ok && at == k {
		return e, true
	}
	i := slices.IndexFunc(m.view, func(e entry) bool { return e.row >= 0 && m.keyOf(e.row) == k })
	if i < 0 {
		return entry{}, false
	}
	return m.view[i], true
}

// cursorEntry is the entry of the row, or the heading, under the cursor, and
// its key.
func (m *Model[T]) cursorEntry() (e entry, k string, ok bool) {
	r, ok := m.rows.Cursor()
	if !ok {
		return entry{}, "", false
	}
	e, ok = m.entryOf(r.Source, r.Index)
	return e, r.Key, ok
}

// text is row i's text for the filter: its values, apart.
func (m *Model[T]) text(i int) string {
	if t := m.texts[i]; t != "" || len(m.cols) == 0 {
		return t
	}
	var b strings.Builder
	for c := range m.cols {
		if c > 0 {
			b.WriteString(sep)
		}
		b.WriteString(m.cols[c].value(m.data[i]))
	}
	// A row of empty values is told from one not read yet by its separators,
	// and a row of one empty value is read each time.
	m.texts[i] = b.String()
	return m.texts[i]
}

// itemText is row i's text for the collection under the table, which reads
// it only to match a query, or to type ahead: without either, it's none, so
// reading the rows, as the collection does each time they change, costs no
// more than their keys.
func (m *Model[T]) itemText(i int) string {
	if m.rows.Query() == "" && !m.typeahead {
		return ""
	}
	return m.text(i)
}

// cellMatches is where the filter's matches, pos, as byte offsets into the
// text of a row, fall in its value of column c, as offsets into that
// value.
func (m *Model[T]) cellMatches(row, c int, pos []int) []int {
	if len(pos) == 0 {
		return nil
	}
	start := 0
	for k := range c {
		start += len(m.cols[k].value(m.data[row])) + len(sep)
	}
	end := start + len(m.cols[c].value(m.data[row]))
	var out []int
	for _, p := range pos {
		if p >= start && p < end {
			out = append(out, p-start)
		}
	}
	return out
}

// groups is the table's groups as the collection under it reads them, in
// the order shown: each heading a branch, its rows its children, so the
// cursor can rest on it, and it can be folded.
type groups[T any] struct{ m *Model[T] }

func (s groups[T]) Len() int { return len(s.m.heads) }

func (s groups[T]) Item(i int) collection.Item {
	h := s.m.heads[i]
	e := s.m.view[h]
	// No text, so the filter shows a heading only above the rows it
	// matches, which the table draws itself.
	return collection.Item{Key: groupKey(e.group), Children: members[T]{s.m, h + 1, e.size}}
}

// members is a group's rows, n of them from start in the table's view.
type members[T any] struct {
	m        *Model[T]
	start, n int
}

func (s members[T]) Len() int { return s.n }

func (s members[T]) Item(i int) collection.Item {
	r := s.m.view[s.start+i].row
	return collection.Item{Key: s.m.keyOf(r), Text: s.m.itemText(r)}
}

// source is the table's rows as the collection under it reads them, in
// the order shown, without groups.
type source[T any] struct{ m *Model[T] }

func (s source[T]) Len() int { return len(s.m.view) }

func (s source[T]) Item(i int) collection.Item {
	e := s.m.view[i]
	if e.row < 0 {
		// Read only in passing, as the rows are put in groups: arrange opens
		// them before it gives the collection the groups' own source.
		return collection.Item{Key: groupKey(e.group), Inert: true}
	}
	return collection.Item{Key: s.m.keyOf(e.row), Text: s.m.itemText(e.row)}
}
