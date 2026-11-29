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

	panel    lipgloss.Style // a frame
	item     lipgloss.Style // a file
	hovered  lipgloss.Style // a file under the pointer
	selected lipgloss.Style // the selected file
	selHover lipgloss.Style // the selected file, under the pointer
	status   lipgloss.Style // the status line

	menuItem        lipgloss.Style // an item of a menu
	menuHover       lipgloss.Style // an item of a menu under the pointer
	menuDanger      lipgloss.Style // an item of a menu that destroys something
	menuDangerHover lipgloss.Style // an item that destroys something, under the pointer
	menuRule        lipgloss.Style // a rule between items of a menu
}

// newStyles makes the example's styles from theme t. Every style asks the
// theme for a role, never a color, so the example reads on any theme, dark
// or light, and at any color depth.
func newStyles(t *style.Theme) styles {
	// The list is the only thing that takes the selection, so its selected
	// row is drawn as focused.
	sel := style.Selected | style.Focus
	selText := t.On(style.SelectedRow).Text().Bold(true)

	// A menu has no border, so the overlay's shade sets it apart from the
	// list.
	menu := t.On(style.Overlay)
	// item is text style st as an item of a menu, on the menu's fill.
	item := func(st lipgloss.Style) lipgloss.Style { return menu.Filled(st).Padding(0, 1).Width(menuWidth) }
	return styles{
		theme:    t,
		panel:    t.Box(style.Idle),
		item:     t.Text().Padding(0, 1),
		hovered:  style.Onto(t.Text(), t.Row(style.Hover)).Padding(0, 1),
		selected: style.Onto(selText, t.Row(sel)).Padding(0, 1),
		selHover: style.Onto(selText, t.Row(sel|style.Hover)).Padding(0, 1),
		status:   t.Muted(),

		menuItem:        item(menu.Text()),
		menuHover:       item(menu.Tone(style.Primary, style.Solid, style.Hover)),
		menuDanger:      item(menu.ToneText(style.Danger)),
		menuDangerHover: item(menu.Tone(style.Danger, style.Solid, style.Hover)),
		menuRule:        item(menu.Line()),
	}
}
