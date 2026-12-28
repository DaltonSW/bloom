// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/flex"
	"bloomfx.dev/bloom/fx"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/on"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/control"
	tea "charm.land/bubbletea/v2"
)

// confirmKeys are the dialog's bindings, besides its buttons', which enter
// and space press. Cancel is the cancel button's own, which shows on it.
type confirmKeys struct {
	Switch, Cancel key.Binding
}

func defaultConfirmKeys() confirmKeys {
	return confirmKeys{
		Switch: key.New("confirm.switch", "switch", "left", "right", "tab").WithHelp("←→"),
		Cancel: key.New("confirm.cancel", "cancel", "esc"),
	}
}

var _ = key.Register(defaultConfirmKeys())

// confirm is the dialog that asks before restarting a service, which slides
// up over a dimmed backdrop.
type confirm struct {
	st              styles
	keys            confirmKeys
	shown           anim.Presence
	restart, cancel *control.Button // they take the model's focus

	// close closes the dialog, restarting the service if restart is true.
	close func(restart bool) tea.Cmd
}

// newConfirm returns the dialog, whose buttons take focus from focus, and
// which closes with done.
func newConfirm(st styles, focus *bloom.Focus, done func(restart bool) tea.Cmd) confirm {
	button := func(label string, tone style.Tone, restart bool) *control.Button {
		return control.NewButton(label).Tone(tone).FocusFrom(focus).
			OnPress(func() tea.Cmd { return done(restart) })
	}
	keys := defaultConfirmKeys()
	return confirm{
		st:      st,
		keys:    keys,
		shown:   anim.NewPresence(anim.Duration(220*time.Millisecond), anim.FPS(120)),
		restart: button("restart", style.Warning, true),
		cancel:  button("cancel", style.Neutral, false).Key(keys.Cancel),
		close:   done,
	}
}

// open shows the dialog, with restart focused.
func (c *confirm) open() tea.Cmd {
	return tea.Batch(c.restart.Focus(), c.shown.Show())
}

// handlers are the dialog's bindings, on its layer. The layer is modal and
// has the focus while it's shown, so the app's keys don't reach past it.
func (c *confirm) handlers() []key.Handler {
	return []key.Handler{
		key.Do(c.keys.Switch, func() tea.Cmd {
			if c.restart.Focused() {
				return c.cancel.Focus()
			}
			return c.restart.Focus()
		}),
	}
}

// Layer is the dialog, asking whether to restart service.
func (c *confirm) Layer(service string) bloom.LayerNode {
	body := bloom.Column(
		bloom.Text("Restart "+service+"?").Style(c.st.dialogTitle),
		bloom.Text("In-flight requests will be drained first.").Style(c.st.dialogText),
		bloom.Fixed(1, nil),
		bloom.Row(c.restart, c.cancel).Gap(2).Justify(flex.End),
	)

	return bloom.Layer(bloom.Box(c.st.dialog, body).Theme(c.st.theme.On(style.Raised))).
		ID(paneDialog).
		Modal().
		Keys(c.handlers()...).
		On(on.ClickOutside(func() tea.Cmd { return c.close(false) })).
		Backdrop(fx.Dim{Amount: 0.55}, fx.Desaturate{Amount: 0.7}).
		Shadow(2, 1, fx.Dim{Amount: 0.6}).
		Presence(c.shown, fx.Slide{From: fx.Bottom}, fx.Fade{})
}
