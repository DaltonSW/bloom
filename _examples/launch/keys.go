// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"strings"

	"bloomfx.dev/bloom/key"
)

// keys are the app's own bindings, which go on the outermost node, so they
// work wherever the focus is. The form's, the tour's and the numbers' are
// in their own files, on their own nodes.
type keys struct {
	Quit key.Binding
}

func defaultKeys() keys {
	return keys{
		// ctrl+c quits even while typing in the input.
		Quit: key.New("app.quit", "quit", "ctrl+c").WithPriority(),
	}
}

// Registered, so a key.Map could rebind them by ID, as from a config file.
var _ = key.Register(defaultKeys())

// hints writes bindings as a line of help, such as "ctrl+t tour · ctrl+p
// pause".
func hints(bs ...key.Binding) string {
	parts := make([]string, len(bs))
	for i, b := range bs {
		parts[i] = b.HelpKey() + " " + b.Label
	}
	return strings.Join(parts, " · ")
}
