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

// Target is what a right click, or [KeyMap] Menu, was on.
type Target uint8

const (
	// TargetRow is a row, with a row cursor, or a row's gutter.
	TargetRow Target = iota
	// TargetCell is a cell, with a cell cursor.
	TargetCell
	// TargetHeader is a column's title.
	TargetHeader
	// TargetGroup is a group's heading.
	TargetGroup
	// TargetFooter is the footer, under a column, or under the count of
	// rows.
	TargetFooter
	// TargetEmpty is the room below the rows, or the table with none.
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

// ContextMsg is a right click on the table, or [KeyMap] Menu pressed, for
// the program to open a menu of what can be done to what it was on, as
// given to [Model.OnContext].
type ContextMsg[T any] struct {
	// Event is the row, or with a cell cursor, the cell, the menu is for: on
	// a row, the cursor's moved onto it first. For a column's title or the
	// footer, Column is the column, or -1 under the count of rows, and Key
	// and Row are empty; for a group's heading, Group is the group's.
	Event[T]

	// Target is what was clicked, or under the cursor for the key.
	Target Target
	// X and Y are where to open a menu, on screen: where the pointer was,
	// or for the key, under the start of the cursor's cell or row.
	X, Y int
}

// OnContext sets fn to run on a right click on the table, and for
// [KeyMap] Menu, with what it was on, so the program can open a menu there,
// such as an [overlay.Float]. Without it, right clicks go on to what the
// table is in, and Menu does nothing.
//
// [overlay.Float]: https://pkg.go.dev/bloomfx.dev/petals/overlay#Float
func (m *Model[T]) OnContext(fn func(msg ContextMsg[T]) tea.Cmd) *Model[T] {
	m.onContext = fn
	return m
}

// context runs OnContext for target, at x, y on screen, of the row shown as
// e, or none for a row of -1 and no group, in column c.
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

// none is the entry of no row.
var none = entry{row: -1}

// rightClick is a handler for a right click on target, of the row shown as
// e, in column c, with the cursor moved onto the row with key k first,
// unless k is empty, and onto column c with a cell cursor.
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

// menu runs OnContext for the row or the cell under the cursor, as
// [KeyMap] Menu does, with f the frame on screen, which says where it is.
func (m *Model[T]) menu(f *bloom.Frame) tea.Cmd {
	r, ok := m.rows.Cursor()
	if !ok {
		return nil
	}
	e, ok := m.entryOf(r.Source, r.Index)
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
	// Under the start of the cursor's cell, or of its row's first cell.
	var x, y int
	if f != nil {
		if rect, laid := f.Rect(m.rows.ListID()); laid {
			first := 0
			if v, listed := f.List(m.rows.ListID()); listed {
				first = v.First
			}
			x, y = rect.Min.X+m.laid.gutter, rect.Min.Y+(r.At-first)*(1+max(m.drawn.Rows.Gap, 0))+1
			if s := m.laid.find(c); s != nil {
				x = rect.Min.X + s.x
			}
		}
	}
	return m.context(target, e, c, x, y)
}
