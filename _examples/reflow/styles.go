// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"bloomfx.dev/bloom/style"
	"charm.land/lipgloss/v2"
)

// styles holds the styles the example draws with. newStyles makes them all
// from one bloom/style theme, and the model keeps them, so that no style is
// a package global.
type styles struct {
	theme *style.Theme

	panel    lipgloss.Style // a frame
	heading  lipgloss.Style // the title at the top
	item     lipgloss.Style // an item of the list
	selected lipgloss.Style // the selected item
	marker   lipgloss.Style // the marker that follows the selected item
}

// newStyles makes the example's styles from theme t. Every style asks the
// theme for a role, never a color, so the example reads well on any theme,
// dark or light.
func newStyles(t *style.Theme) styles {
	return styles{
		theme:   t,
		panel:   t.Box(style.Idle),
		heading: t.ToneText(style.Primary).Bold(true),
		item:    t.Text().Padding(0, 1),
		// The selected item is drawn as a selected row of a focused list.
		// Its text comes from the theme's scope for a selected row.
		selected: style.Onto(t.On(style.SelectedRow).Text(), t.Row(style.Selected|style.Focus)).Padding(0, 1),
		marker:   t.ToneText(style.Secondary).Bold(true),
	}
}
