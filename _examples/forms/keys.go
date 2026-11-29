// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import "bloomfx.dev/bloom/key"

// keys are the app's own bindings. Quit goes on the outermost node, as a
// priority binding, so it works while typing and past the dialogs, which
// are modal layers that keys stop at. Close goes on each dialog.
type keys struct {
	Quit, Close key.Binding
}

func defaultKeys() keys {
	return keys{
		Quit:  key.New("app.quit", "quit", "ctrl+c").WithPriority(),
		Close: key.New("app.close", "close", "esc"),
	}
}

// Registered, so a key.Map could rebind them by ID, as from a config file.
var _ = key.Register(defaultKeys())
