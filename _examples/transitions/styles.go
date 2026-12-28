// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"bloomfx.dev/bloom/style"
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

	card    lipgloss.Style // the frame of a card
	name    lipgloss.Style // a card's name, and a dialog's title
	rowEven lipgloss.Style // the even rows of a list, from the first
	rowOdd  lipgloss.Style // the odd rows of a list
	panel   lipgloss.Style // the bordered panel a card transitions
	status  lipgloss.Style // quieter text, such as the status line
	dialog  lipgloss.Style // the frame of a dialog
}

// newStyles makes the example's styles from theme t. Every style asks the
// theme for a role, never a color, so the example reads well on any theme,
// dark or light, and at any color depth.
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
		dialog:  t.Frame(style.Primary, style.Idle).Border(lipgloss.DoubleBorder()).Padding(1, 3),
	}
}
