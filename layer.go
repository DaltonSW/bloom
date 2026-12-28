// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package bloom

import (
	"cmp"
	"image"
	"slices"
	"time"

	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/canvas"
	"bloomfx.dev/bloom/fx"
	"bloomfx.dev/bloom/internal/anchor"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
)

// OverlayNode puts layers over a base. Build one with [Overlay].
type OverlayNode struct {
	meta

	base   Child
	layers []LayerNode
}

// Overlay draws layers, in order, over base, which gets all the overlay's
// space. Layers do not take space from the base.
func Overlay(base Child, layers ...LayerNode) OverlayNode {
	if base == nil {
		base = Text("")
	}
	return OverlayNode{base: base, layers: layers}
}

// LayerNode is a child of an [Overlay], such as a dialog, placed over the
// base. Build one with [Layer].
type LayerNode struct {
	meta

	child     Child
	x, y      Align
	offsetX   int
	offsetY   int
	margin    int
	w, h      int
	maxW      int
	maxH      int
	anchor    ID
	side      Direction // the side anchored to, or zero for a layer not anchored to a node
	along     Align     // where an anchored layer lines up along the side of its node
	within    image.Rectangle
	in        bool // anchored to within, relative to the node, rather than to all of it
	arrow     Arrow
	modal     bool
	float     bool
	absent    bool
	leaving   bool // drawn by a presence animating out, so it takes no input
	clear     bool
	backdrop  []fx.Effect
	shadowX   int
	shadowY   int
	shadow    []fx.Effect
	t         float64
	effects   []fx.Effect
	animation *layoutAnimation
	moves     []fx.Effect
	enter     *layerMotion
	exit      *layerMotion
}

// layerMotion is how a layer enters or exits: the options of its progress,
// and the effects drawn with it.
type layerMotion struct {
	opts    []anim.Option
	effects []fx.Effect
}

// Layer returns a layer showing child at its natural size, in the middle of
// its overlay.
func Layer(child Child) LayerNode {
	return LayerNode{child: child, x: Center, y: Center, along: Start, t: 1}
}

// Anchor sets where the layer goes in its overlay on each axis.
func (n LayerNode) Anchor(x, y Align) LayerNode { n.x, n.y = x, y; return n }

// Offset moves the layer from where it is anchored.
func (n LayerNode) Offset(x, y int) LayerNode { n.offsetX, n.offsetY = x, y; return n }

// Margin keeps the layer at least cells away from the overlay's edges, or
// the screen's for a layer that floats, shrinking it if needed.
func (n LayerNode) Margin(cells int) LayerNode { n.margin = max(cells, 0); return n }

// Size sets the layer's size; zero for either is the child's natural size
// on that axis, measured with the other axis at the layer's size, so a layer
// of fixed width is as tall as its content wraps to at that width. The size
// is clamped to the overlay, or the screen for a layer that floats, less the
// margin.
func (n LayerNode) Size(w, h int) LayerNode { n.w, n.h = w, h; return n }

// Max sets the largest the layer gets, as [SlotNode.Max] does for a slot: a
// child of its natural size up to w×h, which content that wraps, such as
// text, wraps to, and a list that scrolls scrolls in. Zero or less for
// either is no limit on that axis but the overlay's, or the screen's. It
// limits the size set with [LayerNode.Size] and the length [Stretch] gives
// an anchored layer too, and the layer shrinks further where there isn't
// that much room:
//
//	bloom.Layer(bloom.Box(card, help)).AnchorTo(id, bloom.Bottom).Max(40, 10)
func (n LayerNode) Max(w, h int) LayerNode { n.maxW, n.maxH = max(w, 0), max(h, 0); return n }

// Place puts the layer at r in its overlay, or on the screen for a layer
// that floats, for a layer whose place and size the model keeps, such as a
// window that is dragged around. It is Anchor(Start, Start), Offset to
// r.Min, and Size of r's, which a zero width or height of r leaves to the
// child as Size does, and it undoes AnchorTo.
func (n LayerNode) Place(r image.Rectangle) LayerNode {
	n.x, n.y, n.anchor, n.side = Start, Start, "", 0
	n.offsetX, n.offsetY = r.Min.X, r.Min.Y
	n.w, n.h = r.Dx(), r.Dy()
	return n
}

