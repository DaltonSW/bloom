// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import "bloomfx.dev/bloom/key"

// keys are the example's own bindings, which go on the outermost node.
// Copy and Quit share ctrl+c: copy works only while there is a selection,
// so ctrl+c quits when there is none.
type keys struct {
	Copy, Clear, Quit key.Binding
}

func defaultKeys() keys {
	return keys{
		Copy:  key.New("app.copy", "copy", "ctrl+c"),
		Clear: key.New("app.clear", "clear selection", "esc"),
		Quit:  key.New("app.quit", "quit", "q", "ctrl+c"),
	}
}

// Registered, so a key.Map could rebind them by ID, as from a config file.
var _ = key.Register(defaultKeys())
