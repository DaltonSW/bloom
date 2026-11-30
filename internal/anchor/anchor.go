// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package anchor places a box against a side or corner of another, as a
// layer anchored to a node is, flipping it to the opposite side when it does
// not fit on the one asked for, or, with [Scene.Fit], on whichever side
// hides the least of what is drawn on screen.
package anchor

import (
	"image"

	"bloomfx.dev/bloom/fx"
)

// Align is where a box against a side of another lines up along that side.
type Align uint8

const (
	// Start lines the box up with the start of the side: its left edge, or
	// its top for a side on the left or right.
	Start Align = iota
	// Center puts the box in the middle of the side, rounding toward the
	// start.
	Center
	// End lines the box up with the end of the side: its right edge, or its
	// bottom.
	End
)

// Place returns where a box of size goes against side of target, moved by
// offset and lined up by align, inside area, the side it goes on, and the
// most room it has there. The box goes on the side asked for when it fits
// there, and on the opposite one when it fits there instead, each way on its
// own for a corner. When it fits on neither, it goes on the one with more
// room, preferring the side asked for, and the room says how much it must
// shrink to fit. With no room at all on that side, such as beside a target
// as big as the area, the room is the whole area, and the box is shifted
// over target to stay inside it. See [Side], [Room], and [On].
func Place(target, area image.Rectangle, size image.Point, side fx.Direction, offset image.Point, align Align) (at image.Point, placed fx.Direction, room image.Point) {
	placed = Side(target, area, size, side, offset)
	room = Room(target, area, side, placed, offset)
	if room.X <= 0 || room.Y <= 0 {
		room = area.Size()
	}
	size = image.Pt(min(size.X, room.X), min(size.Y, room.Y))
	return On(target, area, size, side, placed, offset, align), placed, room
}

// Side returns the side of target a box of size goes on, asked to go on
// side, moved by offset, inside area. It is side when the box fits there,
// and the opposite one when it fits there instead. When it fits on neither,
// it is the one with more room, and side when they have as much. A corner
// is two sides, one each way, and flips each way on its own. The offset is
// mirrored on the axes it flips, so a gap stays between the box and target.
func Side(target, area image.Rectangle, size image.Point, side fx.Direction, offset image.Point) fx.Direction {
	dx, dy := side.Vector()
	if flip(target.Min.X, target.Max.X, area.Min.X, area.Max.X, size.X, dx, offset.X) {
		dx = -dx
	}
	if flip(target.Min.Y, target.Max.Y, area.Min.Y, area.Max.Y, size.Y, dy, offset.Y) {
		dy = -dy
	}
	return sideOf(dx, dy)
}

// Room returns how big a box can be against placed, the side [Side] chose
// for a box asked to go on asked, moved by offset, without covering target
// or leaving area. Along a side, it is the whole of the area.
func Room(target, area image.Rectangle, asked, placed fx.Direction, offset image.Point) image.Point {
	offset = mirror(asked, placed, offset)
	dx, dy := placed.Vector()
	return image.Pt(
		room(target.Min.X, target.Max.X, area.Min.X, area.Max.X, dx, offset.X),
		room(target.Min.Y, target.Max.Y, area.Min.Y, area.Max.Y, dy, offset.Y),
	)
}

// On returns where a box of size goes against placed, a side [Side] chose
// for a box asked to go on asked, without flipping it again: offset is
// mirrored on the axes placed flips, and a box that does not fit is shifted
// to stay inside area. Along a side, the box is lined up by align; at a
// corner, it is beyond the corner each way.
func On(target, area image.Rectangle, size image.Point, asked, placed fx.Direction, offset image.Point, align Align) image.Point {
	offset = mirror(asked, placed, offset)
	dx, dy := placed.Vector()
	x := axis(target.Min.X, target.Max.X, area.Min.X, area.Max.X, size.X, dx, offset.X, align)
	y := axis(target.Min.Y, target.Max.Y, area.Min.Y, area.Max.Y, size.Y, dy, offset.Y, align)
	return image.Pt(x, y)
}

// mirror returns offset mirrored on the axes placed is on the other side
// of from asked.
func mirror(asked, placed fx.Direction, offset image.Point) image.Point {
	ax, ay := asked.Vector()
	dx, dy := placed.Vector()
	if dx != ax {
		offset.X = -offset.X
	}
	if dy != ay {
		offset.Y = -offset.Y
	}
	return offset
}

// axis returns where a box n cells long goes on one axis against a node
// from lo to hi, in an area from start to end. A d of 0 lines it up with
// the node by align, less than 0 places it after hi, and more than 0 before
// lo. It is shifted to stay inside the area.
func axis(lo, hi, start, end, n, d, offset int, align Align) int {
	var at int
	switch {
	case d < 0:
		at = hi + offset
	case d > 0:
		at = lo - n + offset
	case align == Center:
		// Rounded down, toward the start, for a box longer than the node too.
		spare := hi - lo - n
		at = lo + (spare-spare&1)/2 + offset
	case align == End:
		at = hi - n + offset
	default:
		at = lo + offset
	}
	return min(max(at, start), end-n)
}

// flip reports whether a box n cells long, on the side of a node from lo to
// hi that d points away from, as for axis, goes on the other side: when it
// does not fit on its own, and fits on the other or has more room there.
func flip(lo, hi, start, end, n, d, offset int) bool {
	if d == 0 {
		return false
	}
	here, there := room(lo, hi, start, end, d, offset), room(lo, hi, start, end, -d, -offset)
	if n <= here {
		return false
	}
	return n <= there || there > here
}

// room returns how long a box can be on one axis on the side of a node from
// lo to hi that d points away from, as for axis, moved by offset, inside an
// area from start to end: all of it for a d of 0.
func room(lo, hi, start, end, d, offset int) int {
	switch {
	case d < 0:
		return max(end-(hi+offset), 0)
	case d > 0:
		return max(lo+offset-start, 0)
	}
	return end - start
}

// Opposite returns the side or corner across from d.
func Opposite(d fx.Direction) fx.Direction {
	dx, dy := d.Vector()
	return sideOf(-dx, -dy)
}

// sideOf returns the side or corner whose vector is dx, dy.
func sideOf(dx, dy int) fx.Direction {
	for _, d := range [...]fx.Direction{fx.Bottom, fx.Top, fx.Left, fx.Right, fx.TopLeft, fx.TopRight, fx.BottomLeft, fx.BottomRight} {
		if x, y := d.Vector(); x == dx && y == dy {
			return d
		}
	}
	return 0
}