// AnchorTo places the layer against side of the node with ID id, such as a
// dropdown below its input, lined up with its start, as [LayerNode.AnchorAlign]
// changes, and shifted along the side to stay inside the overlay. A corner
// places the layer diagonally off that corner of the node, such as below it
// and to its right for BottomRight. The zero value is Bottom.
//
// A layer that does not fit on that side goes on the opposite one when it
// fits there, such as above its input near the bottom of the screen. When it
// fits on neither, it goes on the one with more room, preferring the side
// asked for, and is made as big as the room there, so a list in a
// [Scroll] or a [List] in it shows fewer rows and scrolls, rather than the
// layer covering its node or running off the screen. Only beside a node
// with no room on either side, such as one filling the screen, is the layer
// shifted over it. A corner flips each way on its own. A component in the
// layer reads the side it went on from [Context.Side], and the size it was
// given from its Context, and [LayerNode.Offset] is mirrored with the side,
// so a gap stays between the layer and the node.
//
// The node can be anywhere laid out before the layer: in the overlay's base,
// or, for a layer that floats, anywhere on screen. The layer is hidden while
// no such node is on screen.
func (n LayerNode) AnchorTo(id ID, side Direction) LayerNode {
	n.anchor, n.side = id, cmp.Or(side, Bottom)
	return n
}

// AnchorAlign sets where a layer anchored to a side of its node lines up
// along that side: Start, the default, lines it up with the node's left
// edge, or its top for a side on the left or right; Center puts it in the
// middle of the side; and End lines it up with the node's right edge or
// bottom. Stretch lines it up with the start, and makes it at least as long
// as the side, such as a select's list as wide as its field, unless
// [LayerNode.Size] sets its size on that axis. A layer at a corner of its
// node is beyond the corner each way, and ignores it.
func (n LayerNode) AnchorAlign(a Align) LayerNode { n.along = a; return n }

// AnchorIn anchors the layer to r rather than to all of its node, with r
// relative to the node's top-left cell, such as the cell of a cursor in a
// text field, for completions that open below where it is typing:
//
//	bloom.Layer(completions).AnchorTo(fieldID, bloom.Bottom).AnchorIn(image.Rect(col, 0, col+1, 1))
//
// An empty r is the point at r.Min, the top-left corner of that cell, such
// as where a menu was right clicked: a layer at BottomRight of it has its
// top-left corner in that cell, and one that flips to TopLeft has its
// bottom-right corner just above and to the left of it. The layer follows
// the node as the node moves, as with AnchorTo, and is hidden while r is
// not on screen, such as when that part of the node is scrolled out of
// sight.
func (n LayerNode) AnchorIn(r image.Rectangle) LayerNode {
	if r.Empty() {
		r = image.Rectangle{Min: r.Min, Max: r.Min}
	}
	n.within, n.in = r.Canon(), true
	return n
}

// Arrow is the glyphs a layer anchored to a side of its node draws on its
// own edge facing the node, pointing at it, such as a popover's notch: Up on
// its top edge, for a layer below its node, Down on its bottom edge, Left on
// its left edge, and Right on its right edge. Vertical and Horizontal are
// its stem, drawn across a gap between the layer and the node, such as one
// [LayerNode.Offset] leaves: Vertical for a layer above or below its node,
// and Horizontal for one beside it. Each is a single cell wide; an empty one
// draws nothing. See [LayerNode.Arrow].
type Arrow struct {
	Up, Down, Left, Right string
	Vertical, Horizontal  string
	// Outside draws the glyph outside the layer, in the cell of the gap
	// next to the node, leaving the layer's edge whole, such as a ▲ between
	// a card and the node above it. The stem fills the rest of a wider gap.
	// A layer with no gap, or with its arrow kept off a corner of its node,
	// has the glyph on its edge.
	Outside bool
}

// stem returns the glyph of a's stem, for a layer placed against side of its
// node.
func (a Arrow) stem(side Direction) string {
	if side == Left || side == Right {
		return a.Horizontal
	}
	return a.Vertical
}

