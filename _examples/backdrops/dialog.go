// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/fx"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/on"
	tea "charm.land/bubbletea/v2"
)

// dialogKeys are the dialog's bindings, on its layer, which keys go to
// while it is open.
type dialogKeys struct {
	Next, Close key.Binding
}

func defaultDialogKeys() dialogKeys {
	return dialogKeys{
		Next:  key.New("dialog.next", "next backdrop", "b"),
		Close: key.New("dialog.close", "close", "esc", "d").WithHelp("esc/d"),
	}
}

var _ = key.Register(defaultDialogKeys())

// dialog is a modal dialog about one of the dialogs' backdrops, which
// changes the screen beneath it as it fades in and out.
type dialog struct {
	st       styles
	keys     dialogKeys
	presence anim.Presence
	next     func() tea.Cmd // switches to the next backdrop
}

// Layer is the dialog's layer, about backdrop b, with b's effects as its
// backdrop.
func (d *dialog) Layer(b backdrop, effects ...fx.Effect) bloom.LayerNode {
	// The dialog sits below the panel, so its backdrop shows on the panel.
	return bloom.Layer(bloom.Box(d.st.dialog, bloom.Column(
		bloom.Text("Backdrop: "+b.name).Style(d.st.dialogTitle),
		bloom.Text(" ").Style(d.st.dialogText),
		bloom.Text(b.about).Style(d.st.dialogText),
		bloom.Text(" ").Style(d.st.dialogText),
		bloom.Text(hints(d.keys.Next, d.keys.Close)).Style(d.st.dialogDim),
	))).Modal().
		Anchor(bloom.Center, bloom.End).
		Margin(2).
		Backdrop(effects...).
		Presence(d.presence, fx.Fade{}).
		On(on.ClickOutside(func() tea.Cmd { return d.presence.Hide() })).
		Keys(
			key.Do(d.keys.Next, d.next),
			key.Do(d.keys.Close, d.presence.Hide),
		)
}
