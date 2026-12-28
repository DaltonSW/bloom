// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import "bloomfx.dev/bloom/key"

// keys are the example's own bindings, which go on the outermost node.
type keys struct {
	Quit key.Binding

	// Tools holds the binding that picks each entry of tools, in the same
	// order.
	Tools [5]key.Binding

	Smaller, Bigger, Rain, Clear, Pause key.Binding
}

func defaultKeys() keys {
	return keys{
		Quit: key.New("app.quit", "quit", "q", "ctrl+c").WithWeight(2),
		// The sidebar lists the materials' keys, so short help leaves them
		// out.
		Tools: [5]key.Binding{
			key.New("app.sand", "sand", "1").WithSecondary(),
			key.New("app.water", "water", "2").WithSecondary(),
			key.New("app.stone", "stone", "3").WithSecondary(),
			key.New("app.lava", "lava", "4").WithSecondary(),
			key.New("app.eraser", "eraser", "5").WithSecondary(),
		},
		Smaller: key.New("app.brush-smaller", "smaller brush", "["),
		Bigger:  key.New("app.brush-bigger", "bigger brush", "]"),
		Rain:    key.New("app.rain", "rain", "r").WithWeight(1),
		Clear:   key.New("app.clear", "clear", "c").WithWeight(1),
		Pause:   key.New("app.pause", "pause", "space").WithWeight(1),
	}
}

// Registering the bindings lets a key.Map rebind them by ID, for example from
// a config file.
var _ = key.Register(defaultKeys())
