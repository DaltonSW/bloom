// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import "bloomfx.dev/bloom/key"

// keys are the app's own bindings, which go on the outermost node. The
// watchlist's are in watchlist.go, and the banner's in banner.go.
type keys struct {
	Pause, Quit key.Binding
}

func defaultKeys() keys {
	return keys{
		Pause: key.New("app.pause", "pause", "space"),
		Quit:  key.New("app.quit", "quit", "q", "ctrl+c").WithWeight(1),
	}
}

// Registered, so a key.Map could rebind them by ID, as from a config file.
var _ = key.Register(defaultKeys())
