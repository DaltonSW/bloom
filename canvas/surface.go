// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package canvas

import (
	"image"
	"image/color"
	"iter"

	uv "github.com/charmbracelet/ultraviolet"
)

// Surface is the area of cells an effect transforms. It is either a node's
// own cells, drawn separately before being composited onto the frame, or a
// region of the frame itself, for example for a backdrop. Coordinates are
// relative to the surface's top-left cell.
type Surface struct {
	c      *Canvas
	origin image.Point // where the surface's (0,0) is in c
	w, h   int
	mask   []bool // which cells are shown; nil when hiding is not possible
	maskAt int    // index in mask of the surface's (0,0)
	stride int    // length of a row of mask, the width of the surface it came from

	under *Canvas         // the frame beneath a node's cells; nil for a region of the frame
	rect  image.Rectangle // where the surface sits in the frame
	reach image.Rectangle // the cells effects can draw, in the surface's coordinates

	// Offset moves the surface when it is composited onto the frame. Effects
	// that move a node, such as a slide, set it. The next effect then sees
	// [Surface.Under] at the moved position.
	Offset image.Point
	// Viewport is the area of the frame the surface's node is placed in, such
	// as the screen for a dialog. It tells effects how far a node can move
	// before it is out of sight.
	Viewport image.Rectangle
	// From is where the surface's node was in the frame, while the node moves
	// to [Surface.Rect] with effects. For example, it is set for a slot that
	// was laid out somewhere new. It is empty otherwise. Effects such as a
	// flight can draw the node's cells anywhere in [Surface.Reach] on their
	// way from it.
	From image.Rectangle
	// Env describes the terminal, for resolving cells without a color. Its
	// colors are never nil. Any that were missing are taken
	// from [DefaultEnv].
	Env Env

	mixer *Mixer
}

// Region returns a surface over rect of c. Effects change those cells in
// place, and cannot hide them.
//
// The surface belongs to c, which reuses it from frame to frame. It is valid
// until the next call to Region on c.
func (c *Canvas) Region(rect image.Rectangle, env Env, mixer *Mixer) *Surface {
	rect, env = rect.Intersect(c.Bounds()), env.withDefaults()
	c.region = Surface{
		c: c, origin: rect.Min, w: rect.Dx(), h: rect.Dy(),
		rect: rect, reach: image.Rect(0, 0, rect.Dx(), rect.Dy()), Viewport: c.Bounds(), Env: env, mixer: mixer,
	}
	return &c.region
}

// Layer returns a surface over all of c, which holds a node's cells drawn
// separately. The surface will be composited at rect of under, inside
// viewport. All of its cells start out shown.
//
// The surface, and the record of which cells are shown, belong to c, which
// reuses them from frame to frame. They are valid until the next call to
// Layer or TravelLayer on c.
func (c *Canvas) Layer(rect, viewport image.Rectangle, under *Canvas, env Env, mixer *Mixer) *Surface {
	return c.TravelLayer(c.Bounds(), rect, viewport, under, env, mixer)
}

// TravelLayer is [Canvas.Layer] for a node that moves across more of c than
// it covers, for example from where it was to where it is. node is the part
// of c that holds the node's cells, in c's coordinates. Those cells start out
// shown, and will be composited at rect of under.
//
// The rest of c is in the surface's [Surface.Reach]. It starts out hidden,
// and effects can draw the node there on its way. It is composited around
// rect, at the same distance as it is from node in c.
//
// As with Layer, the surface belongs to c, and is valid until the next call
// to Layer or TravelLayer on c.
func (c *Canvas) TravelLayer(node, rect, viewport image.Rectangle, under *Canvas, env Env, mixer *Mixer) *Surface {
	node, env = node.Intersect(c.Bounds()), env.withDefaults()
	if cap(c.mask) < c.w*c.h {
		c.mask = make([]bool, c.w*c.h)
	}
	mask := c.mask[:c.w*c.h]
	clear(mask)
	for y := node.Min.Y; y < node.Max.Y; y++ {
		row := mask[y*c.w+node.Min.X : y*c.w+node.Max.X]
		for i := range row {
			row[i] = true
		}
	}
	c.layer = Surface{
		c: c, origin: node.Min, w: node.Dx(), h: node.Dy(),
		mask: mask, maskAt: node.Min.Y*c.w + node.Min.X, stride: c.w, under: under,
		rect: rect, reach: c.Bounds().Sub(node.Min), Viewport: viewport, Env: env, mixer: mixer,
	}
	return &c.layer
}

