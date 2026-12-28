// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import "bloomfx.dev/bloom/key"

// keys are the app's own bindings. Quit and Pause go on the outermost node.
// Iris and Unfold go on the buttons they press. Quit is a priority binding,
// so it works even while a dialog, which is modal, is open.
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

// dialogKeys are a dialog's bindings, which go on its layer.
type dialogKeys struct {
	Close key.Binding
}

func defaultDialogKeys() dialogKeys {
	return dialogKeys{
		Close: key.New("dialog.close", "close", "esc"),
	}
}

// Registering the bindings lets a key.Map rebind them by ID, for example
// from a config file.
var (
	_ = key.Register(defaultKeys())
	_ = key.Register(defaultDialogKeys())
)
