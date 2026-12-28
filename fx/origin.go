// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package fx

import "image"

// Origin is a spot an effect works from, for example the spot a dialog opens
// from. It is either a cell on screen, such as where the user clicked, or a
// side, a corner, or the middle of the node. Build one with [At] or [Side],
// or use [Middle].
//
// The zero value is no spot. Each effect that takes an Origin documents what
// it does then.
type Origin struct {
	at   image.Point
	side Direction
	kind originKind
}

type originKind uint8

const (
	originNone originKind = iota
	originSide
	originAt
)

// Middle is the middle of a node.
var Middle = Origin{kind: originSide}

// At returns the Origin at cell p, in frame coordinates. Use it, for example,
// for where a click was, or for the middle of a button's rectangle from the
// previous frame.
func At(p image.Point) Origin { return Origin{at: p, kind: originAt} }

// Side returns the Origin at side or corner d of a node. For example, a menu
// that drops down from its top edge uses [Top]. The zero value of d gives the
// middle, like [Middle].
func Side(d Direction) Origin { return Origin{side: d, kind: originSide} }

// IsZero reports whether o is the zero value, which is no spot.
func (o Origin) IsZero() bool { return o.kind == originNone }

// Cell returns the cell of node r nearest to o, relative to r's top-left
// cell. For a point on r, that is the cell itself. For a side it is the
// side's middle cell, and for a corner it is the corner cell. For [Middle] or
// the zero value, it is the middle cell of r. An empty r gives the
// zero point.
func (o Origin) Cell(r image.Rectangle) image.Point {
	if r.Empty() {
		return image.Point{}
	}
	x, y := o.point(r)
	return image.Pt(
		min(max(int(x), 0), r.Dx()-1),
		min(max(int(y), 0), r.Dy()-1),
	)
}

// point returns where o is relative to r's top-left corner, with each cell
// spanning one unit. A point from [At] is the middle of its cell, and may be
// off r. A side or corner is on r's own edges. For example, the middle of a
// 10×4 node is (5, 2), and its bottom right corner is (10, 4).
func (o Origin) point(r image.Rectangle) (x, y float64) {
	if o.kind == originAt {
		p := o.at.Sub(r.Min)
		return float64(p.X) + 0.5, float64(p.Y) + 0.5
	}
	dx, dy := o.side.Vector()
	return edge(dx, r.Dx()), edge(dy, r.Dy())
}

// edge returns the position of a side along n cells. d is the direction from
// that side toward the opposite one: 1 gives the start, -1 gives the end, and
// 0 gives the middle.
func edge(d, n int) float64 {
	switch {
	case d > 0:
		return 0
	case d < 0:
		return float64(n)
	}
	return float64(n) / 2
}
