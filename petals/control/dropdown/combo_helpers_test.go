// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package dropdown

import (
	"errors"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/collection"
	"bloomfx.dev/petals/overlay"
	tea "charm.land/bubbletea/v2"
)

// services returns the options for the combo's tests. A few match "kbn" in
// different ways, one has a hint, and one can't be picked.
func services() []Option[string] {
	return []Option[string]{
		{Value: "checkout-api", Detail: "svc"},
		{Value: "billing-worker", Detail: "job", Hint: "Runs nightly"},
		{Value: "kube-bench", Detail: "job"},
		{Value: "k8s-bundle-ctl", Detail: "svc"},
		{Value: "search-indexer", Detail: "svc"},
		{Value: "legacy-proxy", Disabled: true, Why: "retired"},
	}
}

// stillCombo returns st with a menu that opens and closes at once.
func stillCombo(st ComboStyles) ComboStyles {
	st.Float.Open, st.Float.Close = style.Transition{}, style.Transition{}
	return st
}

// comboRig is a combo in a Root, laid out y rows down a w×h screen. sent
// holds the messages the combo sent.
type comboRig struct {
	ui    *bloom.Root
	focus *bloom.Focus
	c     *Combo[string]
	w, h  int
	y     int
	sent  []tea.Msg
	// While hold is set, loaded options are kept in held rather than given
	// to the combo, as though they were still on their way. release gives
	// them to the combo.
	hold bool
	held []tea.Msg
}

func newComboRig(c *Combo[string], w, h, y int) *comboRig {
	fc := &bloom.Focus{}
	r := &comboRig{ui: bloom.New(bloom.WithFocus(fc)), focus: fc, c: c, w: w, h: h, y: y}
	c.FocusFrom(fc).Styles(stillCombo(c.st())).LoadDelay(0)
	// The spinner's ticks wait for frames that the rig doesn't draw.
	c.spin = func() tea.Cmd { c.spinner.Start(); return nil }
	c.Focus()
	r.draw()
	return r
}

func (r *comboRig) layout() bloom.Child {
	return bloom.Column(
		bloom.Fixed(r.y, nil),
		bloom.Auto(bloom.Row(bloom.Fixed(2, nil), bloom.Fixed(28, r.c))),
		bloom.Fill(nil),
	)
}

// draw draws the screen and returns it without its styles.
func (r *comboRig) draw() string { return screen(r.ui.Render(r.w, r.h, r.layout())) }

// key presses k, routed by Root.Key, and draws the screen.
func (r *comboRig) key(k string) *comboRig {
	cmd, _ := r.ui.Key(press(k))
	r.run(cmd)
	r.update(nil)
	r.draw()
	return r
}

// typing types s, one key for each letter.
func (r *comboRig) typing(s string) *comboRig {
	for _, c := range s {
		r.key(string(c))
	}
	return r
}

// update gives msg to the combo, as a program does with every message.
func (r *comboRig) update(msg tea.Msg) {
	cmd, _ := r.c.Update(msg, r.ui.Frame())
	r.run(cmd)
}

// run runs cmd and the commands that follow from it. It gives the combo its
// own messages, and records the messages it sent. It ignores the messages of
// other commands.
func (r *comboRig) run(cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	switch msg := cmd().(type) {
	case tea.BatchMsg:
		for _, c := range msg {
			r.run(c)
		}
	case loadedMsg[string]:
		if r.hold {
			r.held = append(r.held, msg)
			return
		}
		r.update(msg)
	case loadMsg, overlay.ClosedMsg:
		r.update(msg)
	case ChangeMsg[string], CreateMsg:
		r.sent = append(r.sent, msg)
	}
}

// take returns the messages the combo sent since the last call to take.
func (r *comboRig) take() []tea.Msg {
	out := r.sent
	r.sent = nil
	return out
}

// release gives the combo the options held back, as though they just
// arrived, and draws the screen.
func (r *comboRig) release() {
	held := r.held
	r.held, r.hold = nil, false
	for _, msg := range held {
		r.update(msg)
	}
	r.draw()
}

// containsMatcher is collection.Contains as a collection.Matcher.
func containsMatcher(q string) collection.MatchFunc { return collection.Contains(q) }

// errNoRegistry is the error of a failed load.
var errNoRegistry = errors.New("registry unreachable")
