// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package bloom

import (
	"fmt"
	"image"
)

// ListNode shows as many items of a list as fit in the space it is given. It
// lays out and draws only those items, however many there are. Build one
// with [List].
type ListNode struct {
	meta

	count    int
	item     func(i int) Child
	itemText func(i int) string
	offset   int
	keep     int // -1 for none
	gap      int
}

// List returns a list of count items, shown top to bottom. item returns the
// node for item i. It is called only for items that may be shown, so a list
// of a million rows costs no more to draw than the rows on screen.
//
// Each item is as wide as the list and as tall as it wants. The list shows
// items from the first one, set with [ListNode.Offset], and cuts off the
// last one if it does not fit. It never leaves space below its last item
// while there are items before the first that would fill it.
//
// [Frame.List] reports which items a frame showed. To make a scrollbar for
// the list, in items, pass the list's ID to [ScrollbarOf]. In space of
// unbounded height, for example inside a [Scroll], every item from the first
// is laid out.
//
// item is also called outside of a frame, in Update, to read the text of a
// selection in the list (see [ListNode.Selectable]). [Root.Selection],
// [Root.CopySelection], and the Root when it sends a [SelectionMsg] all need
// that text. They build the selected items that the last frame did not
// build, at the width the list was laid out at.
//
// Until the next frame, item must therefore return the items of the list as
// it was drawn, for any index below count. That applies even after the
// program has changed what the list holds. If item panics then, for example
// with an index out of range, the panic is raised again with a message
// explaining this.
func List(count int, item func(i int) Child) ListNode {
	return ListNode{count: max(count, 0), item: item, keep: -1}
}

// Offset sets the first item shown.
func (n ListNode) Offset(i int) ListNode { n.offset = i; return n }

// Keep scrolls the list so that item i is shown whole, moving it as little
// as possible from its offset. Use it, for example, for the item under a
// cursor. An item taller than the list is shown from its top.
//
// While Keep is given, the list cannot be scrolled away from item i. To let
// the wheel do that, move i along with the offset, or stop calling Keep.
func (n ListNode) Keep(i int) ListNode { n.keep = i; return n }

// Gap sets how many empty cells go between items.
func (n ListNode) Gap(cells int) ListNode { n.gap = max(cells, 0); return n }

// ItemText sets a function that returns the text of item i for a selection.
// The list uses it for an item that is selected whole and that the list did
// not build, for example because it is scrolled out of sight. Without
// ItemText, the list builds the item to read its text.
//
// text must return what selecting all of the item would give. That is the
// text of the item's nodes, joined as a selection joins them: one line for
// each row, and a space between nodes side by side. The items that a
// selection starts and ends in are always built, because the selection
// starts and ends at a place within their layout.
//
// Like item, text is called outside of a frame (see [List]). It is called
// for each such item every time the selected text is read.
func (n ListNode) ItemText(text func(i int) string) ListNode { n.itemText = text; return n }

// ListView is the part of a [List] that a frame showed. [Frame.List] returns
// it.
type ListView struct {
	// First is the first item shown. This is where the list was scrolled to
	// after its offset was clamped and [ListNode.Keep] was applied. Use it
	// as the offset to scroll from.
	First int
	// Visible is how many items from First were shown whole. A last item
	// that was cut off is not counted. Visible is 1 when even the first item
	// is too tall to be shown whole. A page is therefore Visible items long.
	Visible int
	// Count is how many items the list has.
	Count int
}

// listRec is an item of a list being expanded. box is the item's box, or -1
// for a nil item, and h is its height.
type listRec struct{ box, h int }

// listWindow holds the items of a list that are built while the list, n, box
// i, is expanded at a width of w cells.
//
// Items are built outward from the anchor without skipping any, so each is
// stored by its distance from the anchor. The anchor and the items after it
// are in the engine's listUp arena, from index up. The items before it are
// in the listDown arena, from index down, nearest first. Lists inside the
// items use the arenas past these while they are measured, and remove what
// they added.
type listWindow struct {
	i                   int
	n                   ListNode
	w, anchor, up, down int
}

// listItem returns item j of the list of win. It builds and measures the
// item the first time it is asked for.
func (e *engine) listItem(win *listWindow, j int) listRec {
	arena, at := &e.listUp, win.up+j-win.anchor
	if j < win.anchor {
		arena, at = &e.listDown, win.down+win.anchor-1-j
	}
	if at < len(*arena) {
		return (*arena)[at]
	}
	r := listRec{box: -1}
	var c Child
	if e.apart {
		c = itemApart(win.n.count, j, win.n.item)
	} else {
		c = win.n.item(j)
	}
	if c != nil && !absent(c) {
		// The item's index is its slot, so that as the list scrolls, the
		// item is identified by its index and not by where it is on screen.
		r.box = e.build(c, win.i, j)
		r.h = e.measure(r.box, Size{W: win.w, H: unbounded}).H
	}
	*arena = append(*arena, r)
	return r
}

