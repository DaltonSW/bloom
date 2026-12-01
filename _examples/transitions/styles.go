// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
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

	card    lipgloss.Style       // the frame of a card
	name    lipgloss.Style       // a card's name, and a dialog's title
	rowEven lipgloss.Style       // the even rows of a list, from the first
	rowOdd  lipgloss.Style       // the odd rows of a list
	panel   lipgloss.Style       // the bordered panel a card transitions
	status  lipgloss.Style       // quieter text, such as the status line
	button  control.ButtonStyles // a button that opens a dialog
	dialog  lipgloss.Style       // the frame of a dialog
}

// newStyles makes the example's styles from theme t. Every style asks the
// theme for a role, never a color, so the example reads on any theme, dark
// or light, and at any color depth.
func newStyles(t *style.Theme) styles {
	surface := t.On(style.Surface)
	return styles{
		theme:   t,
		card:    t.Box(style.Idle),
		name:    t.ToneText(style.Primary).Bold(true),
		rowEven: surface.Fill(),
		rowOdd:  t.On(style.Raised).Fill(),
		panel:   surface.Frame(style.Secondary, style.Idle).Border(lipgloss.NormalBorder()).Padding(0, 1),
		status:  t.Muted(),
		button:  control.ButtonStylesFor(t.Scope, style.Primary, style.Solid),
		dialog:  t.Frame(style.Primary, style.Idle).Border(lipgloss.DoubleBorder()).Padding(1, 3),
	}
}
