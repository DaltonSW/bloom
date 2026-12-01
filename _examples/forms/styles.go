// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"bloomfx.dev/bloom/fx"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/control"
	"charm.land/lipgloss/v2"
)

// styles are the example's styles, all made from one bloom/style theme by
// newStyles, so that nothing is a package global. The model keeps them, and
// gives a copy to each component it keeps. A component built afresh each
// frame borrows the styles of whatever builds it, by pointer, rather than
// copying them into every frame.
type styles struct {
	theme *style.Theme

	panel       lipgloss.Style
	heading     lipgloss.Style
	headingWarn lipgloss.Style // the heading of the overwrite dialog
	label       lipgloss.Style
	dropdown    lipgloss.Style
	option      lipgloss.Style
	dialog      lipgloss.Style
	danger      lipgloss.Style
	toastBox    lipgloss.Style
	statusBar   lipgloss.Style
	backdrop    fx.Recolor

	// button is a plain button, such as cancel, buttonMain the one that does
	// what the form or dialog is for, and buttonDanger the one that
	// overwrites.
	button, buttonMain, buttonDanger control.ButtonStyles
}

// newStyles makes the example's styles from theme t. Every style asks the
// theme for a role, never a color, so the example reads on any theme, dark
// or light, and at any color depth.
func newStyles(t *style.Theme) styles {
	overlay := t.On(style.Overlay) // for drawing on the dropdown

	// The dialogs are framed in a heavy line, which always shows: the
	// primary tone's, or, for the dialog that warns, the danger tone's.
	thick := lipgloss.ThickBorder()
	p := t.Palette().Background // the backdrop recolors what's under it, so it takes colors
	return styles{
		theme: t,

		panel:       t.Box(style.Idle).Padding(1, 2),
		heading:     t.ToneText(style.Primary).Bold(true),
		headingWarn: t.ToneText(style.Danger).Bold(true),
		label:       t.Muted(),
		dropdown:    overlay.Frame(style.Primary, style.Idle).Border(lipgloss.NormalBorder()),
		option:      overlay.Text().Padding(0, 1),
		dialog:      t.Frame(style.Primary, style.Idle).Border(thick).Padding(1, 3),
		danger:      t.Frame(style.Danger, style.Idle).Border(thick).Padding(1, 3),
		toastBox:    t.Frame(style.Success, style.Idle).Padding(0, 1),
		statusBar:   t.Muted(),
		backdrop:    fx.Recolor{Fg: p.Line.Color, Bg: p.Inset.Color},

		button:       control.DefaultButtonStyles(t.Scope),
		buttonMain:   control.ButtonStylesFor(t.Scope, style.Primary, style.Solid),
		buttonDanger: control.ButtonStylesFor(t.Scope, style.Danger, style.Solid),
	}
}
