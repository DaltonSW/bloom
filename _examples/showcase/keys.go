// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import "bloomfx.dev/bloom/key"

// keys are the example's own bindings, which go on the outermost node, so
// they work wherever the pointer is.
type keys struct {
	NextTint, PrevTint, Quit key.Binding
}

func defaultKeys() keys {
	return keys{
		NextTint: key.New("app.next-tint", "tint", "t"),
		PrevTint: key.New("app.prev-tint", "previous tint", "T").WithSecondary(), // t's other way goes without saying
		Quit:     key.New("app.quit", "quit", "q", "ctrl+c").WithWeight(1),
	}
}

// Registered, so a key.Map could rebind them by ID, as from a config file.
var _ = key.Register(defaultKeys())
