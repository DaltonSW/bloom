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

	onBg   lipgloss.Style // the background, and nothing else
	panel  lipgloss.Style // the frame of a card
	title  lipgloss.Style // a card's title
	text   lipgloss.Style // the names of services and deploys
	dim    lipgloss.Style // notes, and the keys' descriptions
	keycap lipgloss.Style // a key in the footer
	plain  lipgloss.Style // the header, when no font fits

	// good, bad, and warn color what is up, down, or slow.
	good lipgloss.Style
	bad  lipgloss.Style
	warn lipgloss.Style

	// The colors the figures and the chart are blended in, which take
	// colors rather than styles: the body text, which the header's shine
	// turns toward, and the tones the chart's rows go from and to.
	shineTo, calm, alarm color.Color

	headerPaint fig.Paint
	toastPaint  fig.Paint
}

// newStyles makes the example's styles from theme t. Every style asks the
// theme for a role, never a color, so the example reads on any theme, dark
// or light.
func newStyles(t *style.Theme) styles {
	// Everything is drawn on the background's fill, so the toast's backdrop
	// has a color to dim.
	onBg := t.Fill()
	// The figures are painted in the tones' colors, from the palette.
	g := t.Palette().Background

	title := t.Filled(t.ToneText(style.Primary).Bold(true))
	return styles{
		theme:  t,
		onBg:   onBg,
		panel:  t.Box(style.Idle).Padding(0, 1),
		title:  title,
		text:   onBg,
		dim:    t.Filled(t.Muted()),
		keycap: t.On(style.Raised).Fill().Padding(0, 1),
		plain:  title.Padding(0, 1),
		good:   t.Filled(t.ToneText(style.Success)),
		bad:    t.Filled(t.ToneText(style.Danger)),
		warn:   t.Filled(t.ToneText(style.Warning)),

		shineTo: g.Text.Color,
		calm:    g.Success.Text.Color,
		alarm:   g.Danger.Text.Color,

		headerPaint: fig.Gradient(g.Secondary.Text.Color, g.Primary.Text.Color, g.Info.Text.Color).By(fig.ByDiagonal),
		toastPaint:  fig.Gradient(g.Success.Text.Color, g.Warning.Text.Color).By(fig.ByColumn),
	}
}

// card is a panel with a title, and a note on the right, on its border.
func (st *styles) card(title, note string, child bloom.Child) bloom.BoxNode {
	return bloom.Box(st.panel, child).
		Edge(bloom.Top, bloom.Start, bloom.Text(" "+title+" ").Style(st.title)).
		Edge(bloom.Top, bloom.End, bloom.Text(" "+note+" ").Style(st.dim))
}

// keys is a footer of bindings: each one's key, and what it does.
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

// blend returns the color t of the way from a to b.
func blend(a, b color.Color, t float64) color.Color {
	ar, ag, ab, _ := a.RGBA()
	br, bg, bb, _ := b.RGBA()
	mix := func(x, y uint32) uint8 { return uint8((float64(x) + (float64(y)-float64(x))*t) / 257) }
	return color.RGBA{R: mix(ar, br), G: mix(ag, bg), B: mix(ab, bb), A: 255}
}
