// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package collection

import (
	"maps"
	"slices"

	tea "charm.land/bubbletea/v2"
)

// Selected returns the keys of the selected items, in the order of the
// source, including those a filter or a collapsed branch hides.
func (m *Model) Selected() []string {
	if len(m.selected) == 0 || m.src == nil {
		return nil
	}
	out := make([]string, 0, len(m.selected))
	walkKeys(m.src, func(k string) bool {
		if _, ok := m.selected[k]; ok {
			out = append(out, k)
		}
		return len(out) < len(m.selected)
	})
	return out
}

// SelectedLen returns how many items are selected, without walking the
// source as [Model.Selected] does.
func (m *Model) SelectedLen() int { return len(m.selected) }

// IsSelected reports whether the item with key k is selected.
func (m *Model) IsSelected(k string) bool {
	_, ok := m.selected[k]
	return ok
}

// SetSelected selects the items with keys ks, and no others: in a single
// selection, the first of them. It doesn't run OnSelect.
func (m *Model) SetSelected(ks ...string) *Model {
	clear(m.selected)
	m.anchor, m.base = "", nil
	if m.mode == SelectNone {
		return m
	}
	for _, k := range ks {
		m.selected[k] = struct{}{}
		if m.mode == SelectSingle {
			break
		}
	}
	m.prune() // only those in the source
	m.settle()
	return m
}

func (m *Model) selectionChanged() tea.Cmd {
	// Every selected key is in the source, so one needs no walk to order.
	var keys []string
	if len(m.selected) > 1 {
		keys = m.Selected()
	} else {
		keys = slices.Collect(maps.Keys(m.selected))
	}
	msg := SelectMsg{ID: m.id, Keys: keys}
	if m.onSelect != nil {
		return m.onSelect(msg)
	}
	return send(msg)
}

// selectable reports whether row j can be selected.
func (m *Model) selectable(j int) bool {
	r := m.rowAt(j)
	return !r.has(rowDisabled) && !r.has(rowInert)
}

// markable reports whether row j is marked by a range of marks, or by
// marking all: one that can be selected, other than, as marking a branch
// marks everything inside it, one a filter shows only for its matches.
func (m *Model) markable(j int) bool {
	return m.selectable(j) && (!m.cascading() || !m.rowAt(j).has(rowAncestor))
}

// Toggle selects the item under the cursor: in a multiple selection, marks
// it or takes its mark off, and starts a range of marks from it.
func (m *Model) Toggle() tea.Cmd {
	if m.cur < 0 || !m.selectable(m.cur) {
		return nil
	}
	switch m.mode {
	case SelectSingle:
		return m.choose(m.cur)
	case SelectMultiple:
		k := m.keyAt(m.cur)
		_, on := m.selected[k]
		m.mark(m.cur, !on)
		m.anchor, m.anchorAt, m.base = k, m.cur, nil
		return m.selectionChanged()
	case SelectNone:
	}
	return nil
}

// extend moves the cursor with move, and in a multiple selection, marks
// every row from where the range started to the cursor, on top of the marks
// there were when it started.
func (m *Model) extend(move func() tea.Cmd) tea.Cmd {
	if m.mode != SelectMultiple {
		return move()
	}
	if m.anchorRow() < 0 {
		if m.cur >= 0 {
			m.anchor, m.anchorAt = m.keyAt(m.cur), m.cur
		}
		m.base = nil
	}
	if m.base == nil {
		m.base = maps.Clone(m.selected)
	}
	cmd := move()
	return tea.Batch(cmd, m.markRange())
}

// markRange marks the rows from the anchor to the cursor, on top of base.
func (m *Model) markRange() tea.Cmd {
	from := m.anchorRow()
	if from < 0 || m.cur < 0 {
		return nil
	}
	lo, hi := min(from, m.cur), max(from, m.cur)
	next := make(map[string]struct{}, len(m.base)+hi-lo+1)
	maps.Copy(next, m.base)
	for j := lo; j <= hi; j++ {
		if m.markable(j) {
			next[m.keyAt(j)] = struct{}{}
		}
	}
	was := m.selected
	m.selected = next
	m.settle()
	if maps.Equal(was, m.selected) {
		return nil
	}
	return m.selectionChanged()
}

