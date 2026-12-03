// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package collection

import (
	"slices"
	"strings"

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
	// MoveUp and MoveDown move the item under the cursor past its sibling
	// before or after it, and in a tree, Outdent moves it out of its parent,
	// after it, and Indent into the branch before it, last, with items that
	// can be moved (see [Model.Movable]).
	MoveUp, MoveDown, Outdent, Indent key.Binding
}

// DefaultKeyMap returns the arrows, j and k, and ctrl+n and ctrl+p to move,
// the usual paging keys, right and left (l and h) to expand and collapse,
// enter to activate, space to select, shift with a move to mark a range,
// ctrl+a to mark all, esc to clear the selection, and alt with an arrow to
// move items that can be moved. Short help shows up
// and down as one hint, "↑↓ move", first, and leaves the paging keys and
// those of a multiple selection but space to full help (see
// [key.Binding.Group], [key.Binding.Order] and [key.Binding.Secondary]).
func DefaultKeyMap() KeyMap {
	return KeyMap{
		Up:             key.New("collection.up", "up", "up", "k", "ctrl+p").WithHelp("↑/k").WithGroup("move").WithOrder(-1),
		Down:           key.New("collection.down", "down", "down", "j", "ctrl+n").WithHelp("↓/j").WithGroup("move").WithOrder(-1),
		PageUp:         key.New("collection.page-up", "page up", "pgup").WithSecondary(),
		PageDown:       key.New("collection.page-down", "page down", "pgdown").WithSecondary(),
		Home:           key.New("collection.home", "first", "home").WithSecondary(),
		End:            key.New("collection.end", "last", "end").WithSecondary(),
		Expand:         key.New("collection.expand", "expand", "right", "l").WithHelp("→/l"),
		Collapse:       key.New("collection.collapse", "collapse", "left", "h").WithHelp("←/h"),
		Activate:       key.New("collection.activate", "open", "enter"),
		Toggle:         key.New("collection.toggle", "select", "space"),
		ExtendUp:       key.New("collection.extend-up", "select up", "shift+up").WithSecondary(),
		ExtendDown:     key.New("collection.extend-down", "select down", "shift+down").WithSecondary(),
		ExtendHome:     key.New("collection.extend-home", "select to first", "shift+home").WithSecondary(),
		ExtendEnd:      key.New("collection.extend-end", "select to last", "shift+end").WithSecondary(),
		SelectAll:      key.New("collection.select-all", "select all", "ctrl+a").WithSecondary(),
		ClearSelection: key.New("collection.clear-selection", "select none", "esc").WithSecondary(),
		MoveUp:         key.New("collection.move-up", "move up", "alt+up").WithSecondary(),
		MoveDown:       key.New("collection.move-down", "move down", "alt+down").WithSecondary(),
		Outdent:        key.New("collection.outdent", "move out", "alt+left").WithSecondary(),
		Indent:         key.New("collection.indent", "move in", "alt+right").WithSecondary(),
	}
}

// Typing returns km for while something above the rows takes what's typed,
// such as a filter: only the keys that move the cursor and mark a range, and
// of them only those that don't type, so letters, spaces, home and end, and
// enter and esc go to what types, and the arrows still move the cursor.
func (km KeyMap) Typing() KeyMap {
	for _, b := range []*key.Binding{&km.Up, &km.Down, &km.PageUp, &km.PageDown, &km.ExtendUp, &km.ExtendDown} {
		*b = untyped(*b)
	}
	for _, b := range []*key.Binding{
		&km.Home, &km.End, &km.Expand, &km.Collapse, &km.Activate, &km.Toggle,
		&km.ExtendHome, &km.ExtendEnd, &km.SelectAll, &km.ClearSelection,
		&km.MoveUp, &km.MoveDown, &km.Outdent, &km.Indent,
	} {
		*b = b.WithDisabled(true)
	}
	return km
}

// untyped is b without the keys that type, and its help without them too,
// such as "↑/k" without k.
func untyped(b key.Binding) key.Binding {
	var gone []string
	keys := slices.DeleteFunc(slices.Clone(b.Keys), func(k string) bool {
		if key.TypesText(k) {
			gone = append(gone, k)
			return true
		}
		return false
	})
	if b.Help != "" && len(gone) > 0 {
		parts := slices.DeleteFunc(strings.Split(b.Help, "/"), func(p string) bool { return slices.Contains(gone, p) })
		b.Help = strings.Join(parts, "/")
	}
	return b.WithKeys(keys...)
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
	if m.movable {
		can := func() bool { _, ok := m.movableRow(); return ok }
		hs = append(hs,
			do(km.MoveUp, func() tea.Cmd { return m.shift(-1) }).When(can),
			do(km.MoveDown, func() tea.Cmd { return m.shift(1) }).When(can),
		)
		if !m.flat {
			hs = append(hs, do(km.Outdent, m.outdent).When(can), do(km.Indent, m.indent).When(can))
		}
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
// which tells how many rows are in sight, and reports whether it used msg.
// A program that routes keys with [bloom.Root.Key] doesn't need it: the
// collection's node takes its keys there. It is for a program that routes
// keys itself, and does what [key.Run] does, so a binding rebound to a
// sequence works only through Root.Key.
func (m *Model) Update(msg tea.Msg, f *bloom.Frame) (tea.Cmd, bool) {
	k, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return nil, false
	}
	m.sync(f)
	return key.Run(k, m.handlers(nil)...)
}
