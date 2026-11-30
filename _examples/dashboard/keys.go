// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import "bloomfx.dev/bloom/key"

// keys are the example's own bindings, which go on the outermost node, so
// they work wherever the focus is, but in the dialog, which is modal.
type keys struct {
	Restart, Sidebar, Quit key.Binding
}

func defaultKeys() keys {
	return keys{
		Restart: key.New("app.restart", "restart", "enter").WithWeight(1),
		Sidebar: key.New("app.sidebar", "sidebar", "ctrl+b"),
		Quit:    key.New("app.quit", "quit", "q", "ctrl+c").WithWeight(2),
	}
}

// Registered, so a key.Map could rebind them by ID, as from a config file.
var _ = key.Register(defaultKeys())
