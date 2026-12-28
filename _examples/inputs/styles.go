// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"bloomfx.dev/bloom/style"
	"charm.land/bubbles/v2/textinput"
	"charm.land/lipgloss/v2"
)

// styles holds the styles the example draws with. newStyles makes them all
// from one bloom/style theme, and the model keeps them, so that no style is
// a package global.
type styles struct {
	theme *style.Theme

	panel   lipgloss.Style   // the frame of a box, padded
	focused lipgloss.Style   // the frame of the box with focus
	hint    lipgloss.Style   // the line of help under the boxes
	input   textinput.Styles // the inputs' own styles
}

// newStyles makes the example's styles from theme t. Every style asks the
// theme for a role, never a color, so the example reads well on any theme,
// dark or light, and at any color depth.
func newStyles(t *style.Theme) styles {
	// The inputs' text, prompt, and placeholder also take their styles from
	// the theme, instead of the fixed colors Bubbles uses.
	text := textinput.StyleState{
		Text:        t.Text(),
		Prompt:      t.Text(),
		Placeholder: t.Subtle(),
		Suggestion:  t.Subtle(),
	}
	input := textinput.DefaultDarkStyles()
	input.Focused, input.Blurred = text, text
	input.Cursor.Color = t.Palette().Background.Text.Color
	return styles{
		theme:   t,
		panel:   t.Frame(style.Neutral, style.Idle).Padding(0, 1),
		focused: t.Frame(style.Neutral, style.Focus).Padding(0, 1),
		hint:    t.Subtle().PaddingLeft(1),
		input:   input,
	}
}
