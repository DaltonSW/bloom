// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package table

import (
	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/on"
	"bloomfx.dev/petals/collection"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// Detail lets each row open to show what fn draws for it, under it, across
// the table: more of the row than its columns have room for. An arrow before
// the row, or [KeyMap] Open, opens it and closes it, any number of them at a
// time. fn is called only for the open rows in sight. Nil, the default,
// lets none open.
//
// It is as tall as it asks to be, so what takes the room it's given, such as
// another table, goes in a [bloom.Fixed] of a column. Taller than the table,
// its end is out of reach: put a long one in a [bloom.Scroll] of a fixed
// height.
//
// A click on it moves the cursor to its row, and nothing more, and what's in
// it, such as a button, takes its own clicks. The filter doesn't match it.
func (m *Model[T]) Detail(fn func(row T) bloom.Child) *Model[T] { m.detail = fn; return m }

// Openable sets fn to say which rows have details to open, for a table where
// some don't: the others have no arrow. Without it, every row does.
func (m *Model[T]) Openable(fn func(row T) bool) *Model[T] { m.canOpen = fn; return m }

// Open opens the row with key k, or with open unset, closes it. It stays as
// it is while the row is hidden by the filter or in a folded group, and as
// the rows are given again, until the row is gone. It doesn't run OnOpen.
func (m *Model[T]) Open(k string, open bool) *Model[T] {
	if open {
		m.open[k] = true
	} else {
		delete(m.open, k)
	}
	return m
}

// OpenAll opens every row, or with open unset, closes them all. It doesn't
// run OnOpen.
func (m *Model[T]) OpenAll(open bool) *Model[T] {
	clear(m.open)
	if open {
		for i := range m.data {
			m.open[m.keyOf(i)] = true
		}
	}
	return m
}

// Opened reports whether the row with key k is open, as [Model.Open] and the
// arrows leave it: one that isn't Openable shows no details all the same.
func (m *Model[T]) Opened(k string) bool { return m.open[k] }

// ToggleOpen opens the row with key k, or closes it, if it can be opened, as
// a click on its arrow does, such as for [Model.OnActivate] to open the row
// activated. Unlike [Model.Open], it runs OnOpen.
func (m *Model[T]) ToggleOpen(k string) tea.Cmd {
	if e, ok := m.entryAt(k); ok {
		return m.toggleOpen(k, e)
	}
	return nil
}

// OnOpen sets fn to run when a row is opened or closed by a click or a key,
// such as to read what its details show. Without it, the table sends an
// [OpenMsg].
func (m *Model[T]) OnOpen(fn func(msg OpenMsg[T]) tea.Cmd) *Model[T] { m.onOpen = fn; return m }

// OpenMsg is a row opened or closed by a click or a key, as sent without
// [Model.OnOpen].
type OpenMsg[T any] struct {
	Event[T]

	// Open is whether the row is open now.
	Open bool
}

// openable reports whether the row shown as e has details to open.
func (m *Model[T]) openable(e entry) bool {
	return m.detail != nil && e.row >= 0 && (m.canOpen == nil || m.canOpen(m.data[e.row]))
}

// toggleOpen is [Model.ToggleOpen] of the row with key k, shown as e.
func (m *Model[T]) toggleOpen(k string, e entry) tea.Cmd {
	if !m.openable(e) {
		return nil
	}
	m.Open(k, !m.open[k])
	msg := OpenMsg[T]{Event: m.event(e), Open: m.open[k]}
	if m.onOpen != nil {
		return m.onOpen(msg)
	}
	return func() tea.Msg { return msg }
}

// openKey opens the row under the cursor, or closes it, as [KeyMap] Open
// does.
func (m *Model[T]) openKey() tea.Cmd {
	e, k, _ := m.cursorEntry()
	return m.toggleOpen(k, e)
}

// canOpenKey reports whether the row under the cursor can be opened.
func (m *Model[T]) canOpenKey() bool {
	e, _, ok := m.cursorEntry()
	return ok && m.openable(e)
}

// closeGone closes the rows that are gone, as they stop being selected.
func (m *Model[T]) closeGone() {
	if len(m.open) == 0 {
		return
	}
	left, still := len(m.open), make(map[string]bool, len(m.open))
	for i := 0; i < len(m.data) && left > 0; i++ {
		if k := m.keyOf(i); m.open[k] && !still[k] {
			still[k] = true
			left--
		}
	}
	m.open = still
}

// openHandlers are the handlers of the arrow of the row with key k: a click
// opens it, or closes it, with the cursor moved onto it.
func (m *Model[T]) openHandlers(k string) []on.Handler {
	return []on.Handler{
		on.Click(func() tea.Cmd {
			if m.edit != nil {
				return nil
			}
			var moved tea.Cmd
			if _, at, ok := m.cursorEntry(); !ok || at != k {
				if !m.rows.SetCursor(k) {
					return nil // gone since it was drawn
				}
				moved = m.moved()
			}
			return tea.Batch(moved, m.ToggleOpen(k))
		}),
		// Each click opens it or closes it: the second of two isn't also the
		// row's double click.
		on.DoubleClick(func() tea.Cmd { return nil }),
	}
}

// arrowWidth is how wide the arrows of rows that open are.
func (s *Styles) arrowWidth() int {
	return max(ansi.StringWidth(s.Rows.Expanded), ansi.StringWidth(s.Rows.Collapsed))
}

// under is what goes under a row of the collection: in the table's own look,
// the details of one that's open, from under its arrow to the table's right
// edge. A view of the program's draws them itself.
func (m *Model[T]) under(cr collection.Row) bloom.Child {
	e, ok := m.entryOf(cr.Source, cr.Index)
	if !ok || m.custom || !m.open[cr.Key] || !m.openable(e) {
		return nil
	}
	c := m.detail(m.data[e.row])
	if c == nil {
		return nil
	}
	return bloom.Row(
		bloom.Fixed(max(m.laid.gutter-m.drawn.arrowWidth(), 0), nil),
		bloom.Fill(bloom.Box(m.drawn.Detail, c)),
	).On(m.rightClick(TargetRow, cr.Key, e, -1))
}
