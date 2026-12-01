// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package input

import (
	"bloomfx.dev/petals/input/textedit"

	"bloomfx.dev/bloom/key"
)

// TextKeyMap is the keys a [Text] handles.
type TextKeyMap struct {
	// Edit is the keys that move the caret and edit; see
	// [textedit.DefaultKeyMap].
	Edit textedit.KeyMap
	// Accept takes the ghost text, while there is any. Edit's Right and
	// LineEnd take it too, with the caret at the end of the value.
	Accept key.Binding
	// Submit checks the value, and sends a [SubmitMsg] once it's valid.
	Submit key.Binding
	// Clear empties a [Text.Clearable] input, while it holds a value.
	Clear key.Binding
}

// DefaultTextKeyMap returns the editing keys, tab to accept ghost text, enter
// to submit, and esc to clear.
func DefaultTextKeyMap() TextKeyMap {
	return TextKeyMap{
		Edit:   textedit.DefaultKeyMap(),
		Accept: key.New("input.accept", "accept", "tab"),
		Submit: key.New("input.submit", "submit", "enter"),
		Clear:  key.New("input.clear", "clear", "esc"),
	}
}

// Registered, so a [key.Map] knows the input's IDs.
var _ = key.Register(DefaultTextKeyMap())

// AreaKeyMap is the keys an [Area] handles.
type AreaKeyMap struct {
	// Edit is the keys that move the caret and edit, enter starting a new
	// line; see [textedit.DefaultKeyMap].
	Edit textedit.KeyMap
	// Submit checks the value, and sends a [SubmitMsg] once it's valid. It
	// comes before Edit's keys, so bound to enter, it takes enter from
	// Edit's Newline.
	Submit key.Binding
}

// DefaultAreaKeyMap returns the editing keys, and alt+enter to submit, or
// ctrl+enter in a terminal that tells it apart from enter.
func DefaultAreaKeyMap() AreaKeyMap {
	return AreaKeyMap{
		Edit:   textedit.DefaultKeyMap(),
		Submit: key.New("area.submit", "submit", "alt+enter", "ctrl+enter"),
	}
}

// Registered, so a [key.Map] knows the area's IDs.
var _ = key.Register(DefaultAreaKeyMap())
