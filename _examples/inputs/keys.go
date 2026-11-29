// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import "bloomfx.dev/bloom/key"

// keys are the example's own bindings, which go on the outermost node, so
// they work wherever the focus is. Typing goes to the focused input, and
// tab and shift+tab are the root's focus keys.
type keys struct {
	Quit key.Binding
}

func defaultKeys() keys {
	return keys{
		// A priority binding, so it quits from inside an input too.
		Quit: key.New("app.quit", "quit", "esc", "ctrl+c").WithPriority(),
	}
}

// Registered, so a key.Map could rebind them by ID, as from a config file.
var _ = key.Register(defaultKeys())
