// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package table

import (
	"slices"

	"bloomfx.dev/bloom"
	tea "charm.land/bubbletea/v2"
)

// sync places the columns again for f, the frame on screen, as wide as it
// shows the rows, so what the keys do follows what's on screen.
func (m *Model[T]) sync(f *bloom.Frame) {
	if f == nil {
		return
	}
	if r, ok := f.Rect(m.rows.ListID()); ok {
		w := r.Dx()
		if m.custom {
			w = m.laid.width // as wide as the program's view says they are
		}
		m.settle(m.sizes, w)
	}
}

// settle places the columns in rows width cells wide, with the room sz says
// goes around their values, as [Model.place] does, and moves a cell cursor on a column left out, for
// want of room, to the nearest column that isn't, putting back a cell being
// edited there. It doesn't run OnMove: the cursor's row hasn't changed, and
// the column it's on shows in [Model.CursorColumn].
func (m *Model[T]) settle(sz Sizes, width int) {
	m.sizes = sz
	m.laid = m.place(sz, width)
	if m.cursor != CursorCell || len(m.laid.order) == 0 || slices.Contains(m.laid.order, m.col) {
		return
	}
	dist := func(c int) int { return max(c-m.col, m.col-c) }
	near := m.laid.order[0]
	for _, c := range m.laid.order {
		if dist(c) < dist(near) {
			near = c
		}
	}
	m.col = near
	m.CancelEdit()
	m.laid = m.place(sz, width) // kept in reach of the cursor's column
}

// SortBy sorts the rows by column c, an index into the columns given,
// reversed when desc is set, or puts back the order they were given in, for
// -1, or a column that can't be sorted by. The cursor stays on its row. It
// doesn't run OnSort.
func (m *Model[T]) SortBy(c int, desc bool) *Model[T] {
	if c < 0 || c >= len(m.cols) || m.cols[c].compare == nil {
		c, desc = -1, false
	}
	if c == m.sortCol && desc == m.desc {
		return m
	}
	m.sortCol, m.desc = c, desc
	m.arrange()
	return m
}

// Sorted returns the column the rows are sorted by, an index into the
// columns given, or -1 for the order they were given in, and whether the
// order is reversed.
func (m *Model[T]) Sorted() (c int, desc bool) { return m.sortCol, m.desc }

// sorted runs OnSort, after the table was sorted by a click or a key.
func (m *Model[T]) sorted() tea.Cmd {
	msg := SortMsg{ID: m.sh.ID, Column: m.sortCol, Desc: m.desc}
	if m.onSort != nil {
		return m.onSort(msg)
	}
	return func() tea.Msg { return msg }
}

// ToggleSort sorts by column c, as a click on its title does: by it, then
// reversed, then in the order the rows were given in. Unlike [Model.SortBy],
// it runs OnSort.
func (m *Model[T]) ToggleSort(c int) tea.Cmd {
	switch {
	case c < 0 || c >= len(m.cols) || m.cols[c].compare == nil:
		return nil
	case m.sortCol != c:
		m.SortBy(c, false)
	case !m.desc:
		m.SortBy(c, true)
	default:
		m.SortBy(-1, false)
	}
	return m.sorted()
}

// sortable reports whether [KeyMap] Sort can sort: by the column under a
// cell cursor, or with a row cursor, by any.
func (m *Model[T]) sortable() bool {
	if m.cursor == CursorCell {
		return m.col < len(m.cols) && m.cols[m.col].compare != nil
	}
	return slices.ContainsFunc(m.cols, func(c Column[T]) bool { return c.compare != nil })
}

// sortKey sorts as [KeyMap] Sort does: by the column under a cell cursor,
// or with a row cursor, the next column that can be sorted by, after the
// one sorted by, then in the order given.
func (m *Model[T]) sortKey() tea.Cmd {
	if m.cursor == CursorCell {
		return m.ToggleSort(m.col)
	}
	pinned, rest := m.order()
	order := slices.Concat(pinned, rest)
	at := slices.Index(order, m.sortCol)
	for i := at + 1; i < len(order); i++ {
		if m.cols[order[i]].compare != nil {
			m.SortBy(order[i], false)
			return m.sorted()
		}
	}
	m.SortBy(-1, false)
	return m.sorted()
}

// reverse reverses the order the rows are sorted in.
func (m *Model[T]) reverse() tea.Cmd {
	if m.sortCol < 0 {
		return nil
	}
	m.SortBy(m.sortCol, !m.desc)
	return m.sorted()
}

// Width returns column c's width as dragged, or set with
// [Model.SetWidth], or 0 while it's as wide as its values.
func (m *Model[T]) Width(c int) int { return m.widths[c] }

// SetWidth sets column c's width, its padding not counted, as dragging its
// edge does, or with 0, gives it back the width of its values.
func (m *Model[T]) SetWidth(c, w int) *Model[T] {
	switch {
	case c < 0 || c >= len(m.cols):
	case w <= 0:
		delete(m.widths, c)
	default:
		m.widths[c] = w
	}
	return m
}

// widthOf is how wide column c is drawn, its padding not counted: as the
// layout drawn last placed it, or as wide as its values.
func (m *Model[T]) widthOf(c int) int {
	if s := m.laid.find(c); s != nil {
		return max(s.w-2*m.sizes.Pad, 1)
	}
	if w := m.widths[c]; w > 0 {
		return w
	}
	return m.naturalOf(m.sizes, c)
}

// nudge makes the column under a cell cursor by cells wider, or narrower.
func (m *Model[T]) nudge(by int) {
	m.SetWidth(m.col, max(m.widthOf(m.col)+by, 1))
}

// canStep reports whether [KeyMap] Left, for dir -1, or Right, for 1, can
// move: a cell cursor to a column that side, or the columns, scrolled.
func (m *Model[T]) canStep(dir int) bool {
	if m.cursor == CursorCell {
		at := slices.Index(m.laid.order, m.col)
		next := at + dir
		return at >= 0 && next >= 0 && next < len(m.laid.order)
	}
	if dir < 0 {
		return m.laid.left
	}
	return m.laid.right
}

// step moves a cell cursor to the column beside it, dir -1 for left and 1
// for right, or scrolls the columns that way.
func (m *Model[T]) step(dir int) tea.Cmd {
	if m.cursor == CursorCell {
		at := slices.Index(m.laid.order, m.col)
		next := at + dir
		if at < 0 || next < 0 || next >= len(m.laid.order) {
			return nil
		}
		m.col = m.laid.order[next]
		m.replace()
		return m.moved()
	}
	m.ScrollColumns(dir)
	return nil
}

// ScrollColumns scrolls the columns that aren't pinned by n columns, to the
// right, or with n negative, to the left, while they don't all fit, reporting
// whether it did.
func (m *Model[T]) ScrollColumns(n int) bool {
	if n == 0 || (n < 0 && !m.laid.left) || (n > 0 && !m.laid.right) {
		return false
	}
	m.hoff = max(m.laid.hoff+n, 0)
	m.replace()
	return true
}

// replace places the columns again, as wide as they were last placed, so a
// key pressed next acts on what's shown after this one.
func (m *Model[T]) replace() {
	if m.laid.width > 0 {
		m.settle(m.sizes, m.laid.width)
		m.hoff = m.laid.hoff
	}
}
