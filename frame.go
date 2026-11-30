// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package bloom

import (
	"image"
	"slices"

	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/on"
	tea "charm.land/bubbletea/v2"
)

// entry is a node of a frame that input refers to: one with an ID, key or
// mouse handlers, a hover style, or a tooltip, or a modal layer.
type entry struct {
	id                      ID
	key                     nodeKey
	rect                    image.Rectangle // where the node was laid out
	vis                     image.Rectangle // the part of rect on screen
	block                   image.Rectangle // for a modal layer, the area it takes events from
	parent                  int             // nearest ancestor entry, or -1
	focusable, scope, modal bool
	hoverable               bool // the node has a hover style
	selectable              bool
	cut                     bool // a truncated text node cut to fit
	leaving                 bool // drawn by a presence animating out, so it takes no events
	keysOnly                bool // it has an entry only for its key handlers, so the mouse passes through it
	list                    ListView
	isList                  bool
	vp                      ViewportView
	isVP                    bool
	// For a [ScrollNode], the offsets it was drawn at, and whether it
	// scrolls sideways.
	scrollAt          image.Point
	isScroll, scrollX bool
	// scrolled is set inside a scroll, which can bring the node into sight,
	// so it can take focus while out of it. offscreen is set for a node a
	// scroll moved wholly out of sight, which has an entry only for focus,
	// scopes, and [Frame.Reveal], and takes no input of its own.
	scrolled, offscreen bool
}

// nodeKey is what a node is followed by from frame to frame: its ID, or
// without one, where it is in the nearest node with an ID that it is in, or
// in the tree.
type nodeKey struct {
	id   ID
	path uint64
}

func (b *box) key() nodeKey {
	if !b.meta.id.IsZero() {
		return nodeKey{id: b.meta.id}
	}
	return nodeKey{path: b.path}
}

func (r *renderer) addEntry(i int, vis, clip image.Rectangle, parent int) int {
	b := &r.boxes[i]
	e := entry{
		id: b.meta.id, key: b.key(), rect: b.rect, vis: vis, parent: parent,
		focusable: b.meta.focusable, scope: b.meta.scope, modal: b.modal,
		hoverable: b.meta.hover != nil, selectable: b.meta.selectable,
	}
	e.keysOnly = len(b.meta.keys) > 0 && e.id.IsZero() && !b.modal && len(b.meta.handlers) == 0 &&
		!e.hoverable && !e.selectable && (b.meta.tip == nil || !r.tipsOn)
	if _, ok := b.child.(ListNode); ok {
		e.list, e.isList = b.list, true
	}
	if l := r.viewportOf(i); l != nil {
		e.vp, e.isVP = l.view, true
	}
	// Out of an effect pass, it is in sight in what it is in; through one,
	// it can be cut off by a node it is in, which the scroll can't bring
	// into sight.
	e.scrolled = r.scrolls > 0 && (r.open == 0 || b.rect.Overlaps(r.scrollReach(i)))
	e.scrollAt, e.isScroll, e.scrollX = scrollOf(b)
	if b.modal {
		e.block = clip
	}
	handlers, keys := b.meta.handlers, b.meta.keys
	if b.inert {
		// Something animating out keeps its ID and place, and a modal layer
		// the events it blocks (see [Frame.hit]), but takes no input.
		e.focusable, e.hoverable, e.selectable, e.leaving = false, false, false, true
		handlers, keys = nil, nil
	}
	r.entries = append(r.entries, e)
	r.handlers = append(r.handlers, handlers)
	r.keys = append(r.keys, keys)
	if r.tipsOn && b.meta.tip != nil && !b.inert {
		r.tips = append(r.tips, tipAt{entry: len(r.entries) - 1, tip: b.meta.tip, pinned: b.meta.tipOpen})
	}
	return len(r.entries) - 1
}

