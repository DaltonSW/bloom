// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package bloom

import (
	"cmp"
	"image"

	"bloomfx.dev/bloom/internal/anchor"
)

// arrangeLayer places a layer of an overlay laid out in r.
func (e *engine) arrangeLayer(i int, r image.Rectangle) {
	n, _ := e.boxes[i].child.(LayerNode)
	if n.float {
		r = e.area
	}
	area := r.Inset(n.margin)
	kid := e.firstKid(i)

	// The components in the layer see the side it goes on, which is the one
	// asked for until it is known whether the layer fits there.
	defer func(side Direction) { e.side = side }(e.side)
	e.side = 0
	var target image.Rectangle
	if n.side != 0 {
		var ok bool
		if target, ok = e.anchorOf(n); !ok {
			e.boxes[i].hidden = true
			return
		}
		e.side = n.side
	}

	built := len(e.boxes)
	w, h := e.layerSize(n, kid, Size{W: area.Dx(), H: area.Dy()}, target)
	var at image.Point
	if n.side != 0 {
		asked, off, align := e.side, image.Pt(n.offsetX, n.offsetY), n.along.anchor()
		var (
			side Direction
			room image.Point
		)
		at, side, room = anchor.Place(target, area, image.Pt(w, h), asked, off, align)
		e.side = side
		rebuild := side != asked && len(e.boxes) > built
		if rebuild {
			// Measuring built components, which may have built themselves
			// for the side asked for, so the layer's child is built again
			// for the side it goes on, and placed there at its new size.
			// What was built before stays in the arena, unreachable and
			// never arranged, as boxes a component built for other space do.
			kid = e.build(n.child, i, 0)
			b := &e.boxes[i]
			b.kidsOff, b.kidsLen = len(e.kids), 1
			e.kids = append(e.kids, kid)
		}
		if rebuild || w > room.X || h > room.Y {
			// Measured again in the room it has, so what it holds, such as
			// a list, can show less of itself and scroll, rather than be cut.
			w, h = e.layerSize(n, kid, Size{W: room.X, H: room.Y}, target)
			at = anchor.On(target, area, image.Pt(w, h), asked, side, off, align)
		}
	} else {
		at = area.Min.Add(image.Pt(n.x.offset(w, area.Dx())+n.offsetX, n.y.offset(h, area.Dy())+n.offsetY))
	}

	lr := image.Rectangle{Min: at, Max: at.Add(image.Pt(w, h))}
	if e.motion != nil && !n.id.IsZero() && n.animation != nil {
		lr = e.animate(i, n.id, n.animation, n.moves, lr)
		defer func(at image.Point) { e.moved = at }(e.moved)
		e.moved = lr.Min
	}
	e.boxes[i].rect = lr
	if n.arrow != (Arrow{}) && n.side != 0 {
		e.placeArrow(i, n.arrow, lr, target)
	}
	if e.presence != nil && n.exit != nil {
		e.presence.placed(n.id, lr.Sub(r.Min))
	}
	e.arrange(kid, lr)
}

// anchor returns where a layer anchored with a lines up along the side of
// its node.
func (a Align) anchor() anchor.Align {
	switch a {
	case Center:
		return anchor.Center
	case End:
		return anchor.End
	case Stretch, Start:
	}
	return anchor.Start
}

// layerSize returns the size of layer n, whose child is box kid, within
// avail. A side the layer fits to its child is measured with the other side
// at the layer's size, as the child is drawn, so content that wraps in a
// layer of fixed width gets the height it wraps to there. A layer anchored
// with [Stretch] to the side of target is at least as long as that side,
// and none is bigger than its [LayerNode.Max].
func (e *engine) layerSize(n LayerNode, kid int, avail Size, target image.Rectangle) (w, h int) {
	if n.maxW > 0 {
		avail.W = min(avail.W, n.maxW)
	}
	if n.maxH > 0 {
		avail.H = min(avail.H, n.maxH)
	}
	w, h = min(max(n.w, 0), avail.W), min(max(n.h, 0), avail.H)
	if n.side != 0 && n.along == Stretch {
		// At least as long as the side, measured at its natural length. Where
		// that length is the one it gets, the measure gives the other side
		// too, rather than measuring again at the same size.
		switch dx, dy := n.side.Vector(); {
		case dx == 0 && w == 0:
			s := e.measure(kid, Size{W: avail.W, H: cmp.Or(h, avail.H)})
			w = min(max(s.W, target.Dx()), avail.W)
			if w == s.W && h == 0 {
				h = s.H
			}
		case dy == 0 && h == 0:
			s := e.measure(kid, Size{W: cmp.Or(w, avail.W), H: avail.H})
			h = min(max(s.H, target.Dy()), avail.H)
			if h == s.H && w == 0 {
				w = s.W
			}
		}
	}
	if w == 0 || h == 0 {
		s := e.measure(kid, Size{W: cmp.Or(w, avail.W), H: cmp.Or(h, avail.H)})
		w, h = cmp.Or(w, s.W), cmp.Or(h, s.H)
	}
	return w, h
}

