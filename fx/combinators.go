// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package fx

import (
	"cmp"
	"image"

	"bloomfx.dev/bloom/canvas"
)

// The effects in this file wrap another effect, and change the t it sees or
// the part of the surface it runs on. A wrapper is comparable if the effect
// it wraps is, except for [Ease], which holds a function.

// Stagger splits a surface into rows or columns, and runs Effect on each of
// them, one after another. Use it, for example, for a list whose items slide
// in one by one.
//
// Part i of n starts when t reaches Spread*i/(n-1). It then runs over the
// remaining share of t, which is 1-Spread, so the last part ends as t
// reaches 1.
//
// Effect can move a part by setting an offset, as [Slide] does. Stagger
// applies the offset by moving the part's cells within its own row or column,
// so a part never leaves its band. For example,
// Stagger{Effect: Slide{From: Left}, From: Top} slides each row of a node in
// from the left, clipped to the node's width. The viewport that a part sees
// is the node, so a slide starts at the node's own edge rather than
// the screen's.
//
// A wide glyph cut by the edge of a moving column is blanked while the
// column moves.
type Stagger struct {
	Effect Effect
	// From is the side of the first part, so it decides which parts start
	// first. Top and Bottom split the surface into rows, and Left and Right
	// split it into columns. A corner counts as its top or bottom side,
	// because parts are whole rows or columns. The zero value is Bottom.
	From Direction
	// Spread is how much of t is spent starting the parts, from 0 to 1. At
	// 0.5, the last part starts as the first one ends. At 1, each part runs
	// in an instant. Zero means 0.5.
	Spread float64
}

// Apply implements [Effect].
func (e Stagger) Apply(s *canvas.Surface, t float64) {
	if e.Effect == nil {
		return
	}
	spread := e.Spread
	if spread <= 0 {
		spread = 0.5
	}
	spread = min(spread, 1)

	w, h := s.Width(), s.Height()
	dx, dy := cmp.Or(e.From, Bottom).Vector()
	if dy != 0 {
		dx = 0
	}
	n := w
	if dy != 0 {
		n = h
	}
	base := s.Offset
	node := s.Rect().Add(base)
	for i := range n {
		var start float64
		if n > 1 {
			start = spread * float64(i) / float64(n-1)
		}
		var band image.Rectangle
		switch {
		case dy > 0:
			band = image.Rect(0, i, w, i+1)
		case dy < 0:
			band = image.Rect(0, h-1-i, w, h-i)
		case dx > 0:
			band = image.Rect(i, 0, i+1, h)
		default:
			band = image.Rect(w-1-i, 0, w-i, h)
		}
		part := s.Sub(band)
		part.Viewport = node
		e.Effect.Apply(part, windowed(t, start, start+(1-spread)))
		if d := part.Offset.Sub(base); d != (image.Point{}) {
			s.Move(band, d)
		}
	}
}

// Delay runs Effect over the part of t between From and To. Effect sees 0
// before From, and 1 after To. A zero To means 1. To run several effects in
// sequence, give each one a Delay and combine them in a list of effects.
type Delay struct {
	Effect   Effect
	From, To float64
}

// Apply implements [Effect].
func (e Delay) Apply(s *canvas.Surface, t float64) {
	if e.Effect == nil {
		return
	}
	to := e.To
	if to == 0 {
		to = 1
	}
	e.Effect.Apply(s, windowed(t, e.From, to))
}

// Reverse runs Effect with 1-t. Use it for a node that is leaving while the
// progress passed to it rises, or for a backdrop that weakens as t grows.
type Reverse struct {
	Effect Effect
}

// Apply implements [Effect].
func (e Reverse) Apply(s *canvas.Surface, t float64) {
	if e.Effect != nil {
		e.Effect.Apply(s, 1-t)
	}
}

// Ease runs Effect with t eased by Easing, for example one of the easings of
// package anim. A nil Easing leaves t as it is. The values 0 and 1 are never
// eased, so an easing that overshoots, such as anim.OutBack, still ends where
// the effect does.
//
// A function is not comparable, so a frame that uses Ease is composited again
// every time, even if t has not changed.
type Ease struct {
	Effect Effect
	Easing func(float64) float64
}

// Apply implements [Effect].
func (e Ease) Apply(s *canvas.Surface, t float64) {
	if e.Effect == nil {
		return
	}
	if e.Easing != nil && t > 0 && t < 1 {
		t = e.Easing(t)
	}
	e.Effect.Apply(s, t)
}

// windowed returns how far t is through the window between from and to,
// clamped to [0, 1]. A window with no length is a step at from.
func windowed(t, from, to float64) float64 {
	switch {
	case t <= from && t < to:
		return 0
	case t >= to:
		return 1
	}
	return (t - from) / (to - from)
}
