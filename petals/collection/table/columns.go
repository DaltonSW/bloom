// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package table

import (
	"slices"

	"bloomfx.dev/bloom"
	tea "charm.land/bubbletea/v2"
)

// sync places the columns again to match f, the frame on screen, at the
// width of its rows. The keys then act on what's on screen.
func (m *Model[T]) sync(f *bloom.Frame) {
	if f == nil {
		return
	}
	if r, ok := f.Rect(m.rows.ListID()); ok {
		w := r.Dx()
		if m.custom {
			w = m.laid.width // as wide as the program's layout says they are
		}
		m.settle(m.sizes, w)
	}
}

// settle places the columns in rows width cells wide, with the room sz puts
// around their values (see [Model.place]).
//
// If a cell cursor is on a column that was left out for lack of room, settle
// moves it to the nearest column that wasn't, and cancels an edit in
// progress. It doesn't run OnMove, because the cursor's row hasn't changed.
// The new column shows in [Model.CursorColumn].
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
	m.laid = m.place(sz, width) // again, to keep the cursor's new column in sight
}

// SortBy sorts the rows by column c, an index into the columns given, in
// reverse order if desc is set. If c is -1, or a column that can't be sorted
// by, the rows go back to the order they were given in. The cursor stays on
// its row. It doesn't run OnSort.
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

// Sorted returns the column the rows are sorted by, as an index into the
// columns given, and whether the order is reversed. The column is -1 when
// the rows are in the order they were given in.
func (m *Model[T]) Sorted() (c int, desc bool) { return m.sortCol, m.desc }

// sorted runs OnSort, after a click or a key sorted the table.
func (m *Model[T]) sorted() tea.Cmd {
	msg := SortMsg{ID: m.sh.ID, Column: m.sortCol, Desc: m.desc}
	if m.onSort != nil {
		return m.onSort(msg)
	}
	return func() tea.Msg { return msg }
}

// ToggleSort sorts by column c the way a click on its title does. The first
// call sorts by the column, the next reverses the order, and the one after
// restores the order the rows were given in. Unlike [Model.SortBy], it runs
// OnSort.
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

// sortable reports whether the [KeyMap] Sort key can sort. With a cell
// cursor, the cursor's column must be sortable. With a row cursor, any
// column will do.
func (m *Model[T]) sortable() bool {
	if m.cursor == CursorCell {
		return m.col < len(m.cols) && m.cols[m.col].compare != nil
	}
	return slices.ContainsFunc(m.cols, func(c Column[T]) bool { return c.compare != nil })
}

// sortKey sorts as the [KeyMap] Sort key does. With a cell cursor, it
// toggles the sort of the cursor's column. With a row cursor, it sorts by
// the next sortable column after the current one. After the last, it
// restores the order the rows were given in.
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

// reverse reverses the sort order. It does nothing if the rows aren't
// sorted.
func (m *Model[T]) reverse() tea.Cmd {
	if m.sortCol < 0 {
		return nil
	}
	m.SortBy(m.sortCol, !m.desc)
	return m.sorted()
}

// Width returns the width column c was dragged to or given with
// [Model.SetWidth], padding not counted. It returns 0 for a column whose
// width hasn't been set either way.
func (m *Model[T]) Width(c int) int { return m.widths[c] }

// SetWidth sets column c's width, padding not counted, as dragging its edge
// does. A width of 0 returns the column to the width of its values.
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

// widthOf returns how wide column c is drawn, padding not counted. That's
// its width in the last layout, or if it isn't shown there, the width set
// for it or its natural width.
func (m *Model[T]) widthOf(c int) int {
	if s := m.laid.find(c); s != nil {
		return max(s.w-2*m.sizes.Pad, 1)
	}
	if w := m.widths[c]; w > 0 {
		return w
	}
	return m.naturalOf(m.sizes, c)
}

// nudge adds by cells to the width of the column under a cell cursor. A
// negative by makes the column narrower, down to 1 cell.
func (m *Model[T]) nudge(by int) {
	m.SetWidth(m.col, max(m.widthOf(m.col)+by, 1))
}

// canStep reports whether the [KeyMap] Left key, for dir -1, or Right key,
// for dir 1, can move. A cell cursor needs a column on that side. With a row
// cursor, there must be columns scrolled off that side.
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

// step moves a cell cursor to the next column, left for dir -1 or right for
// dir 1. With a row cursor, it scrolls the columns that way.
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
// right, or to the left if n is negative. It reports whether it scrolled. It
// does nothing if no columns are scrolled off that side.
func (m *Model[T]) ScrollColumns(n int) bool {
	if n == 0 || (n < 0 && !m.laid.left) || (n > 0 && !m.laid.right) {
		return false
	}
	m.hoff = max(m.laid.hoff+n, 0)
	m.replace()
	return true
}

// replace places the columns again at the width they were last placed in.
// The next key pressed then acts on the result of this one, even before the
// next frame is drawn.
func (m *Model[T]) replace() {
	if m.laid.width > 0 {
		m.settle(m.sizes, m.laid.width)
		m.hoff = m.laid.hoff
	}
}
