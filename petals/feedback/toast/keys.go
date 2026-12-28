// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package toast

import "bloomfx.dev/bloom/key"

// KeyMap holds a [Stack]'s bindings. Focus works wherever the focus is,
// while a toast shows. The others work only while a toast has the focus. The
// actions of a toast have keys of their own: see [Action].
type KeyMap struct {
	// Focus moves the focus to the newest toast, so the user can act
	// on it, or back to where it was. It needs the model's focus:
	// see [Stack.Focus].
	Focus key.Binding
	// Up and Down move the focus to the toast above or below.
	Up, Down key.Binding
	// Act runs the focused toast's first action, or dismisses the toast if
	// it has none.
	Act key.Binding
	// Dismiss dismisses the focused toast, and moves the focus to the
	// closest one left.
	Dismiss key.Binding
	// Leave gives the focus back to where it was.
	Leave key.Binding
}

// DefaultKeyMap returns the default keys. Alt+t focuses the toasts, which
// is also the key in the sonner toast library. The up and down arrows, or k
// and j, move between the toasts. Enter acts, x or delete dismisses, and
// esc leaves.
func DefaultKeyMap() KeyMap {
	return KeyMap{
		Focus:   key.New("toast.focus", "focus toasts", "alt+t"),
		Up:      key.New("toast.up", "previous toast", "up", "k").WithGroup("move").WithOrder(-1),
		Down:    key.New("toast.down", "next toast", "down", "j").WithGroup("move").WithOrder(-1),
		Act:     key.New("toast.act", "act", "enter"),
		Dismiss: key.New("toast.dismiss", "dismiss", "x", "delete"),
		Leave:   key.New("toast.leave", "leave toasts", "esc"),
	}
}

// Registered so that a [key.Map] knows the IDs of the stack's bindings.
var _ = key.Register(DefaultKeyMap())