// itemApart calls fn for item j outside of a frame, to read the text of a
// selection. fn is the item function of a list as it was last drawn, with
// count items, or the function given to [ListNode.ItemText].
//
// The program may have changed what the list holds since then, so fn may
// panic, for example with an index out of range. itemApart then panics with
// an [itemError], which explains the cause.
func itemApart[T any](count, j int, fn func(i int) T) T {
	defer func() {
		if v := recover(); v != nil {
			panic(itemError{item: j, count: count, value: v})
		}
	}()
	return fn(j)
}

// itemError is the panic of a list's item function that was called outside
// of a frame. It holds the item asked for, the list's count of items, and
// the value the function panicked with.
type itemError struct {
	item, count int
	value       any
}

func (p itemError) Error() string {
	return fmt.Sprintf("bloom: a List's item function panicked for item %d, called outside of a frame to read the "+
		"selected text: %v. The list was last drawn with %d items, and until the next frame its functions are "+
		"called for any of those: read the selection before changing what the list holds, or return nil for an "+
		"index it no longer has", p.item, p.value, p.count)
}

// Unwrap returns the value the function panicked with if it is an error, or
// nil.
func (p itemError) Unwrap() error {
	err, _ := p.value.(error)
	return err
}

// listSpan returns how many rows item j of the list of win takes: its height
// and the gap after it, or 0 for a nil item. A run of items fits in h rows
// when their spans add up to at most h plus one gap, because the last item
// needs no gap after it.
func (e *engine) listSpan(win *listWindow, j int) int {
	if r := e.listItem(win, j); r.box >= 0 {
		return r.h + win.n.gap
	}
	return 0
}

// listFirst returns the first item that the list of win shows in h rows.
// This is the list's offset, clamped. It is moved as little as needed to
// show the kept item whole, and moved back to fill any space below the last
// item.
func (e *engine) listFirst(win *listWindow, h int) int {
	n, room := win.n, h+win.n.gap
	first := min(max(n.offset, 0), n.count-1)
	if k := win.anchor; k < first {
		first = k
	} else if k > first {
		// Find the lowest first item from which item k is still wholly in
		// sight, but no lower than where the list was.
		j, used := k, e.listSpan(win, k)
		for j > first {
			s := e.listSpan(win, j-1)
			if used+s > room {
				break
			}
			used += s
			j--
		}
		first = j
	}

	used := 0
	for j := first; j < n.count && used < room; j++ {
		used += e.listSpan(win, j)
	}
	for first > 0 && used < room {
		s := e.listSpan(win, first-1)
		if used+s > room {
			break
		}
		used += s
		first--
	}
	return first
}

// expandList works out which items of list n, box i, show in avail, and
// builds them as the box's children. It builds them again only when avail
// changed.
func (e *engine) expandList(i int, n ListNode, avail Size) {
	b := &e.boxes[i]
	if b.listOK && b.expandedFor == avail {
		return
	}
	b.listOK, b.expandedFor, b.kidsLen = true, avail, 0
	b.list, b.listSize = ListView{Count: n.count}, Size{}
	if n.count == 0 || avail.H <= 0 {
		return
	}

	win := listWindow{
		i: i, n: n, w: avail.W, anchor: min(max(n.offset, 0), n.count-1),
		up: len(e.listUp), down: len(e.listDown),
	}
	if n.keep >= 0 && n.keep < n.count {
		win.anchor = n.keep
	}
	first := e.listFirst(&win, avail.H)

	// The items in sight become the box's children, in one span of kids.
	view, natural, start := ListView{First: first, Count: n.count}, Size{}, len(e.stack)
	for j, y := first, 0; j < n.count && y < avail.H; j++ {
		r := e.listItem(&win, j)
		if r.box < 0 {
			continue
		}
		if y+r.h <= avail.H {
			view.Visible++
		}
		e.stack = append(e.stack, r.box)
		natural.W = max(natural.W, e.measure(r.box, Size{W: avail.W, H: unbounded}).W)
		natural.H = min(y+r.h, avail.H)
		y += r.h + n.gap
	}
	if view.Visible == 0 && len(e.stack) > start {
		view.Visible = 1
	}
	e.listUp, e.listDown = e.listUp[:win.up], e.listDown[:win.down]

	b = &e.boxes[i] // building items grew the arena
	b.kidsOff, b.kidsLen = len(e.kids), len(e.stack)-start
	b.list, b.listSize = view, natural
	e.kids = append(e.kids, e.stack[start:]...)
	e.stack = e.stack[:start]
}

// arrangeList places the items that list n, box i, shows in r, top to
// bottom.
func (e *engine) arrangeList(i int, n ListNode, r image.Rectangle) {
	e.expandList(i, n, Size{W: r.Dx(), H: r.Dy()})
	y := r.Min.Y
	for _, k := range e.kidsOf(i) {
		h := e.measure(k, Size{W: r.Dx(), H: unbounded}).H
		e.arrange(k, image.Rect(r.Min.X, y, r.Max.X, y+h))
		y += h + n.gap
	}
}
