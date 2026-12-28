// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/control"
	"bloomfx.dev/petals/overlay"
	"charm.land/lipgloss/v2"
)

// styles holds the styles the example draws with. newStyles makes them all
// from one bloom/style theme.
type styles struct {
	theme *style.Theme

	button   control.ButtonStyles
	buttonOn control.ButtonStyles // the button while its card is open
	triangle overlay.Styles       // the triangle card's, with the arrow outside its box

	heading  lipgloss.Style
	muted    lipgloss.Style
	row      lipgloss.Style
	rowHover lipgloss.Style
	rowOpen  lipgloss.Style // the row whose menu is open
	item     lipgloss.Style // an item of a menu or of the completions
	itemOn   lipgloss.Style // an item under the pointer, or the highlighted completion
	cardPad  lipgloss.Style // inside a card's box
	cardHead lipgloss.Style
	cardText lipgloss.Style
	status   lipgloss.Style
}

// newStyles makes the example's styles from theme t. Every style asks the
// theme for a role, never a color.
func newStyles(t *style.Theme) styles {
	over := t.On(style.Overlay)
	item := func(st lipgloss.Style) lipgloss.Style { return over.Filled(st).Padding(0, 1) }
	tri := overlay.DefaultStyles(t)
	tri.Arrow = bloom.Arrow{Up: "▲", Down: "▼", Left: "◀", Right: "▶", Outside: true}
	return styles{
		theme:    t,
		button:   control.ButtonStylesFor(t.Scope, style.Neutral, style.Outline),
		buttonOn: control.ButtonStylesFor(t.Scope, style.Primary, style.Solid),
		triangle: tri,
		heading:  t.Heading(),
		muted:    t.Muted(),
		row:      t.Text().Padding(0, 1),
		rowHover: style.Onto(t.Text(), t.Row(style.Hover)).Padding(0, 1),
		rowOpen:  style.Onto(t.On(style.SelectedRow).Text(), t.Row(style.Selected)).Padding(0, 1),
		item:     item(over.Text()),
		itemOn:   item(over.Tone(style.Primary, style.Solid, style.Hover)),
		cardPad:  lipgloss.NewStyle().Padding(0, 1),
		cardHead: over.Heading(),
		cardText: over.Muted(),
		status:   t.Muted(),
	}
}
