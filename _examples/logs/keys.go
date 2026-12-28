// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import "bloomfx.dev/bloom/key"

// keys are the app's own bindings, which go on the outermost node. The
// log's are in logview.go.
type keys struct {
	Pause, Copy, Quit key.Binding
}

func defaultKeys() keys {
	return keys{
		Pause: key.New("app.pause", "pause", "p"),
		// ctrl+c copies the selection, or quits when there is none.
		Copy: key.New("app.copy", "copy", "ctrl+c").WithSecondary(),
		Quit: key.New("app.quit", "quit", "q").WithWeight(2),
	}
}

// Registering the bindings lets a key.Map rebind them by ID, for example from
// a config file.
var _ = key.Register(defaultKeys())