// placeArrow notes arrow a of layer box i, at lr against e.side of target,
// for paintArrow to draw: its glyph on the edge facing target, and the gap
// between them for its stem, or for the glyph itself when a is drawn
// outside the layer.
func (e *engine) placeArrow(i int, a Arrow, lr, target image.Rectangle) {
	g := a.glyph(e.side)
	at, ok := arrowAt(lr, target, e.side)
	if g == "" || !ok {
		return
	}
	stem := stemAt(at, target, e.side)
	la := layerArrow{box: i, at: at, glyph: g, stem: stem, stemGlyph: a.stem(e.side)}
	if a.Outside && !stem.Empty() {
		la.glyph, la.tip, la.tipGlyph = "", tipOf(stem, e.side), g
	}
	e.arrows = append(e.arrows, la)
}

// layerArrow is the glyph of a layer's [Arrow], box, at the cell at on its
// edge facing its node, and its stem, the cells of stem between the edge
// and the node, which are drawn stemGlyph. An arrow drawn outside the layer
// has no glyph on its edge, and tipGlyph at tip, the cell of the stem next
// to the node.
type layerArrow struct {
	box       int
	at        image.Point
	glyph     string
	stem      image.Rectangle
	stemGlyph string
	tip       image.Point
	tipGlyph  string
}

// tipOf returns the cell of stem, the gap between a layer placed against
// side of its node and the node, next to the node.
func tipOf(stem image.Rectangle, side Direction) image.Point {
	if side == Top || side == Left {
		return stem.Max.Sub(image.Pt(1, 1))
	}
	return stem.Min
}

// stemAt returns the cells between at, the cell of an arrow on the edge of
// a layer placed against side of target, and target, in at's row or
// column: empty for a layer against target, or an arrow not beside it.
func stemAt(at image.Point, target image.Rectangle, side Direction) image.Rectangle {
	var r image.Rectangle
	switch side {
	case Bottom:
		r = image.Rect(at.X, target.Max.Y, at.X+1, at.Y)
	case Top:
		r = image.Rect(at.X, at.Y+1, at.X+1, target.Min.Y)
	case Right:
		r = image.Rect(target.Max.X, at.Y, at.X, at.Y+1)
	case Left:
		r = image.Rect(at.X+1, at.Y, target.Min.X, at.Y+1)
	case TopLeft, TopRight, BottomLeft, BottomRight:
		return image.Rectangle{}
	}
	// Beside target: in its span across the stem.
	if side == Left || side == Right {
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

// arrowAt returns the cell on the edge of a layer at lr facing target, the
// node it was placed against side of, that its arrow goes in: in the middle
// of the part of target beside the layer, kept off the layer's corners, so
// a target beside a corner has it in the next cell. It reports false for a
// corner side, a layer too small to have a border around something, one
// over target, and one with no part of target beside its edge.
func arrowAt(lr, target image.Rectangle, side Direction) (image.Point, bool) {
	if lr.Overlaps(target) || lr.Dx() < 3 || lr.Dy() < 3 {
		return image.Point{}, false
	}
	// lo and hi are the span of the edge between the corners, and from and
	// to the span of target beside it.
	var lo, hi, from, to, edge int
	vertical := side == Left || side == Right
	switch side {
	case Bottom:
		edge = lr.Min.Y
	case Top:
		edge = lr.Max.Y - 1
	case Right:
		edge = lr.Min.X
	case Left:
		edge = lr.Max.X - 1
	case TopLeft, TopRight, BottomLeft, BottomRight:
		return image.Point{}, false
	}
	if vertical {
		lo, hi, from, to = lr.Min.Y+1, lr.Max.Y-1, target.Min.Y, target.Max.Y
	} else {
		lo, hi, from, to = lr.Min.X+1, lr.Max.X-1, target.Min.X, target.Max.X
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

// anchorOf returns the rectangle layer n is anchored to, if it is on
// screen: its node, or the part of it the layer is anchored in, which must
// be in sight.
func (e *engine) anchorOf(n LayerNode) (image.Rectangle, bool) {
	i, vis := e.shown(n.anchor)
	if i < 0 {
		return image.Rectangle{}, false
	}
	r := e.boxes[i].rect
	if !n.in {
		return r, true
	}
	r = n.within.Add(r.Min)
	if r.Empty() {
		return r, r.Min.In(vis)
	}
	return r, r.Overlaps(vis)
}

// shown returns the index of the box with ID id, if some of it is on screen,
// and the part of it that is, or -1, as for the empty ID, which is no box's.
func (e *engine) shown(id ID) (int, image.Rectangle) {
	if id.IsZero() {
		return -1, image.Rectangle{}
	}
	for i := range e.boxes {
		b := &e.boxes[i]
		if b.meta.id != id || b.hidden {
			continue
		}
		// A layer that floats is clipped to the screen, not to what it is in.
		vis := b.rect.Intersect(e.area)
		for p := i; !vis.Empty() && !e.boxes[p].float && e.boxes[p].parent >= 0; {
			p = e.boxes[p].parent
			vis = vis.Intersect(e.boxes[p].rect)
		}
		if !vis.Empty() {
			return i, vis
		}
	}
	return -1, image.Rectangle{}
}
