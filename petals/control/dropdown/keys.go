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

// KeyMap is the keys a [Select] handles: those of its field, and Close,
// its menu's. The keys that move through the options and pick one are the
// collection's, as the list in the menu takes them (see
// [DefaultRowKeyMap]).
type KeyMap struct {
	// Open opens the menu, with the cursor on the value picked.
	Open key.Binding
	// Close closes the menu without picking, putting back the value it
	// previewed.
	Close key.Binding
	// Clear clears the value of a [Select.Clearable] select, while the menu
	// is closed.
	Clear key.Binding
}

// DefaultKeyMap returns enter, space, down and alt+down to open the menu,
// esc to close it, and backspace and delete to clear.
func DefaultKeyMap() KeyMap {
	return KeyMap{
		Open:  key.New("select.open", "open", "enter", "space", "down", "alt+down"),
		Close: key.New("select.close", "restore", "esc"),
		Clear: key.New("select.clear", "clear", "backspace", "delete"),
	}
}

// Registered, so a [key.Map] knows the select's IDs.
var _ = key.Register(DefaultKeyMap())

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
