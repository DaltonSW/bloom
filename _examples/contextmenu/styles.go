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
type styles struct {
	theme *style.Theme

	panel    lipgloss.Style // a frame
	item     lipgloss.Style // a file
	hovered  lipgloss.Style // a file under the pointer
	selected lipgloss.Style // the selected file
	selHover lipgloss.Style // the selected file, under the pointer
	status   lipgloss.Style // the status line
}

// newStyles makes the example's styles from theme t. Every style asks the
// theme for a role, never a color, so the example reads well on any theme,
// dark or light, and at any color depth.
func newStyles(t *style.Theme) styles {
	// The list is the only thing that takes the selection, so its selected
	// row is always drawn as focused.
	sel := style.Selected | style.Focus
	selText := t.On(style.SelectedRow).Text().Bold(true)
	return styles{
		theme:    t,
		panel:    t.Box(style.Idle),
		item:     t.Text().Padding(0, 1),
		hovered:  style.Onto(t.Text(), t.Row(style.Hover)).Padding(0, 1),
		selected: style.Onto(selText, t.Row(sel)).Padding(0, 1),
		selHover: style.Onto(selText, t.Row(sel|style.Hover)).Padding(0, 1),
		status:   t.Muted(),
	}
}
