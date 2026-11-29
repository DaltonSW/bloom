// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"bloomfx.dev/bloom"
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

	panel   lipgloss.Style // the text's frame
	title   lipgloss.Style // the text's name, on the frame
	counter lipgloss.Style // how many lines the text has, on the frame
	status  lipgloss.Style // the status line
	hint    lipgloss.Style // where the caret is, and the keys
	numbers lipgloss.Style // the line numbers
	current lipgloss.Style // the line the caret is on

	// The scrollbars on the text's frame, and while the pointer is over
	// them.
	bar      bloom.ScrollbarStyle
	barHover bloom.ScrollbarStyle
}

// newStyles makes the example's styles from theme t. Every style asks the
// theme for a role, never a color, so the example reads on any theme, dark
// or light. The line the caret is on is shaded as a surface is.
func newStyles(t *style.Theme) styles {
	return styles{
		theme:    t,
		panel:    t.Box(style.Idle),
		title:    t.ToneText(style.Primary).Bold(true).Padding(0, 1),
		counter:  t.Muted().Padding(0, 1),
		status:   t.Text(),
		hint:     t.Muted(),
		numbers:  t.Subtle(),
		current:  t.On(style.Surface).Fill(),
		bar:      bloom.ScrollbarStyle{ThumbStyle: t.LineStrong()},
		barHover: bloom.ScrollbarStyle{ThumbStyle: t.ToneText(style.Primary)},
	}
}
