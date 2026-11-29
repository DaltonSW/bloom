// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"bloomfx.dev/bloom/style"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// styles are the example's styles, all made from one bloom/style theme by
// newStyles, so that nothing is a package global. The model keeps them, and
// gives a copy to each component it keeps. A component built afresh each
// frame borrows the styles of whatever builds it, by pointer, rather than
// copying them into every frame.
type styles struct {
	theme *style.Theme

	// On the screen's background.
	panel    lipgloss.Style
	focused  lipgloss.Style
	header   lipgloss.Style
	item     lipgloss.Style
	selected lipgloss.Style
	label    lipgloss.Style
	spark    lipgloss.Style
	logText  lipgloss.Style

	// On the raised layer of the status bar, dialog, and toast.
	status      lipgloss.Style
	dialog      lipgloss.Style
	dialogTitle lipgloss.Style
	dialogText  lipgloss.Style
	button      lipgloss.Style
	buttonHover lipgloss.Style
	active      lipgloss.Style
	activeHover lipgloss.Style
	toast       lipgloss.Style

	// The escape sequences that start the table's dim and green text. The
	// table colors its rows with these rather than with styles, as there are
	// many of them, redrawn every frame.
	tableDim  string
	tableGood string
}

// newStyles makes the example's styles from theme t. Every style asks the
// theme for a role, never a color, so the example reads on any theme, dark
// or light. The only raw colors, for the table's escape sequences, are the
// theme's own swatches.
func newStyles(t *style.Theme) styles {
	raised := t.On(style.Raised) // for drawing on the status bar, dialog, and toast
	pal := t.Palette()
	onRaised := raised.Fill()

	return styles{
		theme: t,

		panel:    t.Box(style.Idle),
		focused:  t.Box(style.Focus),
		header:   t.Tone(style.Primary, style.Solid, style.Idle).Padding(0, 1),
		item:     t.Fill().Padding(0, 1),
		selected: t.Tone(style.Primary, style.Solid, style.Idle).Padding(0, 1),
		label:    t.Muted(),
		spark:    t.ToneText(style.Success),
		logText:  t.Text().AlignVertical(lipgloss.Bottom),

		status:      onRaised.Padding(0, 1),
		dialog:      raised.Frame(style.Warning, style.Idle).Border(lipgloss.ThickBorder()).Padding(1, 2),
		dialogTitle: raised.Heading(),
		dialogText:  raised.Muted(),
		button:      raised.Tone(style.Neutral, style.Solid, style.Idle).Padding(0, 2),
		buttonHover: raised.Tone(style.Neutral, style.Solid, style.Hover).Padding(0, 2),
		active:      raised.Tone(style.Warning, style.Solid, style.Idle).Padding(0, 2),
		activeHover: raised.Tone(style.Warning, style.Solid, style.Hover).Padding(0, 2),
		toast:       raised.Frame(style.Success, style.Idle).Padding(0, 1),

		tableDim:  ansi.NewStyle().ForegroundColor(pal.Background.Muted.Color).String(),
		tableGood: ansi.NewStyle().ForegroundColor(pal.Background.Success.Text.Color).String(),
	}
}
