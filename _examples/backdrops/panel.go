// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/style"
	tea "charm.land/bubbletea/v2"
)

// panelID names the panel, so that the spotlight backdrop can find it.
const panelID bloom.ID = "panel"

// panel is the card in the middle of the screen. It has tabs for the
// screen's backdrops, a row of names for the dialog's, and a description of
// the screen's current backdrop.
type panel struct {
	st      *styles
	screens bloom.Child // the tabs that pick the screen's backdrop
	about   string      // what the screen's backdrop does
	backed  int         // the dialog's backdrop, by its index in dialogs

	pickDialog func(i int) tea.Cmd // opens the dialog with backdrop i
}

func (p panel) Layout(bloom.Context) bloom.Child {
	return bloom.Box(p.st.card, bloom.Column(
		bloom.Text("bloom · backdrops").Style(p.st.title),
		bloom.Text(" ").Style(p.st.text),
		bloom.Row(bloom.Text("Screen").Style(p.st.label), p.screens).Gap(1),
		p.st.dialogs("Dialog", dialogs, p.backed, p.pickDialog),
		bloom.Text(" ").Style(p.st.text),
		bloom.Text(p.about).Style(p.st.text),
		bloom.Text(" ").Style(p.st.text),
		bloom.Text("click anywhere to drop a ripple, or a dialog backdrop to open it").Style(p.st.dim),
	)).ID(panelID).Theme(p.st.theme.On(style.Surface))
}
