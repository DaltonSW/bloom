// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import "bloomfx.dev/bloom/key"

// keys are the example's own bindings. Quit goes on the outermost node, so
// it works wherever the focus is, and the rest on what they move: the
// list's on the list, and the completions' on the command line.
type keys struct {
	Quit     key.Binding
	PageUp   key.Binding
	PageDown key.Binding
	Up       key.Binding
	Down     key.Binding
	Accept   key.Binding
}

func defaultKeys() keys {
	return keys{
		Quit:     key.New("app.quit", "quit", "ctrl+c").WithPriority(),
		PageUp:   key.New("tasks.pageup", "scroll up", "pgup"),
		PageDown: key.New("tasks.pagedown", "scroll down", "pgdown"),
		Up:       key.New("complete.up", "previous", "up"),
		Down:     key.New("complete.down", "next", "down"),
		Accept:   key.New("complete.accept", "accept", "tab", "enter"),
	}
}

// Registered, so a key.Map could rebind them by ID, as from a config file.
var _ = key.Register(defaultKeys())
