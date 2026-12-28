// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package fx

import (
	"image/color"

	"bloomfx.dev/bloom/canvas"
)

// The effects in this file are made for backdrops, where t is the strength.
// They also work on any other surface.

// Dim fades colors toward the terminal's background by Amount, from 0 to 1. A
// zero Amount does nothing. Unset backgrounds are left unset, because they
// already show the terminal's background.
type Dim struct {
	Amount float64
}

// Apply implements [Effect].
func (e Dim) Apply(s *canvas.Surface, t float64) {
	f := e.Amount * t
	if f <= 0 {
		return
	}
	toBg := func(c color.Color) color.Color { return s.Mix(c, s.Env.Bg, f) }
	recolor(s, toBg, toBg, true)
}

// Recolor moves every cell's colors toward Fg and Bg, keeping the glyphs. If
// Fg or Bg is nil, that color of each cell is left as it is.
//
// Amount is how far the colors move, from 0 to 1. Zero means 1, which draws
// every cell in exactly the two colors, for example as a dialog's backdrop. A
// smaller Amount tints the cells. To tint everything toward one color, use it
// for both, as in Recolor{Fg: c, Bg: c, Amount: 0.3}.
type Recolor struct {
	Fg, Bg color.Color
	Amount float64
}

// Apply implements [Effect].
func (e Recolor) Apply(s *canvas.Surface, t float64) {
	f := t
	if e.Amount > 0 {
		f *= e.Amount
	}
	if f <= 0 {
		return
	}
	var fg, bg func(color.Color) color.Color
	if e.Fg != nil {
		fg = func(c color.Color) color.Color { return s.Mix(c, e.Fg, f) }
	}
	if e.Bg != nil {
		bg = func(c color.Color) color.Color { return s.Mix(c, e.Bg, f) }
	}
	recolor(s, fg, bg, false)
}

// Desaturate moves colors toward gray by Amount, from 0 to 1. A zero Amount
// does nothing. Unset backgrounds are left unset.
type Desaturate struct {
	Amount float64
}

// Apply implements [Effect].
func (e Desaturate) Apply(s *canvas.Surface, t float64) {
	f := e.Amount * t
	if f <= 0 {
		return
	}
	gray := func(c color.Color) color.Color { return s.Gray(c, f) }
	recolor(s, gray, gray, true)
}
