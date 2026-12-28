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

// styles holds the colors and styles the example draws with. newStyles
// makes them all from one bloom/style theme, so that none of them is a
// package global.
//
// The model keeps a styles value, and gives a copy to each component it
// keeps. A component built anew each frame instead takes a pointer to the
// styles of whatever builds it, which avoids copying them every frame.
type styles struct {
	theme *style.Theme

	// The colors the border effects are drawn in, from the theme's tones.
	// Effects blend colors rather than draw with styles.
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
	icon  lipgloss.Style // an icon down the list's side
	onTip lipgloss.Style // an icon under the pointer
	side  lipgloss.Style // the log's name down its side

	scrollbar bloom.ScrollbarStyle // a scrollbar's thumb
	onBar     bloom.ScrollbarStyle // a scrollbar's thumb under the pointer
}

// newStyles makes the example's styles from theme t. Every style asks the
// theme for a role, never a color, so the example reads well on any theme,
// dark or light.
//
// pink is the theme's secondary tone, which the example uses only
// for decoration.
func newStyles(t *style.Theme) styles {
	g := t.Palette().Background
	panel := t.Box(style.Idle)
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
		icon:  t.Text(),
		onTip: on,
		side:  t.ToneText(style.Secondary).Bold(true),

		scrollbar: bloom.ScrollbarStyle{ThumbStyle: t.ToneText(style.Primary)},
		onBar:     bloom.ScrollbarStyle{ThumbStyle: t.ToneText(style.Secondary)},
	}
}
