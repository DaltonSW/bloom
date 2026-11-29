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

// styles are the example's styles, all made from one bloom/style theme by
// newStyles, so that nothing is a package global. The model keeps them, and
// gives a copy to each component it keeps. A component built afresh each
// frame borrows the styles of whatever builds it, by pointer, rather than
// copying them into every frame.
type styles struct {
	theme *style.Theme

	panel   lipgloss.Style // the log's rounded frame
	title   lipgloss.Style // the log's name, on the frame
	counter lipgloss.Style // how many lines the log has, on the frame
	status  lipgloss.Style // the status line
	hint    lipgloss.Style // where the log is, and the keys
	numbers lipgloss.Style // the line numbers

	// The scrollbars on the log's frame, and while the pointer is over
	// them.
	bar      bloom.ScrollbarStyle
	barHover bloom.ScrollbarStyle

	match   lipgloss.Style // a match of the search
	current lipgloss.Style // the match found
	focused lipgloss.Style // the line of the match found

	// The styles of a log line, as the escape sequences that start them, made
	// once rather than rendered for each line.
	stamp  string
	levels map[string]string
}

// newStyles makes the example's styles from theme t. Every style asks the
// theme for a role, never a color, so the example reads on any theme, dark
// or light, and at any color depth.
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
