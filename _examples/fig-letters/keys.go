// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import "bloomfx.dev/bloom/key"

// keys are the app's own bindings, which go on the outermost node. The
// footer lists them.
type keys struct {
	Next, Replay, Pause, Quit key.Binding
}

func defaultKeys() keys {
	return keys{
		Next:   key.New("app.next", "next anagram", "space"),
		Replay: key.New("app.replay", "replay title", "i"),
		Pause:  key.New("app.pause", "pause clock", "p"),
		Quit:   key.New("app.quit", "quit", "q", "ctrl+c"),
	}
}

// Registering the bindings lets a key.Map rebind them by ID, for example
// from a config file.
var _ = key.Register(defaultKeys())
