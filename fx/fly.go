// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package fx

import (
	"image"
	"math"
	"slices"
	"sync"

	"bloomfx.dev/bloom/canvas"
	uv "github.com/charmbracelet/ultraviolet"
)

// Fly flies a node's cells from somewhere else to where the node is. They
// start from one of two places:
//
//   - With From set, they fly out of that spot, for example a menu flying out
//     of where it was clicked, or a dialog out of the middle of the screen.
//   - Otherwise, they fly from where the node was, [canvas.Surface.From].
//     That is set for a slot or layer that moves with effects, for example
//     with [bloom.SlotNode.MoveWith].
//
// Without From, on a node that is not moving, Fly does nothing.
//
// The node starts out whole in its starting place, squeezed or stretched to
// the size it had there, or to a single cell at From. Its columns then take
// off one after another, from the edge facing where they go. For a move
// mostly up or down, its rows do instead. Each cell takes off at a slightly
// different time from its neighbors, arcs over, and lands.
//
// A glyph in flight shows as a bright random glyph in its own color, or as
// itself if Plain is set. Blank cells are not drawn in flight, but they are
// drawn before they take off and after they land, so the node is whole at
// both ends. Flights are the same for the same Seed. Run backward, for
// example when a layer's presence hides, the node flies back.
//
// [bloom.SlotNode.MoveWith]: https://pkg.go.dev/bloomfx.dev/bloom#SlotNode.MoveWith
type Fly struct {
	// From is the spot the node flies out of, whether or not the node moved.
	// If the spot is outside the node, the node's nearest cell to it is used.
	// The zero value means where the node was.
	From Origin
	Seed uint32
	// Plain flies each glyph as itself, rather than as a bright random glyph
	// that keeps changing. Use it for a quick flight, where the random glyphs
	// would only flicker.
	Plain bool
}

const (
	flySpread = 0.45 // how much of t is spent starting the columns
	flyJitter = 0.12 // how much later than its column a cell may start
	flyTime   = 1 - flySpread - flyJitter
	flySteps  = 40 // how many times the glyphs change over a flight
)

// flyCell is a cell of a node that has not landed: where it lands, its
// progress, and what it shows.
type flyCell struct {
	x, y int
	p    float64
	c    uv.Cell
}

// flyBuf holds what a flight needs between drawing its cells.
//
// cells holds the cells that have not landed. at is filled only for a node
// that changed size. For each cell of the node, at holds the cell's index in
// cells plus one, or 0 if the cell is not in cells. The rest of a wide glyph
// has the index of its glyph.
type flyBuf struct {
	cells []flyCell
	at    []int32
}

var flyBufs = sync.Pool{New: func() any { return new(flyBuf) }}

// Apply implements [Effect].
func (e Fly) Apply(s *canvas.Surface, t float64) {
	from, to := s.From, s.Rect()
	if !e.From.IsZero() && !to.Empty() {
		at := to.Min.Add(e.From.Cell(to))
		from = image.Rectangle{Min: at, Max: at.Add(image.Pt(1, 1))}
	}
	if t >= 1 || from.Empty() || to.Empty() || from == to {
		return
	}
	buf, _ := flyBufs.Get().(*flyBuf)
	defer func() {
		clear(buf.cells) // so no cell is kept past the frame
		buf.cells = buf.cells[:0]
		flyBufs.Put(buf)
	}()

	shift := from.Min.Sub(to.Min) // from where a cell of the node is to where it was
	resized := from.Size() != to.Size()
	waiting := e.lift(s, buf, from, t, resized)

	// Draw the cells waiting to leave where they were, and then the cells in
	// flight over them.
	if resized && waiting {
		e.waitResized(s, buf, from, shift)
	} else if !resized {
		for i := range buf.cells {
			if c := &buf.cells[i]; c.p <= 0 {
				s.Set(c.x+shift.X, c.y+shift.Y, &c.c)
			}
		}
	}
	step := uint32(max(t, 0) * flySteps)
	for i := range buf.cells {
		c := &buf.cells[i]
		if c.p <= 0 || c.c.Content == " " || c.c.Content == "" {
			continue
		}
		// A cell starts at the same relative position in the area the node
		// was in as it has in the node now.
		start := shift
		if resized {
			start = start.Add(image.Pt(c.x*from.Dx()/s.Width()-c.x, c.y*from.Dy()/s.Height()-c.y))
		}
		k := smoothstep(c.p)
		if !e.Plain {
			c.c.Content, c.c.Width = flicker(decodeGlyphs, c.x, c.y, e.Seed, step), 1
			c.c.Style.Attrs |= uv.AttrBold
			if c.c.Style.Fg == nil {
				c.c.Style.Fg = s.Env.Fg
			}
		}
		// An arc up and over, a row or two high.
		lift := int(math.Round(math.Sin(math.Pi*k) * (1 + hash(c.y, c.x, e.Seed))))
		s.Set(
			c.x+start.X-int(math.Round(float64(start.X)*k)),
			c.y+start.Y-int(math.Round(float64(start.Y)*k))-lift,
			&c.c,
		)
	}
}

