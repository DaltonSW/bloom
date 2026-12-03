// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"bloomfx.dev/bloom/fx"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/control"
	"bloomfx.dev/petals/control/dropdown"
	"charm.land/lipgloss/v2"
)

// styles are the example's styles, all made from one bloom/style theme by
// newStyles, so that nothing is a package global. The model keeps them, and
// makes them again when the theme changes; the petals take them from the
// model each time they're drawn, so they follow.
type styles struct {
	theme *style.Theme

	heading    lipgloss.Style
	text       lipgloss.Style
	label      lipgloss.Style
	panel      lipgloss.Style
	dialog     lipgloss.Style
	status     lipgloss.Style
	backdrop   fx.Dim
	button     control.ButtonStyles
	buttonMain control.ButtonStyles // the save button
	dropdown   dropdown.SelectStyles
}

// newStyles makes the example's styles from theme t. Every style asks the
// theme for a role, never a color, so the example reads on any theme, dark
// or light, and at any color depth.
func newStyles(t *style.Theme) styles {
	return styles{
		theme: t,

		heading:    t.ToneText(style.Primary).Bold(true),
		text:       t.Text(),
		label:      t.Muted(),
		panel:      t.Box(style.Idle).Padding(1, 2),
		dialog:     t.Box(style.Focus).Padding(1, 2),
		status:     t.Muted(),
		backdrop:   fx.Dim{Amount: 0.5},
		button:     control.DefaultButtonStyles(t.Scope),
		buttonMain: control.ButtonStylesFor(t.Scope, style.Primary, style.Solid),
		dropdown:   dropdown.DefaultSelectStyles(t.Scope),
	}
}
