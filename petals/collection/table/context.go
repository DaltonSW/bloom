// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package table

import (
	"strconv"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/on"
	tea "charm.land/bubbletea/v2"
)

// Target is the part of a table that a right click or the [KeyMap] Menu key
// was on.
type Target uint8

const (
	// TargetRow is a row, with a row cursor, or a row's gutter or details.
	TargetRow Target = iota
	// TargetCell is a cell, with a cell cursor.
	TargetCell
	// TargetHeader is a column's title.
	TargetHeader
	// TargetGroup is a group's heading.
	TargetGroup
	// TargetFooter is the footer, either under a column or under the number of
	// rows.
	TargetFooter
	// TargetEmpty is the room below the rows, or the body of a table with no
	// rows.
	TargetEmpty
)

var targetNames = [...]string{"row", "cell", "header", "group", "footer", "empty"}

// String returns the target's name, such as "header".
func (t Target) String() string {
	if int(t) < len(targetNames) {
		return targetNames[t]
	}
	return "target(" + strconv.Itoa(int(t)) + ")"
}

// ContextMsg says what a right click or the [KeyMap] Menu key was on, and
// where it was. [Model.OnContext] receives it, so the program can open a
// menu of what can be done there.
type ContextMsg[T any] struct {
	// Event is what the menu is for. On a row, it's that row, or with a cell
	// cursor, the cell, and the cursor has already moved there. For a group's
	// heading, Group is the group's name. For a column's title or the footer,
	// Key and Row are empty and Column is the column, or -1 under the number of
	// rows.
	Event[T]

	// Target is what was clicked, or what the cursor was on for the key.
	Target Target
	// X and Y are where to open the menu, on screen. For a click, that's the
	// pointer's position. For the key, it's the line under the start of the
	// cursor's cell or row.
	X, Y int
}

// OnContext sets fn to run on a right click on the table, or when the
// [KeyMap] Menu key is pressed. Use it to open a menu, for example an
// [overlay.Float], at the position in the message. Without it, right clicks
// pass to whatever contains the table, and the Menu key does nothing.
//
// [overlay.Float]: https://pkg.go.dev/bloomfx.dev/petals/overlay#Float
func (m *Model[T]) OnContext(fn func(msg ContextMsg[T]) tea.Cmd) *Model[T] {
	m.onContext = fn
	return m
}

// context runs OnContext for target at x, y on screen. e is the row or
// heading it's for, or the entry none when there isn't one. c is the column.
func (m *Model[T]) context(target Target, e entry, c, x, y int) tea.Cmd {
	if m.onContext == nil {
		return on.Pass
	}
	ev := m.event(e)
	if target != TargetRow {
		ev.Column = c
	}
	return m.onContext(ContextMsg[T]{Event: ev, Target: target, X: x, Y: y})
}

// none is the entry used when there is no row.
var none = entry{row: -1}

// rightClick returns a handler for a right click on target, in the row e and
// the column c. Unless k is empty, the handler first moves the cursor to the
// row with key k, and for a cell, to column c.
func (m *Model[T]) rightClick(target Target, k string, e entry, c int) on.Handler {
	return on.RightClickAt(func(ev on.Event) tea.Cmd {
		if m.onContext == nil || m.edit != nil {
			return on.Pass
		}
		if k != "" {
			m.rows.SetCursor(k)
			if target == TargetCell {
				m.col = c
			}
		}
		return m.context(target, e, c, ev.Screen.X, ev.Screen.Y)
	})
}

// menu runs OnContext for the row, cell or heading under the cursor, as the
// [KeyMap] Menu key does. f is the frame on screen, used to find where to
// open the menu.
func (m *Model[T]) menu(f *bloom.Frame) tea.Cmd {
	e, k, ok := m.cursorEntry()
	if !ok {
		return nil
	}
	target, c := TargetRow, -1
	switch {
	case e.row < 0:
		target = TargetGroup
	case m.cursor == CursorCell:
		target, c = TargetCell, m.col
	}
	// Open the menu under the start of the cursor's cell, or for a row, under
	// the start of its first cell. If the row is out of sight, open it at the
	// top left of the rows.
	var x, y int
	if f != nil {
		if row, shown := f.Rect(m.rowID(k)); shown {
			x, y = row.Min.X+m.laid.gutter, row.Max.Y
			if s := m.laid.find(c); s != nil && !m.sizes.Stacked {
				x = row.Min.X + s.x
			}
		} else if rows, laid := f.Rect(m.rows.ListID()); laid {
			x, y = rows.Min.X, rows.Min.Y
		}
	}
	return m.context(target, e, c, x, y)
}
