// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/control"
	tea "charm.land/bubbletea/v2"
)

// confirmKeys are the confirm dialog's bindings.
type confirmKeys struct {
	Yes, No key.Binding
}

func defaultConfirmKeys() confirmKeys {
	return confirmKeys{
		Yes: key.New("confirm.yes", "open", "y", "enter"),
		No:  key.New("confirm.no", "cancel", "n", "esc"),
	}
}

var _ = key.Register(defaultConfirmKeys())

// answerMsg is the dialog answered: whether to open name.
type answerMsg struct {
	name string
	yes  bool
}

// confirmDialog asks whether to open a file. It's a modal layer: while it's
// open, keys stop at it, but for priority bindings.
type confirmDialog struct {
	id      bloom.ID
	look    *look
	keys    confirmKeys
	name    string          // the file asked about, or "" while closed
	yes, no *control.Button // each with its key, and a click answers too
}

func newConfirmDialog(id bloom.ID, lk *look) *confirmDialog {
	d := &confirmDialog{id: id, look: lk, keys: defaultConfirmKeys()}
	// The buttons have the keys, which help lists with the dialog's layer.
	sc := lk.theme.On(style.Raised)
	d.yes = control.NewButton("open").Key(d.keys.Yes).OnPress(d.answer(true)).
		Styles(control.ButtonStylesFor(sc, style.Primary, style.Solid))
	d.no = control.NewButton("cancel").Key(d.keys.No).OnPress(d.answer(false)).
		Styles(control.ButtonStylesFor(sc, style.Neutral, style.Soft))
	return d
}

// Ask opens the dialog, asking about name.
func (d *confirmDialog) Ask(name string) { d.name = name }

// Close closes the dialog.
func (d *confirmDialog) Close() { d.name = "" }

// IsOpen reports whether the dialog is open.
func (d *confirmDialog) IsOpen() bool { return d.name != "" }

func (d *confirmDialog) answer(yes bool) func() tea.Cmd {
	return func() tea.Cmd {
		msg := answerMsg{name: d.name, yes: yes}
		return func() tea.Msg { return msg }
	}
}

// Layer is the dialog, for the app's overlay, while it's open.
func (d *confirmDialog) Layer() bloom.LayerNode {
	return bloom.Layer(d).ID(d.id).Modal().Shadow(1, 1)
}

// Layout implements [bloom.Child].
func (d *confirmDialog) Layout(bloom.Context) bloom.Child {
	sc := d.look.theme.On(style.Raised)
	body := bloom.Column(
		bloom.Text("Open "+d.name+"?").Style(sc.Heading()),
		bloom.Fixed(1, nil),
		bloom.Row(d.yes, d.no).Gap(2),
	)
	return bloom.Box(sc.Box(style.Focus).Padding(1, 3), body)
}
