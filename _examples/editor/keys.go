// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import "bloomfx.dev/bloom/key"

// keys are the example's own bindings, on the outermost node. The text's
// node is inside it, so its bindings come first, and a chord it doesn't
// bind comes here. The clipboard's are here, as they go through the Root, so
// that what is copied flashes.
type keys struct {
	SelectAll, Copy, Cut, Paste, Clear key.Binding
	Save, Quit                         key.Binding
}

func defaultKeys() keys {
	return keys{
		SelectAll: key.New("app.select-all", "all", "ctrl+a"),
		Copy:      key.New("app.copy", "copy", "ctrl+c"),
		Cut:       key.New("app.cut", "cut", "ctrl+x"),
		Paste:     key.New("app.paste", "paste", "ctrl+v"),
		Clear:     key.New("app.clear", "clear selection", "esc"),
		Save:      key.New("app.save", "save", "ctrl+s"),
		// ctrl+c quits too, when nothing is selected to copy.
		Quit: key.New("app.quit", "quit", "ctrl+q", "ctrl+c"),
	}
}

// Registered, so a key.Map could rebind them by ID, as from a config file.
var _ = key.Register(defaultKeys())
