// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"strings"

	"bloomfx.dev/bloom/key"
)

// keys are the tour's bindings, which go on the outermost node.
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

// Registered, so a key.Map could rebind them by ID, as from a config file.
var _ = key.Register(defaultKeys())

// help is the line of hints, made from the bindings, such as "p palette".
func (k keys) help() string {
	var hints []string
	for _, b := range key.All(k) {
		hints = append(hints, b.HelpKey()+" "+b.Label)
	}
	return strings.Join(hints, " · ")
}
