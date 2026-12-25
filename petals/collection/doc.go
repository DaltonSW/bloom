// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package collection is the model behind every list-like petal: items, a
// cursor over them, a selection, a filter, and rows laid out only while
// they're in sight, so lists, selects, menus, trees, tables and the command
// palette move, scroll and filter the same way. It is a petal of its own
// too, a list of the items' text, which the others build on by drawing
// their own rows with [Model.Render].
//
//	files := collection.New(collection.Strings("go.mod", "main.go", "README.md")).
//		Selection(collection.SelectMultiple).
//		StylesFunc(func() collection.Styles { return listStyles(theme) })
//
// # Items
//
// A [Source] is a count of items and each of them, read only as they're
// needed, so a source can hold far more than is ever built at once. An
// [Item] has a key, text for typing ahead and filtering, can be disabled
// with a reason, dangerous, or inert, such as a heading, and can have
// children, which make it a branch of a tree. [Items], [Strings] and [Of]
// are sources of what the program has.
//
// Keys are stable: the cursor, the selection and what's expanded follow
// them as [Model.SetSource] replaces the items, such as when a listing is
// read again.
//
// # The cursor and scrolling
//
// One cursor, which keys, clicks, the mouse wheel, the scrollbar and a drag
// across the rows all move, scrolling the rows as little as it can to keep
// it in sight. Rows can be any height; only those in sight are laid out,
// with [bloom.List]. [Model.Drag] turns dragging off.
//
// # Selection
//
// [SelectNone] only activates items, [SelectSingle] selects the one
// activated, and [SelectMultiple] marks any number, with ranges from shift
// and a move or a click, or a drag. In a tree, marking a branch marks
// everything inside it, and a branch with only some of it marked shows
// [Styles] Partial, unless [Model.Cascade] turns that off.
//
// # Filtering
//
// [Model.Filter] shows the items whose text matches a query, best first,
// with where they matched for highlighting. [Fuzzy] is the default
// [Matcher], and [Contains] the plain one. A heading stays above the
// matches of its group, which go best first among themselves, unless
// [Model.FilterHeadings] turns that off. [Model.Typeahead] moves the
// cursor to the item starting with what's typed.
//
// # Moving items
//
// [Model.Movable] lets items be dragged to another place, or moved with
// alt and an arrow, each sending a [DropMsg] that says where they go, for
// the program to move them in its source. A line shows where a drag would
// put them as it goes.
//
// # Keys
//
// The keys are bound by ID, for [key.Map] to rebind them:
//
//	collection.up               up, k, ctrl+p
//	collection.down             down, j, ctrl+n
//	collection.page-up          pgup
//	collection.page-down        pgdown
//	collection.home             home
//	collection.end              end
//	collection.expand           right, l (trees)
//	collection.collapse         left, h (trees)
//	collection.activate         enter
//	collection.toggle           space (with a selection)
//	collection.extend-up        shift+up (multiple selection)
//	collection.extend-down      shift+down (multiple selection)
//	collection.extend-home      shift+home (multiple selection)
//	collection.extend-end       shift+end (multiple selection)
//	collection.select-all       ctrl+a (multiple selection)
//	collection.clear-selection  esc (multiple selection, with marks)
//	collection.move-up          alt+up (movable)
//	collection.move-down        alt+down (movable)
//	collection.outdent          alt+left (movable trees)
//	collection.indent           alt+right (movable trees)
//
// They're on the collection's node, for [bloom.Root.Key] to route to it.
// [Model.Update] handles them as [key.Run] does, for a program that routes
// keys itself; one that uses Root.Key doesn't need it.
//
// # Styles
//
// [Styles] is how rows look, from a [style.Scope]: [DefaultStyles], or
// [StylesFor] a [Look] (a soft [Bar], [Inverted], or an [Arrow]) at a
// [Density]. A tree draws its lines in the indent with a [Guide], such as
// [GuideLines] or [GuideRounded].
//
// With the zero Styles, a collection draws nothing of its own: each row is
// only what [Model.Render] returns for it, as many lines tall as it is, and
// the keys and the mouse work on it all the same.
//
// [key.Map]: https://pkg.go.dev/bloomfx.dev/bloom/key#Map
// [style.Scope]: https://pkg.go.dev/bloomfx.dev/bloom/style#Scope
package collection