// Width returns the number of columns.
func (s *Surface) Width() int { return s.w }

// Height returns the number of rows.
func (s *Surface) Height() int { return s.h }

// Rect returns where the surface sits in the frame, before [Surface.Offset].
func (s *Surface) Rect() image.Rectangle { return s.rect }

// Reach returns the cells effects can draw, in the surface's coordinates. It
// always includes the surface's own cells, from 0,0 to its width and height.
// While the node moves from [Surface.From], it also includes the cells around
// them that the node passes over. Those start out hidden.
func (s *Surface) Reach() image.Rectangle { return s.reach }

// reaches reports whether x, y is in the surface's reach. It checks the
// surface's own cells first, because effects ask about those the most.
func (s *Surface) reaches(x, y int) bool {
	if uint(x) < uint(s.w) && uint(y) < uint(s.h) {
		return true
	}
	return x >= s.reach.Min.X && y >= s.reach.Min.Y && x < s.reach.Max.X && y < s.reach.Max.Y
}

// Cell returns the cell at x, y, or nil outside the surface's reach. Effects
// may change the cell's content and style, but must keep its width. To
// replace a whole cell, use [Surface.Set].
func (s *Surface) Cell(x, y int) *uv.Cell {
	if !s.reaches(x, y) {
		return nil
	}
	return &s.c.cells[(s.origin.Y+y)*s.c.w+s.origin.X+x]
}

// Set replaces the cell at x, y with c, and shows it. x, y can be anywhere in
// the surface's reach.
//
// A wide c that does not fit in the reach is drawn as blanks in its style, up
// to the edge of the reach. Overwriting part of a wide glyph blanks the rest
// of it, even outside the reach, so that no glyph is left broken.
func (s *Surface) Set(x, y int, c *uv.Cell) {
	if !s.reaches(x, y) {
		return
	}
	line := s.c.lines[s.origin.Y+y]
	if x+c.Width <= s.reach.Max.X {
		s.show(line, x, y, c)
		return
	}
	blank := blankLike(c)
	for ; x < s.reach.Max.X; x++ {
		s.show(line, x, y, &blank)
	}
}

// show sets the cell at x, y to c and shows it. line is the canvas row that y
// is on.
func (s *Surface) show(line uv.Line, x, y int, c *uv.Cell) {
	line.Set(s.origin.X+x, c)
	if s.mask != nil {
		s.mask[s.maskAt+y*s.stride+x] = true
	}
}

// Cells returns the surface's own cells that are shown, row by row, each with
// its position. It is for effects that change every cell:
//
//	for _, c := range s.Cells() {
//		c.Style.Fg = s.Mix(s.Fg(c), tint, t)
//	}
//
// It is safe to change or hide cells inside the loop. A cell that is hidden
// before the loop reaches it is skipped. The second cell of a wide glyph is
// included, with a Width of zero. Change such a glyph through its first cell.
func (s *Surface) Cells() iter.Seq2[image.Point, *uv.Cell] {
	return func(yield func(image.Point, *uv.Cell) bool) {
		for y := range s.h {
			row, shown := s.row(y)
			for x := range row {
				if len(shown) > x && !shown[x] {
					continue
				}
				if !yield(image.Pt(x, y), &row[x]) {
					return
				}
			}
		}
	}
}

// Under returns the frame's cell beneath x, y at the surface's current
// offset. It returns nil if x, y is off the frame, or if the surface is a
// region of the frame itself. The cell must not be changed.
func (s *Surface) Under(x, y int) *uv.Cell {
	if s.under == nil {
		return nil
	}
	p := s.rect.Min.Add(s.Offset).Add(image.Pt(x, y))
	return s.under.CellAt(p.X, p.Y)
}

// Visible reports whether the cell at x, y will be composited.
func (s *Surface) Visible(x, y int) bool {
	if !s.reaches(x, y) {
		return false
	}
	if s.mask == nil {
		return true
	}
	return s.mask[s.maskAt+y*s.stride+x]
}

