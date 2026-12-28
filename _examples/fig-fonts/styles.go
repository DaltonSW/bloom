// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"image/color"

	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/media/fig"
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

	panel      lipgloss.Style // the frame of the font list
	stage      lipgloss.Style // the frame of the font shown
	title      lipgloss.Style // a title on a frame's border
	dim        lipgloss.Style // notes, and the keys' descriptions
	item       lipgloss.Style // a font in the list
	selected   lipgloss.Style // the font shown, in the list
	paintLabel lipgloss.Style // the label before the paints
	chip       lipgloss.Style // a paint
	chipOn     lipgloss.Style // the paint in use

	// paints are the paints to choose from, in order.
	paints []paint
}

// paint is one of fig's paints, with its name.
type paint struct {
	name  string
	paint fig.Paint
}

// newStyles makes the example's styles from theme t. Every style asks the
// theme for a role, never a color, so the example reads well on any theme,
// dark or light, and at any color depth.
func newStyles(t *style.Theme) styles {
	// Text styles set no background. These two are also drawn on a frame's
	// border, so they fill in the page's background themselves.
	title := t.Filled(t.ToneText(style.Primary).Bold(true))
	muted := t.Filled(t.Muted())

	// The figures are painted in the tones' text colors. fig blends colors
	// rather than styles, so take them from the palette.
	g := t.Palette().Background
	c := func(tn style.Tone) color.Color { return g.Tone(tn).Text.Color }
	pink, peach := c(style.Danger), c(style.Warning)
	sky, violet := c(style.Info), c(style.Primary)

	return styles{
		theme:      t,
		panel:      t.Box(style.Idle),
		stage:      t.Box(style.Focus).Padding(0, 2),
		title:      title,
		dim:        muted,
		item:       t.Fill().Padding(0, 1),
		selected:   t.Tone(style.Primary, style.Solid, style.Idle).Padding(0, 1),
		paintLabel: title.PaddingRight(1),
		chip:       muted.Padding(0, 1),
		chipOn:     t.Tone(style.Secondary, style.Solid, style.Idle).Padding(0, 1),
		paints: []paint{
			{"column", fig.Gradient(pink, peach)},
			{"diagonal", fig.Gradient(sky, violet, pink).By(fig.ByDiagonal)},
			{"row", fig.Gradient(peach, pink, violet).By(fig.ByRow)},
			{"glyph", fig.Gradient(sky, pink).By(fig.ByGlyph)},
			{"palette", fig.Palette(pink, peach, c(style.Success), sky, violet)},
			{"rainbow", fig.Rainbow()},
			{"metal", fig.Metal()},
			{"filled", fig.Fill(g.Primary.Soft.Color, fig.Solid(peach))},
		},
	}
}
