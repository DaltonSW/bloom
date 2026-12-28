// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package help

import "bloomfx.dev/bloom/key"

// KeyMap is the keys of an [Overlay]. A [Bar] has no keys of its own.
type KeyMap struct {
	// Toggle opens the overlay. It is bound on the node that
	// [Overlay.Attach] wraps, so it works wherever the focus is, unless
	// something takes the key first, such as a text input typing it.
	//
	// Toggle also closes the overlay. If the key types text, such as "?", it
	// closes the overlay only while the filter is empty. Otherwise the
	// filter types it.
	Toggle key.Binding
	// Close closes the overlay. With text in the filter, the filter's own
	// clear key takes the press first, so the first press clears the text.
	Close key.Binding
	// Run closes the overlay and runs the first hint the filter matches.
	Run key.Binding
	// Up, Down, PageUp and PageDown scroll the overlay.
	Up, Down, PageUp, PageDown key.Binding
}

// DefaultKeyMap returns the overlay's default keys. ? opens the overlay,
// esc closes it, enter runs the first match, and the arrows and page keys
// scroll it. ? is a [key.Binding.Priority] binding, so it works in a modal
// layer too.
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

// Registered so that a [key.Map] knows the IDs of help's bindings.
var _ = key.Register(DefaultKeyMap())
