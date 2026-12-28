// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package toast shows results and events briefly in a corner of the screen,
// without taking the focus: a [Stack] of toasts, the newest nearest the
// edge, each in a tone, marked with a glyph, that slides in, counts down,
// and goes on its own.
//
//	╭──────────────────────────────╮
//	│ ✓ Deployed web-api           │
//	│   v2.14.0 · 3 replicas       │
//	│   ━━━━━━━━━━━━━━━━━╾──────── │
//	╰──────────────────────────────╯
//
//	m.toasts = toast.New(m.ui).Focus(&m.focus)
//
//	// in View, around the whole layout, its own layers too:
//	return m.ui.View(m.toasts.Attach(page))
//
//	// in Update, for every message:
//	cmd, _ := m.toasts.Update(msg)
//
//	// wherever something happens:
//	return m.toasts.Show(toast.Success("Deployed web-api").Detail("v2.14.0 · 3 replicas"))
//
// # Toasts
//
// A [Toast] is a value: [Info], [Success], [Warning], [Error] and
// [Neutral] make one in their tone, and [Of] in any other, such as
// [style.Primary]. Its methods return a changed copy: [Toast.Detail] adds a
// quieter second line, [Toast.Action] a button, such as Undo, and
// [Toast.Duration] how long it shows.
//
// Showing a toast that says the same as one that shows counts that one up,
// "Connection lost ×3", restarting its time, rather than stacking another.
// Showing one with the [Toast.ID] of one that shows changes that one in
// place. Past [Stack.Max] toasts, the oldest go.
//
// # Time
//
// A toast shows for 4 seconds, an error for 8, and one with actions for 10
// (see [Stack.Durations]), with a bar that empties as its time runs out. The
// time of all of them stands still while the pointer is over them, while
// the focus is in them, and while the terminal isn't focused, which a
// program learns of with [tea.View] ReportFocus. A toast with a
// [Toast.Duration] below zero shows until it's dismissed.
//
// # Work under way
//
// A [Loading] toast spins in place of its glyph, with no countdown, until
// it's settled. [Stack.Promise] runs work behind one, and shows the toast
// the work returns in its place:
//
//	return m.toasts.Promise(toast.Loading("Publishing release"), func() toast.Toast {
//		if err := publish(); err != nil {
//			return toast.Error("Couldn't publish").Detail(err.Error())
//		}
//		return toast.Success("Published v2.14.0")
//	})
//
// An app that runs the work itself shows a Loading toast with an ID, and
// later a toast with the same ID in its place.
//
// # Actions
//
// An action is a button of the control petal on the toast. Its key works
// wherever the focus is while the toast shows, given to the app's
// outermost node by [Stack.Attach], or [Stack.Handlers], and a click on it
// works too. Either dismisses the toast, and runs the action:
//
//	m.toasts.Show(toast.Neutral("Moved 3 files to the trash").Action("Undo", keys.Undo, m.undo))
//
// Where two toasts' actions take the same key, the newest's runs.
//
// # Focus
//
// Given the model's focus with [Stack.Focus], [KeyMap] Focus, alt+t, moves
// the focus to the newest toast, to act on the toasts with the keyboard,
// and back. The toasts take the focus only then, so they never join the
// app's own order of focus, and their time stands still meanwhile. The
// focus goes back as the last toast goes, as the focus leaves some other
// way, or with a click elsewhere.
//
// # Mouse
//
// The pointer over the toasts stops their time, and shows a toast's ×,
// whose click dismisses it, as [KeyMap] Dismiss does. A click on an action
// runs it.
//
// # Keys
//
// The stack's bindings, in [DefaultKeyMap], by ID:
//
//	toast.focus    alt+t      focus the newest toast, or give the focus back
//	toast.up       up, k      the toast above
//	toast.down     down, j    the toast below
//	toast.act      enter      run the toast's first action, or dismiss it
//	toast.dismiss  x, delete  dismiss the toast
//	toast.leave    esc        give the focus back
//
// All but toast.focus work only while a toast has the focus.
//
// # Styles
//
// [Stack.Variant] is how toasts are drawn: a [Card], a box in a line of its
// tone; a [Bar], a card set apart by a bar down its left edge; or a [Pill],
// one line, filled with its tone, whose fill drains as its countdown. For
// anything else, give [Stack.Styles] or [Stack.StylesFunc] a [Styles], from
// [StylesFor] a variant. Each tone's look is a [Look] in [Styles.Tones],
// built from
// [bloomfx.dev/bloom/style] roles, so toasts read in 16 colors and in none:
// each tone has its glyph, and a toast with the focus shows it by its
// line's weight, its bar, or an underline, as well as by color.
//
// Toasts come in as the theme's [style.MotionToast], sliding in from the
// edge they sit on, the others gliding out of the way, and go as its
// [style.MotionClose], fading. With motion reduced, they only fade, and
// with it off, they come and go at once.
package toast
