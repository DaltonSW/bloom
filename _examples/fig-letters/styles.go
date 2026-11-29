// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"image/color"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/fig"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"charm.land/lipgloss/v2"
)

// styles are the example's styles, all made from one bloom/style theme by
// newStyles, so that nothing is a package global. The model keeps them, and
// gives a copy to each component it keeps. A component built afresh each
// frame borrows the styles of whatever builds it, by pointer, rather than
// copying them into every frame.
type styles struct {
	theme *style.Theme

	onBg    lipgloss.Style // the background, and nothing else
	panel   lipgloss.Style // the frame of a card
	label   lipgloss.Style // a card's title
	dim     lipgloss.Style // notes, and the keys' descriptions
	chip    lipgloss.Style // an anagram under the cards
	chipOn  lipgloss.Style // the anagram shown
	keycap  lipgloss.Style // a key in the footer
	running lipgloss.Style // the clock's state, while it runs
	paused  lipgloss.Style // the clock's state, while it is paused

	titlePaint fig.Paint
	clockPaint fig.Paint
	wordPaint  fig.Paint
	lit        color.Color // the letter of the anagram under the pointer
}

// newStyles makes the example's styles from theme t. Every style asks the
// theme for a role, never a color, so the example reads on any theme, dark
// or light, and at any color depth.
func newStyles(t *style.Theme) styles {
	// Text styles set no background, and these are drawn on a card's border
	// too, so they paint the page's fill themselves.
	onBg := t.Fill()

	// The figures are painted in the tones' colors, as text on the page,
	// which fig blends, so it takes them from the palette.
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
		keycap:  t.On(style.Raised).Fill().Padding(0, 1),
		running: t.Filled(t.ToneText(style.Success)),
		paused:  t.Filled(t.ToneText(style.Warning)),

		titlePaint: fig.Gradient(c(style.Primary), c(style.Danger), c(style.Info)).By(fig.ByDiagonal),
		clockPaint: fig.Gradient(c(style.Info), c(style.Success)).By(fig.ByRow),
		wordPaint: fig.Palette(c(style.Secondary), c(style.Danger), c(style.Warning),
			c(style.Success), c(style.Info), c(style.Primary)),
		lit: g.Text.Color,
	}
}

// card is a panel with a title on its border, 8 rows tall inside.
func (st *styles) card(title string, child bloom.Child) bloom.BoxNode {
	return bloom.Box(st.panel, bloom.Column(bloom.Fixed(8, child))).
		Edge(bloom.Top, bloom.Start, bloom.Text(" "+title+" ").Style(st.label))
}

// keys is a footer of the bindings, each key and what it does.
func (st *styles) keys(bs ...key.Binding) bloom.Child {
	parts := make([]bloom.Child, 0, len(bs))
	for _, b := range bs {
		parts = append(parts, bloom.Row(
			bloom.Text(b.HelpKey()).Style(st.keycap),
			bloom.Text(" "+b.Label).Style(st.dim),
		))
	}
	return bloom.Wrap(parts...).Gap(2, 0)
}
