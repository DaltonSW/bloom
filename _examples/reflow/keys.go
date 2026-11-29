// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"strings"

	"bloomfx.dev/bloom/key"
)

// keys are the example's bindings, which go on the outermost node.
type keys struct {
	Sidebar, Sort, Ratio, Details, Up, Down, Quit key.Binding
}

func defaultKeys() keys {
	return keys{
		Sidebar: key.New("app.sidebar", "sidebar", "b"),
		Sort:    key.New("app.sort", "sort", "s"),
		Ratio:   key.New("app.ratio", "ratio", "r"),
		Details: key.New("app.details", "details", "d"),
		// Up and down are shown in help as one.
		Up:   key.New("app.up", "select", "up").WithHelp("up,down"),
		Down: key.New("app.down", "select down", "down").WithHidden(),
		Quit: key.New("app.quit", "quit", "q", "ctrl+c"),
	}
}

// Registered, so a key.Map could rebind them by ID, as from a config file.
var _ = key.Register(defaultKeys())

// help is the line of hints, made from the bindings, such as "b sidebar".
func (k keys) help() string {
	var hints []string
	for _, b := range key.All(k) {
		if !b.Hidden {
			hints = append(hints, b.HelpKey()+" "+b.Label)
		}
	}
	return strings.Join(hints, " / ")
}
