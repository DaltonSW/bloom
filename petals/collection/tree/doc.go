// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package tree is a tree of items to move through, open and pick from:
// branches that expand and collapse, children read only once they're asked
// for, lines that show how each row hangs from its parent, a filter typed
// into a line above them that keeps the ancestors of what it matches, a
// selection at any depth, and items dragged to another place. It is built on
// [bloomfx.dev/petals/collection], which moves its cursor, selects, filters,
// and lays out only the rows in sight, so a tree of a hundred thousand rows
// costs what one of a hundred does.
//
//	files := tree.New(tree.Items{
//		{Key: "app", Text: "app/", Children: tree.Items{
//			{Key: "app/main.go", Text: "main.go", Hint: "2.1K"},
//			{Key: "app/store", Text: "store/", Lazy: true},
//		}},
//		{Key: "go.mod", Text: "go.mod"},
//	}).Title("Files").Selection(tree.SelectMultiple).FocusFrom(&m.focus).
//		OnLoad(readDir)
//
// # Items
//
// A [Source] is a count of items and each of them, read only as they're
// needed. An [Item] has a key, text, which is what a filter matches, an icon
// before it in a tone, a detail after it, and a hint at the right edge, such
// as a size. Its Children make it a branch. It can be disabled, with the
// reason in place of its detail, or dangerous, which tints it. [Items],
// [Strings] and [Of] are sources of what the program has.
//
// Keys are unique in the whole tree, and stable: the cursor, the selection
// and what's expanded follow them as [Model.SetSource] replaces the items,
// such as when a directory is read again. [Model.Reveal] opens the
// ancestors of an item and moves the cursor to it.
//
// # Children read later
//
// A [Item] Lazy branch's children aren't known until it's expanded, which
// runs [Model.OnLoad], or sends a [LoadMsg], for the program to read them.
// Until it gives them, with [Model.SetSource], the branch's arrow is a
// spinner, and its row says they're loading. [Model.Loaded] says they're
// read, or why they couldn't be: the branch collapses, its arrow becomes a
// mark of the failure, and its row says why, and r, expanding it, or a click
// on the mark tries again, in place. Pass [Model.Update] every message, for
// the spinner's frames.
//
// # Filtering
//
// / opens the filter, a line above the rows that shows the items whose text
// matches what's typed, fuzzily, the letters matched highlighted, with
// their ancestors, opened to show them, and how many match. A branch that
// matches and was expanded shows all its children. Enter applies it, and esc
// clears it, which puts back what was expanded. While it's open, the filter
// takes the keys that type, and the rows only the arrows and the paging
// keys. [Model.Filterable] turns filtering off, and [Model.Filter] filters as
// the program asks.
//
// # Selection
//
// [SelectNone] only activates leaves, [SelectSingle] selects the one
// activated, and [SelectMultiple] marks any number, at any depth: space marks
// one, shift and a move or a click a range, and a drag every row dragged
// over. Marking a branch marks everything inside it, read or not, and taking
// its mark off takes theirs; a branch is marked while everything inside it
// is, and shows a partial mark while only some of it is. [Model.Cascade]
// turns that off, for items marked each on their own. The count of what's
// marked shows beside the title, and a collapsed branch with marked items
// inside says how many.
//
// # Moving items
//
// [Model.Movable] lets items be dragged to another place, or moved with alt
// and an arrow, each of which sends a [DropMsg] saying where they go, for the
// program to move them in its source and give it back. Dropped on a
// branch's text, they go into it, first; elsewhere on a row, before it; and
// dragged down past the last row, after it. A line shows where they'd go as
// they're dragged. Dragging a marked item moves every marked item, a marked
// branch with what's inside it.
//
// # Rows of your own
//
// [Model.Render] draws each row's content the program's way, as many lines
// tall as it likes, from a [Row]: the item, whether it's a branch, expanded,
// loading or failed, how many are marked inside it, where the filter matched
// its text, and the styles of the row's text. The cursor's lead, the indent
// and guides, the arrow, the selection's check and the row's fill stay the
// tree's, and [Model.Content], the tree's own content, can go inside it.
//
// # Mouse
//
// The keys, a click, the wheel, a drag across the rows, and the scrollbar
// all move one cursor. A click on a branch's arrow expands or collapses it;
// a click on a leaf activates it, or in a selection, selects it.
//
// # Keys
//
// The tree's own bindings, in [DefaultKeyMap], by ID:
//
//	tree.filter        /      open the filter
//	tree.apply-filter  enter  apply the filter, back to the rows (while typing)
//	tree.clear-filter  esc    clear the filter
//	tree.retry         r      read a branch's children again, after they failed
//
// The rows take the collection's keys, by its IDs (see
// [collection.DefaultKeyMap] and [Model.RowKeyMap]): the arrows, j and k,
// ctrl+n and ctrl+p to move, the paging keys, right and left (l and h) to
// expand and collapse, right on an expanded branch stepping into it and left
// on a child going to its parent, enter to activate, space to select, shift
// with a move to mark a range, ctrl+a to mark all, esc to clear the marks,
// before the filter's esc clears the filter, and with [Model.Movable], alt
// and an arrow to move the item under the cursor.
//
// The bindings are on the tree's node, for [bloom.Root.Update] to route to it
// while it has focus: give it the model's focus with [Model.FocusFrom].
// [Model.Update] takes the spinner's frames and text pasted into the open
// filter. A program that routes keys itself gives them to
// [Model.HandleKey], which handles them as [key.Run] does. [Model.Keys] adds
// the program's own bindings.
//
// # Styles
//
// [Model.Guides] draws the indent, with [Square] or [Rounded] lines, as
// [ArrowsOnly], or [IndentOnly]. [Model.Look] marks the row under the
// cursor, with a soft [Bar], [Inverted], or with an [Arrow], and
// [Model.Density] sets how far apart rows are, [Compact] or [Comfortable].
// [Model.Boxed] puts the tree in a box, with its title and count on the top
// border, and its scrollbar on the right one. For anything else, give
// [Model.Styles] or [Model.StylesFunc] a [Styles], from [StylesFor] those
// over a [style.Scope].
//
// [key.Run]: https://pkg.go.dev/bloomfx.dev/bloom/key#Run
// [style.Scope]: https://pkg.go.dev/bloomfx.dev/bloom/style#Scope
// [bloom.Root.Update]: https://pkg.go.dev/bloomfx.dev/bloom#Root.Update
package tree