// Hide stops the cell at x, y from being composited, so the frame beneath
// shows through. It does nothing on a region of the frame.
func (s *Surface) Hide(x, y int) {
	if s.mask != nil && s.reaches(x, y) {
		s.mask[s.maskAt+y*s.stride+x] = false
	}
}

// Sub returns a surface over r, in s's coordinates, clipped to s. It shares
// s's cells and which of them are shown, so what an effect does to it shows
// in s.
//
// Its [Surface.Rect] is the matching part of the frame, and its
// [Surface.From] is the matching part of where s's node was. Its reach is
// only its own cells. Its offset starts out as s's, and an effect may change
// it without changing s's.
func (s *Surface) Sub(r image.Rectangle) *Surface {
	r = r.Intersect(image.Rect(0, 0, s.w, s.h))
	if r.Empty() {
		r = image.Rectangle{}
	}
	sub := *s
	sub.origin = s.origin.Add(r.Min)
	sub.w, sub.h = r.Dx(), r.Dy()
	sub.maskAt = s.maskAt + r.Min.Y*s.stride + r.Min.X
	sub.rect = r.Add(s.rect.Min)
	sub.reach = image.Rect(0, 0, r.Dx(), r.Dy())
	if !s.From.Empty() && s.w > 0 && s.h > 0 {
		// The part had the same relative position in the area the node was in
		// as it has in the node now.
		f := s.From
		sub.From = image.Rect(
			f.Min.X+r.Min.X*f.Dx()/s.w, f.Min.Y+r.Min.Y*f.Dy()/s.h,
			f.Min.X+r.Max.X*f.Dx()/s.w, f.Min.Y+r.Max.Y*f.Dy()/s.h,
		)
	}
	return &sub
}

// Move shifts the cells of r by d, along with whether each one is shown.
// Cells shifted out of r are dropped. Cells of r left uncovered are blanked.
// On a layer they are also hidden, so the frame beneath shows through. A
// region of the frame cannot hide cells, so there they are only blanked.
//
// Wide glyphs stay whole. A glyph cut by an edge of r, before or after the
// move, becomes blanks in its style.
func (s *Surface) Move(r image.Rectangle, d image.Point) {
	r = r.Intersect(image.Rect(0, 0, s.w, s.h))
	if r.Empty() || d == (image.Point{}) {
		return
	}
	// Start with the row farthest in the direction of the move, so that no
	// row is overwritten before it has been read.
	y, end, step := r.Min.Y, r.Max.Y, 1
	if d.Y > 0 {
		y, end, step = r.Max.Y-1, r.Min.Y-1, -1
	}
	covered := image.Rect(r.Min.X+d.X, r.Min.Y+d.Y, r.Max.X+d.X, r.Max.Y+d.Y).Intersect(r)
	for ; y != end; y += step {
		row, mask := s.row(y)
		if y >= covered.Min.Y && y < covered.Max.Y && !covered.Empty() {
			src, srcMask := s.row(y - d.Y)
			from := covered.Min.X - d.X
			copy(row[covered.Min.X:covered.Max.X], src[from:from+covered.Dx()])
			if mask != nil {
				copy(mask[covered.Min.X:covered.Max.X], srcMask[from:from+covered.Dx()])
			}
			blankSpan(row, mask, r.Min.X, covered.Min.X)
			blankSpan(row, mask, covered.Max.X, r.Max.X)
		} else {
			blankSpan(row, mask, r.Min.X, r.Max.X)
		}
		// Repair the glyphs against the whole canvas row, because the halves
		// of a glyph cut by the edge of r may lie outside the surface.
		x0 := s.origin.X
		cutGlyphs(s.c.lines[s.origin.Y+y], x0+r.Min.X, x0+r.Max.X)
	}
}

// row returns the cells and the shown flags (nil on a region) of row y.
func (s *Surface) row(y int) (cells []uv.Cell, shown []bool) {
	x0 := s.origin.X
	cells = s.c.lines[s.origin.Y+y][x0 : x0+s.w]
	if s.mask == nil {
		return cells, nil
	}
	i := s.maskAt + y*s.stride
	return cells, s.mask[i : i+s.w]
}

