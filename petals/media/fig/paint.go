// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package fig

import (
	"image/color"
	"reflect"
	"slices"
	"strconv"

	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/internal/blend"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
)

// Paint chooses the style of each cell of a [Figure]. The paints made by
// this package can be compared, so a figure remembers what it rendered with
// each of them. A paint that cannot be compared, such as a [PaintFunc], is
// rendered again each time.
type Paint interface {
	// Shade returns the style of c, a cell of f.
	Shade(f *Figure, c Cell) uv.Style
}

// PaintFunc adapts a function to a [Paint]. A figure rendered with one is
// rendered again each time.
type PaintFunc func(f *Figure, c Cell) uv.Style

// Shade implements [Paint].
func (p PaintFunc) Shade(f *Figure, c Cell) uv.Style { return p(f, c) }

// shows reports whether a cell shows a character that a paint should color.
func shows(c Cell) bool { return c.Kind == KindStroke || c.Kind == KindSeam }

// Solid draws every character in one color.
func Solid(c color.Color) Paint { return solid{c: c} }

type solid struct{ c color.Color }

func (p solid) Shade(_ *Figure, c Cell) uv.Style {
	if !shows(c) {
		return uv.Style{}
	}
	return uv.Style{Fg: p.c}
}

// Axis is what a [GradientPaint] runs along.
type Axis uint8

const (
	// ByColumn runs from the left column to the right. It is the default.
	ByColumn Axis = iota
	// ByGlyph gives each glyph a single color, from the first glyph to
	// the last.
	ByGlyph
	// ByRow runs from the top row to the bottom.
	ByRow
	// ByDiagonal runs from the top left corner to the bottom right. The
	// diagonal is 45 degrees as it appears in a terminal, where a cell is
	// twice as tall as it is wide.
	ByDiagonal
)

var axisNames = [...]string{"column", "glyph", "row", "diagonal"}

// String returns the axis's name, such as "diagonal".
func (a Axis) String() string {
	if int(a) < len(axisNames) {
		return axisNames[a]
	}
	return "axis(" + strconv.Itoa(int(a)) + ")"
}

// maxStops is how many colors a [GradientPaint] or [Palette] holds.
const maxStops = 16

// GradientPaint colors characters by blending from one color stop to the
// next. Build one with [Gradient].
type GradientPaint struct {
	stops [maxStops]color.Color
	n     int
	axis  Axis
	blend bool
}

// Gradient returns a paint that blends from the first of stops to the last.
// It runs across the columns unless [GradientPaint.By] changes that. Only
// the first 16 stops are used.
//
// The terminal's own 16 colors can't be mixed, because the terminal decides
// what they look like. If any stop is one of them, each cell takes the color
// of the nearest stop instead.
func Gradient(stops ...color.Color) GradientPaint {
	var g GradientPaint
	g.n = copy(g.stops[:], stops)
	return g
}

// Tones returns a gradient of the text colors of tones on sc, such as
// [style.Primary] and [style.Info]. One tone is a single color. Where there
// is no color, characters aren't styled.
func Tones(sc style.Scope, tones ...style.Tone) GradientPaint {
	return Gradient(slices.DeleteFunc(blend.Tones(sc, tones), func(c color.Color) bool { return !style.HasColor(c) })...)
}

// By sets what the gradient runs along.
func (g GradientPaint) By(a Axis) GradientPaint { g.axis = a; return g }

// Blend mixes the glyphs' colors in the cells where glyphs met. Without it,
// such a cell has the color of the glyph whose character it shows. Blend
// only has an effect with [ByGlyph], because along the other axes the color
// depends only on the cell's position.
func (g GradientPaint) Blend() GradientPaint { g.blend = true; return g }

// Shade implements [Paint].
func (g GradientPaint) Shade(f *Figure, c Cell) uv.Style {
	if g.n == 0 || !shows(c) {
		return uv.Style{}
	}
	var t float64
	switch g.axis {
	case ByColumn:
		t = frac(c.X, f.w-1)
	case ByRow:
		t = frac(c.Y, f.h-1)
	case ByDiagonal:
		t = frac(c.X+2*c.Y, f.w-1+2*(f.h-1))
	case ByGlyph:
		t = frac(f.visible[c.Glyph], f.shown-1)
		if s := f.seamAt(c.X, c.Y); s != nil && c.Kind == KindSeam {
			a, b := frac(f.visible[s.Earlier], f.shown-1), frac(f.visible[s.Later], f.shown-1)
			switch {
			case g.blend:
				t = (a + b) / 2
			case s.Winner == Earlier:
				t = a
			default:
				t = b
			}
		}
	}
	return uv.Style{Fg: g.at(t)}
}