// glyph returns the glyph of a, for a layer placed against side of its node.
func (a Arrow) glyph(side Direction) string {
	switch side {
	case Bottom:
		return a.Up
	case Top:
		return a.Down
	case Right:
		return a.Left
	case Left:
		return a.Right
	case TopLeft, TopRight, BottomLeft, BottomRight:
	}
	return ""
}

// Arrow draws a's glyphs on the edge of an anchored layer facing its node,
// pointing at the node's middle, or at the middle of the part of it beside
// the layer, kept off the corners of the layer so it lands on a border's
// edge rather than its corner. The glyph replaces the cell drawn there,
// keeping its style, so it takes the color of the layer's border. It goes
// to the other edge with the glyph for it when the layer flips, and is not
// drawn at a corner of the node, by a layer that covers its node, or by
// one not anchored to a node. A box-drawing tee joins a border:
//
//	bloom.Layer(bloom.Box(card, body)).AnchorTo(id, bloom.Bottom).Offset(0, 1).
//		Arrow(bloom.Arrow{Up: "┴", Down: "┬", Left: "┤", Right: "├", Vertical: "│", Horizontal: "─"})
//
// draws the card's top edge as ╭──┴──╮ below the node, and a │ in the row
// between them, joining the two. The stem is drawn over what is beneath the
// gap, in the color of the arrow's glyph, and only where the arrow is
// beside the node rather than kept off a corner of the layer. With
// [Arrow.Outside], the glyph is drawn in the gap instead, next to the node,
// in the color of the layer's edge, which is left whole:
//
//	bloom.Arrow{Up: "▲", Down: "▼", Left: "◀", Right: "▶", Outside: true}
func (n LayerNode) Arrow(a Arrow) LayerNode {
	for _, g := range [...]*string{&a.Up, &a.Down, &a.Left, &a.Right, &a.Vertical, &a.Horizontal} {
		if ansi.StringWidth(*g) != 1 {
			*g = ""
		}
	}
	n.arrow = a
	return n
}

// Float places and draws the layer against the whole screen rather than the
// overlay it is in, so a component can keep its popover next to it, in its
// own overlay, without the popover being cut off at the edges of that
// overlay or of a dialog it is in:
//
//	bloom.Overlay(field, bloom.Layer(menu).AnchorTo(fieldID, bloom.Bottom).Float())
//
// It is drawn once everything else in the layer its overlay is in, such as a
// dialog, has been drawn, or in the overlay base it is in, or in the whole
// tree, so it covers the rest of that, and layers declared after it, such as
// a toast, cover it. Inside a node drawn with effects, such as a dialog
// fading in, it waits for that node, and is drawn without them. It is shown
// only while its own overlay is on screen.
//
// Mouse handlers, [on.ClickOutside], modal layers, and focus treat it as
// part of what it is declared in: a click on it is not outside the dialog
// it is in, and its focusable nodes are in that dialog's focus scope. A
// modal layer that floats takes mouse events from the whole screen.
func (n LayerNode) Float() LayerNode { n.float = true; return n }

// Modal makes the layer take every mouse event from what is beneath it.
// Clicks outside it run its [on.ClickOutside] handlers, such as to close a
// dialog when its backdrop is clicked. It is also a focus scope, for
// [Focus.Push].
func (n LayerNode) Modal() LayerNode { n.modal, n.scope = true, true; return n }

// Transparent lets what is beneath the layer show through the blank cells
// its child draws, rather than the layer covering its whole rectangle: cells
// holding a space with no background, underline, or reverse video. Use it
// for text drawn over other content, such as a banner from package fig, or
// ASCII art. A transparent layer is drawn into cells of its own each frame,
// as a layer with effects is.
func (n LayerNode) Transparent() LayerNode { n.clear = true; return n }

// Backdrop applies effects to everything drawn beneath the layer, with the
// layer's transition progress as their strength.
func (n LayerNode) Backdrop(effects ...fx.Effect) LayerNode { n.backdrop = effects; return n }

// Shadow applies effects to the frame beneath the layer, offset by x, y, the
// way a drop shadow darkens what is under it. Unless the layer is
// [LayerNode.Transparent], the shadow is only where the layer doesn't cover
// it, as cells of the layer without a background keep the one beneath.
func (n LayerNode) Shadow(x, y int, effects ...fx.Effect) LayerNode {
	n.shadowX, n.shadowY, n.shadow = x, y, effects
	return n
}

