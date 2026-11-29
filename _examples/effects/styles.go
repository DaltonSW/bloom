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
// newStyles. The model keeps them, so that nothing is a package global.
type styles struct {
	theme *style.Theme

	frame  lipgloss.Style // the frame of a card
	name   lipgloss.Style // the name of a card's effect
	sample lipgloss.Style // the text the effects run on
	status lipgloss.Style // the status line
}

// newStyles makes the example's styles from theme t. Every style asks the
// theme for a role, never a color, so the example reads on any theme, dark
// or light. The text the effects run on is on a raised panel, so the effects
// that blend toward the background show it.
func newStyles(t *style.Theme) styles {
	return styles{
		theme:  t,
		frame:  t.Box(style.Idle),
		name:   t.ToneText(style.Secondary).Bold(true),
		sample: t.On(style.Raised).Fill().Padding(0, 1),
		status: t.Muted(),
	}
}

// card is a frame with the name of its effect, around body.
func (st *styles) card(title string, body bloom.Child) bloom.Child {
	return bloom.Box(st.frame, bloom.Column(
		bloom.Text(title).Style(st.name),
		bloom.Fill(body),
	))
}
