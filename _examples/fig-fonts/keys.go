// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import "bloomfx.dev/bloom/key"

// keys are the app's own bindings, which go on the outermost node. The
// footer lists them, each pair as one.
type keys struct {
	PrevFont, NextFont   key.Binding
	PrevPaint, NextPaint key.Binding
	Quit                 key.Binding
}

func defaultKeys() keys {
	return keys{
		PrevFont:  key.New("app.prevfont", "previous font", "up", "k").WithHelp("↑"),
		NextFont:  key.New("app.nextfont", "next font", "down", "j").WithHelp("↓"),
		PrevPaint: key.New("app.prevpaint", "previous paint", "left", "h").WithHelp("←"),
		NextPaint: key.New("app.nextpaint", "next paint", "right", "l").WithHelp("→"),
		Quit:      key.New("app.quit", "quit", "q", "ctrl+c"),
	}
}

// Registered, so a key.Map could rebind them by ID, as from a config file.
var _ = key.Register(defaultKeys())