// Transition draws the layer with effects applied to its cells for progress
// t, as with [Transition], and sets the strength of its backdrop and shadow.
func (n LayerNode) Transition(t float64, effects ...fx.Effect) LayerNode {
	n.t, n.effects = min(max(t, 0), 1), effects
	return n
}

// Presence sets the transition from p, omitting the entire layer, including
// its backdrop, shadow, and input entries, while p is not visible. While p
// animates out, the layer is still drawn but takes no input: its mouse
// handlers do not run, and its nodes cannot be focused, selected, or show
// tooltips. A modal layer still keeps events from what is beneath it until
// it is gone, unless another modal layer is beneath it, such as the next
// dialog of a stack, which then gets them.
func (n LayerNode) Presence(p anim.Presence, effects ...fx.Effect) LayerNode {
	n.absent = !p.Visible()
	n.leaving = p.Visible() && !p.Shown()
	return n.Transition(p.Progress(), effects...)
}

// Animate smoothly moves and resizes the layer when layout changes. It needs
// an ID and a retained [Root]; without either it does nothing. Options default
// to [anim.NewValue] and are captured when it starts animating. A layer drawn
// without Animate on the last frame, such as one following the pointer while
// dragged, glides from where it was then. Root controls the clock and FPS. A
// hidden anchor or removed layer disappears immediately.
func (n LayerNode) Animate(opts ...anim.Option) LayerNode {
	n.animation = &layoutAnimation{opts: opts}
	return n
}

// Enter draws the layer with effects as it appears, with its transition
// running from 0 to 1, such as a dialog flying out of the middle of the
// screen with [fx.Fly] and [fx.Middle]. opts configure that progress, which
// defaults to [anim.NewValue]'s. The layer takes input as it enters.
//
// [Root] plays it, noticing by the layer's ID that it was not drawn on the
// last frame, so the layer needs an ID, and does nothing outside a Root.
// While it enters, the layer's own [LayerNode.Transition] is set aside. A
// layer that appears on a frame Root cannot follow with another, as when
// its overlay was not on screen the frame before, or on the first frame or
// one of a new size, is shown at once. Turning motion off with
// [anim.SetMotion] shows it at once too.
func (n LayerNode) Enter(opts []anim.Option, effects ...fx.Effect) LayerNode {
	n.enter = &layerMotion{opts: opts, effects: effects}
	return n
}

// Exit keeps the layer on screen once it is no longer drawn, showing what
// it last showed, where it was, with its transition running back from 1 to 0
// with effects, such as a dialog flying back into where it came from,
// playing [LayerNode.Enter]'s effects backward. opts configure that
// progress, as for Enter. Its child is not drawn again, so a component in
// it may go away with it. Its backdrop and shadow follow the progress. It
// stays where it was among its overlay's layers, and takes no input: it is
// not in the [Frame], and what is beneath it gets mouse events at once.
//
// Like Enter, it needs an ID and a [Root], which notices that the layer is
// gone. The layer exits only while its overlay is still on screen, where it
// was in the tree or with the same ID. Drawing a layer with the same ID
// again has it enter from where its exit had got to. A layer gone while
// its [LayerNode.Presence] was hiding does not exit again.
func (n LayerNode) Exit(opts []anim.Option, effects ...fx.Effect) LayerNode {
	n.exit = &layerMotion{opts: opts, effects: effects}
	return n
}

