// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package fig

import (
	"image"

	"bloomfx.dev/bloom/canvas"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
)

// renderLimit is how many renderings a figure keeps, in addition to enough
// for every glyph's layers in one paint.
const renderLimit = 64

type renderKey struct {
	p     Paint
	glyph int // -1 for the whole figure
	rest  bool
}

// Render returns the figure as a string with ANSI styles from p. Use it with
// Lip Gloss, or in any other program that prints strings. A nil p gives the
// same result as [Figure.String].
func (f *Figure) Render(p Paint) string {
	if p == nil {
		return f.cached(renderKey{glyph: -1}, f.String)
	}
	return f.cached(renderKey{p: p, glyph: -1}, func() string {
		c := canvas.New(f.w, f.h, ansi.GraphemeWidth)
		for y := range f.h {
			for x := range f.w {
				if f.cells[y*f.w+x].s != subCont {
					f.draw(c, x, y, f.At(x, y), p)
				}
			}
		}
		return c.Render()
	})
}

// draw sets the cell of c at x, y to fc, styled by p.
func (f *Figure) draw(c *canvas.Canvas, x, y int, fc Cell, p Paint) {
	uc := uv.Cell{Content: fc.Content, Width: max(ansi.StringWidth(fc.Content), 1)}
	if p != nil {
		uc.Style = p.Shade(f, fc)
	}
	c.SetCell(x, y, &uc)
}

func (f *Figure) cached(k renderKey, fn func() string) string {
	p := k.p
	if l, ok := p.(lit); ok {
		// The step changes each frame, and never makes a paint any less
		// cacheable. Leave it out, so that the rest is checked only once.
		l.step = 0
		p = l
	}
	f.mu.Lock()
	if p != f.fixed {
		if !cacheable(p) {
			f.mu.Unlock()
			return fn()
		}
		f.fixed = p
	}
	s, ok := f.renders[k]
	f.mu.Unlock()
	if ok {
		return s
	}
	s = fn()
	f.mu.Lock()
	if f.renders == nil || len(f.renders) >= renderLimit+2*len(f.glyphs) {
		f.renders = make(map[renderKey]string, 8)
	}
	f.renders[k] = s
	f.mu.Unlock()
	return s
}

// layer returns what glyph i draws on its own, and the position of its top
// left corner in the figure. It holds the glyph's own sub-characters and the
// blanks inside the glyph. When rest is true, it also holds the merged cells
// where the glyph is drawn on top, as the figure shows them.
//
// Drawing every layer of a figure at rest, in the order of [Figure.order],
// gives exactly the figure. That holds only for fonts where all rows of a
// glyph have the same width, which is the case for every bundled font.
// figlet joins rows as C strings, so rows of different widths can be split
// or cut in ways that the layers do not follow.
func (f *Figure) layer(i int, p Paint, rest bool) (string, image.Point) {
	r := f.glyphs[i].Rect
	if r.Empty() {
		return "", image.Point{}
	}
	s := f.cached(renderKey{p: p, glyph: i, rest: rest}, func() string {
		c := canvas.New(r.Dx(), r.Dy(), ansi.GraphemeWidth)
		for _, sc := range f.strokes(f.marks[i]).cells {
			if sc.s == subCont {
				continue
			}
			kind := KindStroke
			if sc.s == subHard {
				kind = KindHardblank
			}
			f.draw(c, sc.x-r.Min.X, sc.y-r.Min.Y, Cell{X: sc.x, Y: sc.y, Content: f.content(sc.s), Kind: kind, Glyph: i}, p)
		}
		for y := r.Min.Y; y < r.Max.Y; y++ {
			for x := r.Min.X; x < r.Max.X; x++ {
				fc := f.cells[y*f.w+x]
				switch {
				case fc.s == subCont:
					continue
				case fc.kind == KindSeam && int(fc.g) == i && rest:
				case fc.kind == KindInside && int(fc.g) == i:
				default:
					continue
				}
				f.draw(c, x-r.Min.X, y-r.Min.Y, f.At(x, y), p)
			}
		}
		return c.Render()
	})
	return s, r.Min
}

// order returns the glyphs in the order their layers are drawn, with the
// topmost glyph last.
func (f *Figure) order() []int {
	out := make([]int, len(f.glyphs))
	for i := range out {
		out[i] = i
		if f.stack == EarlierOnTop {
			out[i] = len(out) - 1 - i
		}
	}
	return out
}

// over returns the topmost glyph whose bounds contain x, y, or -1.
func (f *Figure) over(x, y int) int {
	top := -1
	for _, i := range f.order() {
		if (image.Point{X: x, Y: y}).In(f.glyphs[i].Rect) {
			top = i
		}
	}
	return top
}