// anchorRow is the row the anchor is on, or -1, looked for only when it
// isn't where it was last found.
func (m *Model) anchorRow() int {
	if m.anchor == "" {
		return -1
	}
	if j := m.anchorAt; j >= 0 && j < m.count() && m.keyAt(j) == m.anchor {
		return j
	}
	m.anchorAt = m.find(m.anchor)
	return m.anchorAt
}

// SelectAll marks every item shown that can be, in a multiple selection.
func (m *Model) SelectAll() tea.Cmd {
	if m.mode != SelectMultiple {
		return nil
	}
	was := len(m.selected)
	for j := range m.count() {
		if m.markable(j) {
			m.selected[m.keyAt(j)] = struct{}{}
		}
	}
	m.settle()
	m.anchor, m.base = "", nil
	if len(m.selected) == was {
		return nil
	}
	return m.selectionChanged()
}

// ClearSelection selects nothing.
func (m *Model) ClearSelection() tea.Cmd {
	m.anchor, m.base = "", nil
	if len(m.selected) == 0 {
		return nil
	}
	clear(m.selected)
	clear(m.marksIn)
	return m.selectionChanged()
}

// Cascade sets whether, in a multiple selection of a tree, marking a
// branch marks everything inside it, and taking its mark off takes theirs,
// and the marks of the branches it's in. A branch is marked while
// everything inside it that can be is, and shows [Styles] Partial while
// only some of it is. A branch whose children aren't known yet, marked,
// marks them once they are. Marking a range, or all, leaves out the rows a
// filter shows only for their matches. It's on by default; off, each item
// is marked on its own.
func (m *Model) Cascade(cascade bool) *Model {
	m.cascade = cascade
	m.settle()
	return m
}

// cascading reports whether marking a branch marks what's inside it now.
func (m *Model) cascading() bool { return m.cascade && m.mode == SelectMultiple && !m.flat }

// mark marks row j, or takes its mark off: with cascade, what's inside it
// too, and taking it off, the marks of the branches it's in.
func (m *Model) mark(j int, on bool) {
	k := m.keyAt(j)
	if on {
		m.selected[k] = struct{}{}
	} else {
		delete(m.selected, k)
	}
	if m.cascading() && !on {
		r := m.rowAt(j)
		if kids := r.src.Item(r.i).Children; kids != nil {
			walkKeys(kids, func(k string) bool {
				delete(m.selected, k)
				return true
			})
		}
		for p := r.parent; p >= 0; p = m.rowAt(p).parent {
			delete(m.selected, m.keyAt(p))
		}
	}
	m.settle() // marking it marks what's inside it, and maybe its branches
}

// settle makes the marks of a multiple selection of a tree whole, with
// cascade: everything inside a marked branch is marked, and a branch with
// everything inside it marked is too. It counts how many are marked inside
// each branch.
func (m *Model) settle() {
	clear(m.marksIn)
	if m.mode != SelectMultiple || len(m.selected) == 0 || m.src == nil || m.flat {
		return
	}
	m.settleIn(m.src, false)
}

// settleIn settles the items of src, inside a marked branch when under,
// reporting whether every one of them that can be marked is, with at least
// one that can, and how many are marked, inside them too.
func (m *Model) settleIn(src Source, under bool) (all bool, n int) {
	cascade := m.cascading()
	all, some := true, false
	for i := range src.Len() {
		it := src.Item(i)
		if it.Inert {
			continue
		}
		k := it.key()
		_, on := m.selected[k]
		if !it.Disabled {
			some = true
			if under && cascade && !on {
				m.selected[k], on = struct{}{}, true
			}
		}
		if kids := it.Children; kids != nil && kids.Len() > 0 {
			full, in := m.settleIn(kids, on || (under && it.Disabled))
			if full && cascade && !on && !it.Disabled {
				m.selected[k], on = struct{}{}, true
			}
			if in > 0 {
				m.marksIn[k] = in
			}
			n += in
		}
		switch {
		case on:
			n++
		case !it.Disabled:
			all = false
		}
	}
	return all && some, n
}

// topSelected is [Model.Selected] without the items inside a selected
// branch, which go with it.
func (m *Model) topSelected() []string {
	if len(m.selected) == 0 || m.src == nil {
		return nil
	}
	var out []string
	var visit func(src Source)
	visit = func(src Source) {
		for i := range src.Len() {
			it := src.Item(i)
			k := it.key()
			if _, ok := m.selected[k]; ok {
				out = append(out, k)
				continue
			}
			if it.Children != nil {
				visit(it.Children)
			}
		}
	}
	visit(m.src)
	return out
}