// reachRow returns the cells and the shown flags of row y, across the whole
// width of the surface's reach.
func (s *Surface) reachRow(y int) (cells []uv.Cell, shown []bool) {
	x0 := s.origin.X + s.reach.Min.X
	cells = s.c.lines[s.origin.Y+y][x0 : x0+s.reach.Dx()]
	i := s.maskAt + y*s.stride + s.reach.Min.X
	return cells, s.mask[i : i+s.reach.Dx()]
}

// blankSpan blanks row[x0:x1] and hides it.
func blankSpan(row []uv.Cell, mask []bool, x0, x1 int) {
	for x := x0; x < x1; x++ {
		row[x] = uv.EmptyCell
		if mask != nil {
			mask[x] = false
		}
	}
}

// cutGlyphs blanks the wide glyphs in row[x0:x1] that are no longer whole
// after a move. It also blanks the halves just outside that range that lost
// their other half.
func cutGlyphs(row []uv.Cell, x0, x1 int) {
	for x := x0; x < x1; {
		w := row[x].Width
		whole := w > 0 && x+w <= x1
		for i := 1; whole && i < w; i++ {
			whole = row[x+i].Width == 0
		}
		if !whole {
			row[x] = blankLike(&row[x])
			x++
			continue
		}
		x += w
	}
	if x0 > 0 && row[x0-1].Width > 1 {
		row[x0-1] = blankLike(&row[x0-1])
	}
	for x := x1; x < len(row) && row[x].Width == 0; x++ {
		row[x] = blankLike(&row[x])
	}
}

// Fg returns the foreground color c shows. If c has none, that is the
// terminal's default.
func (s *Surface) Fg(c *uv.Cell) color.Color {
	if c == nil || c.Style.Fg == nil {
		return s.Env.Fg
	}
	return c.Style.Fg
}

// Bg returns the background color c shows. If c has none, that is the
// terminal's default.
func (s *Surface) Bg(c *uv.Cell) color.Color {
	if c == nil || c.Style.Bg == nil {
		return s.Env.Bg
	}
	return c.Style.Bg
}

// Mix returns the color t of the way from a to b; see [Mixer.Mix].
func (s *Surface) Mix(a, b color.Color, t float64) color.Color { return s.mixer.Mix(a, b, t) }

// Gray returns c moved t of the way toward gray; see [Mixer.Gray].
func (s *Surface) Gray(c color.Color, t float64) color.Color { return s.mixer.Gray(c, t) }

// Composite copies the shown cells of s onto c, writing only inside clip. s
// must come from [Canvas.Layer] or [Canvas.TravelLayer]. Its own cells go at
// its rect moved by its offset, and the rest of its reach goes around them. A
// wide glyph is copied whole or not at all, depending on whether its first
// cell is shown.
//
// Cells without a background of their own keep the one already in c, as with
// [Canvas.Blit]. A node drawn with effects inside a colored box therefore
// sits on the box's color, as it does without them.
func (c *Canvas) Composite(s *Surface, clip image.Rectangle) {
	at := s.rect.Min.Add(s.Offset).Add(s.reach.Min)
	area := image.Rectangle{Min: at, Max: at.Add(s.reach.Size())}.Intersect(clip).Intersect(c.Bounds())
	for y := area.Min.Y; y < area.Max.Y; y++ {
		row, mask := s.reachRow(y - at.Y + s.reach.Min.Y)
		for x := area.Min.X; x < area.Max.X; x++ {
			sx := x - at.X
			cell := &row[sx]
			switch {
			case cell.Width == 0:
				// If a glyph's lead is shown but is left of the clip, its
				// tail shows as a blank in the glyph's style.
				if lead := leadIndex(row, sx); x == area.Min.X && lead >= 0 && mask[lead] {
					blank := blankAt(row, lead)
					c.setOver(x, y, &blank)
				}
			case !mask[sx]:
			case x+cell.Width > area.Max.X:
				blank := blankLike(cell)
				for i := x; i < area.Max.X; i++ {
					c.setOver(i, y, &blank)
				}
			default:
				c.setOver(x, y, cell)
			}
		}
	}
}
