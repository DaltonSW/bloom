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

	panel         lipgloss.Style
	heading       lipgloss.Style
	headingWarn   lipgloss.Style // the heading of the overwrite dialog
	label         lipgloss.Style
	input         lipgloss.Style
	inputOn       lipgloss.Style
	inputOnHint   lipgloss.Style // the focused input, while it shows its placeholder
	hint          lipgloss.Style
	button        lipgloss.Style
	buttonHover   lipgloss.Style
	buttonOn      lipgloss.Style
	buttonOnHover lipgloss.Style // the focused button, under the pointer
	dropdown      lipgloss.Style
	option        lipgloss.Style
	dialog        lipgloss.Style
	danger        lipgloss.Style
	toastBox      lipgloss.Style
	statusBar     lipgloss.Style
	backdrop      fx.Recolor
}

// newStyles makes the example's styles from theme t. Every style asks the
// theme for a role, never a color, so the example reads on any theme, dark
// or light, and at any color depth.
func newStyles(t *style.Theme) styles {
	overlay := t.On(style.Overlay) // for drawing on the dropdown

	// An input is inset into the page, and the focused one's well takes the
	// focus shade, so the one being typed in stands out.
	input, inputOn := t.Field(style.Idle), t.Field(style.Focus)
	placeholder := t.On(style.Inset).Subtle()

	// The dialogs are framed in a heavy line, which always shows: the
	// primary tone's, or, for the dialog that warns, the danger tone's.
	thick := lipgloss.ThickBorder()
	p := t.Palette().Background // the backdrop recolors what's under it, so it takes colors
	return styles{
		theme: t,

		panel:         t.Box(style.Idle).Padding(1, 2),
		heading:       t.ToneText(style.Primary).Bold(true),
		headingWarn:   t.ToneText(style.Danger).Bold(true),
		label:         t.Muted(),
		input:         input.Padding(0, 1),
		inputOn:       inputOn.Padding(0, 1),
		inputOnHint:   style.Onto(placeholder, inputOn).Padding(0, 1),
		hint:          style.Onto(placeholder, input).Padding(0, 1),
		button:        t.Tone(style.Neutral, style.Solid, style.Idle).Padding(0, 2),
		buttonHover:   t.Tone(style.Neutral, style.Solid, style.Hover).Padding(0, 2),
		buttonOn:      t.Tone(style.Primary, style.Solid, style.Idle).Padding(0, 2),
		buttonOnHover: t.Tone(style.Primary, style.Solid, style.Hover).Padding(0, 2),
		dropdown:      overlay.Frame(style.Primary, style.Idle).Border(lipgloss.NormalBorder()),
		option:        overlay.Text().Padding(0, 1),
		dialog:        t.Frame(style.Primary, style.Idle).Border(thick).Padding(1, 3),
		danger:        t.Frame(style.Danger, style.Idle).Border(thick).Padding(1, 3),
		toastBox:      t.Frame(style.Success, style.Idle).Padding(0, 1),
		statusBar:     t.Muted(),
		backdrop:      fx.Recolor{Fg: p.Line.Color, Bg: p.Inset.Color},
	}
}
