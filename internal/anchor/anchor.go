// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Package anchor places a box against a side or corner of another box, for
// example a layer anchored to a node. [Place] flips the box to the opposite
// side when it does not fit on the side asked for. [Scene.Fit] instead picks
// the side where the box hides the least of what is drawn on screen.
//
// [Arrow], [Stem], and [Tip] find the cells of an arrow that points from a
// placed box to its target.
package anchor

import (
	"image"

	"bloomfx.dev/bloom/fx"
)

// Align is how a box placed against a side of another box lines up along
// that side.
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

// Place returns where a box of size goes against side of target, inside
// area. The box is moved by offset and lined up by align. Place also returns
// the side the box is placed on, and the most room it has there.
//
// The box goes on the side asked for when it fits there, or on the opposite
// side when it fits only there. A corner flips on each axis separately. When
// the box fits on neither side, it goes on the one with more room,
// preferring the side asked for. The box must then shrink to the returned
// room.
//
// A target as big as the area leaves no room at all on that side. The room
// is then the whole area, and the box is shifted over target to stay inside
// the area. See [Side], [Room], and [On].
func Place(target, area image.Rectangle, size image.Point, side fx.Direction, offset image.Point, align Align) (at image.Point, placed fx.Direction, room image.Point) {
	placed = Side(target, area, size, side, offset)
	room = Room(target, area, side, placed, offset)
	if room.X <= 0 || room.Y <= 0 {
		room = area.Size()
	}
	size = image.Pt(min(size.X, room.X), min(size.Y, room.Y))
	return On(target, area, size, side, placed, offset, align), placed, room
}

// Side returns the side of target that a box of size goes on, inside area,
// when asked to go on side and moved by offset. It returns side when the box
// fits there, or the opposite side when the box fits only there. When the
// box fits on neither, it returns the one with more room, or side when both
// have as much.
//
// A corner is a side on each axis, and flips on each axis separately. The
// offset is mirrored on an axis that flips, so a gap between the box and
// target is kept.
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

// Room returns how big a box can be against placed without covering target
// or leaving area. placed is the side that [Side] chose for a box asked to
// go on asked, and offset is how far the box is moved. Along a side, the
// room is the full length of the area.
func Room(target, area image.Rectangle, asked, placed fx.Direction, offset image.Point) image.Point {
	offset = mirror(asked, placed, offset)
	dx, dy := placed.Vector()
	return image.Pt(
		room(target.Min.X, target.Max.X, area.Min.X, area.Max.X, dx, offset.X),
		room(target.Min.Y, target.Max.Y, area.Min.Y, area.Max.Y, dy, offset.Y),
	)
}

// On returns where a box of size goes against placed, the side that [Side]
// chose for a box asked to go on asked. It does not flip the box again. The
// offset is mirrored on the axes where placed is flipped from asked, and a
// box that does not fit is shifted to stay inside area.
//
// Against a side, the box is lined up along it by align. At a corner, the
// box is past the corner on both axes, and align is not used.
func On(target, area image.Rectangle, size image.Point, asked, placed fx.Direction, offset image.Point, align Align) image.Point {
	offset = mirror(asked, placed, offset)
	dx, dy := placed.Vector()
	x := axis(target.Min.X, target.Max.X, area.Min.X, area.Max.X, size.X, dx, offset.X, align)
	y := axis(target.Min.Y, target.Max.Y, area.Min.Y, area.Max.Y, size.Y, dy, offset.Y, align)
	return image.Pt(x, y)
}

// mirror returns offset mirrored on each axis that placed flips from asked.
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

// axis returns where a box n cells long goes on one axis, next to a node
// from lo to hi, in an area from start to end. The box is shifted to stay
// inside the area. d is this axis of the side's [fx.Direction.Vector], which
// points away from the side:
//
//   - Less than 0 places the box after hi.
//   - More than 0 places the box before lo.
//   - 0 lines the box up with the node by align.
func axis(lo, hi, start, end, n, d, offset int, align Align) int {
	var at int
	switch {
	case d < 0:
		at = hi + offset
	case d > 0:
		at = lo - n + offset
	case align == Center:
		// Round down, toward the start, even for a box longer than the node.
		spare := hi - lo - n
		at = lo + (spare-spare&1)/2 + offset
	case align == End:
		at = hi - n + offset
	default:
		at = lo + offset
	}
	return min(max(at, start), end-n)
}