// scrollOf returns the offsets box b, a [ScrollNode], is drawn at, and
// whether it scrolls sideways, with ok set, or nothing for any other box.
func scrollOf(b *box) (at image.Point, ok, sideways bool) {
	if s, isScroll := b.child.(ScrollNode); isScroll {
		return image.Pt(s.x, s.y), true, s.horizontal
	}
	return image.Point{}, false, false
}

// hasEntry reports whether box b needs an entry in the frame. A node with a
// tooltip has one only while tooltips are on. Text cut to fit, whose full
// text is its tooltip, is given one as it is painted, once it is known to
// be cut; see [renderer.noteCut].
func (r *renderer) hasEntry(b *box) bool {
	return !b.meta.id.IsZero() || b.modal || len(b.meta.handlers) > 0 || len(b.meta.keys) > 0 ||
		b.meta.hover != nil || b.meta.selectable || (r.tipsOn && b.meta.tip != nil)
}

// isScrollbar reports whether box b is a [ScrollbarNode], whose entry covers
// only the cells it draws, and is added as it is painted.
func isScrollbar(b *box) bool {
	_, ok := b.child.(ScrollbarNode)
	return ok
}

// Frame is the geometry of a laid-out frame: where each node with an ID
// went, which nodes can be focused, and what the mouse can hit, with the
// mouse handlers nodes were given. It does not change once made, so it is
// safe to keep.
type Frame struct {
	entries  []entry
	handlers [][]on.Handler  // by entry
	keys     [][]key.Handler // by entry
	keyed    []int           // the entries with key handlers, in order
	tips     []tipAt         // of the entries with tooltips, in order
	cursor   *tea.Cursor
	needs    mouseNeeds
}

// mouseNeeds is what the nodes of a frame need the terminal to report of
// the mouse.
type mouseNeeds uint8

const (
	needsClicks mouseNeeds = 1 << iota // clicks, the wheel, and drags
	needsMotion                        // the pointer moving with no button down, such as to open tooltips
	needsFocus                         // a click to focus a node, with WithFocus
)

// needsOf returns what the nodes of a frame need of the mouse. A tooltip
// pinned open needs nothing: it shows already.
func needsOf(entries []entry, handlers [][]on.Handler, tips []tipAt) mouseNeeds {
	var n mouseNeeds
	if slices.ContainsFunc(tips, func(t tipAt) bool { return !t.pinned && !t.pinOnly }) {
		n |= needsMotion
	}
	for i := range entries {
		e := &entries[i]
		if e.offscreen {
			continue // nothing of it is on screen to point at
		}
		switch {
		case e.hoverable || has(handlers[i], hovers):
			n |= needsMotion
		case len(handlers[i]) > 0 || e.selectable:
			n |= needsClicks
		}
		if e.focusable {
			n |= needsFocus
		}
	}
	return n
}

// mouseMode returns the least the terminal must report of the mouse for
// the frame, which clicks focus nodes in when clickFocus.
func (f *Frame) mouseMode(clickFocus bool) tea.MouseMode {
	switch {
	case f.needs&needsMotion != 0:
		return tea.MouseModeAllMotion
	case f.needs&needsClicks != 0, clickFocus && f.needs&needsFocus != 0:
		return tea.MouseModeCellMotion
	}
	return tea.MouseModeNone
}

// Rect returns where the node with ID id was laid out, which may be partly
// off screen, or for one that can be focused, a scope, or a [Scroll], wholly
// scrolled out of sight, and whether it is in the frame. Retained layout animations
// report the visual rectangle drawn this frame, except for a node moving
// with effects, such as with [SlotNode.MoveWith], which is laid out where it
// goes from the start.
func (f *Frame) Rect(id ID) (image.Rectangle, bool) {
	if i := f.index(id); i >= 0 {
		return f.entries[i].rect, true
	}
	return image.Rectangle{}, false
}

// Truncated reports whether the [TextNode.Truncate] node with ID id was cut
// to fit in the frame, so it shows "…" in place of the rest of its text. It
// is false for a node that fits, that is not in the frame, or that is not
// truncated. A frame from [Solve] reports it too, as the node would be drawn.
func (f *Frame) Truncated(id ID) bool {
	i := f.index(id)
	return i >= 0 && f.entries[i].cut
}

