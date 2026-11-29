// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import "bloomfx.dev/bloom/key"

// keys are the example's own bindings, which go on the outermost node.
type keys struct {
	Quit key.Binding

	// Tools pick each of tools, in its order.
	Tools [5]key.Binding

	Smaller, Bigger, Rain, Clear, Pause key.Binding
}

func defaultKeys() keys {
	return keys{
		Quit: key.New("app.quit", "quit", "q", "ctrl+c"),
		Tools: [5]key.Binding{
			key.New("app.sand", "sand", "1"),
			key.New("app.water", "water", "2"),
			key.New("app.stone", "stone", "3"),
			key.New("app.lava", "lava", "4"),
			key.New("app.eraser", "eraser", "5"),
		},
		Smaller: key.New("app.brush-smaller", "smaller brush", "["),
		Bigger:  key.New("app.brush-bigger", "bigger brush", "]"),
		Rain:    key.New("app.rain", "rain", "r"),
		Clear:   key.New("app.clear", "clear", "c"),
		Pause:   key.New("app.pause", "pause", "space"),
	}
}

// Registered, so a key.Map could rebind them by ID, as from a config file.
var _ = key.Register(defaultKeys())
