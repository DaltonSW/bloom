// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package list is a list of items to move through and pick from: rows with
// a title, a detail, a hint and a badge, in groups under headings, a filter
// typed into a line above them, and a selection of one item or many. It is
// built on [bloomfx.dev/petals/collection], which moves its cursor, selects,
// filters, and lays out only the rows in sight, so ten thousand items cost
// what ten do.
//
//	services := list.New(list.Items{
//		list.Heading("Deployed"),
//		{Key: "gw", Title: "api-gateway", Detail: "12 replicas", Hint: "v2.4.1"},
//		{Key: "router", Title: "apps-router", Badge: "new", Tone: style.Info},
//		list.Heading("Staging"),
//		{Key: "mock", Title: "api-mock", Disabled: true, Reason: "read-only"},
//	}).Title("Services").Selection(list.SelectMultiple).FocusFrom(&m.focus)
//
// # Items
//
// A [Source] is a count of items and each of them, read only as they're
// needed. An [Item] has a key, a title, which is what a filter matches, a
// detail beside the title, or wrapped under it to as many lines as
// [Model.DetailLines] allows, a hint at the right edge, such as a key or a
// version, and a badge in a tone. It can be disabled, with the reason in
// place of its detail, or dangerous, which tints it. [Heading] starts a group, and [Separator] draws a line between
// groups; the cursor passes over both. [Items], [Strings] and [Of] are
// sources of what the program has. Keys are stable: the cursor and the
// selection follow them as [Model.SetSource] replaces the items.
//
// Text that doesn't fit is cut with "…", the detail first, and shows whole
// as its tooltip, with the Root's tooltips on.
//
// # Rows of your own
//
// [Model.Render] draws each row's content the program's way, as many lines
// tall as it likes, from a [Row]: the item, where the filter matched its
// title, and the styles of the row's text. The cursor's lead, the
// selection's check and the row's fill stay the list's, and
// [Model.Content], the list's own content, can go inside it:
//
//	services.Render(func(r list.Row) bloom.Child {
//		return bloom.Row(bloom.Text(icon(r.Item)+" "), bloom.Fill(services.Content(r)))
//	})
//
// # Filtering
//
// / opens the filter, a line above the rows that shows the items whose
// titles match what's typed, fuzzily, the letters matched highlighted, and
// how many match, of how many there are. A heading stays above its group's
// matches, which go best first among themselves ([Model.FilterHeadings]
// turns that off). While it's open, the filter takes the keys that type, and
// the rows only the arrows and the paging keys, so the cursor moves as the
// query is typed. Enter applies it, keeping what it shows, so the keys move
// through the rows again, and a click on its line opens it again; esc
// clears it. With nothing matching, the list says so, and how to clear it.
// [Model.Filterable] turns filtering off, and [Model.Filter] filters as
// the program asks.
//
// # Selection
//
// [SelectNone] only activates items, [SelectSingle] selects the one
// activated, and [SelectMultiple] marks any number: space marks one, shift
// and a move or a click a range, and a drag every row dragged over. The
// count of what's marked shows beside the title.
//
// # Mouse
//
// The keys, a click, the wheel, a drag across the rows, and the scrollbar
// all move one cursor. A click activates the item clicked, or in a
// selection, selects it.
//
// # Keys
//
// The list's own bindings, in [DefaultKeyMap], by ID:
//
//	list.filter        /      open the filter
//	list.apply-filter  enter  apply the filter, back to the rows (while typing)
//	list.clear-filter  esc    clear the filter
//
// The rows take the collection's keys, by its IDs (see
// [collection.DefaultKeyMap] and [Model.RowKeyMap]): the arrows, j and k,
// ctrl+n and ctrl+p to move, the paging keys, enter to activate, space to
// select, shift with a move to mark a range, ctrl+a to mark all, and esc to
// clear the marks, before the filter's esc clears the filter.
//
// The bindings are on the list's node, for [bloom.Root.Update] to route to it
// while it has focus: give it the model's focus with [Model.FocusFrom].
// [Model.Update] takes text pasted into the open filter. A program that
// routes keys itself gives them to [Model.HandleKey], which handles them as
// [key.Run] does. [Model.Keys] adds the program's own bindings, such as a key
// that deletes the item under the cursor.
//
// # Styles
//
// [Model.Look] marks the row under the cursor, with a soft [Bar],
// [Inverted], or with an [Arrow], and [Model.Density] sets how far apart
// rows are, [Compact] or [Comfortable]. [Model.Boxed] puts the list in a
// box, with its title and count on the top border, and its scrollbar on the
// right one. For anything else, give [Model.Styles] or [Model.StylesFunc] a
// [Styles], from [StylesFor] a look at a density over a [style.Scope].
//
// [key.Run]: https://pkg.go.dev/bloomfx.dev/bloom/key#Run
// [style.Scope]: https://pkg.go.dev/bloomfx.dev/bloom/style#Scope
// [bloom.Root.Update]: https://pkg.go.dev/bloomfx.dev/bloom#Root.Update
package list
