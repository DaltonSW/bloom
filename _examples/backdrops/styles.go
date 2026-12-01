// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"image/color"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/on"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/help"
	"bloomfx.dev/petals/nav"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// styles are the example's styles, all made from one bloom/style theme by
// newStyles, so that nothing is a package global. The model keeps them, and
// gives a copy to each component it keeps. A component built afresh each
// frame borrows the styles of whatever builds it, by pointer, rather than
// copying them into every frame.
type styles struct {
	theme *style.Theme

	card    lipgloss.Style // the frame of the panel
	title   lipgloss.Style // the panel's title
	text    lipgloss.Style // what a backdrop does, and blank lines
	dim     lipgloss.Style // notes
	label   lipgloss.Style // the name before a row of tabs
	item    lipgloss.Style // a dialog's backdrop
	picked  lipgloss.Style // the dialog's backdrop it last opened with
	pickHov lipgloss.Style // the dialog's backdrop, under the pointer
	hover   lipgloss.Style // a tab under the pointer
	status  lipgloss.Style // the screen's backdrop and state, before the keys
	keys    help.BarStyles // the line of keys at the bottom
	screens nav.TabsStyles // the tabs of the screen's backdrops

	dialog      lipgloss.Style // the frame of the dialog
	dialogTitle lipgloss.Style // the dialog's title
	dialogText  lipgloss.Style // what the dialog's backdrop does, and blank lines

	// fx are the colors the effects draw in, which take colors rather than
	// styles, from the palette's roles.
	fx struct {
		text, primary, info, success, line, inset color.Color
	}
}

// newStyles makes the example's styles from theme t. Every style asks the
// theme for a role, never a color, so the example reads on any theme, dark
// or light.
func newStyles(t *style.Theme) styles {
	panel := t.On(style.Surface) // for drawing on the panel
	raised := t.On(style.Raised) // for drawing on the dialog

	dim := panel.Muted()
	tab := func(tone style.Tone, v style.Variant, st style.State) lipgloss.Style {
		return panel.Tone(tone, v, st).Padding(0, 1)
	}
	s := styles{
		theme:   t,
		card:    panel.Box(style.Idle).Padding(1, 3),
		title:   panel.ToneText(style.Primary).Bold(true),
		text:    panel.Fill(),
		dim:     dim,
		label:   dim.Width(8),
		item:    tab(style.Neutral, style.Ghost, style.Idle),
		picked:  tab(style.Primary, style.Solid, style.Idle),
		pickHov: tab(style.Primary, style.Solid, style.Hover),
		hover:   tab(style.Neutral, style.Ghost, style.Hover),
		status:  t.Muted(),
		keys:    help.DefaultBarStyles(t.Scope),
		screens: nav.TabsStylesFor(panel, nav.Pill, style.Secondary),

		// The dialog's line always shows, in the primary tone.
		dialog:      raised.Frame(style.Primary, style.Idle).Padding(1, 4),
		dialogTitle: raised.ToneText(style.Primary).Bold(true),
		dialogText:  raised.Fill(),
	}
	g := t.Palette().Background
	s.fx.text, s.fx.primary, s.fx.info = g.Text.Color, g.Primary.Text.Color, g.Info.Text.Color
	s.fx.success, s.fx.line, s.fx.inset = g.Success.Text.Color, g.Line.Color, g.Inset.Color
	return s
}

// dialogs is a row of clickable backdrop names after name, each opening
// the dialog with it, as buttons do, with the one it last opened with,
// current, drawn as picked. Too many for the panel, whole names go on to
// another line, under the first.
func (st *styles) dialogs(name string, list []backdrop, current int, pick func(i int) tea.Cmd) bloom.Child {
	items := make([]bloom.Child, 0, len(list))
	for i, d := range list {
		s, h := st.item, st.hover
		if i == current {
			s, h = st.picked, st.pickHov
		}
		items = append(items, bloom.Text(d.name).Style(s).HoverStyle(h).NoWrap().On(on.Click(func() tea.Cmd { return pick(i) })))
	}
	return bloom.Row(bloom.Text(name).Style(st.label), bloom.Fill(bloom.Wrap(items...).Gap(1, 0))).Gap(1)
}
