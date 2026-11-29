// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"strings"

	"bloomfx.dev/bloom/key"
)

// appKeys are the app's own bindings, on the outermost node. Quit is a
// priority binding, so it works past the code view and search, which are
// modal layers that keep other keys from the nodes beneath them. Search
// captures text, so "q" still types there, while ctrl+c quits.
type appKeys struct {
	Quit, Close key.Binding
}

func defaultAppKeys() appKeys {
	return appKeys{
		Quit:  key.New("app.quit", "quit", "q", "ctrl+c").WithPriority(),
		Close: key.New("app.close", "quit", "esc"), // while there's nothing to show
	}
}

var _ = key.Register(defaultAppKeys())

// treeKeys are the tree's bindings.
type treeKeys struct {
	Up, Down, PageUp, PageDown, First, Last key.Binding
	In, Back, Open, Search                  key.Binding
}

func defaultTreeKeys() treeKeys {
	return treeKeys{
		Up:       key.New("tree.up", "up", "up", "k").WithHelp("↑"),
		Down:     key.New("tree.down", "down", "down", "j").WithHelp("↓"),
		PageUp:   key.New("tree.pageup", "page up", "pgup"),
		PageDown: key.New("tree.pagedown", "page down", "pgdown"),
		First:    key.New("tree.first", "first", "home", "g"),
		Last:     key.New("tree.last", "last", "end", "G"),
		In:       key.New("tree.in", "walk in", "right", "l").WithHelp("→"),
		Back:     key.New("tree.back", "walk back", "left", "h", "backspace").WithHelp("←"),
		Open:     key.New("tree.open", "code", "enter", "space"),
		Search:   key.New("tree.search", "search", "/"),
	}
}

var _ = key.Register(defaultTreeKeys())

// codeKeys are the code view's bindings.
type codeKeys struct {
	Up, Down, PageUp, PageDown, First, Last key.Binding
	In, Back, Switch, Close, Search         key.Binding
}

func defaultCodeKeys() codeKeys {
	return codeKeys{
		Up:       key.New("code.up", "up", "up", "k").WithHelp("↑"),
		Down:     key.New("code.down", "down", "down", "j").WithHelp("↓"),
		PageUp:   key.New("code.pageup", "scroll up", "pgup"),
		PageDown: key.New("code.pagedown", "scroll down", "pgdown"),
		First:    key.New("code.first", "first", "home", "g"),
		Last:     key.New("code.last", "last", "end", "G"),
		In:       key.New("code.in", "walk in", "enter", "space", "right", "l"),
		Back:     key.New("code.back", "back", "left", "h", "backspace").WithHelp("←"),
		Switch:   key.New("code.switch", "callers", "tab", "shift+tab"),
		Close:    key.New("code.close", "tree", "esc"),
		Search:   key.New("code.search", "search", "/"),
	}
}

var _ = key.Register(defaultCodeKeys())

// searchKeys are the search dialog's bindings, besides the query it types.
type searchKeys struct {
	Up, Down, Pick, Clear, Close key.Binding
}

func defaultSearchKeys() searchKeys {
	return searchKeys{
		Up:    key.New("search.up", "up", "up", "ctrl+p", "shift+tab"),
		Down:  key.New("search.down", "down", "down", "ctrl+n", "tab"),
		Pick:  key.New("search.pick", "jump to", "enter"),
		Clear: key.New("search.clear", "clear", "ctrl+u"),
		Close: key.New("search.close", "close", "esc"),
	}
}

var _ = key.Register(defaultSearchKeys())

// keys are every scope's bindings, which the model keeps.
type keys struct {
	app    appKeys
	tree   treeKeys
	code   codeKeys
	search searchKeys
}

func defaultKeys() keys {
	return keys{defaultAppKeys(), defaultTreeKeys(), defaultCodeKeys(), defaultSearchKeys()}
}

// hint is a key hint in the footer: keys, then what they do.
type hint struct{ keys, label string }

// hintOf is the hint of b, by its help key and its label.
func hintOf(b key.Binding) hint { return hint{b.HelpKey(), b.Label} }

// hintFor is a hint of the help keys of bs together, as "↑↓", doing what
// label says.
func hintFor(label string, bs ...key.Binding) hint {
	ks := make([]string, len(bs))
	for i, b := range bs {
		ks[i] = b.HelpKey()
	}
	return hint{strings.Join(ks, ""), label}
}