// lift hides the cells of the node on s that have not landed at t, and keeps
// them in buf. from is where the node was. If the node was resized, lift also
// fills buf.at. It reports whether any cells are still waiting to leave.
// Cells that have landed stay where they are drawn.
func (e Fly) lift(s *canvas.Surface, buf *flyBuf, from image.Rectangle, t float64, resized bool) (waiting bool) {
	w, h := s.Width(), s.Height()
	if resized {
		buf.at = slices.Grow(buf.at[:0], w*h)[:w*h]
		clear(buf.at)
	}
	// Parts leave in order, starting from the edge facing where they go. The
	// parts are columns if the node's middle moves mostly across, and rows if
	// it moves mostly up or down.
	to := s.Rect()
	d := from.Min.Add(from.Max).Sub(to.Min.Add(to.Max))
	across := abs(d.X) >= abs(d.Y)
	parts, toward := w, d.X
	if !across {
		parts, toward = h, d.Y
	}
	for y := range h {
		lifted := false // whether the last glyph was lifted, for the rest of a wide one
		for x := range w {
			if !s.Visible(x, y) {
				continue
			}
			if s.Cell(x, y).Width == 0 {
				if lifted {
					s.Hide(x, y) // Set draws it along with its glyph
					if resized {
						buf.at[y*w+x] = int32(len(buf.cells)) //nolint:gosec // a node has fewer cells.
					}
				}
				continue
			}
			part := x
			if !across {
				part = y
			}
			lead := float64(part) / float64(max(parts-1, 1))
			if toward < 0 {
				lead = 1 - lead // going right or down, the far edge leaves first
			}
			start := lead*flySpread + hash(x, y, e.Seed)*flyJitter
			p := min(max((t-start)/flyTime, 0), 1)
			if lifted = p < 1; !lifted {
				continue
			}
			buf.cells = append(buf.cells, flyCell{x: x, y: y, p: p, c: *s.Cell(x, y)})
			waiting = waiting || p <= 0
			if resized {
				buf.at[y*w+x] = int32(len(buf.cells)) //nolint:gosec // a node has fewer cells.
			}
			s.Hide(x, y)
		}
	}
	return waiting
}

// waitResized draws the cells that are waiting to leave, for a node that
// changed size. They are squeezed or stretched to fill from, which is where
// the node was. Each cell of from shows the cell at the same relative
// position in the node. A wide glyph is drawn as blanks in its style while
// it waits.
func (e Fly) waitResized(s *canvas.Surface, buf *flyBuf, from image.Rectangle, shift image.Point) {
	w, h := s.Width(), s.Height()
	for oy := range from.Dy() {
		row := oy * h / from.Dy() * w
		for ox := range from.Dx() {
			i := buf.at[row+ox*w/from.Dx()] - 1
			if i < 0 || buf.cells[i].p > 0 {
				continue
			}
			c := buf.cells[i].c
			if c.Width != 1 {
				c.Empty()
			}
			s.Set(shift.X+ox, shift.Y+oy, &c)
		}
	}
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
