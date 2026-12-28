// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"image/color"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/fig"
	"bloomfx.dev/bloom/style"
	"charm.land/lipgloss/v2"
)

// styles holds the styles the example draws with. newStyles makes them all
// from one bloom/style theme, so that no style is a package global.
//
// The model keeps a styles value, and gives a copy to each component it
// keeps. A component built anew each frame instead takes a pointer to the
// styles of whatever builds it, which avoids copying them every frame.
type styles struct {
	theme *style.Theme

	onBg    lipgloss.Style // the background, and nothing else
	panel   lipgloss.Style // the frame of a card
	label   lipgloss.Style // a card's title
	dim     lipgloss.Style // notes, and the keys' descriptions
	chip    lipgloss.Style // an anagram under the cards
	chipOn  lipgloss.Style // the anagram shown
	running lipgloss.Style // the clock's state, while it runs
	paused  lipgloss.Style // the clock's state, while it's paused

	titlePaint fig.Paint
	clockPaint fig.Paint
	wordPaint  fig.Paint
	lit        color.Color // the color of the anagram's letter under the pointer
}

// newStyles makes the example's styles from theme t. Every style asks the
// theme for a role, never a color, so the example reads well on any theme,
// dark or light, and at any color depth.
func newStyles(t *style.Theme) styles {
	// Text styles set no background. These are also drawn on a card's
	// border, so they fill in the page's background themselves.
	onBg := t.Fill()

	// The figures are painted in the tones' text colors. fig blends colors
	// rather than styles, so take them from the palette.
	g := t.Palette().Background
	c := func(tn style.Tone) color.Color { return g.Tone(tn).Text.Color }

	muted := t.Filled(t.Muted())
	return styles{
		theme:   t,
		onBg:    onBg,
		panel:   t.Box(style.Idle).Padding(0, 2),
		label:   t.Filled(t.ToneText(style.Primary).Bold(true)),
		dim:     muted,
		chip:    muted.Padding(0, 1),
		chipOn:  t.Tone(style.Primary, style.Solid, style.Idle).Padding(0, 1),
		running: t.Filled(t.ToneText(style.Success)),
		paused:  t.Filled(t.ToneText(style.Warning)),

		titlePaint: fig.Gradient(c(style.Primary), c(style.Danger), c(style.Info)).By(fig.ByDiagonal),
		clockPaint: fig.Gradient(c(style.Info), c(style.Success)).By(fig.ByRow),
		wordPaint: fig.Palette(c(style.Secondary), c(style.Danger), c(style.Warning),
			c(style.Success), c(style.Info), c(style.Primary)),
		lit: g.Text.Color,
	}
}

// card returns a panel with a title on its border, 8 rows tall inside.
func (st *styles) card(title string, child bloom.Child) bloom.BoxNode {
	return bloom.Box(st.panel, bloom.Column(bloom.Fixed(8, child))).
		Edge(bloom.Top, bloom.Start, bloom.Text(" "+title+" ").Style(st.label))
}
