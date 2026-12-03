// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package collection

import (
	"slices"

	"bloomfx.dev/bloom/on"
	"bloomfx.dev/bloom/style"
	"charm.land/lipgloss/v2"
)

// passCmd leaves an event to what the collection is in.
var passCmd = on.Pass

// Row is a row of a collection as it's drawn: an item, where it is, and
// what's happening to it.
type Row struct {
	// Item is the row's item, and Key its key.
	Item Item
	Key  string
	// Index is where the item is in Source: the collection's, or for a
	// child in a tree, its parent's Children.
	Index  int
	Source Source
	// At is the row's place among those shown, from 0, which a filter or
	// collapsed branches change, such as for shading every other row.
	At int
	// Depth is how many ancestors the item has in a tree.
	Depth int
	// Branch is set for an item that has children, or may have, and
	// Expanded for one that shows them.
	Branch, Expanded bool
	// Cursor is set for the row under the cursor, Selected for a selected
	// item, Hovered while the pointer is over the row, and Focused while
	// the collection has focus.
	Cursor, Selected, Hovered, Focused bool
	// Inside is how many items inside a branch are marked, in a multiple
	// selection, and Partial is set for a branch that isn't marked with
	// some of them marked, as [Model.Cascade] marks a branch with all of
	// them.
	Inside  int
	Partial bool
	// Matches are where the filter matched the item's text, as byte
	// offsets into it, in order. See [Highlight]. Ancestor is set for a row
	// the filter didn't match, shown only for the matches under it.
	Matches  []int
	Ancestor bool
	// Ink is the row's text styles, drawn onto its fill: those for the
	// cursor's row, or for any other, in the state it's in. It's set for
	// [Model.Render], and empty from [Model.Row].
	Ink RowText
	// Fill is the row's fill, as the collection draws it under what
	// [Model.Render] gives it: the cursor's, the pointer's, or none. It's set
	// for [Model.Render], and empty from [Model.Row].
	Fill lipgloss.Style

	// lines has bit d set while a tree's line at depth d goes on below the
	// row (see [Row.Continues]).
	lines uint64
}

// Continues reports whether a tree's line at depth goes on below the row,
// as guides draw it: at a depth less than the row's, whether its ancestor at
// that depth has a sibling shown after it, and at its own, whether the row
// has. It's false past a depth of 63.
func (r Row) Continues(depth int) bool {
	return depth >= 0 && depth < 64 && r.lines&(1<<depth) != 0
}

// Last reports whether the row is the last of its siblings shown.
func (r Row) Last() bool { return !r.Continues(r.Depth) }

// State is the row's state in the style contract: [style.Selected] under
// the cursor, [style.Focus] while the collection has focus, [style.Hover]
// under the pointer, and [style.Disabled] for a disabled item.
func (r Row) State() style.State {
	var st style.State
	if r.Cursor {
		st |= style.Selected
	}
	if r.Focused {
		st |= style.Focus
	}
	if r.Hovered {
		st |= style.Hover
	}
	if r.Item.Disabled {
		st |= style.Disabled
	}
	return st
}

// TextStyle is the style the row's item text is drawn in: Ink's Disabled for
// a disabled item, Danger for a dangerous one, and Text otherwise.
func (r Row) TextStyle() lipgloss.Style {
	switch {
	case r.Item.Disabled:
		return r.Ink.Disabled
	case r.Item.Danger:
		return r.Ink.Danger
	}
	return r.Ink.Text
}

// rowFlags are what a row is.
type rowFlags uint8

const (
	rowBranch rowFlags = 1 << iota
	rowExpanded
	rowInert
	rowDisabled
	rowMatched  // matched by the filter
	rowAncestor // shown only for the matches under it
)

// row is a row shown: an item of src, where it is in the tree, and where
// its filter matches are in the view's pos.
type row struct {
	src       Source
	i         int
	parent    int // the row of its parent, or -1
	depth     int
	score     int
	pos, npos int
	flags     rowFlags
	lines     uint64 // see [Row.Continues]
}

func (r row) has(f rowFlags) bool { return r.flags&f != 0 }

// view is the rows shown, worked out from the source: its items, flattened
// to the branches expanded, and filtered. A flat source with no filter is
// shown as it is, with no rows of its own, however many items it has.
type view struct {
	rows []row
	pos  []int
	// direct is set while the rows are the source's own items, n of them.
	direct bool
	n      int
	// matched is how many items the filter matched.
	matched int
	// headings keeps the headings of the groups a filter matches in.
	headings bool
	flat     bool // no item is a branch
	src      Source
	later    []bool // scratch for lines: whether a row has a child after
}

// count is how many rows there are.
func (v *view) count() int {
	if v.direct {
		return v.n
	}
	return len(v.rows)
}

// rowAt is row j.
func (v *view) rowAt(j int) row {
	if !v.direct {
		return v.rows[j]
	}
	r := row{src: v.src, i: j, parent: -1}
	it := v.src.Item(j)
	r.flags = flagsOf(&it)
	return r
}