// List returns which items the [List] with ID id showed, and whether it is
// in the frame. Use it in Update to page by [ListView.Visible] items, and to
// scroll from [ListView.First], where the list actually was.
func (f *Frame) List(id ID) (ListView, bool) {
	if i := f.index(id); i >= 0 && f.entries[i].isList {
		return f.entries[i].list, true
	}
	return ListView{}, false
}

// Reveal returns the offsets to give the [Scroll] with ID scroll, as its
// offset and [ScrollNode.X]'s, that show the node with ID id whole,
// moving it as little as they can from where the frame drew it, and
// whether both are in the frame, with id inside scroll. A node taller or
// wider than the scroll is shown from its top or left edge, and a scroll
// that doesn't scroll sideways keeps an X of zero.
//
// The node can be one the scroll moved out of sight, if it can be
// focused, as the focus moves to those too. Reveal the focused node as
// the focus moves, at the end of Update (see [Focus]):
//
//	if !m.focus.Holds(m.seen) {
//		if at, ok := m.ui.Frame().Reveal(paneForm, m.focus.Current()); ok {
//			m.formY = at.Y
//		}
//		m.seen = m.focus.Session()
//	}
func (f *Frame) Reveal(scroll, id ID) (image.Point, bool) {
	s := f.index(scroll)
	if s < 0 || !f.entries[s].isScroll {
		return image.Point{}, false
	}
	i := f.index(id)
	if i < 0 {
		return image.Point{}, false
	}
	rect, in := f.entries[i].rect, f.entries[i].parent
	for in >= 0 && in != s {
		in = f.entries[in].parent
	}
	if in != s {
		return image.Point{}, false
	}
	// The view is the part of the scroll on screen, which a scroll it is in
	// may cut, or all of it, when that scroll moved it wholly out of sight:
	// that one can reveal it in turn.
	e := &f.entries[s]
	at, view := e.scrollAt, e.vis
	if view.Empty() {
		view = e.rect
	}
	at.Y = max(at.Y+revealBy(view.Min.Y, view.Max.Y, rect.Min.Y, rect.Max.Y), 0)
	if e.scrollX {
		at.X = max(at.X+revealBy(view.Min.X, view.Max.X, rect.Min.X, rect.Max.X), 0)
	}
	return at, true
}

// revealBy returns how far to scroll a view from lo to hi along an axis to
// show the span from a to b whole, or from a if it's longer than the view.
func revealBy(lo, hi, a, b int) int {
	switch {
	case a < lo:
		return a - lo
	case b > hi:
		return min(b-hi, a-lo)
	}
	return 0
}

// Viewport returns where the [Viewport] with ID id was scrolled to, and
// whether it is in the frame. Use it in Update to scroll from where it
// actually was, with the methods of [ViewportView].
func (f *Frame) Viewport(id ID) (ViewportView, bool) {
	if i := f.index(id); i >= 0 && f.entries[i].isVP {
		return f.entries[i].vp, true
	}
	return ViewportView{}, false
}

// Hit returns the IDs of the nodes at x, y on screen that mouse events
// there reach, outermost first, so the last is the topmost node hit. It is
// nil when nothing with an ID is there, or when a modal layer takes the
// point although it is outside the layer. It is for handling a
// [tea.MouseMsg] in Update rather than with handlers.
func (f *Frame) Hit(x, y int) []ID {
	if f == nil {
		return nil
	}
	chain, _ := f.under(image.Pt(x, y), nil)
	var path []ID
	for _, i := range slices.Backward(chain) {
		if id := f.entries[i].id; !id.IsZero() {
			path = append(path, id)
		}
	}
	return path
}

