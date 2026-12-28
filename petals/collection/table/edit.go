// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package table

import (
	"bloomfx.dev/petals/input"

	"bloomfx.dev/bloom/style"
	tea "charm.land/bubbletea/v2"
)

// editing is an edit in progress. It's of the cell in column col of the row
// with key key, and in is the input that holds what's typed.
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

// Edit starts editing the cell under a cell cursor, as the [KeyMap] Edit key
// does. It does nothing if the cell can't be edited. What's typed goes into
// the cell. Enter commits it and sends an [EditMsg], and esc restores the
// old value. During the edit, the table's other keys type into the cell
// instead.
func (m *Model[T]) Edit() tea.Cmd {
	if m.edit != nil || !m.editable() {
		return nil
	}
	row, k, _ := m.CursorRow()
	col := &m.cols[m.col]
	km := input.DefaultTextKeyMap()
	km.Submit = m.keys.Get().Commit
	km.Clear = km.Clear.WithDisabled(true) // esc is the table's Cancel key
	in := input.NewText().KeyMap(km).StylesFunc(func(style.Scope) input.Styles { return m.drawn.Edit }).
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

// CancelEdit stops the edit in progress and restores the cell's old value,
// as the [KeyMap] Cancel key does.
func (m *Model[T]) CancelEdit() *Model[T] {
	if m.edit != nil {
		m.edit = nil
		m.sh.Hold(false)
	}
	return m
}

// CommitEdit commits what's typed into the cell being edited, as a click
// outside the cell does. If the value isn't valid, it cancels the edit
// instead.
func (m *Model[T]) CommitEdit() tea.Cmd {
	if m.edit == nil {
		return nil
	}
	if m.edit.in.Check() != nil {
		m.CancelEdit()
		return nil
	}
	return m.commit(m.edit.in.Value())
}

// commit stops the edit and sends value, what was typed, as an EditMsg.
func (m *Model[T]) commit(value string) tea.Cmd {
	ed := m.edit
	if ed == nil {
		return nil
	}
	m.CancelEdit()
	e, ok := m.entryAt(ed.key)
	if !ok {
		return nil
	}
	ev := m.event(e)
	ev.Column = ed.col
	msg := EditMsg[T]{Event: ev, Value: value}
	if m.onEdit != nil {
		return m.onEdit(msg)
	}
	return func() tea.Msg { return msg }
}
