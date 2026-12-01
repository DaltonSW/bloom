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
		if _, ok := m.selected[k]; ok {
			delete(m.selected, k)
		} else {
			m.selected[k] = struct{}{}
		}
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
		if m.selectable(j) {
			next[m.keyAt(j)] = struct{}{}
		}
	}
	if maps.Equal(next, m.selected) {
		return nil
	}
	m.selected = next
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
		if m.selectable(j) {
			m.selected[m.keyAt(j)] = struct{}{}
		}
	}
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
	return m.selectionChanged()
}
