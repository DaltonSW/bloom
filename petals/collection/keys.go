// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package collection

import (
	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	tea "charm.land/bubbletea/v2"
)

// KeyMap is the keys a [Model] handles. A collection binds only those for
// what it is: a tree's keys for a tree, and the selection's for its
// selection mode.
type KeyMap struct {
	Up, Down, PageUp, PageDown, Home, End key.Binding
	// Expand expands the branch under the cursor, or moves into it once
	// it's expanded; Collapse collapses it, or moves to the parent.
	Expand, Collapse key.Binding
	// Activate activates the item under the cursor.
	Activate key.Binding
	// Toggle selects the item under the cursor, or in a multiple
	// selection, marks it or takes its mark off.
	Toggle key.Binding
	// ExtendUp, ExtendDown, ExtendHome and ExtendEnd move the cursor and
	// mark every item from where marking started, in a multiple selection.
	ExtendUp, ExtendDown, ExtendHome, ExtendEnd key.Binding
	// SelectAll marks every item shown, and ClearSelection selects none.
	SelectAll, ClearSelection key.Binding
}

// DefaultKeyMap returns the arrows, j and k, and ctrl+n and ctrl+p to move,
// the usual paging keys, right and left (l and h) to expand and collapse,
// enter to activate, space to select, shift with a move to mark a range,
// ctrl+a to mark all, and esc to clear the selection.
func DefaultKeyMap() KeyMap {
	return KeyMap{
		Up:             key.New("collection.up", "up", "up", "k", "ctrl+p").WithHelp("↑/k"),
		Down:           key.New("collection.down", "down", "down", "j", "ctrl+n").WithHelp("↓/j"),
		PageUp:         key.New("collection.page-up", "page up", "pgup"),
		PageDown:       key.New("collection.page-down", "page down", "pgdown"),
		Home:           key.New("collection.home", "first", "home"),
		End:            key.New("collection.end", "last", "end"),
		Expand:         key.New("collection.expand", "expand", "right", "l").WithHelp("→/l"),
		Collapse:       key.New("collection.collapse", "collapse", "left", "h").WithHelp("←/h"),
		Activate:       key.New("collection.activate", "open", "enter"),
		Toggle:         key.New("collection.toggle", "select", "space"),
		ExtendUp:       key.New("collection.extend-up", "select up", "shift+up"),
		ExtendDown:     key.New("collection.extend-down", "select down", "shift+down"),
		ExtendHome:     key.New("collection.extend-home", "select to first", "shift+home"),
		ExtendEnd:      key.New("collection.extend-end", "select to last", "shift+end"),
		SelectAll:      key.New("collection.select-all", "select all", "ctrl+a"),
		ClearSelection: key.New("collection.clear-selection", "select none", "esc"),
	}
}

// Registered, so a [key.Map] knows the collection's IDs.
var _ = key.Register(DefaultKeyMap())

// handlers are the collection's key bindings, for its node, syncing with
// the frame on screen, as frame finds it, before each runs.
func (m *Model) handlers(frame func() *bloom.Frame) []key.Handler {
	km := m.keys.Get()
	do := func(b key.Binding, fn func() tea.Cmd) key.Handler {
		return key.Do(b, func() tea.Cmd {
			if frame != nil {
				m.sync(frame())
			}
			return fn()
		})
	}
	some := func() bool { return m.count() > 0 }
	hs := []key.Handler{
		do(km.Up, func() tea.Cmd { return m.Step(-1) }).When(some),
		do(km.Down, func() tea.Cmd { return m.Step(1) }).When(some),
		do(km.PageUp, func() tea.Cmd { return m.Step(-m.Page()) }).When(some),
		do(km.PageDown, func() tea.Cmd { return m.Step(m.Page()) }).When(some),
		do(km.Home, m.Home).When(some),
		do(km.End, m.End).When(some),
		do(km.Activate, m.Activate).When(func() bool {
			return m.cur >= 0 && m.cur < m.count() && m.selectable(m.cur)
		}),
	}
	// Only the keys for what the collection is: a tree's for a tree, and a
	// selection's for a selection, so help lists no more than can work.
	if !m.flat {
		hs = append(hs, do(km.Expand, m.Expand).When(some), do(km.Collapse, m.Collapse).When(some))
	}
	if m.mode != SelectNone {
		hs = append(hs, do(km.Toggle, m.Toggle).When(func() bool {
			return m.cur >= 0 && m.cur < m.count() && m.selectable(m.cur)
		}))
	}
	if m.mode == SelectMultiple {
		hs = append(hs,
			do(km.ExtendUp, func() tea.Cmd { return m.extend(func() tea.Cmd { return m.Step(-1) }) }).When(some),
			do(km.ExtendDown, func() tea.Cmd { return m.extend(func() tea.Cmd { return m.Step(1) }) }).When(some),
			do(km.ExtendHome, func() tea.Cmd { return m.extend(m.Home) }).When(some),
			do(km.ExtendEnd, func() tea.Cmd { return m.extend(m.End) }).When(some),
			do(km.SelectAll, m.SelectAll).When(some),
			do(km.ClearSelection, m.ClearSelection).When(func() bool { return len(m.selected) > 0 }),
		)
	}
	// The program's own bindings before typing ahead, which takes every
	// letter left.
	hs = append(hs, m.extra...)
	if m.typeahead {
		hs = append(hs, key.Func(func(msg tea.KeyPressMsg) (tea.Cmd, bool) {
			if !key.IsText(msg) || msg.Text == " " {
				return nil, false
			}
			return m.typeAhead(msg.Text)
		}))
	}
	return hs
}

// Update handles the keys of the [KeyMap], given f, the frame on screen,
// which tells how many rows are in sight, for a program that routes keys
// itself rather than with [bloom.Root.Key]. It reports whether it used msg.
func (m *Model) Update(msg tea.Msg, f *bloom.Frame) (tea.Cmd, bool) {
	k, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return nil, false
	}
	m.sync(f)
	for _, h := range m.handlers(nil) {
		if h.IsFunc() {
			if cmd, used := h.Handle(k); used {
				return cmd, true
			}
			continue
		}
		b, _ := h.Binding()
		if !h.Active() || !b.Matches(k) {
			continue
		}
		if cmd, used := h.Run(); used {
			return cmd, true
		}
	}
	return nil, false
}
