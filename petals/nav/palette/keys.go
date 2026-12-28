// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package palette

import "bloomfx.dev/bloom/key"

// KeyMap is the keys of a palette.
type KeyMap struct {
	// Open opens the palette. It is bound on the node that [Model.Attach]
	// wraps, so it works wherever the focus is, unless something takes the
	// key first, such as a text input typing it.
	Open key.Binding
	// Close closes the palette, or on a later page, goes back to the page
	// before. With text in the query, the query's own clear key takes the
	// press first, so the first press clears the text.
	Close key.Binding
	// Back goes back to the page before, or leaves a mode. It works only
	// while the query is empty.
	Back key.Binding
	// Run runs the command under the cursor, or opens its page.
	Run key.Binding
	// Complete completes the title of the command under the cursor in the
	// query. Once the whole title is typed, it opens the command's page, if
	// it has one, so a second press opens the page.
	Complete key.Binding
	// Down and Up move the cursor by one command, and PageDown and PageUp by
	// a page of commands.
	Down, Up, PageDown, PageUp key.Binding
}

// DefaultKeyMap returns the palette's default keys:
//
//   - : opens the palette. It is a [key.Binding.Priority] binding, so it
//     works in a modal layer too.
//   - esc goes back a page, or closes the palette.
//   - backspace goes back a page while the query is empty.
//   - enter runs a command, and tab completes its title.
//   - the arrows, ctrl+n, ctrl+p, pgup and pgdown move the cursor.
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

// Registered so that a [key.Map] knows the palette's IDs.
var _ = key.Register(DefaultKeyMap())
