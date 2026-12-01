// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/fx"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/on"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/control"
	tea "charm.land/bubbletea/v2"
)

// dialogKeys are the dialog's bindings, on its buttons, which keys go to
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
	st          styles
	presence    anim.Presence
	next, close *control.Button // each with its key, and a click
}

// newDialog returns the dialog, whose next button runs next, switching to
// the next backdrop.
func newDialog(st styles, next func() tea.Cmd) *dialog {
	d := &dialog{st: st, presence: anim.NewPresence(anim.Duration(350 * time.Millisecond))}
	keys, raised := defaultDialogKeys(), st.theme.On(style.Raised)
	d.next = control.NewButton("next backdrop").Key(keys.Next).OnPress(next).
		Styles(control.ButtonStylesFor(raised, style.Primary, style.Soft))
	d.close = control.NewButton("close").Key(keys.Close).OnPress(d.presence.Hide).
		Styles(control.ButtonStylesFor(raised, style.Neutral, style.Soft))
	return d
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
		bloom.Row(d.next, d.close).Gap(2),
	))).Modal().
		Anchor(bloom.Center, bloom.End).
		Margin(2).
		Backdrop(effects...).
		Presence(d.presence, fx.Fade{}).
		On(on.ClickOutside(func() tea.Cmd { return d.presence.Hide() }))
}
