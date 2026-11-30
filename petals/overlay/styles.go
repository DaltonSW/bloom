// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package overlay

import (
	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/style"
	"charm.land/lipgloss/v2"
)

// Styles is how a [Float] is drawn, and how it comes and goes.
type Styles struct {
	// Box is the float's box, around its content: the overlay layer's fill,
	// with a line only where its shade can't set it apart, as menus and
	// lists over the page have. Content that draws its own box, such as a
	// list whose edge facing its field is open, sets it to a plain style.
	Box lipgloss.Style
	// Framed is the float's box when it has an arrow, whose line always
	// shows, so the arrow has a line to sit on and point from.
	Framed lipgloss.Style
	// Arrow is the glyphs of the arrow, drawn on Framed's line facing what
	// the float hangs from. See [ArrowFor].
	Arrow bloom.Arrow
	// Open is how the float comes in, and Close how it goes. The zero
	// value of either is at once.
	Open, Close style.Transition
}

// DefaultStyles returns t's styles for a float: a box on the [style.Overlay]
// layer, an arrow of tees that join the theme's line, and the motion of a
// popup, which only fades.
func DefaultStyles(t *style.Theme) Styles {
	sc := t.On(style.Overlay)
	return Styles{
		Box:    sc.Box(style.Idle),
		Framed: sc.Frame(style.Neutral, style.Idle),
		Arrow:  ArrowFor(t.Border()),
		Open:   t.Motion(style.MotionPopup),
		Close:  t.Motion(style.MotionClose),
	}
}

// ArrowFor returns the arrow that joins a box drawn with border b: tees of
// its weight, such as ┴ on the top edge of a light line, with a line of the
// same weight as its stem, across a gap to what the box points at. A line
// that is not drawn with box drawing glyphs gets triangles, and no stem.
func ArrowFor(b lipgloss.Border) bloom.Arrow {
	switch b.Top {
	case "─", "╌", "┄", "┈":
		return bloom.Arrow{Up: "┴", Down: "┬", Left: "┤", Right: "├", Vertical: "│", Horizontal: "─"}
	case "━", "╍", "┅", "┉":
		return bloom.Arrow{Up: "┻", Down: "┳", Left: "┫", Right: "┣", Vertical: "┃", Horizontal: "━"}
	case "═":
		return bloom.Arrow{Up: "╩", Down: "╦", Left: "╣", Right: "╠", Vertical: "║", Horizontal: "═"}
	}
	return bloom.Arrow{Up: "▲", Down: "▼", Left: "◀", Right: "▶"}
}
