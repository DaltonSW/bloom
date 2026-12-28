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

	panel    lipgloss.Style // a frame
	page     lipgloss.Style // the frame of the reader, padded
	item     lipgloss.Style // a sidebar item
	selected lipgloss.Style // the sidebar item of the open page
	status   lipgloss.Style // the status bar
}

// newStyles makes the example's styles from theme t. Every style asks the
// theme for a role, never a color, so the example reads well on any theme,
// dark or light, and at any color depth.
func newStyles(t *style.Theme) styles {
	panel := t.Box(style.Idle)
	return styles{
		theme:    t,
		panel:    panel,
		page:     panel.Padding(0, 1),
		item:     t.Text().Padding(0, 1),
		selected: t.Tone(style.Primary, style.Solid, style.Idle).Padding(0, 1),
		status:   t.Muted(),
	}
}
