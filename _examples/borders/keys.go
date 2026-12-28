// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import "bloomfx.dev/bloom/key"

// keys are the app's own bindings. They go on the outermost node, so they
// work wherever the pointer is.
type keys struct {
	Quit, Pause key.Binding
}

func defaultKeys() keys {
	return keys{
		Quit:  key.New("app.quit", "quit", "q", "ctrl+c"),
		Pause: key.New("app.pause", "pause", "space"),
	}
}

// Registering the bindings lets a key.Map rebind them by ID, for example
// from a config file.
var _ = key.Register(defaultKeys())
