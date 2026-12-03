// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package toast

import "bloomfx.dev/bloom/key"

// KeyMap is a [Stack]'s bindings. Focus works wherever the focus is, while
// a toast shows; the rest work while a toast has the focus. Each toast's
// actions bring keys of their own: see [Action].
type KeyMap struct {
	// Focus moves the focus to the newest toast, to act on it, or back to
	// where it was. It takes the model's focus: see [Stack.Focus].
	Focus key.Binding
	// Up and Down move the focus to the toast above or below.
	Up, Down key.Binding
	// Act runs the focused toast's first action.
	Act key.Binding
	// Dismiss dismisses the focused toast, moving the focus to the next.
	Dismiss key.Binding
	// Leave gives the focus back to where it was.
	Leave key.Binding
}

// DefaultKeyMap returns alt+t to focus the toasts, as sonner has it, the
// arrows, and j and k, to move between them, enter to act, x or delete to
// dismiss, and esc to leave.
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

// Registered, so a [key.Map] knows the stack's IDs.
var _ = key.Register(DefaultKeyMap())
