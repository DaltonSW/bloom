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

// dialogKeys are the dialog's bindings. They go on the dialog's buttons,
// which keys go to while the dialog is open.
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

// dialog is a modal dialog that describes one of the backdrops in dialogs.
// That backdrop changes the screen beneath the dialog, and fades in and out
// with it.
type dialog struct {
	st          styles
	presence    anim.Presence
	next, close *control.Button // each pressed by its key or a click
}

// newDialog returns the dialog. Its next button runs next, which switches to
// the next backdrop.
func newDialog(st styles, next func() tea.Cmd) *dialog {
	d := &dialog{st: st, presence: anim.NewPresence(anim.Duration(350 * time.Millisecond))}
	keys := defaultDialogKeys()
	d.next = control.NewButton("next backdrop").Key(keys.Next).OnPress(next).Tone(style.Primary).Variant(style.Soft)
	d.close = control.NewButton("close").Key(keys.Close).OnPress(d.presence.Hide).Variant(style.Soft)
	return d
}

// Layer returns the dialog's layer. The dialog describes backdrop b, and
// effects, which are b's effects, are drawn as the layer's backdrop.
func (d *dialog) Layer(b backdrop, effects ...fx.Effect) bloom.LayerNode {
	// The dialog sits below the panel rather than over it, so the panel
	// shows what the backdrop does.
	return bloom.Layer(bloom.Box(d.st.dialog, bloom.Column(
		bloom.Text("Backdrop: "+b.name).Style(d.st.dialogTitle),
		bloom.Text(" ").Style(d.st.dialogText),
		bloom.Text(b.about).Style(d.st.dialogText),
		bloom.Text(" ").Style(d.st.dialogText),
		bloom.Row(d.next, d.close).Gap(2),
	)).Theme(d.st.theme.On(style.Raised))).Modal().
		Anchor(bloom.Center, bloom.End).
		Margin(2).
		Backdrop(effects...).
		Presence(d.presence, fx.Fade{}).
		On(on.ClickOutside(func() tea.Cmd { return d.presence.Hide() }))
}