// MoveWith has [LayerNode.Animate] move the layer with effects rather than
// by gliding, as [SlotNode.MoveWith] does a slot: it snaps to its new place,
// and effects draw it on its way there from where it was, over the layers
// before it. It does nothing without Animate.
func (n LayerNode) MoveWith(effects ...fx.Effect) LayerNode {
	n.moves = effects
	return n
}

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
	at, ok := anchor.Arrow(lr, target, e.side)
	if g == "" || !ok {
		return
	}
	stem := anchor.Stem(at, target, e.side)
	la := layerArrow{box: i, at: at, glyph: g, stem: stem, stemGlyph: a.stem(e.side)}
	if a.Outside && !stem.Empty() {
		la.glyph, la.tip, la.tipGlyph = "", anchor.Tip(stem, e.side), g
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

// deferredFloat is a layer that floats, box, waiting for what it is in to
// be painted, with its nearest ancestor with an entry.
type deferredFloat struct {
	box, parent int
}

// paintFloats paints the layers that float found since index mark, once
// what they are in is painted: the layer, or the base of the overlay, that
// their overlay is in, or the whole tree. Each is painted against the whole
// screen, over the rest of what it is in, and under what is painted after
// it, such as later layers. While an effect pass is open, they wait for
// what the pass is in, as they would be cut off at the edges of its cells
// and moved by its effects.
func (r *renderer) paintFloats(mark int) {
	if r.open > 0 {
		return
	}
	// A layer is painted as what its own floats are in, which leaves them
	// painted, and r.floats as it found it.
	for k := mark; k < len(r.floats); k++ {
		f := r.floats[k]
		r.paintLayer(f.box, r.area, f.parent)
	}
	r.floats = r.floats[:mark]
}

func (r *renderer) paintLayer(i int, clip image.Rectangle, parent int) {
	b := &r.boxes[i]
	if b.hidden || b.rect.Empty() {
		return
	}
	defer r.paintFloats(len(r.floats))
	n, _ := b.child.(LayerNode)
	if len(n.backdrop) > 0 {
		r.ops = append(r.ops, op{kind: opEffects, rect: clip, viewport: clip, t: n.t, effects: r.snapshot(n.backdrop)})
	}
	if len(n.shadow) > 0 {
		// An opaque layer hides its own shadow: drawn under it, the shadow
		// would show through its cells without a background of their own.
		shadow, effects := b.rect.Add(image.Pt(n.shadowX, n.shadowY)).Intersect(clip), r.snapshot(n.shadow)
		parts := [4]image.Rectangle{shadow}
		if !n.clear {
			parts = outside(shadow, b.rect)
		}
		for _, part := range parts {
			if !part.Empty() {
				r.ops = append(r.ops, op{kind: opEffects, rect: part, viewport: clip, t: n.t, effects: effects})
			}
		}
	}
	from := len(r.entries)
	if r.hasEntry(b) {
		// A layer with effects may move; placeEntries clips it once moved.
		vis := b.rect.Intersect(clip)
		if len(n.effects) > 0 {
			vis = b.rect
		}
		parent = r.addEntry(i, vis, clip, parent)
	}

	// A layer is opaque: whatever its child does not draw, such as a Space,
	// is blank rather than showing the base through. Cells drawn for effects
	// start out blank; otherwise the layer's rect is blanked first. Either
	// way, cells without a background of their own keep the one beneath,
	// as everywhere else, so a layer looks the same moving and still.
	// A layer moving with effects is drawn into cells of its own, among the
	// layers, unlike a slot, which waits for the rest of its container.
	// Its cells are drawn whole, as its effects draw it on its way from
	// where it was, which may be in sight though where it goes is not.
	push, area := -1, clip
	if b.moving {
		push, area = r.beginTravel(b, clip), clip.Union(b.rect)
	}
	effects := n.effects
	if n.clear {
		// Blank cells are hidden before the layer's own effects, which then
		// leave them be rather than filling them in, as a fade does, and again
		// after, for cells an effect drew blank.
		if len(effects) > 0 {
			effects = slices.Concat([]fx.Effect{cutout{}}, effects, []fx.Effect{cutout{}})
		} else {
			effects = []fx.Effect{cutout{}}
		}
	}
	if len(effects) > 0 {
		r.paintEffects(r.firstKid(i), b.rect, area, n.t, effects, parent, from)
	} else {
		r.ops = append(r.ops, op{kind: opClear, rect: b.rect.Intersect(area)})
		mark := len(r.moves)
		r.paint(r.firstKid(i), b.rect.Intersect(area), parent)
		r.paintMoves(mark)
	}
	if r.selected(b) {
		r.paintSelection(i, area)
	}
	if b.moving {
		r.popEffects(b.rect, clip, b.from, b.moveT, n.moves, push, from)
	}
	if n.arrow != (Arrow{}) && n.t >= 1 && !b.moving {
		r.paintArrow(i, clip)
	}
}

// paintArrow draws the arrow of layer box i, if it has one, inside clip,
// once the layer is drawn: its glyph on the layer's edge, and its stem and
// tip across the gap to its node. It is drawn only once the layer is still,
// not while it enters, leaves, or moves with effects, so it never shows
// apart from the layer.
func (r *renderer) paintArrow(i int, clip image.Rectangle) {
	for k := len(r.arrows) - 1; k >= 0; k-- {
		a := &r.arrows[k]
		if a.box != i {
			continue
		}
		if !a.at.In(clip) {
			return
		}
		rect := a.stem.Union(image.Rectangle{Min: a.at, Max: a.at.Add(image.Pt(1, 1))}).Intersect(clip)
		st := arrowCells{glyph: a.glyph, at: a.at.Sub(rect.Min), stem: a.stemGlyph, tip: a.tip.Sub(rect.Min), tipGlyph: a.tipGlyph}
		r.ops = append(r.ops, op{kind: opEffects, rect: rect, viewport: clip, t: 1, effects: r.snapshot([]fx.Effect{st})})
		return
	}
}

// arrowCells is an effect that draws a layer's arrow, each glyph one cell
// wide, in the cells it is given: glyph, if set, in the edge cell at,
// keeping its style, and stem in every other cell, or tipGlyph, if set, at
// tip, over what is there, in the color of the edge cell, keeping each
// cell's background. It leaves cells of wide glyphs be.
type arrowCells struct {
	glyph    string
	at       image.Point
	stem     string
	tip      image.Point
	tipGlyph string
}

// Apply implements [fx.Effect].
func (a arrowCells) Apply(s *canvas.Surface, _ float64) {
	reach := s.Reach()
	edge := s.Cell(reach.Min.X+a.at.X, reach.Min.Y+a.at.Y)
	if edge == nil {
		return
	}
	if a.glyph != "" && edge.Width == 1 {
		edge.Content = a.glyph
	}
	fg, tip := edge.Style.Fg, reach.Min.Add(a.tip)
	for y := reach.Min.Y; y < reach.Max.Y; y++ {
		for x := reach.Min.X; x < reach.Max.X; x++ {
			g := a.stem
			if a.tipGlyph != "" && image.Pt(x, y) == tip {
				g = a.tipGlyph
			}
			if c := s.Cell(x, y); c != nil && c != edge && c.Width == 1 && g != "" {
				c.Content, c.Style = g, uv.Style{Fg: fg, Bg: c.Style.Bg}
			}
		}
	}
}

// outside returns the parts of s outside r: above, below, left of, and right
// of it, some of them empty.
func outside(s, r image.Rectangle) [4]image.Rectangle {
	in := s.Intersect(r)
	if in.Empty() {
		return [4]image.Rectangle{s}
	}
	return [4]image.Rectangle{
		{Min: s.Min, Max: image.Pt(s.Max.X, in.Min.Y)},
		{Min: image.Pt(s.Min.X, in.Max.Y), Max: s.Max},
		{Min: image.Pt(s.Min.X, in.Min.Y), Max: image.Pt(in.Min.X, in.Max.Y)},
		{Min: image.Pt(in.Max.X, in.Min.Y), Max: image.Pt(s.Max.X, in.Max.Y)},
	}
}

// cutout hides the blank cells of a transparent layer, before and after its
// own effects, so that what is beneath shows through them.
type cutout struct{}

// Apply implements [fx.Effect].
func (cutout) Apply(s *canvas.Surface, _ float64) {
	r := s.Reach()
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if c := s.Cell(x, y); c != nil && blankCell(c) {
				s.Hide(x, y)
			}
		}
	}
}

