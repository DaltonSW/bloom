// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import "bloomfx.dev/bloom/key"

// keys are the example's own bindings, on the outermost node. The text's node
// is inside it, so the text's bindings come first, and a chord that they
// don't use comes here. The clipboard's bindings are here because they go
// through the Root, which flashes the copied text.
type keys struct {
	SelectAll, Copy, Cut, Paste, Clear key.Binding
	Save, Quit                         key.Binding
}

func defaultKeys() keys {
	return keys{
		SelectAll: key.New("app.select-all", "all", "ctrl+a"),
		Copy:      key.New("app.copy", "copy", "ctrl+c").WithWeight(1),
		Cut:       key.New("app.cut", "cut", "ctrl+x").WithWeight(1),
		Paste:     key.New("app.paste", "paste", "ctrl+v").WithWeight(1),
		Clear:     key.New("app.clear", "clear selection", "esc").WithSecondary(),
		Save:      key.New("app.save", "save", "ctrl+s").WithSecondary(),
		// ctrl+c also quits, but only when nothing is selected to copy.
		Quit: key.New("app.quit", "quit", "ctrl+q", "ctrl+c").WithWeight(2),
	}
}

// Registering the bindings lets a key.Map rebind them by ID, for example from
// a config file.
var _ = key.Register(defaultKeys())
