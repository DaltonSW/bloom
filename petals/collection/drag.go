// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package collection

import (
	"maps"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/on"
	tea "charm.land/bubbletea/v2"
)

// dragPhase is how far a drag of the rows has gone.
type dragPhase uint8

const (
	dragIdle    dragPhase = iota // no button down
	dragPressed                  // down, the cursor not moved yet
	dragMoved                    // the cursor taken along
)

// dragState is a drag of the rows, from the press that starts it to the
// button coming up.
type dragState struct {
	// key is the item of the row the button last went down on, and at its
	// row then, noted before the drag starts.
	key string
	at  int
	// phase is how far the drag has gone, and jitter is set once the
	// pointer has moved at all, which keeps the press from being a click.
	phase  dragPhase
	jitter bool
}

// dragged follows a drag of the rows, which takes the cursor along: onto
// the rows the pointer moves over, as their hover tells, and a row at a
// time past the top or the bottom of them, scrolling them.
func (m *Model) dragged(ctx bloom.Context, e on.Event) tea.Cmd {
	switch {
	case e.Done:
		cmd := m.dragDone(ctx, e)
		m.held = dragState{}
		return cmd
	case m.held.phase == dragIdle: // the button went down
		m.held.phase, m.held.jitter = dragPressed, false
		return nil
	}
	if e.Screen != e.Start {
		m.held.jitter = true
	}
	dir := 0
	switch {
	case e.Y < 0:
		dir = -1
	case e.Y >= e.H:
		dir = 1
	default:
		return nil
	}
	m.sync(ctx.Frame())
	return m.dragMove(func() tea.Cmd { return m.Step(dir) })
}

// dragOnto takes the cursor of a drag onto row j, of the item with key k,
// once it has left the row it started on.
func (m *Model) dragOnto(ctx bloom.Context, j int, k string) tea.Cmd {
	m.sync(ctx.Frame())
	at := m.resolve(j, k)
	if at < 0 || (m.held.phase == dragPressed && k == m.held.key) {
		return nil
	}
	return m.dragMove(func() tea.Cmd { return m.MoveTo(at, 1) })
}

// dragMove moves the cursor of a drag with move, and in a multiple
// selection, marks the rows from where the drag started to it, on top of
// the marks there were then.
func (m *Model) dragMove(move func() tea.Cmd) tea.Cmd {
	var cmds []tea.Cmd
	if m.held.phase == dragPressed {
		m.held.phase = dragMoved
		if from := m.resolve(m.held.at, m.held.key); from >= 0 {
			cmds = append(cmds, m.MoveTo(from, 1))
		}
		if m.mode == SelectMultiple && m.cur >= 0 {
			m.anchor, m.anchorAt, m.base = m.keyAt(m.cur), m.cur, maps.Clone(m.selected)
		}
	}
	cmds = append(cmds, move())
	if m.mode == SelectMultiple && m.base != nil {
		cmds = append(cmds, m.markRange())
	}
	return tea.Batch(cmds...)
}

// dragDone ends a drag. One that never left the row it started on, but
// moved within it, which keeps it from being a click, is the click it
// would have been.
func (m *Model) dragDone(ctx bloom.Context, e on.Event) tea.Cmd {
	h := m.held
	if h.phase != dragPressed || !h.jitter || h.key == "" || !e.Inside {
		return nil
	}
	if m.hover < 0 || m.hover >= m.count() || m.keyAt(m.hover) != h.key {
		return nil
	}
	return m.click(ctx, m.hover, h.key, e)
}