// layerPresence is how far in a layer with [LayerNode.Enter] or
// [LayerNode.Exit] is, kept by its ID from frame to frame.
type layerPresence struct {
	p anim.Value
	// last is the layer as it was last declared, and kept and at what it
	// last showed and where, in its overlay, or on the screen for one that
	// floats, to draw as it exits: what it is made of may not draw once it
	// is gone.
	last LayerNode
	kept *canvas.Canvas
	at   image.Rectangle
	// overlay is the path of the overlay the layer is in, and index where
	// it is among the overlay's layers.
	overlay uint64
	index   int
	exiting bool
	// live is whether the layer was drawn this frame, as declared, wasLive
	// whether it was on the last, and seen whether it was drawn at all,
	// live or exiting.
	live, wasLive, seen bool
}

// layerPresences tracks the layers that enter or exit, by ID, from frame to
// frame, for a [Root].
type layerPresences struct {
	now    func() time.Time
	method ansi.Method
	m      map[ID]*layerPresence
	at     time.Time
	size   image.Point
	snap   bool
	// follow is whether a frame follows this one, so a layer can start
	// entering or exiting: one is already on its way.
	follow bool
	// running is whether a layer is still entering or exiting, and
	// overlays whether an overlay was drawn, so a layer could appear in it
	// on the next frame.
	running, overlays bool
}

