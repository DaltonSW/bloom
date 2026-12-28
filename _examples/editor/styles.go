// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/style"
	"charm.land/lipgloss/v2"
)

// styles holds the example's styles. newStyles makes them all from one
// bloom/style theme, so none of them is a package global.
//
// The model keeps the styles, and gives a copy to each component it keeps. A
// component that is built again for each frame takes a pointer to its
// builder's styles, which avoids copying them every frame.
type styles struct {
	theme *style.Theme

	panel   lipgloss.Style // the text's frame
	title   lipgloss.Style // the text's name, on the frame
	counter lipgloss.Style // how many lines the text has, on the frame
	status  lipgloss.Style // the status line
	hint    lipgloss.Style // the caret's position and the state beside it
	numbers lipgloss.Style // the line numbers
	current lipgloss.Style // the line the caret is on

	// The scrollbars on the text's frame. barHover is for while the pointer
	// is over one.
	bar      bloom.ScrollbarStyle
	barHover bloom.ScrollbarStyle
}

// newStyles makes the example's styles from theme t. Every style asks the
// theme for a role, and never for a color, so the example reads well on any
// theme, dark or light. The caret's line has the fill of the surface layer.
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
