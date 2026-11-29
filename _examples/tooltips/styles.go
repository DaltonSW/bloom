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

	page        lipgloss.Style
	title       lipgloss.Style
	text        lipgloss.Style
	label       lipgloss.Style
	header      lipgloss.Style
	marker      lipgloss.Style
	tool        lipgloss.Style
	toolHover   lipgloss.Style
	toolOn      lipgloss.Style
	toolOnHover lipgloss.Style // the focused tool, under the pointer
	statusBar   lipgloss.Style
	statusMuted lipgloss.Style // the status line's hint, while tooltips float
	hint        lipgloss.Style

	healthy  lipgloss.Style
	degraded lipgloss.Style
	failed   lipgloss.Style
	rolling  lipgloss.Style

	// failedTip is the tooltip of a failed deploy, which stands out from
	// the others.
	failedTip lipgloss.Style
}

// newStyles makes the example's styles from theme t. Every style asks the
// theme for a role, never a color, so the example reads on any theme, dark
// or light, and at any color depth.
func newStyles(t *style.Theme) styles {
	bar := t.On(style.Surface) // for drawing on the status line

	statusBar := bar.Fill().Padding(0, 1)
	// The status line's muted text paints the bar's fill itself.
	statusMuted := bar.Filled(bar.Muted())
	return styles{
		theme: t,

		page:        lipgloss.NewStyle().Padding(1, 2, 0),
		title:       t.ToneText(style.Primary).Bold(true),
		text:        t.Text(),
		label:       t.Muted(),
		header:      t.Muted().Bold(true),
		marker:      t.ToneText(style.Primary).Bold(true),
		tool:        t.Tone(style.Neutral, style.Soft, style.Idle).Padding(0, 1),
		toolHover:   t.Tone(style.Neutral, style.Soft, style.Hover).Padding(0, 1),
		toolOn:      t.Tone(style.Primary, style.Solid, style.Idle).Padding(0, 1),
		toolOnHover: t.Tone(style.Primary, style.Solid, style.Hover).Padding(0, 1),
		statusBar:   statusBar,
		statusMuted: statusMuted.Padding(0, 1),
		hint:        statusMuted.Padding(0, 1, 0, 0),

		healthy:  t.ToneText(style.Success),
		degraded: t.ToneText(style.Warning),
		failed:   t.ToneText(style.Danger),
		rolling:  t.ToneText(style.Info),

		failedTip: t.Tone(style.Danger, style.Solid, style.Idle).Padding(0, 1),
	}
}
