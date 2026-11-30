// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package control

import "bloomfx.dev/bloom/key"

// KeyMap is the keys a [Button] handles while it has focus. The key that
// presses it from anywhere, shown on it, is its own: see [Button.Key].
type KeyMap struct {
	// Press presses the button, or holds it, for one that's held to
	// confirm.
	Press key.Binding
}

// DefaultKeyMap returns enter and space to press.
func DefaultKeyMap() KeyMap {
	return KeyMap{
		Press: key.New("button.press", "press", "enter", "space"),
	}
}

// Registered, so a [key.Map] knows the button's IDs.
var _ = key.Register(DefaultKeyMap())