func newLayerPresences(now func() time.Time, method ansi.Method) *layerPresences {
	return &layerPresences{now: now, method: method, m: make(map[ID]*layerPresence)}
}

// armed reports whether a layer could enter or exit on the next frame, for
// [Root] to have one follow it.
func (ps *layerPresences) armed() bool { return ps.overlays || len(ps.m) > 0 }

// begin starts a frame laid out in w×h. When the size differs from the last
// frame's, layers are shown or gone at once rather than entering or exiting.
func (ps *layerPresences) begin(w, h int) {
	size := image.Pt(w, h)
	ps.snap, ps.size = size != ps.size, size
	ps.at, ps.running, ps.overlays = time.Time{}, false, false
	for _, s := range ps.m {
		s.wasLive, s.live, s.seen = s.live, false, false
	}
}

// end forgets the layers not drawn this frame.
func (ps *layerPresences) end() {
	for id, s := range ps.m {
		if !s.seen {
			delete(ps.m, id)
		}
	}
}

// clock reads the time of the frame once, when the first layer that enters
// or exits is drawn.
func (ps *layerPresences) clock() time.Time {
	if ps.at.IsZero() {
		ps.at = ps.now()
	}
	return ps.at
}

// still reports whether layers appear and go at once this frame.
func (ps *layerPresences) still() bool { return ps.snap || !ps.follow || !anim.Animates() }

// present returns the layers of the overlay at path to draw this frame:
// those declared, each drawn as far in as it has entered, with those that
// are exiting among them, where they were.
func (ps *layerPresences) present(path uint64, layers []LayerNode) []LayerNode {
	ps.overlays = true
	var out []LayerNode
	for i := range layers {
		n := &layers[i]
		if n.id.IsZero() || (n.enter == nil && n.exit == nil) || n.absent {
			continue
		}
		if out == nil {
			out = slices.Clone(layers)
		}
		out[i] = ps.live(*n, path, i)
	}
	if out == nil {
		out = layers
	}
	// The layers drawn last frame and gone now exit, and those exiting are
	// drawn where they were, in the order they were.
	var exits []*layerPresence
	for id, s := range ps.m {
		if s.overlay != path || s.live {
			continue
		}
		if !s.exiting && !ps.startExit(s) {
			continue
		}
		if done := !ps.advance(s); done && s.p.Float() <= 0 {
			delete(ps.m, id)
			continue
		}
		s.seen = true
		exits = append(exits, s)
	}
	if len(exits) == 0 {
		return out
	}
	slices.SortFunc(exits, func(a, b *layerPresence) int { return a.index - b.index })
	out = slices.Clone(out)
	for _, s := range exits {
		out = slices.Insert(out, min(s.index, len(out)), s.ghost())
	}
	return out
}

// ghost returns the layer of s as it exits: what it last showed, where it
// was, with its backdrop and shadow. It takes no input.
func (s *layerPresence) ghost() LayerNode {
	l := s.last
	n := Layer(Drawable(keptCells{s.kept})).Place(s.at)
	n.float, n.backdrop, n.shadowX, n.shadowY, n.shadow, n.clear = l.float, l.backdrop, l.shadowX, l.shadowY, l.shadow, l.clear
	n = n.Transition(s.p.Float(), l.exit.effects...)
	n.leaving = true
	return n
}

// placed notes where the layer with ID id was laid out this frame, in its
// overlay, or on the screen for one that floats, for it to exit from.
func (ps *layerPresences) placed(id ID, r image.Rectangle) {
	if s := ps.m[id]; s != nil && s.live {
		s.at = r
	}
}

