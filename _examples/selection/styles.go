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
// newStyles, so that nothing is a package global. The model keeps them, and
// gives a copy to each component it keeps. A component built afresh each
// frame borrows the styles of whatever builds it, by pointer, rather than
// copying them into every frame.
type styles struct {
	theme *style.Theme

	panel     lipgloss.Style // a pane's frame, padded
	title     lipgloss.Style // a pane's title, on its frame
	label     lipgloss.Style // a field's name, a timestamp, and the gutter
	value     lipgloss.Style // a field's value, and the text of the log
	caret     lipgloss.Style // the character under the note's caret
	status    lipgloss.Style // the keys, under the panes
	message   lipgloss.Style // the status line, above the keys
	selection lipgloss.Style // what is selected, wherever it is

	dialog      lipgloss.Style // the dialog's frame
	dialogTitle lipgloss.Style // the dialog's title, inside it
	dialogText  lipgloss.Style // the dialog's note, inside it
	token       lipgloss.Style // the token in the dialog

	levels map[string]lipgloss.Style // the levels of the log, by name
}

// newStyles makes the example's styles from theme t. Every style asks the
// theme for a role, never a color, so the example reads on any theme, dark
// or light, and at any color depth.
func newStyles(t *style.Theme) styles {
	raised := t.On(style.Raised) // the styles for drawing on the dialog

	value := t.Text()
	return styles{
		theme:   t,
		panel:   t.Box(style.Idle).Padding(0, 1),
		title:   t.ToneText(style.Primary).Bold(true).Padding(0, 1),
		label:   t.Muted(),
		value:   value,
		caret:   value.Reverse(true),
		status:  t.Muted(),
		message: t.Text(),
		// The selected row's fill alone, which keeps the colors of the log's
		// levels.
		selection: t.Row(style.Selected | style.Focus),
		// The dialog is raised, framed in the primary tone.
		dialog:      raised.Frame(style.Primary, style.Idle).Padding(1, 2),
		dialogTitle: raised.ToneText(style.Primary).Bold(true),
		dialogText:  raised.Muted(),
		token:       raised.ToneText(style.Success).Bold(true),
		levels: map[string]lipgloss.Style{
			info:  t.ToneText(style.Info),
			warn:  t.ToneText(style.Warning),
			fail:  t.ToneText(style.Danger),
			debug: t.Muted(),
		},
	}
}

// pane frames body, with title on the top of its frame.
func (st *styles) pane(title string, body bloom.Child) bloom.Child {
	return bloom.Box(st.panel, body).Edge(bloom.Top, bloom.Start, bloom.Text(title).Style(st.title))
}
