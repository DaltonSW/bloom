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

	panel    lipgloss.Style // a frame
	item     lipgloss.Style // a file in the list
	hovered  lipgloss.Style // a file under the pointer
	selected lipgloss.Style // the selected file
	selHover lipgloss.Style // the selected file, under the pointer
	divider  lipgloss.Style // the line between the panes
	grabbed  lipgloss.Style // the line between the panes, under the pointer
	heading  lipgloss.Style // the name of the opened file, padded
	page     lipgloss.Style // the padding around the file's text
	code     lipgloss.Style // the file's text
	status   lipgloss.Style // the status line
}

// newStyles makes the example's styles from theme t. Every style asks the
// theme for a role, never a color, such as the selected file or the row
// under the pointer, so the example reads on any theme, dark or light, and
// at any color depth.
func newStyles(t *style.Theme) styles {
	// The list is the only thing that takes the mouse, so its selection is
	// always the focused one. Text on it is drawn from the selected row's
	// layer.
	sel, onSel := style.Selected|style.Focus, t.On(style.SelectedRow).Text()
	return styles{
		theme:    t,
		panel:    t.Frame(style.Neutral, style.Idle),
		item:     t.Text().Padding(0, 1),
		hovered:  style.Onto(t.Text(), t.Row(style.Hover)).Padding(0, 1),
		selected: style.Onto(onSel, t.Row(sel)).Bold(true).Padding(0, 1),
		selHover: style.Onto(onSel, t.Row(sel|style.Hover)).Bold(true).Padding(0, 1),
		divider:  t.Line(),
		grabbed:  t.ToneText(style.Primary),
		heading:  t.ToneText(style.Primary).Bold(true).Padding(0, 1),
		page:     lipgloss.NewStyle().Padding(0, 1),
		code:     t.Text(),
		status:   t.Muted(),
	}
}
