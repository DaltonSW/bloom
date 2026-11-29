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

	panel    lipgloss.Style // a rounded frame
	pane     lipgloss.Style // the frame of the reader and the details, padded
	bar      lipgloss.Style // the toolbar and the status bar
	title    lipgloss.Style // the toolbar's title
	action   lipgloss.Style // an action on the toolbar
	item     lipgloss.Style // an article in the list
	selected lipgloss.Style // the article open
	prose    lipgloss.Style // the reader's text
	chip     lipgloss.Style // a tag
	bold     lipgloss.Style // the article's title, in the details
	note     lipgloss.Style // quieter text, in the details
}

// newStyles makes the example's styles from theme t. Every style asks the
// theme for a role, never a color, so the example reads on any theme, dark
// or light, and at any color depth.
func newStyles(t *style.Theme) styles {
	onBar := t.On(style.Surface) // for drawing on the toolbar and the status bar

	panel := t.Box(style.Idle)
	bar := onBar.Fill()
	return styles{
		theme:    t,
		panel:    panel,
		pane:     panel.Padding(0, 1),
		bar:      bar,
		title:    onBar.ToneText(style.Primary).Bold(true).Padding(0, 1),
		action:   bar.Padding(0, 1),
		item:     t.Text().Padding(0, 1),
		selected: t.Tone(style.Primary, style.Solid, style.Idle).Padding(0, 1),
		prose:    t.Text(),
		chip:     t.Tone(style.Secondary, style.Soft, style.Idle).Padding(0, 1),
		bold:     t.Heading(),
		note:     t.Muted(),
	}
}
