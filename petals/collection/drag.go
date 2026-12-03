// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package collection

import (
	"image"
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

	// move is the drag moving items (see [Model.Movable]) once it has
	// started, or nil.
	move *moveState
}

// moveState is a drag moving the items with keys, also in set, which go to
// target, as aimed by the row under the pointer, p on screen, and x, its x
// across the rows.
type moveState struct {
	keys   []string
	set    map[string]struct{}
	target dropTarget
	p      image.Point
	x      int
}

// dragged follows a drag of the rows, which takes the cursor along: onto
// the rows the pointer moves over, as their hover tells, and a row at a
// time past the top or the bottom of them, scrolling them.
func (m *Model) dragged(ctx bloom.Context, e on.Event, cols columns, st *Styles) tea.Cmd {
	switch {
	case e.Done:
		var cmd tea.Cmd
		if m.held.move != nil {
			cmd = m.moveDone(e)
		} else {
			cmd = m.dragDone(ctx, e)
		}
		m.held = dragState{}
		return cmd
	case m.held.phase == dragIdle: // the button went down
		m.held.phase, m.held.jitter = dragPressed, false
		return nil
	}
	if e.Screen != e.Start {
		m.held.jitter = true
	}
	if m.canMove() {
		return m.moveDrag(ctx, e, cols, st)
	}
	if !m.drag {
		return nil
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

// moveDrag follows a drag moving items, which starts once the pointer
// leaves the line it went down on: it aims where they'd go, and past the top
// or the bottom of the rows, scrolls them, leaving the cursor on what's
// moved.
func (m *Model) moveDrag(ctx bloom.Context, e on.Event, cols columns, st *Styles) tea.Cmd {
	h := &m.held
	var cmd tea.Cmd
	if h.move == nil {
		if h.phase != dragPressed || e.Screen.Y == e.Start.Y {
			return nil
		}
		if cmd = m.moveStart(); h.move == nil {
			return cmd
		}
	}
	h.move.p, h.move.x = e.Screen, e.X
	switch {
	case e.Y < 0:
		m.scroll(m.offset() - 1)
	case e.Y >= e.H:
		m.scroll(m.offset() + 1)
	}
	m.aim(ctx.Frame(), cols, st)
	return cmd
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