// flip reports whether a box n cells long goes on the opposite side of a
// node from lo to hi. d gives the side asked for, as for axis. The box flips
// when it does not fit on that side, and either fits on the opposite one or
// has more room there.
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

// room returns how long a box can be on one axis, beside a node from lo to
// hi, inside an area from start to end. d gives the side the box is on, as
// for axis, and offset is how far the box is moved. For a d of 0, the room
// is the whole length of the area.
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

// Arrow returns the cell for an arrow on the edge of box that faces target,
// where box is placed against side of target. The cell is in the middle of
// the part of target beside the box, but never on a corner of the box. When
// target is beside only a corner, the arrow goes in the cell next to that
// corner.
//
// Arrow reports false in these cases:
//
//   - side is a corner.
//   - box is too small to have a border around something.
//   - box is over target.
//   - No part of target is beside the edge of box.
func Arrow(box, target image.Rectangle, side fx.Direction) (image.Point, bool) {
	if box.Overlaps(target) || box.Dx() < 3 || box.Dy() < 3 {
		return image.Point{}, false
	}
	// lo and hi are the span of the edge between the corners. from and to
	// are the span of target beside the edge.
	var lo, hi, from, to, edge int
	vertical := side == fx.Left || side == fx.Right
	switch side {
	case fx.Bottom:
		edge = box.Min.Y
	case fx.Top:
		edge = box.Max.Y - 1
	case fx.Right:
		edge = box.Min.X
	case fx.Left:
		edge = box.Max.X - 1
	case fx.TopLeft, fx.TopRight, fx.BottomLeft, fx.BottomRight:
		return image.Point{}, false
	}
	if vertical {
		lo, hi, from, to = box.Min.Y+1, box.Max.Y-1, target.Min.Y, target.Max.Y
	} else {
		lo, hi, from, to = box.Min.X+1, box.Max.X-1, target.Min.X, target.Max.X
	}
	if from, to = max(from, lo-1), min(to, hi+1); from >= to || lo >= hi {
		return image.Point{}, false
	}
	mid := min(max((from+to-1)/2, lo), hi-1)
	if vertical {
		return image.Pt(edge, mid), true
	}
	return image.Pt(mid, edge), true
}

// Stem returns the cells between an arrow and target, in the arrow's row or
// column. at is the arrow's cell on the edge of a box placed against side of
// target. Stem returns an empty rectangle when the box touches target, or
// when the arrow is not beside target.
func Stem(at image.Point, target image.Rectangle, side fx.Direction) image.Rectangle {
	var r image.Rectangle
	switch side {
	case fx.Bottom:
		r = image.Rect(at.X, target.Max.Y, at.X+1, at.Y)
	case fx.Top:
		r = image.Rect(at.X, at.Y+1, at.X+1, target.Min.Y)
	case fx.Right:
		r = image.Rect(target.Max.X, at.Y, at.X, at.Y+1)
	case fx.Left:
		r = image.Rect(at.X+1, at.Y, target.Min.X, at.Y+1)
	case fx.TopLeft, fx.TopRight, fx.BottomLeft, fx.BottomRight:
		return image.Rectangle{}
	}
	// The arrow must be beside target, within its span across the stem.
	if side == fx.Left || side == fx.Right {
		if at.Y < target.Min.Y || at.Y >= target.Max.Y {
			return image.Rectangle{}
		}
	} else if at.X < target.Min.X || at.X >= target.Max.X {
		return image.Rectangle{}
	}
	if r.Empty() {
		return image.Rectangle{}
	}
	return r
}

// Tip returns the cell of stem that is next to the target. stem is the gap
// between the target and a box placed against side of it. It must not be
// empty, which is what [Stem] returns for a box that touches its target.
func Tip(stem image.Rectangle, side fx.Direction) image.Point {
	if side == fx.Top || side == fx.Left {
		return stem.Max.Sub(image.Pt(1, 1))
	}
	return stem.Min
}
