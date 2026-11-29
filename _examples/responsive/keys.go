// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import "bloomfx.dev/bloom/key"

// keys are the app's own bindings, which go on the outermost node.
type keys struct {
	Quit key.Binding
}

func defaultKeys() keys {
	return keys{
		Quit: key.New("app.quit", "quit", "q", "ctrl+c"),
	}
}

// readerKeys are the reader's bindings, which go on the reader: Prev and
// Next pick an article, and the rest scroll it. While the window is too
// small for the reader, it isn't drawn, so they wait.
type readerKeys struct {
	Prev, Next       key.Binding
	Up, Down         key.Binding
	PageUp, PageDown key.Binding
}

func defaultReaderKeys() readerKeys {
	return readerKeys{
		Prev:     key.New("reader.prev", "previous article", "up"),
		Next:     key.New("reader.next", "next article", "down"),
		Up:       key.New("reader.up", "scroll up", "k"),
		Down:     key.New("reader.down", "scroll down", "j"),
		PageUp:   key.New("reader.pageup", "page up", "pgup"),
		PageDown: key.New("reader.pagedown", "page down", "pgdown", "space"),
	}
}

// Registered, each keymap on its own, so a key.Map could rebind them by ID,
// as from a config file.
var (
	_ = key.Register(defaultKeys())
	_ = key.Register(defaultReaderKeys())
)
