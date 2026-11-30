// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import "bloomfx.dev/bloom/key"

// keys are the example's own bindings, which go on the outermost node, so
// they work anywhere. Copy and Quit have priority, so they
// reach past the dialog, which is modal, and past the note while it types:
// ctrl+c copies the selection there, or quits when there is none. The
// note captures text, so "q" there types it.
type keys struct {
	Copy, Quit, SelectAll, List, Type, AutoCopy, Dialog, Clear key.Binding
}

func defaultKeys() keys {
	return keys{
		Copy:      key.New("app.copy", "copy", "ctrl+c").WithPriority().WithWeight(2),
		Quit:      key.New("app.quit", "quit", "q", "ctrl+c").WithPriority().WithWeight(2),
		SelectAll: key.New("app.select-all", "all", "ctrl+a").WithWeight(1),
		List:      key.New("app.list", "list", "l"),
		Type:      key.New("app.type", "type", "i"),
		AutoCopy:  key.New("app.auto-copy", "auto-copy", "a"),
		Dialog:    key.New("app.dialog", "dialog", "d"),
		Clear:     key.New("app.clear", "clear", "esc").WithSecondary(),
	}
}

// Registered, so a key.Map could rebind them by ID, as from a config file.
var _ = key.Register(defaultKeys())
