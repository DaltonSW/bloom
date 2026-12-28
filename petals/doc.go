// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package petals is bloom's library of ready-made widgets, each in a package
// of its category: [bloomfx.dev/petals/collection], the model behind every
// list-like petal, [bloomfx.dev/petals/collection/list], a list to move
// through, filter and pick from, and [bloomfx.dev/petals/collection/tree], a
// tree whose branches expand and read their children as they're asked for,
// [bloomfx.dev/petals/overlay] for what floats over the rest,
// [bloomfx.dev/petals/feedback] for saying how things stand, such as whether
// an action can run, [bloomfx.dev/petals/input] for entering text,
// [bloomfx.dev/petals/control] for choices and actions, such as buttons,
// radio buttons, checkboxes and switches,
// [bloomfx.dev/petals/control/dropdown] for fields that open a menu of
// options, such as a select or a combobox, [bloomfx.dev/petals/nav] for
// moving around a program, such as tabs, [bloomfx.dev/petals/nav/palette],
// a command palette of every action, searchable from one box,
// [bloomfx.dev/petals/help] for the keys that work now, and more to come.
//
// Every petal is drawn from [bloomfx.dev/bloom/style] roles, never colors,
// takes its keys from a [bloomfx.dev/bloom/key] keymap with stable IDs, and
// is placed in a layout like any other bloom child.
//
// # Themes and looks
//
// A petal is drawn with the theme of the program's Root, set once with
// [bloom.WithTheme] and changed with [bloom.Root.SetTheme], on the
// background, or on the theme and layer a box around it gives to what's in
// it, with [bloom.BoxNode.Theme]:
//
//	panel := theme.On(style.Surface)
//	bloom.Box(panel.Box(style.Idle), m.files).Theme(panel)
//
// How it looks is options of its own, such as a button's tone and a list's
// look:
//
//	save := control.NewButton("Save").Tone(style.Primary)
//	files := list.New(items).Look(list.Inverted).Boxed(true)
//
// For a look no option gives, start from the styles a petal's StylesFor
// makes, which are plain structs, and give it those: with Styles, for styles
// that stay as they are, or with StylesFunc, for styles made from the theme
// each time it's drawn:
//
//	save.StylesFunc(func(sc style.Scope) control.ButtonStyles {
//		st := control.ButtonStylesFor(sc, style.Primary, style.Solid)
//		st.Open, st.Close = "‹", "›"
//		return st
//	})
//
// # Messages and keys
//
// Give every message to [bloom.Root.Update] first, then to each petal that
// has an Update, for its own, such as the frames of its animations, or text
// the terminal pastes:
//
//	cmd := m.ui.Update(msg)
//	fcmd, _ := m.files.Update(msg, m.ui.Frame())
//	return m, tea.Batch(cmd, fcmd)
//
// Key presses reach a petal through the Root, which gives them to the
// bindings on the petal's node, so a petal's Update leaves them. A program
// that routes keys itself, without the Root, gives them to the HandleKey of
// the petal that should have them instead:
//
//	case tea.KeyPressMsg:
//		cmd, used := m.files.HandleKey(msg, m.ui.Frame())
//
// [bloom.WithTheme]: https://pkg.go.dev/bloomfx.dev/bloom#WithTheme
// [bloom.Root.SetTheme]: https://pkg.go.dev/bloomfx.dev/bloom#Root.SetTheme
// [bloom.Root.Update]: https://pkg.go.dev/bloomfx.dev/bloom#Root.Update
// [bloom.BoxNode.Theme]: https://pkg.go.dev/bloomfx.dev/bloom#BoxNode.Theme
package petals
