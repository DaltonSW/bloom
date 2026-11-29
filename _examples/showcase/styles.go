// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"image/color"

	"bloomfx.dev/bloom/style"
	"charm.land/lipgloss/v2"
	tint "github.com/lrstanley/bubbletint/v2"
)

// styles are the example's colors and styles, all made from one bloom/style
// theme by newStyles, so that nothing is a package global. The model keeps
// them, and gives a copy to each component it keeps. A component built
// afresh each frame borrows the styles of whatever builds it, by pointer,
// rather than copying them into every frame. Only the screen, the panes,
// and what is raised above them, set a background; the rest are drawn over
// theirs.
type styles struct {
	tint      *tint.Tint   // the tint the theme is made from, whose name is shown
	theme     *style.Theme // the theme every style is made from
	base      lipgloss.Style
	screen    lipgloss.Style
	text      lipgloss.Style
	muted     lipgloss.Style
	logo      lipgloss.Style
	badge     lipgloss.Style
	raised    lipgloss.Style
	pane      lipgloss.Style
	lifted    lipgloss.Style
	title     lipgloss.Style
	grabbed   lipgloss.Style
	item      lipgloss.Style
	hovered   lipgloss.Style
	selected  lipgloss.Style
	selHover  lipgloss.Style // the selected row, under the pointer
	highlight lipgloss.Style
	current   lipgloss.Style // the current tint's name, on its selected row
	toast     lipgloss.Style
	tour      lipgloss.Style
	status    [3]lipgloss.Style // by a service's status.
	shadow    color.Color
	bars      []color.Color       // the activity bars' gradient.
	swatches  [2][]lipgloss.Style // the theme's tones, solid, then soft.
	dots      [][]lipgloss.Style  // a few of each of the tints' tones.
}

// dotTones are the tones of the dots beside each tint's name.
var dotTones = []style.Tone{style.Danger, style.Warning, style.Success, style.Info, style.Secondary}

// newStyles makes the example's styles from theme t, made from tint tn.
// Every style asks the theme for a role, never a color, so the example reads
// on any theme, dark or light. The raw colors, which effects and the bars'
// gradient blend, are the theme's own swatches. The dots beside each tint's
// name are drawn from that tint's theme, of those in all.
func newStyles(tn *tint.Tint, t *style.Theme, all []*style.Theme) styles {
	raised := t.On(style.Raised) // for drawing on the toast and the tour's note
	// Text on the selected row is drawn from its own scope, so it reads on
	// the row.
	onRow := t.On(style.SelectedRow)
	pal := t.Palette()

	pane := t.Box(style.Idle).Padding(0, 1)
	item := lipgloss.NewStyle().Padding(0, 1)

	tones := style.Tones()
	var swatches [2][]lipgloss.Style
	for _, tone := range tones {
		swatches[0] = append(swatches[0], t.Tone(tone, style.Solid, style.Idle))
		swatches[1] = append(swatches[1], t.Tone(tone, style.Soft, style.Idle))
	}
	dots := make([][]lipgloss.Style, len(all))
	for i, th := range all {
		for _, tone := range dotTones {
			dots[i] = append(dots[i], th.ToneText(tone))
		}
	}
	return styles{
		tint:      tn,
		theme:     t,
		base:      t.Fill(),
		screen:    t.Fill().Padding(0, 1),
		text:      t.Text(),
		muted:     t.Muted(),
		logo:      t.ToneText(style.Primary).Bold(true),
		badge:     t.Tone(style.Primary, style.Solid, style.Idle).Padding(0, 1),
		raised:    raised.Fill(),
		pane:      pane,
		lifted:    t.Box(style.Focus).Padding(0, 1),
		title:     t.ToneText(style.Primary).Bold(true).Padding(0, 1),
		grabbed:   t.Tone(style.Primary, style.Solid, style.Idle).Padding(0, 1),
		item:      item,
		hovered:   t.Row(style.Hover).Padding(0, 1),
		selected:  t.Row(style.Selected|style.Focus).Padding(0, 1),
		selHover:  t.Row(style.Selected|style.Focus|style.Hover).Padding(0, 1),
		highlight: t.ToneText(style.Primary).Bold(true),
		current:   onRow.ToneText(style.Primary).Bold(true),
		toast:     raised.Frame(style.Primary, style.Idle).Padding(0, 2),
		tour:      raised.Frame(style.Info, style.Idle).Padding(0, 2),
		status:    [3]lipgloss.Style{t.ToneText(style.Success), t.ToneText(style.Warning), t.ToneText(style.Danger)},
		// The shadow under a dragged pane is the inset's shade, a step
		// darker than the background.
		shadow:   pal.Inset.Fill.Color,
		bars:     []color.Color{pal.Background.Info.Text.Color, pal.Background.Secondary.Text.Color, pal.Background.Danger.Text.Color},
		swatches: swatches,
		dots:     dots,
	}
}
