// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package table

import (
	"slices"

	"bloomfx.dev/bloom/flex"
	"github.com/charmbracelet/x/ansi"
)

// plan is where a layout places the columns: those shown, left to right,
// and whether more are scrolled off either side.
type plan struct {
	// width is how wide the rows are, and gutter how wide the gutter left of
	// the cells is.
	width, gutter int
	// cols are the columns shown, the pinned first, and order those the
	// cursor can reach, shown or scrolled off, but not left out.
	cols  []slot
	order []int
	// hoff is the first column shown of those not pinned, as an index into
	// them, once kept in reach of the cursor's column. left and right are
	// set while columns are scrolled off that side.
	hoff        int
	left, right bool
}

// slot is a column as a layout places it: its index in the columns given,
// where it starts in the row, and how wide it is, padding included.
type slot struct {
	c, x, w int
	pinned  bool
}

// find is the slot of column c, or nil when it isn't shown.
func (p *plan) find(c int) *slot {
	for i := range p.cols {
		if p.cols[i].c == c {
			return &p.cols[i]
		}
	}
	return nil
}

// order is the columns in the order they're shown: the pinned first, and
// those that aren't after them, each in the order given.
func (m *Model[T]) order() (pinned, rest []int) {
	for c := range m.cols {
		if m.cols[c].pinned {
			pinned = append(pinned, c)
		} else {
			rest = append(rest, c)
		}
	}
	return pinned, rest
}

// track is column c's sizing.
func (m *Model[T]) track(sz Sizes, c int) flex.Track {
	col := &m.cols[c]
	basis, lo, hi := col.trackFor(m.naturalOf(sz, c), m.widths[c], sz.Pad)
	return flex.Track{Basis: basis, Min: lo, Max: hi, Grow: col.grow, Shrink: 1, Collapse: col.collapse}
}

// naturalOf is column c's natural width: its widest value's, or its title's,
// with room for the sort's mark when it can be sorted by.
func (m *Model[T]) naturalOf(sz Sizes, c int) int {
	w := ansi.StringWidth(m.cols[c].title)
	if m.cols[c].compare != nil {
		w += sz.Sort
	}
	return max(w, m.natural[c])
}

// place works out where the columns go in rows width cells wide, with the
// room sz says goes around their values, keeping the column of a cell cursor
// in sight: every column that fits, shrunk to fit, the least important left
// out first, and once those that can't be left out don't fit at their
// narrowest, the pinned and as many of the rest as fit from where they're
// scrolled to. Stacked, it's every column, however wide.
func (m *Model[T]) place(sz Sizes, width int) plan {
	p := plan{width: width, gutter: sz.Gutter}
	if len(m.cols) == 0 {
		return p
	}
	avail := max(width-p.gutter, 0)
	gap := sz.Gap
	pinned, rest := m.order()
	all := append(append(make([]int, 0, len(m.cols)), pinned...), rest...)

	tracks := make([]flex.Track, len(all))
	for i, c := range all {
		tracks[i] = m.track(sz, c)
	}
	var sizes []int
	if sz.Stacked {
		for _, t := range tracks {
			sizes = append(sizes, t.Basis)
		}
	} else {
		sizes = fit(tracks, avail, gap)
	}
	if sz.Stacked || !overflows(sizes, avail, gap) {
		p.lay(all, sizes, gap, len(pinned))
		for _, s := range p.cols {
			p.order = append(p.order, s.c)
		}
		return p
	}

	// Those that can't be left out don't fit: the pinned keep their room,
	// at their narrowest, and the rest scroll, those of them that collapsed
	// staying out.
	var scroll []int
	for i, c := range all {
		if i >= len(pinned) && sizes[i] != flex.Collapsed {
			scroll = append(scroll, c)
		}
	}
	p.order = append(append(p.order, pinned...), scroll...)
	used := 0
	for _, c := range pinned {
		used += m.track(sz, c).Min + gap
	}
	room := max(avail-used, 0)
	p.hoff = m.reach(sz, scroll, room, gap)

	// From hoff, as many as fit at their narrowest; the first always shows,
	// cut to the room there is.
	shown := append(make([]int, 0, len(all)), pinned...)
	left := room
	for i := p.hoff; i < len(scroll); i++ {
		need := m.track(sz, scroll[i]).Min
		if i > p.hoff {
			need += gap
		}
		if need > left && i > p.hoff {
			p.right = true
			break
		}
		shown = append(shown, scroll[i])
		left -= need
	}
	p.left = p.hoff > 0
	tracks = tracks[:len(shown)]
	for i, c := range shown {
		tracks[i] = m.track(sz, c)
	}
	sizes = flex.Split(sizes, avail, gap, tracks, flex.ShrinkByBasis)
	p.lay(shown, sizes, gap, len(pinned))
	return p
}

