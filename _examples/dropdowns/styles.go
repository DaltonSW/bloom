// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"bloomfx.dev/bloom/fx"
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

	heading       lipgloss.Style
	text          lipgloss.Style
	label         lipgloss.Style
	panel         lipgloss.Style
	dialog        lipgloss.Style
	input         lipgloss.Style
	inputOn       lipgloss.Style
	button        lipgloss.Style
	buttonHover   lipgloss.Style
	buttonOn      lipgloss.Style
	buttonOnHover lipgloss.Style // the focused button, under the pointer
	status        lipgloss.Style
	backdrop      fx.Dim

	// A list's line joins its field's sides, and the edge facing the field
	// is left open: listBelow is a list that opens below its field, and
	// listAbove one that opens above it.
	listBelow    lipgloss.Style
	listAbove    lipgloss.Style
	option       lipgloss.Style
	optionPicked lipgloss.Style
	optionCursor lipgloss.Style
}

// newStyles makes the example's styles from theme t. Every style asks the
// theme for a role, never a color, so the example reads on any theme, dark
// or light, and at any color depth.
func newStyles(t *style.Theme) styles {
	overlay := t.On(style.Overlay) // for drawing on a list

	// The list's line always shows, in the primary tone, so it reads as
	// the field opened up.
	list := overlay.Frame(style.Primary, style.Idle).Border(lipgloss.NormalBorder())
	return styles{
		theme: t,

		heading:       t.ToneText(style.Primary).Bold(true),
		text:          t.Text(),
		label:         t.Muted(),
		panel:         t.Box(style.Idle).Padding(1, 2),
		dialog:        t.Box(style.Focus).Padding(1, 2),
		input:         t.Field(style.Idle).Padding(0, 1),
		inputOn:       t.Field(style.Focus).Padding(0, 1),
		button:        t.Tone(style.Neutral, style.Solid, style.Idle).Padding(0, 2),
		buttonHover:   t.Tone(style.Neutral, style.Solid, style.Hover).Padding(0, 2),
		buttonOn:      t.Tone(style.Primary, style.Solid, style.Idle).Padding(0, 2),
		buttonOnHover: t.Tone(style.Primary, style.Solid, style.Hover).Padding(0, 2),
		status:        t.Muted(),
		backdrop:      fx.Dim{Amount: 0.5},

		listBelow:    list.BorderTop(false),
		listAbove:    list.BorderBottom(false),
		option:       overlay.Text().Padding(0, 1),
		optionPicked: overlay.ToneText(style.Primary).Bold(true).Padding(0, 1),
		optionCursor: overlay.Tone(style.Primary, style.Solid, style.Idle).Padding(0, 1),
	}
}
