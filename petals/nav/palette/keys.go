// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package palette

import "bloomfx.dev/bloom/key"

// KeyMap is the keys of a palette.
type KeyMap struct {
	// Open opens the palette, wherever the focus is, from the node
	// [Model.Attach] wraps, unless something takes the key first, such as
	// a text input typing it.
	Open key.Binding
	// Close closes the palette. With text in the query, the query's clear
	// key takes it first, so the first press clears it, and on a page, it
	// goes back to the page before.
	Close key.Binding
	// Back goes back to the page before, or leaves a mode, while the query
	// is empty.
	Back key.Binding
	// Run runs the command under the cursor, or opens its page.
	Run key.Binding
	// Complete types the rest of the title of the command under the
	// cursor into the query. With all of it there, it opens the command's
	// page, if it has one, so pressing it again goes on into it.
	Complete key.Binding
	// Down and Up move the cursor through the commands, and PageDown and
	// PageUp a page of them at a time.
	Down, Up, PageDown, PageUp key.Binding
}

// DefaultKeyMap returns : to open the palette, from inside a modal layer
// too, as a [key.Binding.Priority] binding, esc to close it, or go back a
// page, backspace to go back a page with the query empty, enter to run,
// tab to complete, and the arrows, ctrl+n and ctrl+p, and the page keys to move.
func DefaultKeyMap() KeyMap {
	return KeyMap{
		Open:     key.New("palette.open", "commands", ":").WithPriority(),
		Close:    key.New("palette.close", "close", "esc"),
		Back:     key.New("palette.back", "back", "backspace").WithSecondary(),
		Run:      key.New("palette.run", "run", "enter"),
		Complete: key.New("palette.complete", "complete", "tab"),
		Down:     key.New("palette.down", "next", "down", "ctrl+n").WithHelp("↓").WithGroup("select").WithOrder(-1),
		Up:       key.New("palette.up", "previous", "up", "ctrl+p").WithHelp("↑").WithGroup("select").WithOrder(-1),
		PageDown: key.New("palette.page-down", "page down", "pgdown").WithSecondary(),
		PageUp:   key.New("palette.page-up", "page up", "pgup").WithSecondary(),
	}
}

// Registered, so a [key.Map] knows the palette's IDs.
var _ = key.Register(DefaultKeyMap())
