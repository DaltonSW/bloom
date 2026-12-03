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

// services are the options of the combo's tests: a few that match "kbn"
// in different ways, one with a hint, and one that can't be picked.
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

// stillCombo is st with its menu opening and closing at once.
func stillCombo(st ComboStyles) ComboStyles {
	st.Float.Open, st.Float.Close = style.Transition{}, style.Transition{}
	return st
}

// comboRig is a combo in a Root, laid out on a row of a w×h screen, y rows
// down, with what it sent.
type comboRig struct {
	ui    *bloom.Root
	focus *bloom.Focus
	c     *Combo[string]
	w, h  int
	y     int
	sent  []tea.Msg
	// hold keeps the options loaded in held, rather than giving them to the
	// combo, until release, as though they're still on their way.
	hold bool
	held []tea.Msg
}

func newComboRig(c *Combo[string], w, h, y int) *comboRig {
	fc := &bloom.Focus{}
	r := &comboRig{ui: bloom.New(bloom.WithFocus(fc)), focus: fc, c: c, w: w, h: h, y: y}
	c.FocusFrom(fc).Styles(stillCombo(c.st())).LoadDelay(0)
	// The spinner's beats wait for frames the rig doesn't draw.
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

// draw draws the screen, and returns it without its styles.
func (r *comboRig) draw() string { return screen(r.ui.Render(r.w, r.h, r.layout())) }

// key presses k, as Root.Key routes it, and draws the screen.
func (r *comboRig) key(k string) *comboRig {
	cmd, _ := r.ui.Key(press(k))
	r.run(cmd)
	r.update(nil)
	r.draw()
	return r
}

// typing types s, a key a letter.
func (r *comboRig) typing(s string) *comboRig {
	for _, c := range s {
		r.key(string(c))
	}
	return r
}

// update gives the combo msg, as a program passes it every message.
func (r *comboRig) update(msg tea.Msg) {
	cmd, _ := r.c.Update(msg, r.ui.Frame())
	r.run(cmd)
}

// run runs cmd and what it leads to, giving the combo its own messages,
// and noting what it sent. Other commands, such as the spinner's beats,
// are left.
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

// take returns the messages the combo sent since it was last asked.
func (r *comboRig) take() []tea.Msg {
	out := r.sent
	r.sent = nil
	return out
}

// release gives the combo the options held, as they arrive, and draws the
// screen.
func (r *comboRig) release() {
	held := r.held
	r.held, r.hold = nil, false
	for _, msg := range held {
		r.update(msg)
	}
	r.draw()
}

// containsMatcher is collection.Contains, as a matcher.
func containsMatcher(q string) collection.MatchFunc { return collection.Contains(q) }

// errNoRegistry is an error loading options.
var errNoRegistry = errors.New("registry unreachable")
