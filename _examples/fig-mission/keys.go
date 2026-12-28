// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import "bloomfx.dev/bloom/key"

// keys are the app's own bindings, which go on the outermost node. The
// toast's are in toast.go.
type keys struct {
	Deploy, Quit key.Binding
}

func defaultKeys() keys {
	return keys{
		Deploy: key.New("app.deploy", "deploy", "d"),
		Quit:   key.New("app.quit", "quit", "q", "ctrl+c"),
	}
}

// Registering the bindings lets a key.Map rebind them by ID, for example
// from a config file.
var _ = key.Register(defaultKeys())
