// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"image/color"

	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/help"
	"charm.land/lipgloss/v2"
)

// styles are the example's styles, all made from one bloom/style theme by
// newStyles, so that nothing is a package global. The model keeps them, and
// gives a copy to each component it keeps. A component built afresh each
// frame borrows the styles of whatever builds it, by pointer, rather than
// copying them into every frame.
type styles struct {
	theme *style.Theme

	// The live indicator pulses from dim to lit: from close to the title
	// bar's own fill to its text, so it fades in and out of the bar. A
	// blend takes colors, so these are the palette's.
	dim, lit color.Color

	header lipgloss.Style // the title bar
	pulse  lipgloss.Style // the live indicator, in the title bar
	live   lipgloss.Style // the word after the live indicator
	bar    lipgloss.Style // the headline bar
	badge  lipgloss.Style // the label before the headlines
	panel  lipgloss.Style // the frame of the watchlist
	keys   help.BarStyles // the line of keys at the bottom
	banner lipgloss.Style // the frame of the banner, in a warning line
	alert  lipgloss.Style // the banner's text

	// item and selected are a row of the watchlist, and the selected one;
	// itemRight and selectedRight are those aligned to the right, for the
	// numbers; and up, down, upOn and downOn are a stock's change, on a row
	// and on the selected row.
	item          lipgloss.Style
	selected      lipgloss.Style
	itemRight     lipgloss.Style
	selectedRight lipgloss.Style
	up, down      lipgloss.Style
	upOn, downOn  lipgloss.Style
}

// newStyles makes the example's styles from theme t. Every style asks the
// theme for a role, never a color, so the example reads on any theme, dark
// or light.
func newStyles(t *style.Theme) styles {
	panel := t.On(style.Surface)   // for drawing on the headline bar
	toast := t.On(style.Raised)    // for drawing on the banner
	row := t.On(style.SelectedRow) // for drawing on the selected row

	header := t.Tone(style.Primary, style.Solid, style.Idle).Padding(0, 1)
	onPanel := panel.Fill()
	item := t.Text().Padding(0, 1)
	// The watchlist is the only list, and its keys always reach it, so its
	// selection shows in full, as a focused list's does.
	selRow := t.Row(style.Selected | style.Focus)
	selected := style.Onto(row.Text(), selRow).Padding(0, 1)
	right := func(s lipgloss.Style) lipgloss.Style { return s.Padding(0, 1).Align(lipgloss.Right) }
	onRow := func(s lipgloss.Style) lipgloss.Style { return right(style.Onto(s, selRow)) }

	keys := help.DefaultBarStyles(t.Scope)
	keys.Bar = keys.Bar.Padding(0, 1)

	bar := t.Palette().Background.Primary
	return styles{
		theme: t,
		dim:   blend(bar.Fill.Color, bar.OnFill.Color, 0.4),
		lit:   bar.OnFill.Color,

		header: header,
		pulse:  header.Padding(0),
		live:   header.PaddingLeft(0),
		bar:    onPanel.Padding(0, 1),
		badge:  t.Tone(style.Warning, style.Solid, style.Idle).Padding(0, 1),
		panel:  t.Box(style.Idle),
		keys:   keys,
		banner: toast.Frame(style.Warning, style.Idle).Padding(0, 1),
		alert:  toast.ToneText(style.Warning),

		item:          item,
		selected:      selected,
		itemRight:     right(t.Text()),
		selectedRight: right(selected),
		up:            right(t.ToneText(style.Success)),
		down:          right(t.ToneText(style.Danger)),
		upOn:          onRow(row.ToneText(style.Success)),
		downOn:        onRow(row.ToneText(style.Danger)),
	}
}

// blend returns the color t of the way from a to b.
func blend(a, b color.Color, t float64) color.Color {
	ar, ag, ab, _ := a.RGBA()
	br, bg, bb, _ := b.RGBA()
	mix := func(x, y uint32) uint8 { return uint8((float64(x) + (float64(y)-float64(x))*t) / 257) }
	return color.RGBA{R: mix(ar, br), G: mix(ag, bg), B: mix(ab, bb), A: 255}
}
