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

// styles are the example's styles, all made from one bloom/style theme by
// newStyles.
type styles struct {
	theme *style.Theme

	float    overlay.Styles // every float's: a box on the overlay layer
	triangle overlay.Styles // the triangle card's: its arrow outside its box

	heading  lipgloss.Style
	muted    lipgloss.Style
	button   control.ButtonStyles
	buttonOn control.ButtonStyles // with its float open
	row      lipgloss.Style
	rowHover lipgloss.Style
	rowOpen  lipgloss.Style // the row whose menu is open
	item     lipgloss.Style // an item of a menu or of the completions
	itemOn   lipgloss.Style // under the pointer, or the completions' cursor
	cardPad  lipgloss.Style // inside a card's box
	cardHead lipgloss.Style
	cardText lipgloss.Style
	status   lipgloss.Style
}

// newStyles makes the example's styles from theme t, asking it for roles,
// never colors.
func newStyles(t *style.Theme) styles {
	over := t.On(style.Overlay)
	item := func(st lipgloss.Style) lipgloss.Style { return over.Filled(st).Padding(0, 1) }
	fst := overlay.DefaultStyles(t)
	tri := fst
	tri.Arrow = bloom.Arrow{Up: "▲", Down: "▼", Left: "◀", Right: "▶", Outside: true}
	return styles{
		theme:    t,
		float:    fst,
		triangle: tri,
		heading:  t.Heading(),
		muted:    t.Muted(),
		button:   control.ButtonStylesFor(t.Scope, style.Neutral, style.Outline),
		buttonOn: control.ButtonStylesFor(t.Scope, style.Primary, style.Solid),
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
