// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package help shows the keys that work now, made from the bindings in
// effect, so it can't drift from what the keys do. It has two parts, each
// of use without the other:
//
//   - [Bar], a line of hints for a footer, a status bar or a dialog's
//     border, that gives way as space runs short;
//   - [Overlay], every key over the screen, grouped by scope, with a filter
//     to find one and run it.
//
// A footer alone:
//
//	m.bar = help.NewBar(m.ui)
//	...
//	return bloom.Column(bloom.Fill(body), bloom.Fixed(1, m.bar))
//
// Both, with ? opening the overlay from anywhere, and the bar ending with
// "? help":
//
//	m.bar, m.keys = help.NewBar(m.ui), help.NewOverlay(m.ui)
//	...
//	return m.keys.Attach(bloom.Column(bloom.Fill(body), bloom.Fixed(1, m.bar)))
//
// Neither needs the model's Update: they read and run the bindings through
// the [bloom.Root], whose Update every program passes each message to
// already. Pass [Overlay.Update] messages only for pasting into its filter.
//
// # Where hints come from
//
// Both read [bloom.Root.Bindings]: the bindings keys reach in the frame on
// screen, from the focused node outward, as the handlers on the nodes
// declare them (see [key.Do] and [key.Show]). A binding that's
// [key.Binding.Hidden], or that another before it takes every key of, such
// as a focused text input typing "q", or a [key.Swallow] taking every key,
// isn't shown. The bar shows those that work now; the overlay lists those
// that don't too, as [feedback.Unavailable].
//
// The bindings say how help shows them, as the keymap that has them sets:
//
//	Up:   key.New("files.up", "up", "up", "k").WithHelp("↑").WithGroup("move"),
//	Down: key.New("files.down", "down", "down", "j").WithHelp("↓").WithGroup("move"),
//	Top:  key.New("files.top", "first", "g g").WithSecondary(),
//	Quit: key.New("app.quit", "quit", "q").WithOrder(1).WithWeight(1),
//
// The bar shows a [key.Binding.Group] of them as one hint, "↑↓ move", each
// key a click away, and leaves a [key.Binding.Secondary] one to the
// overlay, which lists each on its own. Both list them by
// [key.Binding.Order], lowest first, as quit, last, and those of the same
// in the order keys reach them. Where the bar is too narrow for them all,
// it leaves out those of the lowest [key.Binding.Weight] first, so quit
// stays the longest.
//
// What the bindings can't say, as it's the app's, Annotate fills in, on
// each: whether the action can run, marked as the
// [bloomfx.dev/petals/feedback] petal marks it, with a tooltip saying why
// ([Hint.Status], [Hint.Why]), and what changes with the app's state, such
// as whether the bar shows it, as Secondary does. Give both the same.
//
// # The bar
//
// A [Bar] is a [bloom.Child] of one line, of each hint's key and label, as
// wide as they are, up to the width it's given: in a slot sized by its
// content, such as [bloom.Auto] or a box's edge, it takes only what it
// needs. Where they don't all fit, hints are left out, those of the lowest
// weight first, of those the dimmed ones first, then the last first. It
// ends with the binding [Bar.More] names, the overlay's toggle by default,
// where the bindings have it: "? help", which reads "? more" while hints
// are left out, with a tooltip listing them. Without it, "…" takes its
// place. Every hint is a click away from running, as its key is, through
// [bloom.Root.Run]: a hint that can't run still runs its binding, whose
// handler says why, as the feedback petal asks.
//
// # The overlay
//
// An [Overlay] is a modal layer, which [KeyMap] Toggle opens: put it over
// the app's layout with [Overlay.Attach], or place [Overlay.Layer] and bind
// [Overlay.Handlers] yourself. It lists the bindings as they were when it
// opened, in columns, a scope each, named by [Overlay.ScopeName]. Typing
// filters them, by label or by key; enter runs the first match, preferring
// a key that is what's typed, and a click runs any row, once the overlay
// has closed, through [bloom.Root.RunNext]. It closes with esc, once the
// filter is empty, with the toggle while the filter is empty, or with a
// click outside it, and scrolls when the keys don't fit.
//
// # Keys
//
// The overlay's bindings, in [DefaultKeyMap], by ID. The bar has none of
// its own.
//
//	help.toggle     ?       open the overlay; close it, its filter empty
//	help.close      esc     close the overlay
//	help.run        enter   run the first match, while the filter has text
//	help.up         up      scroll the overlay up
//	help.down       down    scroll the overlay down
//	help.page-up    pgup    scroll the overlay up a page
//	help.page-down  pgdown  scroll the overlay down a page
//
// The toggle is on the node [Overlay.Attach] wraps, as a priority binding,
// so keys reach it wherever the focus is, a modal layer's too, unless
// something takes "?" first, such as a text input. The filter is an
// [bloomfx.dev/petals/input] text input, with its keys, which a bar leaves
// out but for clearing it.
//
// # Styles
//
// [BarStyles] is how a bar looks, from a [style.Scope]: [DefaultBarStyles],
// or [BarStylesFor] a [Look]: hints split by dimmed [Dots], [Plain] spaces,
// keys as keycap [Chips], or [Powerline] segments. [BarStyles.Sep] sets how
// far apart hints are. [OverlayStyles] is how the overlay looks, from
// [DefaultOverlayStyles].
//
// [style.Scope]: https://pkg.go.dev/bloomfx.dev/bloom/style#Scope
// [bloom.Root.Bindings]: https://pkg.go.dev/bloomfx.dev/bloom#Root.Bindings
// [bloom.Root.Run]: https://pkg.go.dev/bloomfx.dev/bloom#Root.Run
// [bloom.Root.RunNext]: https://pkg.go.dev/bloomfx.dev/bloom#Root.RunNext
// [bloom.Auto]: https://pkg.go.dev/bloomfx.dev/bloom#Auto
package help
