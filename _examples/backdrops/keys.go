// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/petals/nav"
)

// keys are the app's own bindings, which go on the outermost node. The
// dialog is modal, so while it is open only quit, a priority binding,
// reaches past it; the dialog's own are in dialog.go, and the screen's
// tabs' in screenKeys.
type keys struct {
	Backdrop, Dialog, Pause, Quit key.Binding
}

func defaultKeys() keys {
	return keys{
		Backdrop: key.New("app.backdrop", "dialog backdrop", "b"),
		Dialog:   key.New("app.dialog", "dialog", "d"),
		Pause:    key.New("app.pause", "pause", "space"),
		Quit:     key.New("app.quit", "quit", "q", "ctrl+c").WithPriority().WithWeight(1),
	}
}

// Registered, so a key.Map could rebind them by ID, as from a config file.
var _ = key.Register(defaultKeys())

// screenKeys are the keys of the screen's backdrops' tabs: tab and the
// arrows go round them, wherever the focus is, and the rest are off.
func screenKeys() nav.TabsKeyMap {
	km := nav.DefaultTabsKeyMap().FocusedOnly()
	km.Next = km.Next.WithKeys("tab", "right", "l", "down", "j").WithGroup("").WithDisabled(false)
	km.Next.Label = "screen backdrop"
	// Going back goes without saying, as tab's goes on.
	km.Prev = km.Prev.WithKeys("shift+tab", "left", "h", "up", "k").WithGroup("").WithSecondary().WithDisabled(false)
	km.Prev.Label = "previous screen backdrop"
	return km
}
