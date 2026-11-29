// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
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

	card          lipgloss.Style
	heading       lipgloss.Style
	label         lipgloss.Style
	big           lipgloss.Style
	input         lipgloss.Style
	inputOn       lipgloss.Style
	inputOnHint   lipgloss.Style // the focused input, while it shows its placeholder
	hint          lipgloss.Style
	button        lipgloss.Style // the deploy button while it isn't focused
	buttonHover   lipgloss.Style
	buttonOn      lipgloss.Style
	buttonOnHover lipgloss.Style // the focused deploy button, under the pointer
	staged        lipgloss.Style
	live          lipgloss.Style
	failure       lipgloss.Style
	success       lipgloss.Style
	tour          lipgloss.Style
	status        lipgloss.Style
}

// newStyles makes the example's styles from theme t. Every style asks the
// theme for a role, never a color, so the example reads on any theme, dark
// or light, and at any color depth.
func newStyles(t *style.Theme) styles {
	// Both inputs are inset into the background, and the focused one's well
	// takes the focus shade, so that it stands out. A placeholder is subtle
	// text on the field.
	subtle := t.On(style.Inset).Subtle()
	input, inputOn := t.Field(style.Idle), t.Field(style.Focus)
	return styles{
		theme: t,

		card:          t.Box(style.Idle).Padding(0, 2),
		heading:       t.ToneText(style.Primary).Bold(true),
		label:         t.Muted(),
		big:           t.Heading(),
		input:         input.Padding(0, 1),
		inputOn:       inputOn.Padding(0, 1),
		inputOnHint:   style.Onto(subtle, inputOn).Padding(0, 1),
		hint:          style.Onto(subtle, input).Padding(0, 1),
		button:        t.Tone(style.Neutral, style.Solid, style.Idle).Padding(0, 2),
		buttonHover:   t.Tone(style.Neutral, style.Solid, style.Hover).Padding(0, 2),
		buttonOn:      t.Tone(style.Primary, style.Solid, style.Focus).Padding(0, 2),
		buttonOnHover: t.Tone(style.Primary, style.Solid, style.Focus|style.Hover).Padding(0, 2),
		staged:        t.Muted().Padding(0, 1),
		live:          t.Tone(style.Success, style.Solid, style.Idle).Padding(0, 1),
		failure:       t.ToneText(style.Danger),
		success:       t.ToneText(style.Success),
		// The tour's note is a box in the primary tone, in a heavier line.
		tour:   t.Box(style.Focus).Border(lipgloss.ThickBorder()).Padding(0, 2),
		status: t.Muted(),
	}
}
