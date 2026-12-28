// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/help"
	"charm.land/lipgloss/v2"
)

// styles holds the styles the example draws with. newStyles makes them all
// from one bloom/style theme, so that no style is a package global.
//
// The model keeps a styles value, and gives a copy to each component it
// keeps. A component built anew each frame instead takes a pointer to the
// styles of whatever builds it, which avoids copying them every frame.
type styles struct {
	theme *style.Theme

	page        lipgloss.Style
	title       lipgloss.Style
	text        lipgloss.Style
	label       lipgloss.Style
	header      lipgloss.Style
	marker      lipgloss.Style
	statusBar   lipgloss.Style
	statusMuted lipgloss.Style // the status line's hint, while tooltips float
	keys        help.BarStyles // the status line's keys

	healthy  lipgloss.Style
	degraded lipgloss.Style
	failed   lipgloss.Style
	rolling  lipgloss.Style

	// failedTip is the tooltip of a failed deploy, drawn to stand out from
	// the other tooltips.
	failedTip lipgloss.Style
}

// newStyles makes the example's styles from theme t. Every style asks the
// theme for a role, never a color, so the example reads well on any theme,
// dark or light, and at any color depth.
func newStyles(t *style.Theme) styles {
	bar := t.On(style.Surface) // for drawing on the status line

	statusBar := bar.Fill().Padding(0, 1)
	// The status line's muted text fills in the bar's background itself.
	statusMuted := bar.Filled(bar.Muted())
	keys := help.DefaultBarStyles(bar)
	keys.Bar = bar.Fill().Padding(0, 1, 0, 0)
	return styles{
		theme: t,

		page:        lipgloss.NewStyle().Padding(1, 2, 0),
		title:       t.ToneText(style.Primary).Bold(true),
		text:        t.Text(),
		label:       t.Muted(),
		header:      t.Muted().Bold(true),
		marker:      t.ToneText(style.Primary).Bold(true),
		statusBar:   statusBar,
		statusMuted: statusMuted.Padding(0, 1),
		keys:        keys,

		healthy:  t.ToneText(style.Success),
		degraded: t.ToneText(style.Warning),
		failed:   t.ToneText(style.Danger),
		rolling:  t.ToneText(style.Info),

		failedTip: t.Tone(style.Danger, style.Solid, style.Idle).Padding(0, 1),
	}
}
