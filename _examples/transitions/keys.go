// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import "bloomfx.dev/bloom/key"

// keys are the example's own bindings, which go on the outermost node, but
// for Iris and Unfold, which press the buttons they're on. Quit has
// priority, so it reaches past an open dialog, which is modal.
type keys struct {
	Quit, Pause, Iris, Unfold key.Binding
}

func defaultKeys() keys {
	return keys{
		Quit:   key.New("app.quit", "quit", "q", "ctrl+c").WithPriority(),
		Pause:  key.New("app.pause", "pause", "space"),
		Iris:   key.New("app.iris", "iris dialog", "d"),
		Unfold: key.New("app.unfold", "unfold dialog", "u"),
	}
}

// dialogKeys are a dialog's bindings, on its layer.
type dialogKeys struct {
	Close key.Binding
}

func defaultDialogKeys() dialogKeys {
	return dialogKeys{
		Close: key.New("dialog.close", "close", "esc"),
	}
}

// Registered, so a key.Map could rebind them by ID, as from a config file.
var (
	_ = key.Register(defaultKeys())
	_ = key.Register(defaultDialogKeys())
)
