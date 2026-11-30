// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package key is the one key binding type that apps and widgets share. A
// [Binding] gives an action a stable ID, a label, and default keys. Help,
// which-key, menus, the command palette and the footer all read the same
// declarations, and users rebind them by ID.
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
// super. A sequence is keys split by spaces: "g g" or "space f". [Valid]
// checks a key, and [Parse] splits one into its key presses, each a
// [Stroke] of modifiers and a key.
//
// # Showing keys
//
// Keys are written for people to read in one [GlyphSet] for the whole
// program: [Text] ("ctrl+s"), [Symbols] ("⌃S") or [Compact] ("^S"), or a set
// of the app's own. [SetGlyphs] changes it, and every widget that shows a
// key follows. [Format] writes a key in it, and a [Kbd] draws keys from a
// style scope, the same way wherever they're shown: as keycaps ([Chips]),
// in brackets ([Brackets]), or bare ([Bare]).
//
// # Routing
//
// Bindings reach the action they run through a [Handler] on a bloom node:
// [Do] runs a function, [Show] only lists the binding, [Func] takes raw key
// presses, as a text input does, [Swallow] takes every key that gets that
// far, and [Captures] says how far ahead of the nodes around it a node takes
// keys. bloom's Root.Key gives a key press to
// the focused node, then to the nodes it is inside, up to the modal layer or
// the root, and Root.Bindings lists what is bound along that path.
//
// [Run] gives a key to one node's handlers outside Root.Key, for the Update
// of a component whose program routes keys itself. It is an escape hatch: it
// knows only that node and that key, so it has no sequences, and nothing
// around the node takes what it leaves.
//
// The package works without that routing too. [Binding.Matches] checks a key
// press in an Update, [Keys] keeps a widget's keymap as an app's [Lookup]
// has it, and [All] lists the bindings of a keymap struct.
//
// # Rebinding
//
// A [Map] holds the user's keys by binding ID, and replaces them everywhere
// that binding is used, so rebinding "listbox.down" rebinds every list. A
// Map knows the IDs given to [Register], so an unknown ID in a config file is
// an error. [Conflicts] finds bindings that take the same key, for a
// rebinding screen to warn about.
package key
