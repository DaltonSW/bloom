// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"strings"

	"bloomfx.dev/bloom/key"
)

// keys are the app's own bindings, which go on the outermost node. The
// dialog is modal, so while it is open only quit, a priority binding,
// reaches past it; the dialog's own are in dialog.go.
type keys struct {
	Next, Prev, Backdrop, Dialog, Pause, Quit key.Binding
}

func defaultKeys() keys {
	return keys{
		Next:     key.New("app.next", "screen backdrop", "tab", "right", "l", "down", "j"),
		Prev:     key.New("app.prev", "previous screen backdrop", "shift+tab", "left", "h", "up", "k"),
		Backdrop: key.New("app.backdrop", "dialog backdrop", "b"),
		Dialog:   key.New("app.dialog", "dialog", "d"),
		Pause:    key.New("app.pause", "pause", "space"),
		Quit:     key.New("app.quit", "quit", "q", "ctrl+c").WithPriority(),
	}
}

// Registered, so a key.Map could rebind them by ID, as from a config file.
var _ = key.Register(defaultKeys())

// hints writes bindings as a line of help, such as "d: dialog · q: quit".
func hints(bs ...key.Binding) string {
	parts := make([]string, len(bs))
	for i, b := range bs {
		parts[i] = b.HelpKey() + ": " + b.Label
	}
	return strings.Join(parts, " · ")
}
