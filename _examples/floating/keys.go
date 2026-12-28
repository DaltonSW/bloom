// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import "bloomfx.dev/bloom/key"

// keys are the app's own bindings. Quit goes on the outermost node, so it
// works wherever the focus is. The others go on the node they act on: the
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

// Registering the bindings lets a key.Map rebind them by ID, for example
// from a config file.
var _ = key.Register(defaultKeys())
