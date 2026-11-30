// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package help

import "bloomfx.dev/bloom/key"

// KeyMap is the keys of an [Overlay]. A [Bar] has none of its own.
type KeyMap struct {
	// Toggle opens the overlay, wherever the focus is, from the node
	// [Overlay.Attach] wraps, unless something takes the key first, such as
	// a text input typing it. It closes the overlay too, but for a key that
	// types text, such as "?", once the filter has text: the filter types
	// it then.
	Toggle key.Binding
	// Close closes the overlay. With text in the filter, the filter's
	// clear key takes it first, so the first press clears the filter.
	Close key.Binding
	// Run closes the overlay and runs the first hint the filter matches.
	Run key.Binding
	// Up, Down, PageUp and PageDown scroll the overlay.
	Up, Down, PageUp, PageDown key.Binding
}

// DefaultKeyMap returns ? to open the overlay, from inside a modal layer
// too, as a [key.Binding.Priority] binding, esc to close it, enter to
// run the first match, and the arrows and page keys to scroll it.
func DefaultKeyMap() KeyMap {
	return KeyMap{
		Toggle:   key.New("help.toggle", "help", "?").WithPriority(),
		Close:    key.New("help.close", "close", "esc"),
		Run:      key.New("help.run", "run first match", "enter"),
		Up:       key.New("help.up", "scroll up", "up").WithGroup("scroll"),
		Down:     key.New("help.down", "scroll down", "down").WithGroup("scroll"),
		PageUp:   key.New("help.page-up", "page up", "pgup").WithSecondary(),
		PageDown: key.New("help.page-down", "page down", "pgdown").WithSecondary(),
	}
}

// Registered, so a [key.Map] knows the help's IDs.
var _ = key.Register(DefaultKeyMap())
