// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package bloom

import (
	"cmp"
	"hash/maphash"
	"image"
	"slices"

	"bloomfx.dev/bloom/canvas"
	"bloomfx.dev/bloom/flex"
	"bloomfx.dev/bloom/fx"
	"bloomfx.dev/bloom/internal/linebuf"
	"bloomfx.dev/bloom/internal/memo"
	"bloomfx.dev/bloom/internal/motion"
	"bloomfx.dev/bloom/internal/same"
	"bloomfx.dev/bloom/on"
	"bloomfx.dev/bloom/style"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// box is a node of the tree being laid out, kept in the engine's arena and
// referred to by index, so a frame's boxes cost no allocations once the
// arena has grown to fit them. What a box does is decided by the type of its
// child: one of this package's nodes, or a component laid out by its Layout.
type box struct {
	child    Child
	meta     meta
	modal    bool
	float    bool // a layer placed and drawn against the screen; see LayerNode.Float
	inert    bool // inside something a presence is animating out; see renderer.addEntry
	parent   int
	kidsOff  int
	kidsLen  int
	expanded int    // root of a component's subtree, or -1
	laid     bool   // a component, laid out by calling its Layout
	path     uint64 // where the box is in the nearest box with an ID, or in the tree, kept from frame to frame
	slot     int    // where the box is in its parent's children

	view   string // a component's View, called once per frame
	viewOK bool

	// memo is the last measurement, since a child is often measured with
	// the same space more than once in a frame.
	memoAvail   Size
	memoSize    Size
	memoOK      bool
	expandedFor Size
	expandedIn  Direction // the side its layer went on, as in Context.Side
	// space is the space a component's subtree, expanded, was laid out
	// in, as its Context reads it, and the sizes it read, including those
	// read later, such as by the item builder of a list it returned. It is
	// nil until the component is laid out.
	space *laidSpace

	// list is what a [ListNode] shows, and listSize its natural size, for the
	// space it was last expanded in, once listOK.
	list     ListView
	listSize Size
	listOK   bool

	// vp is the layout of a [ViewportNode], an index into the engine's vps
	// plus one, or zero before it is laid out.
	vp int

	// frame is the frame of the box's style, for a box or a styled text.
	frame   frame
	frameOK bool

	// textW is the natural width of a text node's string, once measured, so
	// that drawing it does not measure a long text again; 0 until then.
	textW int

	rect   image.Rectangle // set by arrange; empty for boxes not laid out
	hidden bool            // collapsed by its container
	// A slot or layer moving with effects is drawn at rect, with them
	// applied for moveT, from where it was, from.
	moving bool
	moveT  float64
	from   image.Rectangle
	// cramped marks a [BoxNode] given less space than its frame, which
	// would show a broken piece of it, such as while a panel animates closed.
	cramped bool
}

// engine measures and arranges a tree. It is reused between frames.
type engine struct {
	method     ansi.Method
	cache      *canvas.Cache
	memo       map[memoKey]Size // every measurement this frame
	boxes      []box
	kids       []int                         // children of each box, in spans
	stack      []int                         // children of the boxes being built
	frameMemos memo.Table[frameMemo]         // by box index, from the last layout
	textMemos  memo.Map[textWidth, textMemo] // by box and the width it was rendered at
	scratch    lipgloss.Style                // for comparing styles without allocating
	tracks     []flex.Track
	ints       []int
	apart      bool      // it builds the items of lists apart from a frame; see itemApart
	listUp     []listRec // items of the lists being expanded; see listWindow
	listDown   []listRec
	vps        []vpLayout        // the viewports laid out this frame
	vpRows     []linebuf.RowSpan // the rows they show, in spans
	motion     *motion.Tracker   // nil for pooled renderers, which keep no state between frames
	presence   *layerPresences   // the layers entering and exiting; nil as motion is
	screen     func() *Frame     // the Root's frame on screen, for Context.Frame; nil outside a Root
	lastFrame  func() *Frame     // the Root's frame drawn last, which the screen can be behind; nil outside a Root
	wheel      int               // rows a step of the mouse wheel scrolls; 0 for DefaultWheelStep
	focus      *Focus            // the Root's focus, given by WithFocus; nil without one
	theme      style.Scope       // the Root's theme; zero outside a Root
	// seeds counts the boxes this layout looked up in the last frame, to
	// start animating from where they were then, and seedAt is where the
	// last frame drew each ID, once more than scanSeeds are looked up. The
	// next layout drops it, as a frame many boxes start animating in at once
	// is rare.
	seeds  int
	seedAt map[ID]image.Rectangle
	// moved is where the nearest animated box being arranged is on screen,
	// which the boxes in it animate relative to, so they move with it.
	moved image.Point
	area  image.Rectangle
	// side is the side of its node that the layer being arranged went on,
	// for the Context of the components in it, or zero.
	side Direction
	// arrows are the glyphs of the layers' arrows, by the layers' boxes, in
	// the order they were arranged; see LayerNode.Arrow.
	arrows []layerArrow
}

// memoKey is a box measured within some space.
type memoKey struct {
	box   int
	avail Size
}

// layout builds the tree for c and lays it out in a w×h area, returning the
// index of its root box, or -1 for a nil c. A w or h of zero or less is the
// tree's natural size on that axis.
func (e *engine) layout(w, h int, c Child) int {
	e.seeds, e.seedAt = 0, nil
	defer e.frameMemos.Retire()
	defer e.textMemos.Retire()
	if e.presence != nil {
		e.presence.begin(w, h)
		defer e.presence.end()
	}
	root := e.tree(c)
	if root < 0 {
		if e.motion != nil {
			e.motion.Begin(w, h)
			e.motion.End()
		}
		return -1
	}
	if w <= 0 || h <= 0 {
		s := e.measure(root, space(w, h))
		w, h = s.W, s.H
	}
	e.area = image.Rect(0, 0, w, h)
	if e.motion != nil {
		e.motion.Begin(w, h)
	}
	e.arrange(root, e.area)
	if e.motion != nil {
		e.motion.End()
	}
	return root
}

// tree drops the last tree and builds the one for c, returning the index of
// its root box, or -1 for a nil c.
func (e *engine) tree(c Child) int {
	// Clearing drops last frame's components and strings, which the arena's
	// storage would otherwise keep alive past a smaller frame.
	clear(e.boxes)
	clear(e.memo)
	e.boxes, e.kids = e.boxes[:0], e.kids[:0]
	e.vps, e.vpRows = e.vps[:0], e.vpRows[:0]
	e.arrows = e.arrows[:0]
	if c == nil || absent(c) {
		return -1
	}
	return e.build(c, -1, 0)
}

// space is a w×h space, unbounded on an axis of zero or less.
func space(w, h int) Size {
	if w <= 0 {
		w = unbounded
	}
	if h <= 0 {
		h = unbounded
	}
	return Size{W: w, H: h}
}

// inherit gives b what its parent p passes on to what's in it.
func (b *box) inherit(p *box) {
	b.meta.noTip = b.meta.noTip || p.meta.noTip
	b.inert = b.inert || p.inert
	b.meta.theme = cmp.Or(b.meta.theme, p.meta.theme)
}

// build adds a box for c, the child at index slot of box parent, and its
// children, returning its index.
func (e *engine) build(c Child, parent, slot int) int {
	i := len(e.boxes)
	var path uint64
	if parent >= 0 {
		path = e.boxes[parent].path
	}
	e.boxes = append(e.boxes, box{parent: parent, child: c, expanded: -1, path: childPath(path, slot), slot: slot})

	var kids []Child
	b := &e.boxes[i]
	builtin, own := nodeMeta(c, &b.meta)
	switch c.(type) {
	case ViewNode, absentNode:
		// Drawn, not laid out.
	default:
		b.laid = own || !builtin
	}
	if !b.meta.id.IsZero() {
		// The nodes in one with an ID are known by where they are in it,
		// rather than in the whole tree, so that they stay the same nodes as
		// it moves, such as a layer brought to the front: a click on one goes
		// down on one frame and comes up on the next.
		b.path = idPath(b.meta.id)
	}
	switch n := c.(type) {
	case SlotNode:
		kids = []Child{n.child}
	case FlexNode:
		kids = n.children
	case GridNode:
		kids = n.children
	case WrapNode:
		kids = n.children
	case BoxNode:
		kids = []Child{n.child}
	case TransitionNode:
		b.inert, kids = n.leaving, []Child{n.child}
	case CenterNode:
		kids = []Child{n.child}
	case ScrollNode:
		kids = []Child{n.child}
	case OverlayNode:
		layers := n.layers
		if e.presence != nil && !e.apart {
			layers = e.presence.present(b.path, layers)
		}
		kids = make([]Child, 0, 1+len(layers))
		base := n.base
		if absent(base) {
			base = Text("")
		}
		kids = append(kids, base)
		for i := range layers {
			kids = append(kids, layers[i])
		}
	case LayerNode:
		b.modal, b.float, b.inert, kids = n.modal, n.float, n.leaving, []Child{n.child}
	case ViewportNode:
		if n.caret != nil {
			// Its caret is set from the mouse, as the range of an Editable is.
			b.meta.selectable = true
		}
		if n.onScroll != nil {
			b.meta.handlers = with(n.handlers, []on.Handler{e.viewportScroll(n, b.key())})
		}
	case ViewNode:
		switch n.v.(type) {
		case TextSource, TextMap:
			b.meta.selectable = true
		}
	case TextSource:
		if !builtin {
			b.meta.selectable = true
		}
	}
	if parent >= 0 {
		b.inherit(&e.boxes[parent])
	}

	_, grid := c.(GridNode)
	start := len(e.stack)
	for j, k := range kids {
		if k == nil || absent(k) {
			continue
		}
		if _, slot := k.(SlotNode); slot && grid {
			// A slot sizes its content within a grid cell as it would in a row.
			k = Row(k)
		}
		e.stack = append(e.stack, e.build(k, i, j))
	}
	if n, ok := c.(BoxNode); ok {
		// Edge children follow what is inside, built here rather than
		// gathered into kids, which would cost an allocation per frame.
		for j, edge := range n.edges {
			e.stack = append(e.stack, e.build(edge.child, i, 1+j))
		}
	}
	e.boxes[i].kidsOff, e.boxes[i].kidsLen = len(e.kids), len(e.stack)-start
	e.kids = append(e.kids, e.stack[start:]...)
	e.stack = e.stack[:start]
	return i
}

// childPath returns the path of the child at index slot of a box at path
// parent. Slots count children that are absent, so that a child does not
// move in the tree when one before it comes and goes.
func childPath(parent uint64, slot int) uint64 {
	// The splitmix64 finalizer, which spreads paths that differ by little.
	x := parent ^ uint64(slot+1)*0x9e3779b97f4a7c15 //nolint:gosec // Wrapping is intended.
	x ^= x >> 30
	x *= 0xbf58476d1ce4e5b9
	x ^= x >> 27
	x *= 0x94d049bb133111eb
	return x ^ x>>31
}

// idSeed seeds the paths that IDs start, which are compared only within one
// process.
var idSeed = maphash.MakeSeed()

// idPath returns the path that the nodes in one with ID id are known by
// from.
func idPath(id ID) uint64 {
	return childPath(maphash.String(idSeed, string(id)), 0)
}

func (e *engine) kidsOf(i int) []int {
	b := &e.boxes[i]
	return e.kids[b.kidsOff : b.kidsOff+b.kidsLen]
}

func (e *engine) firstKid(i int) int {
	if kids := e.kidsOf(i); len(kids) > 0 {
		return kids[0]
	}
	return -1
}

// expand returns the root of the subtree that component c, box i, builds
// for avail. It is built again only for a size c read from its Context that
// changed, or in a layer on another side, so a component that reads no size
// is laid out once however often it is measured, and the components in its
// subtree keep their own layouts.
func (e *engine) expand(i int, c Child, avail Size) int {
	if s := e.boxes[i].space; s != nil && e.boxes[i].expandedIn == e.side {
		read := s.reads.Load()
		if (read&readW == 0 || int(s.w.Load()) == avail.W) && (read&readH == 0 || int(s.h.Load()) == avail.H) {
			// A size not read yet is the one it is used in now, for what
			// it built to read later.
			s.w.Store(int64(avail.W))
			s.h.Store(int64(avail.H))
			return e.boxes[i].expanded
		}
	}
	s := new(laidSpace)
	s.w.Store(int64(avail.W))
	s.h.Store(int64(avail.H))
	ctx := Context{space: s, wc: e.method == ansi.WcWidth, screen: e.screen, side: e.side, wheel: e.wheel, theme: cmp.Or(e.boxes[i].meta.theme, e.theme)}
	ctx.focused, ctx.focusOK = e.focusAt(i)
	child := c.Layout(ctx)
	root := -1
	if child != nil && !absent(child) {
		root = e.build(child, i, -1)
	}
	b := &e.boxes[i]
	b.expanded, b.expandedIn, b.space = root, e.side, s
	return root
}

// focusAt reports how the Root's focus reaches box i, as it does keys and
// the cursor (see [renderer.rankCursor]): ok when a node around it, or it,
// can take the focus, and focused when the nearest such node with an ID
// has it. One in something animating out, which takes no input, isn't
// focused.
func (e *engine) focusAt(i int) (focused, ok bool) {
	if e.focus == nil {
		return false, false
	}
	if e.boxes[i].inert {
		return false, true
	}
	for j := i; j >= 0; j = e.boxes[j].parent {
		if m := &e.boxes[j].meta; m.focusable && !m.id.IsZero() {
			return e.focus.Is(m.id), true
		}
	}
	return false, false
}

// viewOf returns the View of box i, a [ViewNode], calling it once per
// frame.
func (e *engine) viewOf(i int) string {
	if b := &e.boxes[i]; !b.viewOK {
		if n, _ := b.child.(ViewNode); n.v != nil {
			b.view = n.v.View()
		}
		b.viewOK = true
	}
	return e.boxes[i].view
}

// measure returns the natural size of box i within avail. Every
// measurement is kept for the frame: a row or column measures its children
// in more than one space, and without it, nesting them would measure the
// leaves a number of times exponential in the depth.
func (e *engine) measure(i int, avail Size) Size {
	if i < 0 {
		return Size{}
	}
	if b := &e.boxes[i]; b.memoOK && b.memoAvail == avail {
		return b.memoSize
	}
	key := memoKey{box: i, avail: avail}
	s, ok := e.memo[key]
	if !ok {
		s = e.measureChild(i, avail)
		s = Size{W: min(max(s.W, 0), avail.W), H: min(max(s.H, 0), avail.H)}
		if e.memo == nil {
			e.memo = make(map[memoKey]Size)
		}
		e.memo[key] = s
	}
	b := &e.boxes[i]
	b.memoAvail, b.memoSize, b.memoOK = avail, s, true
	return s
}

func (e *engine) measureChild(i int, avail Size) Size {
	switch n := e.boxes[i].child.(type) {
	case TextNode:
		return e.measureText(i, n, avail)
	case FlexNode:
		return e.measureFlex(i, n, avail)
	case GridNode:
		return e.measureGrid(i, n, avail)
	case WrapNode:
		return e.flow(i, n, avail.W, image.Point{}, false)
	case BoxNode:
		f := e.frameOf(i, n.style)
		s := e.measure(e.boxContent(i, n), Size{W: max(avail.W-f.l-f.r, 0), H: max(avail.H-f.t-f.b, 0)})
		return Size{W: s.W + f.l + f.r, H: s.H + f.t + f.b}
	case ScrollbarNode:
		if n.horizontal {
			return Size{H: 1}
		}
		return Size{W: 1}
	case ScrollNode:
		return e.measure(e.firstKid(i), n.content(avail.W))
	case SlotNode, TransitionNode, CenterNode, OverlayNode, LayerNode:
		// A slot outside a row or column, a transition, a centered node, an
		// overlay, and a layer are as big as their first child: the slot's
		// child, or the base.
		return e.measure(e.firstKid(i), avail)
	case ListNode:
		e.expandList(i, n, avail)
		return e.boxes[i].listSize
	case ViewportNode:
		return e.measureViewport(n, avail)
	case DrawableNode:
		if m, ok := n.d.(Measurer); ok {
			return m.Measure(avail)
		}
		return Size{}
	case TooltipSinkNode:
		return e.measureSink(i, n, avail)
	case ViewNode:
		if m, ok := n.v.(Measurer); ok {
			return m.Measure(avail)
		}
		w, h := e.cache.Size(e.viewOf(i))
		return Size{W: w, H: h}
	case Measurer:
		return n.Measure(avail)
	case MinSizeNode:
		s := e.measure(e.expand(i, n, avail), avail)
		if !n.tooSmall(avail) {
			// It fits, so it asks for at least its minimum.
			s.W, s.H = max(s.W, n.min.W), max(s.H, n.min.H)
		}
		return s
	default:
		if e.boxes[i].laid {
			return e.measure(e.expand(i, n, avail), avail)
		}
		return Size{}
	}
}

// axes returns a size's main and cross lengths for a row, or a column when
// vertical is set, and size builds one back.
func axes(s Size, vertical bool) (main, cross int) {
	if vertical {
		return s.H, s.W
	}
	return s.W, s.H
}

func size(main, cross int, vertical bool) Size {
	if vertical {
		return Size{W: cross, H: main}
	}
	return Size{W: main, H: cross}
}

func (s Size) point() image.Point { return image.Pt(s.W, s.H) }

// slotOf returns how box i is placed in a row or column: its slot, or [Auto]
// for a child given directly.
func (e *engine) slotOf(i int) SlotNode {
	sl, _ := e.boxes[i].child.(SlotNode)
	return sl
}

// measureFlex returns the natural size of a row or column: the natural sizes
// of its children on the main axis, and on the cross axis, the largest of
// its children at the sizes they get when it is that long.
//
// Growing children share the space left by the others by weight rather
// than by their natural sizes, so they are given the least space in which
// [flex.Split] gives each of them its natural size (see [flex.Fit]).
func (e *engine) measureFlex(i int, n FlexNode, avail Size) Size {
	mainAvail, crossAvail := axes(avail, n.vertical)
	kids := e.kidsOf(i)
	main, visible := 0, 0
	// The growing children's tracks and natural sizes, borrowed from the
	// arenas. Children measured in between give back what they borrow, so
	// each stays contiguous.
	tracksAt, wantsAt := len(e.tracks), len(e.ints)
	for _, k := range kids {
		sl := e.slotOf(k)
		m := sl.track(0, mainAvail).Basis
		if sl.sizing == sizeFill || sl.natural(mainAvail) {
			m, _ = axes(e.measure(k, avail), n.vertical)
			if sl.sizing == sizePercent && sl.n > 0 {
				// The container must be big enough for the percentage of it
				// to fit the child.
				m = (m*100 + sl.n - 1) / sl.n
			}
		}
		m = max(m, sl.min)
		if sl.max > 0 {
			m = min(m, sl.max)
		}
		t := sl.track(m, mainAvail)
		if t.Grow > 0 {
			e.tracks = append(e.tracks, t)
			e.ints = append(e.ints, m)
		} else {
			main += m
		}
		if !t.Empty() {
			visible++
		}
	}
	end := len(e.ints)
	main += flex.Fit(e.ints[end:end], e.tracks[tracksAt:], e.ints[wantsAt:end])
	e.tracks, e.ints = e.tracks[:tracksAt], e.ints[:wantsAt]
	main = min(main+n.gap*max(visible-1, 0), mainAvail)

	sizes, _, mark := e.planFlex(i, n, main, crossAvail)
	cross := 0
	for j, k := range kids {
		if sizes[j] != flex.Collapsed {
			_, c := axes(e.measure(k, size(sizes[j], crossAvail, n.vertical)), n.vertical)
			cross = max(cross, c)
		}
	}
	e.ints = e.ints[:mark]
	return size(main, cross, n.vertical)
}

// planFlex shares mainAvail between the children of row or column i, and
// returns the size and offset of each. Both slices are borrowed from the
// ints arena: give them back with e.ints = e.ints[:mark] once done, after
// the children, which borrow their own, are measured or arranged.
func (e *engine) planFlex(i int, n FlexNode, mainAvail, crossAvail int) (sizes, offsets []int, mark int) {
	kids := e.kidsOf(i)
	tracksAt := len(e.tracks)
	for _, k := range kids {
		sl := e.slotOf(k)
		natural := 0
		if sl.natural(mainAvail) {
			natural, _ = axes(e.measure(k, size(mainAvail, crossAvail, n.vertical)), n.vertical)
		}
		e.tracks = append(e.tracks, sl.track(natural, mainAvail))
	}

	mark = len(e.ints)
	e.ints = slices.Grow(e.ints, 2*len(kids))[:mark+2*len(kids)]
	// A column too short for its children keeps the first at their size
	// and cuts off the last, rather than losing rows from all over it, as
	// shrinking each in proportion would round a row of one line to none. A
	// row shrinks each in proportion, so that text cut short to fit keeps
	// some of every piece, down to a cell each while it can.
	shrink := flex.ShrinkByBasis
	if n.vertical {
		shrink = flex.ShrinkFromEnd
	}
	sizes = flex.Split(e.ints[mark:mark], mainAvail, n.gap, e.tracks[tracksAt:], shrink)
	offsets = flex.Place(e.ints[mark+len(kids):mark+len(kids)], sizes, mainAvail, n.gap, n.justify)
	e.tracks = e.tracks[:tracksAt]
	return sizes, offsets, mark
}

// arrange places box i in r, and its children in turn.
func (e *engine) arrange(i int, r image.Rectangle) {
	if i < 0 {
		return
	}
	if n, ok := e.boxes[i].child.(SlotNode); ok && e.motion != nil && !n.id.IsZero() && n.animation != nil {
		r = e.animate(i, n.id, n.animation, n.moves, r)
		defer func(at image.Point) { e.moved = at }(e.moved)
		e.moved = r.Min
	}
	e.boxes[i].rect = r
	switch n := e.boxes[i].child.(type) {
	case SlotNode, TransitionNode:
		e.arrange(e.firstKid(i), r)
	case FlexNode:
		e.arrangeFlex(i, n, r)
	case GridNode:
		e.arrangeGrid(i, n, r)
	case WrapNode:
		e.flow(i, n, r.Dx(), r.Min, true)
	case CenterNode:
		kid := e.firstKid(i)
		s := e.measure(kid, Size{W: r.Dx(), H: r.Dy()})
		at := r.Min.Add(image.Pt(Center.offset(s.W, r.Dx()), Center.offset(s.H, r.Dy())))
		e.arrange(kid, image.Rectangle{Min: at, Max: at.Add(s.point())})
	case BoxNode:
		// Built directly, as image.Rect would swap the edges of a frame too
		// big for r into a rectangle over the frame, rather than an empty one.
		f := e.frameOf(i, n.style)
		e.boxes[i].cramped = r.Dx() < f.l+f.r || r.Dy() < f.t+f.b
		minX, minY := min(r.Min.X+f.l, r.Max.X), min(r.Min.Y+f.t, r.Max.Y)
		e.arrange(e.boxContent(i, n), image.Rectangle{
			Min: image.Pt(minX, minY),
			Max: image.Pt(max(r.Max.X-f.r, minX), max(r.Max.Y-f.b, minY)),
		})
		e.arrangeEdges(i, n, r)
	case ScrollNode:
		// The child is laid out whole, moved by the offsets, and clipped to r
		// when painted.
		kid := e.firstKid(i)
		s := e.measure(kid, n.content(r.Dx()))
		at := image.Pt(r.Min.X-n.x, r.Min.Y-n.y)
		w := r.Dx()
		if n.horizontal {
			w = max(s.W, w)
		}
		e.arrange(kid, image.Rectangle{Min: at, Max: at.Add(image.Pt(w, max(s.H, r.Dy())))})
	case OverlayNode:
		kids := e.kidsOf(i)
		e.arrange(kids[0], r)
		for _, k := range kids[1:] {
			e.arrangeLayer(k, r)
		}
	case ListNode:
		e.arrangeList(i, n, r)
	case ViewportNode:
		e.layoutViewport(i, n, r)
	default:
		if e.boxes[i].laid {
			e.arrange(e.expand(i, n, Size{W: r.Dx(), H: r.Dy()}), r)
		}
	}
}

func (e *engine) arrangeFlex(i int, n FlexNode, r image.Rectangle) {
	mainAvail, crossAvail := axes(Size{W: r.Dx(), H: r.Dy()}, n.vertical)
	sizes, offsets, mark := e.planFlex(i, n, mainAvail, crossAvail)
	for j, k := range e.kidsOf(i) {
		if sizes[j] == flex.Collapsed {
			e.boxes[k].hidden = true
			continue
		}
		sl := e.slotOf(k)
		align := n.align
		if sl.aligned {
			align = sl.align
		}
		cross, crossAt := crossAvail, 0
		if align != Stretch {
			_, cross = axes(e.measure(k, size(sizes[j], crossAvail, n.vertical)), n.vertical)
			crossAt = align.offset(cross, crossAvail)
		}
		at := r.Min.Add(size(offsets[j], crossAt, n.vertical).point())
		e.arrange(k, image.Rectangle{Min: at, Max: at.Add(size(sizes[j], cross, n.vertical).point())})
	}
	e.ints = e.ints[:mark]
}

// flow measures or arranges using the same cached natural sizes. Height is
// unbounded so an Auto slot in a Column gets every wrapped line.
func (e *engine) flow(i int, n WrapNode, width int, origin image.Point, arrange bool) Size {
	x, y, lineH, widest := 0, 0, 0, 0
	first := true
	for _, k := range e.kidsOf(i) {
		s := e.measure(k, Size{W: unbounded, H: unbounded})
		if !first && (x+n.gapX+s.W > width) {
			y += lineH + n.gapY
			x, lineH, first = 0, 0, true
		}
		if !first {
			x += n.gapX
		}
		if arrange {
			at := origin.Add(image.Pt(x, y))
			e.arrange(k, image.Rectangle{Min: at, Max: at.Add(s.point())})
		}
		x += s.W
		lineH, widest = max(lineH, s.H), max(widest, x)
		first = false
	}
	return Size{W: widest, H: y + lineH}
}

// gridSpan distributes indivisible cells to the first tracks.
func gridSpan(total, count, gap, index int) (offset, length int) {
	available := max(total-gap*(count-1), 0)
	base, extra := available/count, available%count
	return index*(base+gap) + min(index, extra), base + min(max(extra-index, 0), 1)
}

// gridRows appends a track to e.tracks for each row of grid i when it is
// width wide: its tallest cell, growing by an equal share of extra height.
// A grid too short for its rows keeps the first at their height and cuts
// off the last, as a column does.
func (e *engine) gridRows(i int, n GridNode, width int) {
	kids := e.kidsOf(i)
	for row := 0; row*n.cols < len(kids); row++ {
		h := 0
		for c, k := range kids[row*n.cols : min((row+1)*n.cols, len(kids))] {
			_, w := gridSpan(width, n.cols, n.gapX, c)
			h = max(h, e.measure(k, Size{W: w, H: unbounded}).H)
		}
		e.tracks = append(e.tracks, flex.Track{Basis: h, Grow: 1, Shrink: 1})
	}
}

func (e *engine) measureGrid(i int, n GridNode, avail Size) Size {
	n.cols = max(n.cols, 1)
	kids := e.kidsOf(i)
	if len(kids) == 0 {
		return Size{}
	}
	width := avail.W
	if width >= unbounded {
		cellW := 0
		for _, k := range kids {
			cellW = max(cellW, e.measure(k, Size{W: unbounded, H: unbounded}).W)
		}
		width = cellW*n.cols + n.gapX*(n.cols-1)
	}
	at := len(e.tracks)
	e.gridRows(i, n, width)
	height := n.gapY * (len(e.tracks) - at - 1)
	for _, t := range e.tracks[at:] {
		height += t.Basis
	}
	e.tracks = e.tracks[:at]
	return Size{W: width, H: height}
}

func (e *engine) arrangeGrid(i int, n GridNode, r image.Rectangle) {
	n.cols = max(n.cols, 1)
	at := len(e.tracks)
	e.gridRows(i, n, r.Dx())
	rows := e.tracks[at:]
	mark := len(e.ints)
	e.ints = slices.Grow(e.ints, 2*len(rows))[:mark+2*len(rows)]
	heights := flex.Split(e.ints[mark:mark], r.Dy(), n.gapY, rows, flex.ShrinkFromEnd)
	tops := flex.Place(e.ints[mark+len(rows):mark+len(rows)], heights, r.Dy(), n.gapY, flex.Start)
	e.tracks = e.tracks[:at]
	for j, k := range e.kidsOf(i) {
		x, w := gridSpan(r.Dx(), n.cols, n.gapX, j%n.cols)
		at := r.Min.Add(image.Pt(x, tops[j/n.cols]))
		e.arrange(k, image.Rectangle{Min: at, Max: at.Add(image.Pt(w, heights[j/n.cols]))})
	}
	e.ints = e.ints[:mark]
}

// frameOf returns the frame of st, the style of box i. It is worked out
// once a frame, and kept from the last frame while the box at i has the same
// style, as boxes usually do.
func (e *engine) frameOf(i int, st lipgloss.Style) frame {
	b := &e.boxes[i]
	if b.frameOK {
		return b.frame
	}
	m := e.frameMemos.At(i)
	if e.scratch = st; !m.OK || !same.Style(&m.V.style, &e.scratch) {
		m.OK, m.V = true, frameMemo{style: st, frame: frameOf(st)}
	}
	b.frame, b.frameOK = m.V.frame, true
	return m.V.frame
}

// frameMemo is the frame of the style a box had in the last frame.
type frameMemo struct {
	style lipgloss.Style
	frame frame
}

// boxContent returns the box of what is inside box node n at index i, or -1
// when it has none. The children on its edges come after it.
func (e *engine) boxContent(i int, n BoxNode) int {
	if kids := e.kidsOf(i); len(kids) > len(n.edges) {
		return kids[0]
	}
	return -1
}

// boxEdges returns the boxes of the children on box node n's edges, in the
// order of n.edges.
func (e *engine) boxEdges(i int, n BoxNode) []int {
	kids := e.kidsOf(i)
	return kids[len(kids)-len(n.edges):]
}

// arrangeEdges places the children on the edges of box node n at index i,
// laid out in r. See [BoxNode.Edge].
func (e *engine) arrangeEdges(i int, n BoxNode, r image.Rectangle) {
	if len(n.edges) == 0 {
		return
	}
	kids, ring, f := e.boxEdges(i, n), n.bordered(r), e.frameOf(i, n.style)
	for _, side := range [...]Direction{Top, Bottom, Left, Right} {
		if l, ok := f.edgeLine(side, ring); ok && !e.boxes[i].cramped {
			e.arrangeEdge(n, kids, side, l)
			continue
		}
		for j, edge := range n.edges {
			if edge.side == side {
				e.boxes[kids[j]].hidden = true
			}
		}
	}
}

// edgeLine is the row or column of a side of a box's border.
type edgeLine struct {
	vertical   bool
	at         int // the row, or column, of the side
	lo, hi     int // the span of it that children share
	mid        int // the middle of the side
	start, end int // the whole side, corners and all, for [BoxNode.EdgeAt]
}

// edgeLine returns the line of side of the border of a box with frame f,
// the outer cells of ring, reporting false if that side has no border.
func (f frame) edgeLine(side Direction, ring image.Rectangle) (edgeLine, bool) {
	// Children on the top and bottom are kept a cell from the corners.
	horizontal := edgeLine{
		lo: ring.Min.X + f.bl + 1, hi: ring.Max.X - f.br - 1, mid: (ring.Min.X + ring.Max.X) / 2,
		start: ring.Min.X, end: ring.Max.X,
	}
	vertical := edgeLine{
		vertical: true, lo: ring.Min.Y + f.bt, hi: ring.Max.Y - f.bb, mid: (ring.Min.Y + ring.Max.Y) / 2,
		start: ring.Min.Y, end: ring.Max.Y,
	}
	switch side { //nolint:exhaustive // A corner, or the zero value, is not a side.
	case Top:
		horizontal.at = ring.Min.Y
		return horizontal, f.bt > 0
	case Bottom:
		horizontal.at = ring.Max.Y - 1
		return horizontal, f.bb > 0
	case Left:
		vertical.at = ring.Min.X
		return vertical, f.bl > 0
	case Right:
		vertical.at = ring.Max.X - 1
		return vertical, f.br > 0
	}
	return edgeLine{}, false
}

// arrangeEdge places the children of box node n on side, whose line is l,
// given their boxes, kids.
func (e *engine) arrangeEdge(n BoxNode, kids []int, side Direction, l edgeLine) {
	// The ends first, in order, from the corners inward. Children at a cell
	// of their own take no room from the rest.
	for j, edge := range n.edges {
		if edge.side != side {
			continue
		}
		if edge.exact {
			at, length := edge.at, l.end-l.start
			if at < 0 {
				at += length
			}
			if at < 0 || at >= length {
				e.boxes[kids[j]].hidden = true
				continue
			}
			e.placeEdge(kids[j], l, l.start+at, e.edgeSize(kids[j], l, length-at))
			continue
		}
		if edge.align == Center {
			continue
		}
		s := l.hi - l.lo
		if edge.align != Stretch {
			s = e.edgeSize(kids[j], l, s)
		}
		at := l.lo
		if edge.align == End {
			at = l.hi - s
		}
		if !e.placeEdge(kids[j], l, at, s) {
			continue
		}
		if edge.align == End {
			l.hi -= s + 1
		} else {
			l.lo += s + 1
		}
	}

	// Then the middle, sized in order from what is left, and centered on the
	// side as far as the ends allow. Measuring again in the same space is
	// free.
	total := -1
	for j, edge := range n.edges {
		if edge.side == side && !edge.exact && edge.align == Center {
			if s := e.edgeSize(kids[j], l, l.hi-l.lo-total-1); s > 0 {
				total += s + 1
			}
		}
	}
	at, used := min(max(l.mid-total/2, l.lo), l.hi-total), -1
	for j, edge := range n.edges {
		if edge.side == side && !edge.exact && edge.align == Center {
			s := e.edgeSize(kids[j], l, l.hi-l.lo-used-1)
			if e.placeEdge(kids[j], l, at, s) {
				at, used = at+s+1, used+s+1
			}
		}
	}
}

// edgeSize returns how much of room along line l box k takes.
func (e *engine) edgeSize(k int, l edgeLine, room int) int {
	main, _ := axes(e.measure(k, size(max(room, 0), 1, l.vertical)), l.vertical)
	return main
}

// placeEdge arranges box k at at along line l, size cells long, or hides it
// for a size of zero, reporting whether it was placed.
func (e *engine) placeEdge(k int, l edgeLine, at, size int) bool {
	switch {
	case size <= 0:
		e.boxes[k].hidden = true
		return false
	case l.vertical:
		e.arrange(k, image.Rect(l.at, at, l.at+1, at+size))
	default:
		e.arrange(k, image.Rect(at, l.at, at+size, l.at+1))
	}
	return true
}

// animate returns where box i, with ID id, is drawn on its way to target:
// gliding there, or, moving with effects, at target, with its move noted on
// the box for painting. A box still gliding finishes its glide first. One
// that was laid out last frame without an animation, such as a window that
// followed the pointer while it was dragged, starts from where it was then.
func (e *engine) animate(i int, id ID, cfg *layoutAnimation, moves []fx.Effect, target image.Rectangle) image.Rectangle {
	if !e.motion.Has(string(id)) {
		if at, ok := e.lastRect(id); ok {
			e.motion.Start(string(id), cfg.opts, at, e.moved)
		}
	}
	if len(moves) > 0 && !e.motion.Gliding(string(id)) {
		b := &e.boxes[i]
		b.from, b.moveT, b.moving = e.motion.Move(string(id), cfg.opts, target, e.moved)
		return target
	}
	return e.motion.Rect(string(id), cfg.opts, target, e.moved)
}

// scanSeeds is how many boxes a layout looks up in the last frame by
// scanning it, before it indexes the frame for the rest.
const scanSeeds = 8

// lastRect returns where the last frame drew the box with ID id. The first
// few boxes a layout looks up scan the frame, and the rest share an index of
// it, so that many boxes starting to animate at once, such as a long list
// turning Animate on, each take a lookup rather than a scan.
func (e *engine) lastRect(id ID) (image.Rectangle, bool) {
	var f *Frame
	if e.lastFrame != nil {
		f = e.lastFrame()
	}
	if f == nil {
		return image.Rectangle{}, false
	}
	e.seeds++
	if e.seeds <= scanSeeds {
		return f.Rect(id)
	}
	if e.seedAt == nil {
		e.seedAt = make(map[ID]image.Rectangle)
		// Backward, so that the first of a duplicated ID is the one, as for
		// Frame.Rect.
		for i := len(f.entries) - 1; i >= 0; i-- {
			if en := &f.entries[i]; !en.id.IsZero() {
				e.seedAt[en.id] = en.rect
			}
		}
	}
	at, ok := e.seedAt[id]
	return at, ok
}
