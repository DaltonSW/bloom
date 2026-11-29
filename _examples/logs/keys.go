// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"strings"

	"bloomfx.dev/bloom/key"
)

// keys are the app's own bindings, which go on the outermost node. The
// log's are in logview.go.
type keys struct {
	Pause, Copy, Quit key.Binding
}

func defaultKeys() keys {
	return keys{
		Pause: key.New("app.pause", "pause", "p"),
		// ctrl+c copies the selection, or quits when there is none.
		Copy: key.New("app.copy", "copy", "ctrl+c"),
		Quit: key.New("app.quit", "quit", "q"),
	}
}

// Registered, so a key.Map could rebind them by ID, as from a config file.
var _ = key.Register(defaultKeys())

// hint writes bindings as one entry of help: their keys, then label, such
// as "n N matches".
func hint(label string, bs ...key.Binding) string {
	parts := make([]string, 0, len(bs)+1)
	for _, b := range bs {
		parts = append(parts, b.HelpKey())
	}
	return strings.Join(append(parts, label), " ")
}
