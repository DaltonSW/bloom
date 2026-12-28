// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import "bloomfx.dev/bloom/key"

// keys are the app's own bindings. They go on the outermost node, so they
// work wherever the focus is. Typing goes to the focused input, and tab and
// shift+tab are the root's own focus keys.
type keys struct {
	Quit key.Binding
}

func defaultKeys() keys {
	return keys{
		// This is a priority binding, so it quits from inside an input too.
		Quit: key.New("app.quit", "quit", "esc", "ctrl+c").WithPriority(),
	}
}

// Registering the bindings lets a key.Map rebind them by ID, for example
// from a config file.
var _ = key.Register(defaultKeys())
