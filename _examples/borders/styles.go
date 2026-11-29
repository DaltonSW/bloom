// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"image/color"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/style"
	"charm.land/lipgloss/v2"
)

// styles are the example's colors and styles, all made from one bloom/style
// theme by newStyles, so that nothing is a package global. The model keeps
// them, and gives a copy to each component it keeps. A component built
// afresh each frame borrows the styles of whatever builds it, by pointer,
// rather than copying them into every frame.
type styles struct {
	theme *style.Theme

	// The colors the border effects are drawn in, taken from the theme's
	// tones, as effects blend colors rather than draw styles.
	accent color.Color
	pink   color.Color
	warn   color.Color
	good   color.Color
	bad    color.Color

	panel lipgloss.Style // a frame
	pane  lipgloss.Style // the frame of the list and the log, padded
	item  lipgloss.Style // the text inside an effect's box
	text  lipgloss.Style // the lines of the list and the log
	title lipgloss.Style // a box's name, on its top edge
	label lipgloss.Style // quieter text, such as the status line
	tab   lipgloss.Style // a filter tab
	onTab lipgloss.Style // the filter tab chosen, or under the pointer
	icon  lipgloss.Style // an icon down the list's side
	onTip lipgloss.Style // an icon under the pointer
	side  lipgloss.Style // the log's name down its side

	scrollbar bloom.ScrollbarStyle // a scrollbar's thumb
	onBar     bloom.ScrollbarStyle // a scrollbar's thumb under the pointer
}

// newStyles makes the example's styles from theme t. Every style asks the
// theme for a role, never a color, so the example reads on any theme, dark
// or light. Pink is the theme's secondary tone, which the example uses for
// its own sake.
func newStyles(t *style.Theme) styles {
	g := t.Palette().Background
	panel := t.Box(style.Idle)
	tab := t.Muted()
	on := t.ToneText(style.Primary).Bold(true)
	return styles{
		theme:  t,
		accent: g.Primary.Text.Color,
		pink:   g.Secondary.Text.Color,
		warn:   g.Warning.Text.Color,
		good:   g.Success.Text.Color,
		bad:    g.Danger.Text.Color,

		panel: panel,
		pane:  panel.Padding(0, 1),
		item:  t.Text().Padding(0, 1),
		text:  t.Text(),
		title: t.Heading().Padding(0, 1),
		label: t.Muted().Padding(0, 1),
		tab:   tab,
		onTab: on,
		icon:  t.Text(),
		onTip: on,
		side:  t.ToneText(style.Secondary).Bold(true),

		scrollbar: bloom.ScrollbarStyle{ThumbStyle: t.ToneText(style.Primary)},
		onBar:     bloom.ScrollbarStyle{ThumbStyle: t.ToneText(style.Secondary)},
	}
}