// hit returns the entry the point p is on, the topmost one drawn, or -1,
// given modal, the entry of the modal layer that takes p (see
// [Frame.modalAt]), or -1. When a modal layer takes the point although it
// is outside the layer, outside is set and the entry is the layer's.
// Entries animating out take no point, besides modal.
func (f *Frame) hit(p image.Point, modal int) (entry int, outside bool) {
	for i := len(f.entries) - 1; i >= 0; i-- {
		e := &f.entries[i]
		if e.leaving {
			if i == modal {
				return i, true
			}
			continue
		}
		if e.keysOnly {
			continue
		}
		if p.In(e.vis) {
			return i, false
		}
		if e.modal && p.In(e.block) {
			return i, true
		}
	}
	return -1, false
}

// modalAt returns the entry of the topmost modal layer that takes p, or -1.
// One animating out takes p only when no other does: it keeps p from what
// is beneath it until it is gone, but a click right after closing the top
// dialog of a stack reaches the next.
func (f *Frame) modalAt(p image.Point) int {
	leaving := -1
	for i := len(f.entries) - 1; i >= 0; i-- {
		if e := &f.entries[i]; e.modal && p.In(e.block) {
			if !e.leaving {
				return i
			}
			if leaving < 0 {
				leaving = i
			}
		}
	}
	return leaving
}

// under appends to chain the entries that events at p reach, innermost
// first: the entry hit and those it is inside, stopping at the modal layer
// that takes p, whose index is floor, or 0 when there is none. Nothing
// before floor takes events at p, besides the entries inside the modal
// layer itself.
func (f *Frame) under(p image.Point, chain []int) (_ []int, floor int) {
	modal := f.modalAt(p)
	floor = max(modal, 0)
	i, outside := f.hit(p, modal)
	if outside {
		return chain, floor
	}
	for ; i >= floor; i = f.entries[i].parent {
		chain = append(chain, i)
	}
	return chain, floor
}

// checkIDs panics when two nodes of a frame with entries have the same ID,
// other than those drawn by a presence animating out, which an entering node
// may share an ID with. It is only called in test binaries, where the panic
// fails the test that drew the frame: IDs should be unique in a frame, and
// two nodes with the same one are not told apart, nor are the nodes in them.
func checkIDs(entries []entry) {
	var seen map[ID]bool
	for i := range entries {
		e := &entries[i]
		if e.id.IsZero() || e.leaving {
			continue
		}
		if seen == nil {
			seen = make(map[ID]bool)
		}
		if seen[e.id] {
			panic("bloom: two nodes in the frame have the ID " + debugID(e.id) + "; IDs must be unique in a frame: make them with NewID, and the IDs of their parts with ID.Sub")
		}
		seen[e.id] = true
	}
}

// find returns the entry of the node with key k, or -1.
func (f *Frame) find(k nodeKey) int { return findKey(f.entries, k) }

// findKey returns the entry of the node with key k, or -1. A node a scroll
// moved wholly out of sight is not found, as it takes no input: what
// follows a node by its key, such as a hover, a drag, or a tooltip, has it
// leave the frame.
func findKey(entries []entry, k nodeKey) int {
	for i := range entries {
		if entries[i].key == k && !entries[i].offscreen {
			return i
		}
	}
	return -1
}

// inScope reports whether entry i is inside the scope with ID scope. No
// entry is inside the empty ID, which a modal layer without an ID has.
func (f *Frame) inScope(i int, scope ID) bool {
	if scope.IsZero() {
		return false
	}
	for ; i >= 0; i = f.entries[i].parent {
		if e := &f.entries[i]; e.scope && e.id == scope {
			return true
		}
	}
	return false
}

// nearestID returns the ID of entry i, or of its nearest ancestor with one.
func (f *Frame) nearestID(i int) ID {
	for ; i >= 0; i = f.entries[i].parent {
		if id := f.entries[i].id; !id.IsZero() {
			return id
		}
	}
	return ""
}

// index returns the entry with ID id, or -1.
func (f *Frame) index(id ID) int {
	if f != nil && !id.IsZero() {
		for i := range f.entries {
			if f.entries[i].id == id {
				return i
			}
		}
	}
	return -1
}