// at returns the gradient's color at t, from 0 to 1. It's mixed from the
// stops around it, or is the nearest one if they can't be mixed.
func (g GradientPaint) at(t float64) color.Color {
	if g.n == 1 {
		return g.stops[0]
	}
	stops := g.stops[:g.n]
	return blend.At(stops, blend.Mixable(stops...), min(max(t, 0), 1)*float64(g.n-1))
}

func frac(i, n int) float64 {
	if n <= 0 {
		return 0
	}
	return float64(i) / float64(n)
}

// PalettePaint colors the glyphs with a list of colors in turn. Build one
// with [Palette].
type PalettePaint struct {
	colors [maxStops]color.Color
	n      int
}

// Palette returns a paint that gives each glyph the next of colors, starting
// over after the last. Glyphs that show nothing, such as spaces, do not use
// up a color. Only the first 16 colors are used.
func Palette(colors ...color.Color) PalettePaint {
	var p PalettePaint
	p.n = copy(p.colors[:], colors)
	return p
}

// Shade implements [Paint].
func (p PalettePaint) Shade(f *Figure, c Cell) uv.Style {
	if p.n == 0 || !shows(c) {
		return uv.Style{}
	}
	return uv.Style{Fg: p.colors[f.visible[c.Glyph]%p.n]}
}

// Rainbow returns TOIlet's rainbow filter: bright colors in diagonal bands.
func Rainbow() Paint { return rainbow{} }

type rainbow struct{}

var rainbowColors = [...]color.Color{ansi.BrightMagenta, ansi.BrightRed, ansi.BrightYellow, ansi.BrightGreen, ansi.BrightCyan, ansi.BrightBlue}

func (rainbow) Shade(_ *Figure, c Cell) uv.Style {
	if !shows(c) {
		return uv.Style{}
	}
	return uv.Style{Fg: rainbowColors[(c.X/2+c.Y)%len(rainbowColors)]}
}

// Metal returns TOIlet's metal filter: shades of blue and gray in
// slanted bands.
func Metal() Paint { return metal{} }

type metal struct{}

var metalColors = [...]color.Color{ansi.BrightBlue, ansi.Blue, ansi.White, ansi.BrightBlack}

func (metal) Shade(_ *Figure, c Cell) uv.Style {
	if !shows(c) {
		return uv.Style{}
	}
	return uv.Style{Fg: metalColors[((c.Y+c.X/8)/2)%len(metalColors)]}
}

// Fill returns p with the blanks inside letters filled with the color
// inside. One such blank is the middle of an "O". Filling makes outlined
// fonts look solid. p may be nil, which fills the blanks without coloring
// any characters.
func Fill(inside color.Color, p Paint) Paint { return fill{inside: inside, p: p} }

type fill struct {
	inside color.Color
	p      Paint
}

func (p fill) Shade(f *Figure, c Cell) uv.Style {
	if c.Kind == KindInside {
		return uv.Style{Bg: p.inside}
	}
	if p.p == nil {
		return uv.Style{}
	}
	return p.p.Shade(f, c)
}

// cacheable reports whether what p rendered can be kept. That requires p to
// be usable as a map key, and to be unable to change without p
// itself changing.
func cacheable(p Paint) bool {
	return fixed(reflect.ValueOf(p))
}

// fixed reports whether v is comparable and cannot change without v itself
// changing, so that it can be compared with == or used as a map key. A
// pointer is not fixed, because the value behind it can change while the
// pointer stays the same. Neither is a value that wraps one, such as a
// [Fill] around a pointer. The zero Value, which stands for a nil interface,
// is fixed.
func fixed(v reflect.Value) bool {
	if !v.IsValid() {
		return true
	}
	if !v.Comparable() {
		return false
	}
	switch v.Kind() { //nolint:exhaustive // Other kinds are plain values.
	case reflect.Pointer, reflect.UnsafePointer, reflect.Chan, reflect.Func, reflect.Map, reflect.Slice:
		return false
	case reflect.Interface:
		return v.IsNil() || fixed(v.Elem())
	case reflect.Struct:
		for _, f := range v.Fields() {
			if !fixed(f) {
				return false
			}
		}
	case reflect.Array:
		for i := range v.Len() {
			if !fixed(v.Index(i)) {
				return false
			}
		}
	}
	return true
}
