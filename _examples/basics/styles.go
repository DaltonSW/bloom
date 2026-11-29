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
// newStyles. render makes them, and passes them to the examples, so that
// nothing is a package global.
type styles struct {
	border    lipgloss.Style // a rounded frame
	padded    lipgloss.Style // the rounded frame, padded, around the paragraph
	chip      lipgloss.Style // text on a colored background
	stretched lipgloss.Style // a chip, centered in the space it is stretched to
	heading   lipgloss.Style // the title of each example
	prose     lipgloss.Style // the paragraph's text
}

// newStyles makes the example's styles from theme t. Every style asks the
// theme for a role, never a color, so the example reads on any theme, dark
// or light. The frames are in the primary tone and the chips in the
// secondary, and the headings are plain bold text, apart from both.
func newStyles(t *style.Theme) styles {
	border := t.Frame(style.Primary, style.Idle)
	chip := t.Tone(style.Secondary, style.Solid, style.Idle).Padding(0, 1)
	return styles{
		border:    border,
		padded:    border.Padding(1, 2),
		chip:      chip,
		stretched: chip.Align(lipgloss.Center, lipgloss.Center),
		heading:   t.Heading(),
		prose:     t.Text(),
	}
}

// card is text in a rounded frame.
func (st *styles) card(s string) bloom.Child { return bloom.Box(st.border, bloom.Text(s)) }

// tag is text on a colored background.
func (st *styles) tag(s string) bloom.Child { return bloom.Text(s).Style(st.chip) }
