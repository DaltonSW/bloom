// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package table

import (
	"slices"

	"bloomfx.dev/petals/input"
	tea "charm.land/bubbletea/v2"
)

// editing is a cell being edited: the cell of column col of the row with
// key key, and what's typed into it.
type editing struct {
	key string
	col int
	in  *input.Text
}

// editable reports whether the cell under a cell cursor can be edited.
func (m *Model[T]) editable() bool {
	_, _, ok := m.CursorRow()
	return ok && m.cursor == CursorCell && m.col < len(m.cols) && m.cols[m.col].editable
}

// Editing reports whether a cell is being edited.
func (m *Model[T]) Editing() bool { return m.edit != nil }

// Edit edits the cell under a cell cursor, if its column can be edited, as
// [KeyMap] Edit does: what's typed goes into it, enter commits it, sending
// an [EditMsg], and esc puts it back. While it's edited, the table's keys
// but those type into it.
func (m *Model[T]) Edit() tea.Cmd {
	if m.edit != nil || !m.editable() {
		return nil
	}
	row, k, _ := m.CursorRow()
	col := &m.cols[m.col]
	km := input.DefaultTextKeyMap()
	km.Submit = m.keys.Get().Commit
	km.Clear = km.Clear.WithDisabled(true) // esc is the table's: it cancels
	in := input.NewText().KeyMap(km).StylesFunc(func() input.Styles { return m.drawn.Edit }).
		SetValue(col.value(row)).
		OnSubmit(func(msg input.SubmitMsg) tea.Cmd { return m.commit(msg.Value) })
	if col.validate != nil {
		in.Validate(col.validate)
	}
	in.SetID(m.sh.ID.Sub("edit"))
	m.edit = &editing{key: k, col: m.col, in: in}
	m.sh.Hold(true)
	return in.Focus()
}

// CancelEdit stops editing the cell being edited, putting it back as it
// was, as [KeyMap] Cancel does.
func (m *Model[T]) CancelEdit() *Model[T] {
	if m.edit != nil {
		m.edit = nil
		m.sh.Hold(false)
	}
	return m
}

// commitEdit commits what's typed into the cell being edited, as a click
// outside it does, or when it isn't valid, puts the cell back.
func (m *Model[T]) commitEdit() tea.Cmd {
	if m.edit == nil {
		return nil
	}
	if m.edit.in.Check() != nil {
		m.CancelEdit()
		return nil
	}
	return m.commit(m.edit.in.Value())
}

// commit stops editing, and sends what was typed, value, as an EditMsg.
func (m *Model[T]) commit(value string) tea.Cmd {
	ed := m.edit
	if ed == nil {
		return nil
	}
	m.CancelEdit()
	at := slices.IndexFunc(m.view, func(e entry) bool { return e.row >= 0 && m.keyOf(e.row) == ed.key })
	if at < 0 {
		return nil
	}
	ev := m.event(m.view[at])
	ev.Column = ed.col
	msg := EditMsg[T]{Event: ev, Value: value}
	if m.onEdit != nil {
		return m.onEdit(msg)
	}
	return func() tea.Msg { return msg }
}
