// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package dropdown holds the fields that open a menu of options. [Select]
// is a field showing a value, which opens a menu to pick another from:
//
//	region := dropdown.New(
//		dropdown.Option[string]{Value: "eu-west-1", Label: "Dublin", Detail: "eu-west-1", Group: "Europe"},
//		dropdown.Option[string]{Value: "eu-central-1", Label: "Frankfurt", Detail: "eu-central-1", Group: "Europe"},
//		dropdown.Option[string]{Value: "ap-northeast-2", Label: "Seoul", Group: "Asia Pacific", Disabled: true, Why: "no quota"},
//	).Label("Region").FocusFrom(&m.focus).OnPreview(m.showRegion)
//
// [Combo] is a text input whose menu suggests the options matching what's
// typed, a combobox, or an autocomplete (see Combos, below):
//
//	service := dropdown.NewCombo(services...).Placeholder("Search services").
//		Recent(5).OnCreate(m.addService).FocusFrom(&m.focus)
//
// What follows is said of a Select, until Combos.
//
// # The menu
//
// The menu floats in a layer of the select's own layout, from
// [bloomfx.dev/petals/overlay], so it hangs past the edges of a dialog the
// select is in, and the program does nothing to show it. It opens below
// the field, at least as wide as it, or above it where there's no room
// below, and is no taller than [MenuStyles] MenuRows rows of options, or
// the room it has, past which they scroll, with a scrollbar beside them,
// or on the menu's line where it has one. [Select.HideScrollbar] leaves it
// out.
//
// Options next to each other with the same [Option.Group] go under its
// heading, and a line goes between one group and the next. An option's
// [Option.Detail] is beside its label, the details lined up in a column,
// and its [Option.Hint] on a line under the options while the cursor is on
// it. A [Option.Disabled] option shows, struck through, with
// [Option.Why] in place of its detail; the cursor can rest on it, but it
// can't be picked. The value picked is checked.
//
//	Region  Paris              ▴
//	          Europe
//	            Dublin     eu-west-1
//	          ✓ Frankfurt  eu-central-1
//	        ▎   Paris      eu-west-3
//	        ────────────────────────────
//	          Asia Pacific
//	            Seoul      ⊘ no quota
//	                       esc restores
//
// # Picking
//
// Enter, space, down or a click opens the menu, with the cursor on the
// value picked. The arrows move the cursor, and enter, space or a click
// picks the option under it, closing the menu. Typing the first letters of
// an option's label moves the cursor to it, opening the menu if it's
// closed, with the letters typed marked on it, and on the menu's top line
// where it has one; space goes on what's being typed, so "New York" can be
// found. [Select.Typeahead] turns it off.
//
// Esc, a click outside the menu, or the focus moving out of it closes it
// without a pick.
//
// [Select.Preview] or [Select.OnPreview] turns on previewing: while the
// menu is open, the field shows the option under the cursor, and the
// select sends a [PreviewMsg] as it changes, so the page can show it too,
// such as a theme: trying a value is free. Closing the menu without a pick
// puts the value back, with a PreviewMsg that says it's Restored, and the
// menu says which key does it.
//
// Picked by the user, the select runs [Select.OnChange], or sends a
// [ChangeMsg], and [Select.OnPreview] for a PreviewMsg. [Select.SetValue],
// [Select.Select] and [Select.Clear] set the value for a program, sending
// nothing.
//
// # The field
//
// [Select.Placeholder] shows while nothing is picked. [Select.Clearable]
// adds a button that clears the value, for a value that's optional, and
// backspace and delete clear it too. [Select.Required] makes the select
// invalid while nothing is picked, with [ErrRequired], which
// [Select.Check] shows under the field.
//
// [Select.Disabled] dims the select and takes it out of the focus order.
// [Select.Status] marks one that can't be changed as
// [bloomfx.dev/petals/feedback] marks an action everywhere: its value
// struck through, its mark in place of the arrow, and why in its tooltip.
// It still takes focus, so the keyboard reaches why, and a key or a click
// that would open it shows why for a while.
//
// # Routing
//
// The field's node has the select's keys, for [bloom.Root.Update] to route
// to it while it has focus, and while the menu is open, it captures every
// key, so the options take the arrows before the nodes around the select
// do, and letters find options before the program's keys run. Give it the
// model's focus with [Select.FocusFrom], and tab and a click move the
// focus to it, and the menu closes as the focus leaves it. Pass the select
// every message, with the frame on screen, after the Root has had it:
//
//	cmd, _ := m.region.Update(msg, m.ui.Frame())
//
// A program that routes keys itself, without the Root, gives them to
// [Select.HandleKey], which handles them as [key.Run] does.
//
// # Keys
//
// The select's own bindings, in [DefaultSelectKeyMap], by ID:
//
//	select.open   enter, space, down, alt+down  open the menu
//	select.close  esc                           close the menu, restoring the value
//	select.clear  backspace, delete             clear a clearable select's value
//
// The options of the open menu take the collection's keys, by its IDs, as
// [DefaultRowKeyMap] sets them (see [Select.RowKeyMap]): up, down, ctrl+p
// and ctrl+n to move, the paging keys, home and end, and
// collection.activate, enter and space, to pick. j and k are left to type.
//
// # Styles
//
// [Select.Look] is how its field is set apart, one of the looks of a text
// input, so a select matches one beside it: a filled [Inset] well, [Boxed]
// in a line with the label on it, an [Underline], or [Inline] with no frame
// at all. For anything else, give [Select.Styles] or [Select.StylesFunc] a
// [SelectStyles], from [SelectStylesFor] a look. The menu, in [MenuStyles],
// is on the
// [style.Overlay] layer, set apart by its shade, or in a line where the
// shade can't show, as with 16 colors or none, and its options are a
// [bloomfx.dev/petals/collection/list]'s, in its [list.Styles]. It fades in
// and out with the theme's motion.
//
// # Combos
//
// A [Combo]'s field is a [bloomfx.dev/petals/input] text input: typing,
// editing, the caret and the mouse in it are the input's, and
// [Combo.Input] sets what the combo doesn't, such as a prefix or
// validation. Typing opens the menu, with the options matching what's
// typed, best first, as fzf ranks them, the letters that matched lit up;
// [Combo.Matcher] matches otherwise, such as by the words typed. Down, or
// a button going down on the field, opens it with every option, in their
// groups, the value picked checked, and under a heading first, the options
// picked last, which [Combo.Recent] keeps. The cursor passes over options
// that can't be picked. Esc closes it, until what's typed changes.
//
//	kbn
//	╭──────────────────────────────╮
//	│▎   k8s-bundle-ctl  svc       │
//	│    kube-bench      job       │
//	│    ⠹ Searching…              │
//	│    + Create "kbn"            │
//	╰──────────────────────────────╯
//
// The rest of the label of the option under the cursor, where it starts
// with what's typed, shows after it as ghost text, with the key that takes
// it: tab, or right or end at the end of the text, picks it.
// [Combo.GhostOnly] leaves the menu closed, and suggests with the ghost
// text alone, going through what completes what's typed with down and up,
// as a shell does.
//
// Enter picks the option under the cursor, closing the menu. A strict
// combo, the default, has one of the options as its value: as the focus
// leaves, or enter is pressed with no option to pick, text that is an
// option's label, in any case, picks it, other text is put back to the
// label of the value picked, and none picks none. [Combo.Strict] off takes
// free text: the value is what's typed, and the option whose label it is,
// if any, and enter takes the text as it is until the cursor moves onto an
// option. The combo runs [Combo.OnChange], or sends a [ChangeMsg], as the
// user changes the value, with Text, what the field shows.
//
// [Combo.Creatable] adds a row after the options, while none of them is
// what's typed, which runs [Combo.OnCreate], or sends a [CreateMsg], for
// the program to add an option of it, and pick it with [Combo.SetValue].
//
// [Combo.Load] gives the options from a function of what's typed, such as
// a server's search, asked once typing pauses, in a command of its own.
// While they're on their way, a row says so, under the options it had,
// matched to what's typed; they show as given once they arrive, and an
// error on that row in their place. Only the answer to the last request
// counts, and the context of those before it is canceled. Pass the combo
// every message, with the frame on screen, after the Root, as a select
// is, which it needs for those it loads too:
//
//	cmd, _ := m.service.Update(msg, m.ui.Frame())
//
// The combo's bindings, in [DefaultComboKeyMap], by ID, before those of
// its input (see [input.DefaultTextKeyMap]):
//
//	combo.down       down, ctrl+n     next option, opening the menu
//	combo.up         up, ctrl+p       option before
//	combo.page-down  pgdown           a page of options on
//	combo.page-up    pgup             a page of options back
//	combo.pick       enter            pick the option under the cursor, or take what's typed
//	combo.accept     tab, right, end  pick the option whose ghost text shows
//	combo.close      esc              close the menu
//
// A combo has the same looks, with [Combo.Look]. [ComboStyles], from
// [ComboStylesFor] a [Look], is its input's styles, the menu's, as a
// select's, and the rows of the menu that aren't options.
//
// [key.Run]: https://pkg.go.dev/bloomfx.dev/bloom/key#Run
// [style.Overlay]: https://pkg.go.dev/bloomfx.dev/bloom/style#Overlay
// [bloom.Root.Update]: https://pkg.go.dev/bloomfx.dev/bloom#Root.Update
// [input.DefaultTextKeyMap]: https://pkg.go.dev/bloomfx.dev/petals/input#DefaultTextKeyMap
package dropdown
