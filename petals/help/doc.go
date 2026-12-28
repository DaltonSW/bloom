// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package help shows the keys that work now, made from the bindings in
// effect, so it always matches what the keys do. It has three parts, and
// each can be used without the others:
//
//   - [Bar] is a line of hints for a footer, a status bar or a dialog's
//     border. It leaves out hints when space runs short.
//   - [Overlay] lists every key over the screen, grouped by scope, with a
//     filter to find a key and run it.
//   - [WhichKey] is a popup of the keys that can come next in a key
//     sequence, for example after a leader key.
//
// A footer alone:
//
//	m.bar = help.NewBar(m.ui)
//	...
//	return bloom.Column(bloom.Fill(body), bloom.Fixed(1, m.bar))
//
// A bar and an overlay together, where ? opens the overlay from anywhere,
// and the bar ends with "? help":
//
//	m.bar, m.keys = help.NewBar(m.ui), help.NewOverlay(m.ui)
//	...
//	return m.keys.Attach(bloom.Column(bloom.Fill(body), bloom.Fixed(1, m.bar)))
//
// None of them needs anything in the model's Update. They read and run the
// bindings through the [bloom.Root], and every program already passes each
// message to the Root's Update. The one exception is pasting into the
// overlay's filter, which needs [Overlay.Update].
//
// # Where hints come from
//
// The bar and the overlay read [bloom.Root.Bindings]. It lists the bindings
// that keys reach in the frame on screen, from the focused node outward, as
// declared by the handlers on the nodes (see [key.Do] and [key.Show]).
//
// A binding isn't shown if it's [key.Binding.Hidden], or if bindings before
// it take all its keys. For example, a focused text input types "q", and a
// [key.Swallow] takes every key. The bar shows only the bindings that work
// now. The overlay also lists the others, as [feedback.Unavailable].
//
// How help shows a binding is set on the binding, in its keymap:
//
//	Up:   key.New("files.up", "up", "up", "k").WithHelp("↑").WithGroup("move"),
//	Down: key.New("files.down", "down", "down", "j").WithHelp("↓").WithGroup("move"),
//	Top:  key.New("files.top", "first", "g g").WithSecondary(),
//	Quit: key.New("app.quit", "quit", "q").WithOrder(1).WithWeight(1),
//
// The bar shows the bindings of a [key.Binding.Group] as one hint, such as
// "↑↓ move", and a click on one of its keys runs that key's binding. The
// overlay lists each of them on its own. The bar leaves
// [key.Binding.Secondary] bindings to the overlay.
//
// Both list bindings by [key.Binding.Order], lowest first, which puts quit
// last in this example. Bindings with the same order are in the order keys
// reach them. If the bar is too narrow for all of them, it leaves out those
// with the lowest [key.Binding.Weight] first, so quit stays the longest.
//
// Annotate fills in what the app knows about a binding but the binding
// doesn't say. One example is whether the action can run and why not
// ([Hint.Status], [Hint.Why]), which is marked as in the
// [bloomfx.dev/petals/feedback] petal, with a tooltip that says why. Another
// is what changes with the app's state, such as whether the bar shows the
// binding (Secondary). Give the bar and the overlay the same function.
//
// # The bar
//
// A [Bar] is a [bloom.Child] of one line, with the key and label of each
// hint. It is as wide as its hints, up to the width it's given. In a slot
// sized by its content, such as [bloom.Auto] or a box's edge, it takes only
// the width it needs.
//
// To show the hints beside other things at the bottom of the screen, such as a
// mode or a clock, make the bar the Child of a segment of a
// [bloomfx.dev/petals/nav.StatusBar].
//
// If the hints don't all fit, some are left out. Hints with the lowest
// weight go first. Among those, dimmed hints go before the others, and later
// hints before earlier ones.
//
// The bar ends with the binding that [Bar.More] names, if it is in effect.
// By default that is the overlay's toggle, shown as "? help". While hints
// are left out, it reads "? more", and its tooltip lists them. If the
// binding isn't in effect, "…" is shown instead while hints are left out.
//
// A click on a hint runs its binding through [bloom.Root.Run], as pressing
// its key does. A hint that can't run still runs its binding, so that the
// binding's handler can say why, as the feedback petal asks.
//
// # The overlay
//
// An [Overlay] is a modal layer that [KeyMap] Toggle opens. Put it over the
// app's layout with [Overlay.Attach], or place [Overlay.Layer] and bind
// [Overlay.Handlers] yourself. It lists the bindings that were in effect
// when it opened, with a column for each scope, named by
// [Overlay.ScopeName]. It scrolls when the keys don't fit.
//
// Typing filters the bindings by label or by key. Enter runs the first
// match, but prefers a binding whose key is exactly what's typed. A click on
// a row runs that row. Either way, the binding runs after the overlay has
// closed, through [bloom.Root.RunNext].
//
// The overlay closes with esc or the toggle while the filter is empty, or
// with a click outside it.
//
// # The which-key
//
// A [WhichKey] helps with key sequences, such as "space f". It opens when a
// sequence has waited [WhichKey.Delay] for its next key, or at once on ?. It
// lists the keys that can come next, from the bindings that keys reach, as
// the bar does. If more keys can follow a key, that key is shown as a group,
// such as "+git", and pressing it opens the group. [WhichKey.Group] names a
// group. By default it's named for its bindings' IDs.
//
// The title is the keys pressed so far. If those keys are themselves a
// binding, it runs when the wait ends, and a note beside the back and cancel
// hints says so. A click on an entry presses its key, and a click on a key
// of the title goes back to that key. Put the which-key over the app's
// layout with [WhichKey.Attach]:
//
//	m.which = help.NewWhichKey(m.ui)
//	...
//	return m.which.Attach(m.keys.Attach(page))
//
// [WhichKey.Shape] sets where the which-key goes:
//
//   - [Sheet] runs across the bottom of the screen.
//   - [Popup] is a compact box by the node that [WhichKey.Near] names.
//   - [Columns] is a box in the corner, with each group marked by an icon
//     from [WhichKey.Icon] or the styles.
//
// # Keys
//
// These are the overlay's bindings, in [DefaultKeyMap], by ID. The bar has
// no keys of its own.
//
//	help.toggle     ?       open the overlay; close it, its filter empty
//	help.close      esc     close the overlay
//	help.run        enter   run the first match, while the filter has text
//	help.up         up      scroll the overlay up
//	help.down       down    scroll the overlay down
//	help.page-up    pgup    scroll the overlay up a page
//	help.page-down  pgdown  scroll the overlay down a page
//
// The toggle is a priority binding on the node that [Overlay.Attach] wraps.
// It works wherever the focus is, even in a modal layer, unless something
// takes "?" first, such as a text input.
//
// The filter is a text input from [bloomfx.dev/petals/input], with that
// input's keys. A bar leaves those keys out, except for the one that clears
// the filter.
//
// The which-key has no keys of its own either. It shows the root's keys that
// work while a sequence waits (see [bloom.SequenceKeyMap]), by ID:
//
//	keys.cancel  esc        end the sequence, closing the which-key
//	keys.back    backspace  go back a key, up a level
//	keys.hint    ?          open the which-key at once
//
// Back and hint take their keys only if no binding continues the sequence
// with that key.
//
// # Styles
//
// [Bar.Look] sets how a bar's hints are drawn: separated by dimmed [Dots] or
// [Plain] spaces, with keys as keycap [Chips], or as [Powerline] segments.
// For anything else, such as padding, make a [BarStyles] from a
// [style.Scope] and a look with [BarStylesFor], and pass it to [Bar.Styles]
// or [Bar.StylesFunc]. [BarStyles.Sep] sets how far apart hints are.
//
// [OverlayStyles] is how the overlay looks. Make them with
// [DefaultOverlayStyles]. [WhichKeyStyles] is how the which-key looks. Make
// them from a [Shape] with [WhichKeyStylesFor].
//
// [style.Scope]: https://pkg.go.dev/bloomfx.dev/bloom/style#Scope
// [bloom.Root.Bindings]: https://pkg.go.dev/bloomfx.dev/bloom#Root.Bindings
// [bloom.Root.Run]: https://pkg.go.dev/bloomfx.dev/bloom#Root.Run
// [bloom.Root.RunNext]: https://pkg.go.dev/bloomfx.dev/bloom#Root.RunNext
// [bloom.Auto]: https://pkg.go.dev/bloomfx.dev/bloom#Auto
// [bloom.SequenceKeyMap]: https://pkg.go.dev/bloomfx.dev/bloom#SequenceKeyMap
package help
