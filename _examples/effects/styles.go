// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/style"
	"charm.land/lipgloss/v2"
)

// styles holds the styles the example draws with. newStyles makes them all
// from one bloom/style theme, and the model keeps them, so that no style is
// a package global.
type styles struct {
	theme *style.Theme

	frame  lipgloss.Style // the frame of a card
	name   lipgloss.Style // the name of a card's effect
	sample lipgloss.Style // the text the effects run on
	status lipgloss.Style // the status line
}

// newStyles makes the example's styles from theme t. Every style asks the
// theme for a role, never a color, so the example reads well on any theme,
// dark or light.
//
// The text the effects run on is on a raised panel. Effects that blend
// toward the background are visible against it.
func newStyles(t *style.Theme) styles {
	return styles{
		theme:  t,
		frame:  t.Box(style.Idle),
		name:   t.ToneText(style.Secondary).Bold(true),
		sample: t.On(style.Raised).Fill().Padding(0, 1),
		status: t.Muted(),
	}
}

// card returns a frame around body, with title, the name of its effect, at
// the top.
func (st *styles) card(title string, body bloom.Child) bloom.Child {
	return bloom.Box(st.frame, bloom.Column(
		bloom.Text(title).Style(st.name),
		bloom.Fill(body),
	))
}
