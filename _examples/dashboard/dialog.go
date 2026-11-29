// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/flex"
	"bloomfx.dev/bloom/fx"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/on"
	tea "charm.land/bubbletea/v2"
)

// confirmKeys are the dialog's bindings.
type confirmKeys struct {
	Switch, Accept, Cancel key.Binding
}

func defaultConfirmKeys() confirmKeys {
	return confirmKeys{
		Switch: key.New("confirm.switch", "switch", "left", "right", "tab").WithHelp("←→"),
		Accept: key.New("confirm.accept", "choose", "enter"),
		Cancel: key.New("confirm.cancel", "cancel", "esc"),
	}
}

var _ = key.Register(defaultConfirmKeys())

// confirm is the dialog that asks before restarting a service, which slides
// up over a dimmed backdrop.
type confirm struct {
	st      styles
	keys    confirmKeys
	shown   anim.Presence
	restart bool // the dialog's selected button

	// close closes the dialog, restarting the service if restart is true.
	close func(restart bool) tea.Cmd
}

// open shows the dialog, with restart selected.
func (c *confirm) open() tea.Cmd {
	c.restart = true
	return c.shown.Show()
}

// handlers are the dialog's bindings, on its layer. The layer is modal and
// has the focus while it's shown, so the app's keys don't reach past it.
func (c *confirm) handlers() []key.Handler {
	return []key.Handler{
		key.Do(c.keys.Switch, func() tea.Cmd { c.restart = !c.restart; return nil }),
		key.Do(c.keys.Accept, func() tea.Cmd { return c.close(c.restart) }),
		key.Do(c.keys.Cancel, func() tea.Cmd { return c.close(false) }),
	}
}

// Layer is the dialog, asking whether to restart service.
func (c *confirm) Layer(service string) bloom.LayerNode {
	restart, restartHover := c.st.button, c.st.buttonHover
	cancel, cancelHover := c.st.active, c.st.activeHover
	if c.restart {
		restart, restartHover, cancel, cancelHover = cancel, cancelHover, restart, restartHover
	}

	body := bloom.Column(
		bloom.Text("Restart "+service+"?").Style(c.st.dialogTitle),
		bloom.Text("In-flight requests will be drained first.").Style(c.st.dialogText),
		bloom.Fixed(1, nil),
		bloom.Row(
			bloom.Text("restart").Style(restart).HoverStyle(restartHover).On(on.Click(func() tea.Cmd { return c.close(true) })),
			bloom.Text("cancel").Style(cancel).HoverStyle(cancelHover).On(on.Click(func() tea.Cmd { return c.close(false) })),
		).Gap(2).Justify(flex.End),
	)

	return bloom.Layer(bloom.Box(c.st.dialog, body)).
		ID(paneDialog).
		Modal().
		Keys(c.handlers()...).
		On(on.ClickOutside(func() tea.Cmd { return c.close(false) })).
		Backdrop(fx.Dim{Amount: 0.55}, fx.Desaturate{Amount: 0.7}).
		Shadow(2, 1, fx.Dim{Amount: 0.6}).
		Presence(c.shown, fx.Slide{From: fx.Bottom}, fx.Fade{})
}
