// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"strings"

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

	panel   lipgloss.Style // the log's rounded frame
	title   lipgloss.Style // the log's name, on the frame
	counter lipgloss.Style // how many lines the log has, on the frame
	status  lipgloss.Style // the status line
	hint    lipgloss.Style // the scroll position and the state beside it
	numbers lipgloss.Style // the line numbers

	// The scrollbars on the log's frame. barHover is for while the pointer is
	// over one.
	bar      bloom.ScrollbarStyle
	barHover bloom.ScrollbarStyle

	match   lipgloss.Style // a match of the search
	current lipgloss.Style // the match found last
	focused lipgloss.Style // the line of the match found last

	// The styles of a log line, as the escape sequences that start them. They
	// are made once, which saves rendering a style for each line.
	stamp  string
	levels map[string]string
}

// newStyles makes the example's styles from theme t. Every style asks the
// theme for a role, and never for a color, so the example reads well on any
// theme, dark or light, and at any color depth.
func newStyles(t *style.Theme) styles {
	muted := t.Muted()
	return styles{
		theme:    t,
		panel:    t.Box(style.Idle),
		title:    t.ToneText(style.Primary).Bold(true).Padding(0, 1),
		counter:  muted.Padding(0, 1),
		status:   t.Text(),
		hint:     muted,
		numbers:  muted,
		bar:      bloom.ScrollbarStyle{ThumbStyle: t.LineStrong()},
		barHover: bloom.ScrollbarStyle{ThumbStyle: t.ToneText(style.Primary)},
		match:    t.Tone(style.Warning, style.Soft, style.Idle),
		current:  t.Tone(style.Primary, style.Solid, style.Idle),
		focused:  t.Row(style.Selected | style.Focus),
		stamp:    sgr(muted),
		levels: map[string]string{
			info:  sgr(t.ToneText(style.Info)),
			warn:  sgr(t.ToneText(style.Warning)),
			fail:  sgr(t.ToneText(style.Danger).Bold(true)),
			debug: sgr(muted),
		},
	}
}

// sgr returns the escape sequence that starts st.
func sgr(st lipgloss.Style) string {
	s, _, _ := strings.Cut(st.Render("x"), "x")
	return s
}
