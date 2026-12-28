// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package input

import (
	"bloomfx.dev/petals/input/textedit"

	"bloomfx.dev/bloom/key"
)

// TextKeyMap holds the keys that a [Text] handles.
type TextKeyMap struct {
	// Edit holds the keys that move the caret and edit (see
	// [textedit.DefaultKeyMap]).
	Edit textedit.KeyMap
	// Accept accepts the ghost text, while there is any. Edit's Right and
	// LineEnd accept it too when the caret is at the end of the value.
	Accept key.Binding
	// Submit checks the value, and sends a [SubmitMsg] if it's valid.
	Submit key.Binding
	// Clear empties a [Text.Clearable] input that has a value.
	Clear key.Binding
}

// DefaultTextKeyMap returns the default editing keys, with tab to accept
// ghost text, enter to submit, and esc to clear.
func DefaultTextKeyMap() TextKeyMap {
	return TextKeyMap{
		Edit:   textedit.DefaultKeyMap(),
		Accept: key.New("input.accept", "accept", "tab"),
		Submit: key.New("input.submit", "submit", "enter"),
		Clear:  key.New("input.clear", "clear", "esc"),
	}
}

// Registering the keys lets a [key.Map] recognize the input's IDs.
var _ = key.Register(DefaultTextKeyMap())

// AreaKeyMap holds the keys that an [Area] handles.
type AreaKeyMap struct {
	// Edit holds the keys that move the caret and edit, including enter to
	// start a new line (see [textedit.DefaultKeyMap]).
	Edit textedit.KeyMap
	// Submit checks the value, and sends a [SubmitMsg] if it's valid. It comes
	// before Edit's keys. If it's bound to enter, enter no longer starts a new
	// line.
	Submit key.Binding
}

// DefaultAreaKeyMap returns the default editing keys, with alt+enter to
// submit. Ctrl+enter submits too, in terminals that can tell it apart from
// enter.
func DefaultAreaKeyMap() AreaKeyMap {
	return AreaKeyMap{
		Edit:   textedit.DefaultKeyMap(),
		Submit: key.New("area.submit", "submit", "alt+enter", "ctrl+enter"),
	}
}

// Registering the keys lets a [key.Map] recognize the area's IDs.
var _ = key.Register(DefaultAreaKeyMap())
