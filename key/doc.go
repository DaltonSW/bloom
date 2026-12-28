// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package key defines the key binding type that apps and widgets share. A
// [Binding] gives an action a stable ID, a label, and default keys. Help,
// which-key, menus, the command palette and the footer all read the same
// bindings, and users rebind them by ID.
//
//	type KeyMap struct {
//		Up, Down, Top key.Binding
//	}
//
//	func DefaultKeyMap() KeyMap {
//		return KeyMap{
//			Up:   key.New("listbox.up", "up", "up", "k").WithHelp("↑/k"),
//			Down: key.New("listbox.down", "down", "down", "j").WithHelp("↓/j"),
//			Top:  key.New("listbox.top", "first", "g g", "home"),
//		}
//	}
//
//	var _ = key.Register(DefaultKeyMap())
//
// # Keys
//
// A key is written as [tea.KeyPressMsg.String] writes it: "ctrl+s", "enter",
// "G", "space". Modifiers come in the order ctrl, alt, shift, meta, hyper,
// super. A sequence is several keys separated by spaces, such as "g g" or
// "space f". [Valid] checks a key or sequence. [Parse] splits one into its
// key presses, each a [Stroke] with modifiers and a key.
//
// # Showing keys
//
// The whole program shows keys to people in one [GlyphSet]. It is [Text]
// ("ctrl+s"), [Symbols] ("⌃S"), [Compact] ("^S"), or a set that the app
// defines. [SetGlyphs] changes it, and every widget that shows a
// key follows.
//
// [Format] writes a key in the program's glyphs. A [Kbd] draws keys with
// styles from a style scope, so that they look the same everywhere: as
// keycaps ([Chips]), in brackets ([Brackets]), or bare ([Bare]).
//
// # Routing
//
// A [Handler] on a bloom node connects a binding to the action it runs:
//
//   - [Do] runs a function.
//   - [Show] only lists the binding.
//   - [Func] receives raw key presses, for example for a text input.
//   - [Swallow] takes every key that reaches it.
//   - [Captures] sets which keys the node takes before the nodes around it.
//
// bloom's Root.Key gives a key press to the focused node, then to each node
// around it, up to the modal layer or the root. Root.Bindings lists what is
// bound along that path.
//
// [Run] gives a key to one node's handlers without Root.Key. Use it in a
// component whose program routes keys itself. It knows only that node and
// that key, so it can't match sequences, and no other node takes a key that
// the node leaves.
//
// The package also works without that routing. [Binding.Matches] checks a
// key press in an Update. [Keys] holds a widget's keymap with an app's
// [Lookup] applied to it. [All] lists the bindings of a keymap struct.
//
// # Rebinding
//
// A [Map] holds the user's keys by binding ID. It replaces a binding's keys
// everywhere that binding is used, so rebinding "listbox.down" rebinds every
// list. A Map knows the IDs given to [Register], so an unknown ID in a
// config file is an error. [Conflicts] finds bindings that take the same
// key, so that a rebinding screen can warn about them.
package key