// fit splits avail cells between tracks, gap apart, as flex does, but
// leaves out the columns that can be, the least important first, and of
// those the last, before any other is cut narrower than its values.
func fit(tracks []flex.Track, avail, gap int) []int {
	sizes := flex.Split(nil, avail, gap, tracks, flex.ShrinkByBasis)
	for {
		cut := false
		for i, t := range tracks {
			if sizes[i] != flex.Collapsed && !t.Empty() && sizes[i] < min(t.Basis, max(t.Max, t.Basis)) && t.Collapse == 0 {
				cut = true
				break
			}
		}
		if !cut {
			return sizes
		}
		// The least important column still shown, the last of those tied.
		drop := -1
		for i, t := range tracks {
			if t.Collapse > 0 && !t.Empty() && sizes[i] != flex.Collapsed &&
				(drop < 0 || t.Collapse <= tracks[drop].Collapse) {
				drop = i
			}
		}
		if drop < 0 {
			return sizes
		}
		dropped := slices.Clone(tracks)
		dropped[drop] = flex.Track{}
		tracks = dropped
		sizes = flex.Split(sizes, avail, gap, tracks, flex.ShrinkByBasis)
		sizes[drop] = flex.Collapsed
	}
}

// reach is the first of the columns scroll to show, room cells wide, each
// gap apart: where they're scrolled to, moved as little as it can be to
// show the column under a cell cursor whole.
func (m *Model[T]) reach(sz Sizes, scroll []int, room, gap int) int {
	hoff := min(max(m.hoff, 0), max(len(scroll)-1, 0))
	if m.cursor != CursorCell {
		return hoff
	}
	at := -1
	for i, c := range scroll {
		if c == m.col {
			at = i
		}
	}
	if at < 0 {
		return hoff
	}
	if at < hoff {
		return at
	}
	// From the cursor's column back, as many as fit before it.
	for hoff < at {
		need := 0
		for i := hoff; i <= at; i++ {
			need += m.track(sz, scroll[i]).Min
			if i > hoff {
				need += gap
			}
		}
		if need <= room {
			break
		}
		hoff++
	}
	return hoff
}

// lay places the columns cols, at sizes, gap apart, after the gutter, the
// first pinned of them pinned.
func (p *plan) lay(cols, sizes []int, gap, pinned int) {
	x := p.gutter
	first := true
	for i, c := range cols {
		w := sizes[i]
		if w == flex.Collapsed || w <= 0 {
			continue
		}
		if !first {
			x += gap
		}
		p.cols = append(p.cols, slot{c: c, x: x, w: w, pinned: i < pinned})
		x += w
		first = false
	}
}

// overflows reports whether sizes, gap apart, are wider than width.
func overflows(sizes []int, width, gap int) bool {
	total, shown := 0, 0
	for _, w := range sizes {
		if w != flex.Collapsed && w > 0 {
			total += w
			shown++
		}
	}
	return total+gap*max(shown-1, 0) > width
}
