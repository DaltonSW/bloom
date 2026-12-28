// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package palette is a command palette: every action of the app,
// searchable from one box, in a layer over the screen.
//
//	m.palette = palette.New(m.ui).Commands(
//		palette.Command{ID: "app.theme", Title: "Theme", Group: "Preferences", Page: m.themes},
//	).Recent(5)
//	...
//	return m.palette.Attach(page) // : opens it, wherever the focus is
//
// # What it lists
//
// Its first page lists, under headings:
//
//   - the commands run lately from it, which [Model.Recent] keeps, while
//     nothing is typed;
//   - the program's own [Command]s, from [Model.Commands], in their groups;
//   - the actions of the keymap in effect, in the "Actions" group: the
//     bindings that keys reach in the frame on screen as it opens, from
//     [bloom.Root.Bindings], as the help petal lists them, each with its
//     key.
//
// It reads the bindings as it opens, and lists them as they were then:
// it's modal, so the bindings under it don't reach keys while it's open.
// An action it runs, it runs once it has closed, in the frame drawn
// without it, with [bloom.Root.RunNext]. What the bindings can't say, as
// it's the app's, [Model.Annotate] fills in, as the help petal's bar and
// overlay do: whether the action can run, and whether it's listed at all.
// Give all three the same, unless the palette is to leave out more.
//
// A command that can't run (see [feedback.Status.Runs]) stays listed,
// dimmed, its mark before it, and why in place of its detail; the cursor
// rests on it, but enter does nothing.
//
//	╭──────────────────────────────────────────────────────────╮
//	│  Commands                                                │
//	│                                                          │
//	│  All  @ Go to                                            │
//	│ ──────────────────────────────────────────────────────── │
//	│ › de                                                  ×  │
//	│                                                          │
//	│   Actions                                                │
//	│ › ◇ Delete  read-only mode is on                     d   │
//	│   Toggle sidebar  View                          ctrl+b   │
//	│                                                          │
//	│ ──────────────────────────────────────────────────────── │
//	│ ↑↓ select   enter run   tab complete   esc clear         │
//	╰──────────────────────────────────────────────────────────╯
//
// That's in 16 colors: where the theme has shades, the box is its fill
// alone, with no line around it.
//
// # Searching
//
// Typing matches the commands' titles, as fzf matches, best first, the
// letters that matched lit up; [Model.Matcher] matches otherwise. A command
// matches by its [Command.Keywords] and its detail too, but for less. The
// groups stay, each under its heading, ordered by their best match, so
// enter runs the best of all.
//
// Tab types the rest of the title of the command under the cursor, which
// shows after the query, dimmed, where the query is the start of it. With
// all of it typed, tab opens the command's page, if it has one. It doesn't
// type the titles of commands that were loaded for the query.
//
// # Pages
//
// A command with a [Command.Page] opens a [Page] in place of the first one,
// under its own title, such as a list of themes; esc, or backspace
// with nothing typed, goes back, to what was typed before it, and a click
// on the title of a page under it goes back to that one. A command with [Command.Current] is
// the one in effect, checked, the cursor on it as the page opens. One with
// [Command.Preview] shows what it would do as the cursor rests on it, such
// as a theme tried on; the page's [Page.Revert] puts it back if the
// palette leaves the page without running one. [Model.OpenPage] opens the
// palette on a page alone, which going back from closes.
//
// # Modes
//
// [Model.Mode] adds a page that typing its prefix at the start of the
// query opens, such as > for the actions alone ([Model.Actions]), : to go
// to a file, / to search, or @ for a symbol: what's typed after the prefix
// is matched to its commands. A [Dialog] lists the modes as tabs, and the
// other shapes on their edge while nothing is typed, each a click away; a
// click on a tab keeps what's typed. [Model.OpenMode] opens the palette in
// one.
//
// # Loading
//
// A page's [Page.Load] gives commands for the query as they arrive, such
// as a search that takes a while: it's asked as the page opens, and as
// typing pauses for [Model.LoadDelay], on a goroutine of its own. What it
// sends shows as it arrives, after the page's own commands, as given, with
// a spinner at the end of the query's row until it's done, and why on a
// row after them, if it fails. Only the last load counts: the context of
// those before it is canceled. Pass the palette every message, with the
// frame on screen, for what it loads to arrive:
//
//	cmd, _ := m.palette.Update(msg, m.ui.Frame())
//
// # Shapes
//
// [Model.Shape] is where the palette goes: a [Dialog]
// near the top of the screen, over a dimmed backdrop, with a title, and
// its keys along the bottom, a [Sheet] across the
// top, or [Inline] across the bottom, its query on the last line, as vim's
// ":" is. Each fades in, or for a sheet or a line, where the theme's motion
// moves cells, slides in from its edge.
//
// # Mouse
//
// A click runs a command, or opens its page, the wheel and the scrollbar
// scroll, a click on a page's title goes back to it, one on a mode opens
// it, and one on a key in the palette's bar presses it. A click outside
// the palette closes it.
//
// # Keys
//
// The palette's bindings, in [DefaultKeyMap], by ID:
//
//	palette.open       :               open the palette
//	palette.close      esc             go back a page, or close the palette
//	palette.back       backspace       go back a page, with the query empty
//	palette.run        enter           run the command under the cursor, or open its page
//	palette.complete   tab             type the rest of the title, or open its page
//	palette.down       down, ctrl+n    next command
//	palette.up         up, ctrl+p      command before
//	palette.page-down  pgdown          a page of commands on
//	palette.page-up    pgup            a page of commands back
//
// Open is on the node [Model.Attach] wraps, as a priority binding, so keys
// reach it wherever the focus is, a modal layer's too, unless something
// takes ":" first, such as a text input. The query is an
// [bloomfx.dev/petals/input] text input, with its keys: esc clears it
// before the palette's close goes back, or closes it.
//
// # Styles
//
// [Styles] is how the palette looks, for more than its shape: from
// [StylesFor] a [Shape] over a [style.Scope], given with [Model.Styles] or
// [Model.StylesFunc].
// It's drawn on the scope's [style.Overlay] layer, its commands a
// [bloomfx.dev/petals/collection/list]'s rows, in its [list.Styles], its
// keys and marks as the [bloomfx.dev/petals/feedback] petal draws them,
// and its bar the help petal's.
//
// [style.Scope]: https://pkg.go.dev/bloomfx.dev/bloom/style#Scope
// [style.Overlay]: https://pkg.go.dev/bloomfx.dev/bloom/style#Overlay
// [bloom.Root.Bindings]: https://pkg.go.dev/bloomfx.dev/bloom#Root.Bindings
// [bloom.Root.RunNext]: https://pkg.go.dev/bloomfx.dev/bloom#Root.RunNext
package palette
