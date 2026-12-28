// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import "bloomfx.dev/bloom/key"

// keys are the app's own bindings, which go on the outermost node.
type keys struct {
	Sidebar, Sort, Ratio, Details, Up, Down, Quit key.Binding
}

func defaultKeys() keys {
	return keys{
		Sidebar: key.New("app.sidebar", "sidebar", "b"),
		Sort:    key.New("app.sort", "sort", "s"),
		Ratio:   key.New("app.ratio", "ratio", "r"),
		Details: key.New("app.details", "details", "d"),
		// Help shows up and down as one hint.
		Up:   key.New("app.up", "select", "up").WithHelp("up,down"),
		Down: key.New("app.down", "select down", "down").WithHidden(),
		Quit: key.New("app.quit", "quit", "q", "ctrl+c"),
	}
}

// Registering the bindings lets a key.Map rebind them by ID, for example
// from a config file.
var _ = key.Register(defaultKeys())
