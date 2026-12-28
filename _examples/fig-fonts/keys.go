// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import "bloomfx.dev/bloom/key"

// keys are the app's own bindings, which go on the outermost node. The
// footer, a help bar, lists them, with each previous and next pair as
// one hint.
type keys struct {
	PrevFont, NextFont   key.Binding
	PrevPaint, NextPaint key.Binding
	Quit                 key.Binding
}

func defaultKeys() keys {
	return keys{
		PrevFont:  key.New("app.prevfont", "previous font", "up", "k").WithHelp("↑").WithGroup("font"),
		NextFont:  key.New("app.nextfont", "next font", "down", "j").WithHelp("↓").WithGroup("font"),
		PrevPaint: key.New("app.prevpaint", "previous paint", "left", "h").WithHelp("←").WithGroup("paint"),
		NextPaint: key.New("app.nextpaint", "next paint", "right", "l").WithHelp("→").WithGroup("paint"),
		Quit:      key.New("app.quit", "quit", "q", "ctrl+c"),
	}
}

// Registering the bindings lets a key.Map rebind them by ID, for example
// from a config file.
var _ = key.Register(defaultKeys())