func flagsOf(it *Item) rowFlags {
	var f rowFlags
	if it.Inert {
		f |= rowInert
	}
	if it.Disabled {
		f |= rowDisabled
	}
	if it.branch() {
		f |= rowBranch
	}
	return f
}

// build works the rows out from src, expanded as expanded has it, filtered
// by match when it isn't nil, the best matches first when rank is set and
// src is flat: within each heading's group, while the headings stay.
func (v *view) build(src Source, match MatchFunc, expanded map[string]bool, rank bool) {
	v.rows, v.pos, v.src, v.direct, v.n, v.matched = v.rows[:0], v.pos[:0], src, false, 0, 0
	v.flat = true
	if src == nil {
		v.direct, v.src = true, Items(nil)
		return
	}
	if match != nil {
		// The filter finds whether src is flat as it reads it.
		v.filter(src, 0, -1, match, expanded, false)
		if rank && v.flat {
			// Each heading's group on its own, as the headings stay put.
			byScore := func(a, b row) int { return b.score - a.score }
			from := 0
			for j := range v.rows {
				if v.rows[j].has(rowInert) {
					slices.SortStableFunc(v.rows[from:j], byScore)
					from = j + 1
				}
			}
			slices.SortStableFunc(v.rows[from:], byScore)
		}
		if !v.flat {
			v.lines()
		}
		return
	}
	for i := range src.Len() {
		if it := src.Item(i); it.branch() {
			v.flat = false
			break
		}
	}
	if v.flat {
		v.direct, v.n = true, src.Len()
		v.rows = nil // a direct view holds none, and a big one shouldn't linger
		return
	}
	v.walk(src, 0, -1, expanded)
	v.lines()
}

// lines works out which of a tree's lines go on below each row: those of
// its parent, and its own while a sibling is shown after it.
func (v *view) lines() {
	n := len(v.rows)
	if cap(v.later) < n+1 {
		v.later = make([]bool, n+1)
	}
	later := v.later[:n+1]
	clear(later)
	// Back to front, a row's sibling after it is seen first, by their
	// parent: the row's own line goes on past it.
	for j := n - 1; j >= 0; j-- {
		r := &v.rows[j]
		r.lines = 0
		if later[r.parent+1] && r.depth < 64 {
			r.lines = 1 << r.depth
		}
		later[r.parent+1] = true
	}
	// Front to back, the lines of its ancestors go on past it too.
	for j := range v.rows {
		if r := &v.rows[j]; r.parent >= 0 {
			r.lines |= v.rows[r.parent].lines
		}
	}
}

// walk adds the items of src, at depth, and the children of those expanded.
func (v *view) walk(src Source, depth, parent int, expanded map[string]bool) {
	for i := range src.Len() {
		it := src.Item(i)
		r := row{src: src, i: i, parent: parent, depth: depth, flags: flagsOf(&it)}
		open := r.has(rowBranch) && expanded[it.key()]
		if open {
			r.flags |= rowExpanded
		}
		v.rows = append(v.rows, r)
		if open && it.Children != nil {
			v.walk(it.Children, depth+1, len(v.rows)-1, expanded)
		}
	}
}

// filter adds the items of src, at depth, that match, and those with
// descendants that match, expanded to show them whatever was expanded
// before, reporting whether it added any. With all, it adds every item but
// inert ones, as it does the children of an expanded branch that matched,
// or of one among such children, matching them all the same. With the
// view's headings, a heading stays above the items it adds after it, up to
// the next inert row; separators don't stay.
func (v *view) filter(src Source, depth, parent int, match MatchFunc, expanded map[string]bool, all bool) bool {
	start := len(v.rows)
	// head is the row of the heading added last, until an item is added
	// after it, or -1: a heading with nothing under it is taken back.
	head := -1
	for i := range src.Len() {
		it := src.Item(i)
		if depth == 0 && it.branch() {
			v.flat = false
		}
		if it.Inert {
			if head >= 0 {
				v.rows = v.rows[:head]
			}
			head = -1
			if v.headings && it.Text != "" {
				head = len(v.rows)
				v.rows = append(v.rows, row{src: src, i: i, parent: parent, depth: depth, flags: flagsOf(&it)})
			}
			continue
		}
		at, pat := len(v.rows), len(v.pos)
		score, pos, ok := match(it.Text, v.pos)
		v.pos = pos
		r := row{src: src, i: i, parent: parent, depth: depth, score: score, pos: pat, npos: len(pos) - pat, flags: flagsOf(&it)}
		if ok {
			r.flags |= rowMatched
			v.matched++
		}
		v.rows = append(v.rows, r)
		every := (ok || all) && r.has(rowBranch) && expanded[it.key()]
		kids := it.Children != nil && v.filter(it.Children, depth+1, at, match, expanded, every)
		switch {
		case every:
			v.rows[at].flags |= rowExpanded
		case kids:
			v.rows[at].flags |= rowExpanded
			if !ok && !all {
				v.rows[at].flags |= rowAncestor
			}
		case !ok && !all:
			v.rows, v.pos = v.rows[:at], v.pos[:pat]
		}
		if len(v.rows) > at {
			head = -1
		}
	}
	if head >= 0 {
		v.rows = v.rows[:head]
	}
	return len(v.rows) > start
}
