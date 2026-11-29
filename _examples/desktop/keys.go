// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import "bloomfx.dev/bloom/key"

// keys are the desktop's own bindings, which go on the outermost node. The
// window manager's go on the window in front.
type keys struct {
	Quit, Logout key.Binding
	// Launch opens the apps, in the order of apps.All.
	Launch [4]key.Binding
}

func defaultKeys() keys {
	return keys{
		Quit:   key.New("app.quit", "quit", "ctrl+c"),
		Logout: key.New("app.logout", "log out", "q"),
		Launch: [4]key.Binding{
			key.New("app.files", "files", "1"),
			key.New("app.notes", "notes", "2"),
			key.New("app.calc", "calculator", "3"),
			key.New("app.settings", "settings", "4"),
		},
	}
}

// Registered, so a key.Map could rebind them by ID, as from a config file.
var _ = key.Register(defaultKeys())
