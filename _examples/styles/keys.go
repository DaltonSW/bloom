// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import "bloomfx.dev/bloom/key"

// keys are the app's own bindings, which go on the outermost node.
type keys struct {
	Palette, Depth, Layer, Tone, Quit key.Binding
}

func defaultKeys() keys {
	return keys{
		Palette: key.New("app.palette", "palette", "p"),
		Depth:   key.New("app.depth", "depth", "d"),
		Layer:   key.New("app.layer", "layer", "l"),
		Tone:    key.New("app.tone", "tone", "t"),
		Quit:    key.New("app.quit", "quit", "q", "ctrl+c"),
	}
}

// Registering the bindings lets a key.Map rebind them by ID, for example
// from a config file.
var _ = key.Register(defaultKeys())
