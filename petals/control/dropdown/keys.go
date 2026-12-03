// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package dropdown

import (
	"slices"
	"strings"

	"bloomfx.dev/bloom/key"
	"bloomfx.dev/petals/collection"
)

// SelectKeyMap is the keys a [Select] handles: those of its field, and Close,
// its menu's. The keys that move through the options and pick one are the
// collection's, as the list in the menu takes them (see
// [DefaultRowKeyMap]).
type SelectKeyMap struct {
	// Open opens the menu, with the cursor on the value picked.
	Open key.Binding
	// Close closes the menu without picking, putting back the value it
	// previewed.
	Close key.Binding
	// Clear clears the value of a [Select.Clearable] select, while the menu
	// is closed.
	Clear key.Binding
}

// DefaultSelectKeyMap returns enter, space, down and alt+down to open the menu,
// esc to close it, and backspace and delete to clear.
func DefaultSelectKeyMap() SelectKeyMap {
	return SelectKeyMap{
		Open:  key.New("select.open", "open", "enter", "space", "down", "alt+down"),
		Close: key.New("select.close", "restore", "esc"),
		Clear: key.New("select.clear", "clear", "backspace", "delete"),
	}
}

// Registered, so a [key.Map] knows the select's IDs.
var _ = key.Register(DefaultSelectKeyMap())

// DefaultRowKeyMap returns the keys of the options in an open menu: the
// collection's keys that move, without the letters, which find an option
// by its label, and enter and space to pick. Space goes on what's typed
// while it's being typed, so "New York" can be found.
func DefaultRowKeyMap() collection.KeyMap {
	km := collection.DefaultKeyMap()
	for _, b := range []*key.Binding{&km.Up, &km.Down, &km.PageUp, &km.PageDown, &km.Home, &km.End} {
		*b = untyped(*b)
	}
	km.Activate = km.Activate.WithKeys("enter", "space")
	km.Activate.Label = "pick"
	for _, b := range []*key.Binding{
		&km.Expand, &km.Collapse, &km.Toggle,
		&km.ExtendUp, &km.ExtendDown, &km.ExtendHome, &km.ExtendEnd, &km.SelectAll, &km.ClearSelection,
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

// ComboKeyMap is the keys a [Combo] handles, before those of its text
// input (see [input.TextKeyMap]), which edit what's typed.
type ComboKeyMap struct {
	// Down moves the cursor to the next option, opening the menu if it's
	// closed, and Up to the one before. In a [Combo.GhostOnly] combo, they
	// go through the options that complete what's typed.
	Down, Up key.Binding
	// PageDown and PageUp move the cursor a page of the menu at a time.
	PageDown, PageUp key.Binding
	// Pick picks the option under the cursor, closing the menu. In free
	// text, until the cursor has moved, it takes the text as it is.
	// Without an option to pick, it takes what's typed, and goes on to the
	// input, which submits it.
	Pick key.Binding
	// Accept takes the ghost text of the option under the cursor, picking
	// it, while there is ghost text: with the caret at the end of what's
	// typed.
	Accept key.Binding
	// Close closes the menu, without picking, until what's typed changes.
	Close key.Binding
}

// DefaultComboKeyMap returns down and ctrl+n, up and ctrl+p, and the
// paging keys to move, enter to pick, tab, right and end to take the ghost
// text, and esc to close the menu.
func DefaultComboKeyMap() ComboKeyMap {
	return ComboKeyMap{
		Down:     key.New("combo.down", "next", "down", "ctrl+n"),
		Up:       key.New("combo.up", "previous", "up", "ctrl+p"),
		PageDown: key.New("combo.page-down", "page down", "pgdown").WithHidden(),
		PageUp:   key.New("combo.page-up", "page up", "pgup").WithHidden(),
		Pick:     key.New("combo.pick", "pick", "enter"),
		Accept:   key.New("combo.accept", "accept", "tab", "right", "end").WithHelp("tab"),
		Close:    key.New("combo.close", "close", "esc"),
	}
}

// Registered, so a [key.Map] knows the combo's IDs.
var _ = key.Register(DefaultComboKeyMap())
