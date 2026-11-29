// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import "bloomfx.dev/bloom/key"

// keys are the app's own bindings. Quit and Settings go on the outermost
// node, so they work wherever the focus is, and Close on the settings
// dialog, a modal layer, which keys stop at. Quit is a priority binding,
// so it reaches past the dialog too.
type keys struct {
	Quit, Settings, Close key.Binding
}

func defaultKeys() keys {
	return keys{
		Quit:     key.New("app.quit", "quit", "q", "ctrl+c").WithPriority(),
		Settings: key.New("app.settings", "settings", "s"),
		Close:    key.New("app.close", "close", "esc"),
	}
}

// Registered, so a key.Map could rebind them by ID, as from a config file.
var _ = key.Register(defaultKeys())
