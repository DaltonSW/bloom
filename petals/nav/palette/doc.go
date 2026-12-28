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
// The first page lists commands under headings:
//
//   - the commands run recently from the palette, while nothing is typed, if
//     [Model.Recent] keeps any
//   - the program's own [Command]s, from [Model.Commands], in their groups
//   - the actions of the keymap in effect, each with its key, in the
//     "Actions" group
//
// The actions are the bindings that keys could reach in the frame on screen
// when the palette opened. They come from [bloom.Root.Bindings], as in the
// help petal. The palette reads them once, because it's modal: the bindings
// under it don't get keys while it's open. It runs an action only after it
// has closed, in the next frame drawn without it, with [bloom.Root.RunNext].
//
// [Model.Annotate] adds what the app knows about a binding but the binding
// doesn't say: whether the action can run, and whether it's listed at all.
// The help petal's bar and overlay take the same function. Give all three
// the same one, unless the palette should leave out more.
//
// A command that can't run (see [feedback.Status.Runs]) stays listed but
// dimmed. Its mark is before the title, and the reason is in place of its
// detail. The cursor can rest on it, but enter does nothing.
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
// This example is in 16 colors. If the theme has shades, the box is only a
// fill, with no line around it.
//
// # Searching
//
// Typing matches the commands' titles as fzf does, best first, and
// highlights the letters that matched. [Model.Matcher] sets another way to
// match. A command also matches by its [Command.Keywords] and its detail,
// but with a lower score. Commands stay in their groups under headings.
// The groups are ordered by their best match, so enter runs the best match
// of all.
//
// Tab completes the title of the command under the cursor. If the query is
// the start of the title, the rest of the title is shown dimmed after the
// query. Once the whole title is typed, tab opens the command's page, if it
// has one. Tab doesn't complete the titles of commands that were loaded for
// the query.
//
// # Pages
//
// A command with a [Command.Page] opens a [Page] in place of the first page,
// such as a list of themes, under the page's own title. Esc goes back to the
// page before, and so does backspace with nothing typed. The query typed on
// that page is restored. A click on the title of an earlier page goes back
// to that one.
//
// A command with [Command.Current] is the choice in effect. It is checked,
// and the cursor is on it when the page opens. A command with
// [Command.Preview] shows what it would do while the cursor rests on it, for
// example by trying on a theme. If the palette leaves the page without
// running a command, [Page.Revert] undoes the preview.
//
// [Model.OpenPage] opens the palette on a page alone. Going back from that
// page closes the palette.
//
// # Modes
//
// [Model.Mode] adds a page that opens when its prefix is typed at the start
// of the query. For example, > could list only the actions
// ([Model.Actions]), : could go to a file, / could search, and @ could find
// a symbol. What's typed after the prefix is matched to the page's commands.
// [Model.OpenMode] opens the palette in a mode.
//
// A [Dialog] lists the modes as tabs, and a click on a tab keeps what's
// typed. The other shapes list them on their edge while nothing is typed,
// and a click opens one.
//
// # Loading
//
// [Page.Load] gives a page commands that take a while to find, such as the
// results of a search. It runs on its own goroutine when the page opens, and
// when typing pauses for [Model.LoadDelay]. The commands it sends show as
// they arrive, after the page's own, in the order given. A spinner at the
// end of the query's row shows until it's done. If it fails, a row after the
// commands says why.
//
// Only the last load counts, and the context of any earlier one is canceled.
// For loaded commands to arrive, pass the palette every message, with the
// frame on screen:
//
//	cmd, _ := m.palette.Update(msg, m.ui.Frame())
//
// # Shapes
//
// [Model.Shape] sets where the palette goes:
//
//   - [Dialog] is a box near the top of the screen, over a dimmed backdrop,
//     with a title, and its keys along the bottom.
//   - [Sheet] runs across the top of the screen.
//   - [Inline] runs across the bottom, with the query on the last line, like
//     vim's ":".
//
// Each shape fades in. If the theme's motion moves cells, a sheet or an
// inline palette slides in from its edge instead.
//
// # Mouse
//
// A click on a command runs it, or opens its page. The wheel and the
// scrollbar scroll. A click on a page's title goes back to that page, a
// click on a mode opens it, and a click on a key in the palette's bar
// presses it. A click outside the palette closes it.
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
// The open key is a priority binding on the node that [Model.Attach] wraps.
// It works wherever the focus is, even in a modal layer, unless something
// takes ":" first, such as a text input.
//
// The query is a text input from [bloomfx.dev/petals/input], with that
// input's keys. With text in the query, esc clears it. With none, esc goes
// back a page or closes the palette.
//
// # Styles
//
// [Styles] sets more of the palette's look than its shape. Make them with
// [StylesFor], from a [style.Scope] and a [Shape], and set them with
// [Model.Styles] or [Model.StylesFunc].
//
// The palette is drawn on the scope's [style.Overlay] layer. Its commands
// are rows of a [bloomfx.dev/petals/collection/list], drawn in
// [list.Styles]. Its keys and marks are drawn as in the
// [bloomfx.dev/petals/feedback] petal, and its bar is the help petal's.
//
// [style.Scope]: https://pkg.go.dev/bloomfx.dev/bloom/style#Scope
// [style.Overlay]: https://pkg.go.dev/bloomfx.dev/bloom/style#Overlay
// [bloom.Root.Bindings]: https://pkg.go.dev/bloomfx.dev/bloom#Root.Bindings
// [bloom.Root.RunNext]: https://pkg.go.dev/bloomfx.dev/bloom#Root.RunNext
package palette