// live notes layer n, at index i of the overlay at path, drawn this frame,
// and returns it as far in as it has entered.
func (ps *layerPresences) live(n LayerNode, path uint64, i int) LayerNode {
	s := ps.m[n.id]
	switch {
	case s == nil:
		s = &layerPresence{p: anim.NewValue(1)}
		ps.m[n.id] = s
		if n.enter != nil && !ps.still() {
			s.p = anim.NewValue(0, n.enter.opts...)
			s.p.SetTarget(1, ps.clock())
		}
	case s.exiting:
		// Drawn again, it comes back from as far as it went.
		s.exiting = false
		s.p = anim.NewValue(s.p.Float(), enterOpts(n)...)
		if n.enter == nil || ps.still() {
			s.p.Set(1)
		} else {
			s.p.SetTarget(1, ps.clock())
		}
	}
	// Where it is drawn is noted as it is laid out, and what it shows as it
	// is drawn, before its own effects.
	s.live, s.seen, s.last, s.overlay, s.index, s.at = true, true, n, path, i, image.Rectangle{}
	var keep []fx.Effect
	if n.exit != nil {
		if s.kept == nil {
			s.kept = canvas.New(0, 0, ps.method)
		}
		keep = []fx.Effect{keepCells{s.kept}}
	}
	t, effects := n.t, n.effects
	if ps.advance(s) || s.p.Float() < 1 {
		t, effects = s.p.Float(), nil
		if n.enter != nil {
			effects = n.enter.effects
		} else if n.exit != nil {
			effects = n.exit.effects
		}
	}
	if keep == nil && t == n.t && len(effects) == len(n.effects) {
		return n
	}
	return n.Transition(t, slices.Concat(keep, effects)...)
}

// startExit has the layer of s, drawn last frame and gone now, exit,
// reporting whether it does: it needs Exit, and to have been drawn as
// declared rather than hiding by its own presence.
func (ps *layerPresences) startExit(s *layerPresence) bool {
	if !s.wasLive || s.last.exit == nil || s.last.leaving || s.at.Empty() || ps.still() {
		return false
	}
	s.exiting = true
	s.p = anim.NewValue(s.p.Float(), s.last.exit.opts...)
	s.p.SetTarget(0, ps.clock())
	return true
}

// advance moves the progress of s on to this frame, reporting whether it is
// still running. On a frame of a new size, it is done.
func (ps *layerPresences) advance(s *layerPresence) bool {
	if !s.p.Animating() {
		return false
	}
	if ps.snap {
		s.p.Set(s.p.Target())
		return false
	}
	if s.p.Advance(ps.clock()) {
		ps.running = true
		return true
	}
	return false
}

// enterOpts returns the options of n's entrance, or its exit's for a layer
// that only exits.
func enterOpts(n LayerNode) []anim.Option {
	if n.enter != nil {
		return n.enter.opts
	}
	if n.exit != nil {
		return n.exit.opts
	}
	return nil
}

// keepCells copies the cells of a layer that exits into kept, as it is
// drawn, before its own effects, for it to be drawn as it was once gone.
type keepCells struct{ kept *canvas.Canvas }

// Apply implements [fx.Effect].
func (k keepCells) Apply(s *canvas.Surface, _ float64) {
	k.kept.Resize(s.Width(), s.Height())
	k.kept.Clear()
	for y := range s.Height() {
		for x := range s.Width() {
			if c := s.Cell(x, y); c != nil && c.Width > 0 && s.Visible(x, y) {
				k.kept.SetCell(x, y, c)
			}
		}
	}
}

// keptCells draws what a layer that exits last showed.
type keptCells struct{ kept *canvas.Canvas }

// Draw implements [uv.Drawable].
func (k keptCells) Draw(scr uv.Screen, area image.Rectangle) {
	for y := range min(k.kept.Height(), area.Dy()) {
		for x := range min(k.kept.Width(), area.Dx()) {
			if c := k.kept.CellAt(x, y); c != nil && c.Width > 0 {
				scr.SetCell(area.Min.X+x, area.Min.Y+y, c)
			}
		}
	}
}
