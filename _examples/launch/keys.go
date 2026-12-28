// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import "bloomfx.dev/bloom/key"

// keys are the app's own bindings, which go on the outermost node, so they
// work wherever the focus is. The bindings of the form, the tour and the
// numbers are in those components' files.
type keys struct {
	Quit key.Binding
}

func defaultKeys() keys {
	return keys{
		// ctrl+c quits even while typing in the input.
		Quit: key.New("app.quit", "quit", "ctrl+c").WithPriority().WithSecondary(), // expected, so short help omits it
	}
}

// Registering the bindings lets a key.Map rebind them by ID, for example from
// a config file.
var _ = key.Register(defaultKeys())
