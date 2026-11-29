// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"bloomfx.dev/bloom/style"
	"charm.land/lipgloss/v2"
)

// styles are the example's styles, all made from one bloom/style theme by
// newStyles. The model keeps them, so that nothing is a package global.
type styles struct {
	theme *style.Theme

	panel    lipgloss.Style // a frame
	heading  lipgloss.Style // the title at the top
	item     lipgloss.Style // an item of the list
	selected lipgloss.Style // the selected item
	marker   lipgloss.Style // the marker that follows the selected item
}

// newStyles makes the example's styles from theme t. Every style asks the
// theme for a role, never a color, so the example reads on any theme, dark
// or light.
func newStyles(t *style.Theme) styles {
	return styles{
		theme:   t,
		panel:   t.Box(style.Idle),
		heading: t.ToneText(style.Primary).Bold(true),
		item:    t.Text().Padding(0, 1),
		// The selection is a row of a list with focus, its text drawn on the
		// selected row.
		selected: style.Onto(t.On(style.SelectedRow).Text(), t.Row(style.Selected|style.Focus)).Padding(0, 1),
		marker:   t.ToneText(style.Secondary).Bold(true),
	}
}
