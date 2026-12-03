// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package dropdown

import (
	"testing"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/on"
	tea "charm.land/bubbletea/v2"
	"getsteep.dev/steep"
	"getsteep.dev/steep/reel"
)

// comboTerm is a program around a combo, for steep to drive through a
// terminal: a field "other" in the top-left corner, and the combo below
// it, at y. The line at the bottom says what the combo has picked, what's
// typed, and what has the focus.
type comboTerm struct {
	ui    *bloom.Root
	focus *bloom.Focus
	c     *Combo[string]
	y     int
	w, h  int
}

func (a *comboTerm) Init() tea.Cmd { return nil }

func (a *comboTerm) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd := a.ui.Update(msg)
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.w, a.h = msg.Width, msg.Height
	case tea.KeyPressMsg:
		kcmd, _ := a.ui.Key(msg)
		cmd = tea.Batch(cmd, kcmd)
	}
	// Root.Key gave the combo its keys; it's given every other message.
	if _, ok := msg.(tea.KeyPressMsg); ok {
		msg = nil
	}
	ccmd, _ := a.c.Update(msg, a.ui.Frame())
	return a, tea.Batch(cmd, ccmd)
}

func (a *comboTerm) View() tea.View {
	v, _ := a.c.Value()
	return a.ui.View(a.w, a.h, bloom.Column(
		bloom.Fixed(1, bloom.Row(bloom.Fixed(5, bloom.Text("other").ID("other").Focusable().On(on.Click(func() tea.Cmd { return nil }))))),
		bloom.Fixed(a.y, nil),
		bloom.Fixed(1, bloom.Row(bloom.Fixed(2, nil), bloom.Fixed(28, a.c))),
		bloom.Fill(nil),
		bloom.Fixed(1, bloom.Text("value "+v+" | text "+a.c.Text()+" | focus "+string(a.focus.Current()))),
	))
}

// driveCombo runs c in a 64×16 terminal, its field on row y+1, with the
// program quit when the test ends.
func driveCombo(t *testing.T, c *Combo[string], y int) *steep.Harness {
	t.Helper()
	fc := &bloom.Focus{}
	c.SetID("service").FocusFrom(fc).Placeholder("Search services")
	h := steep.NewHarness(t, &comboTerm{ui: bloom.New(bloom.WithFocus(fc)), focus: fc, c: c, y: y},
		steep.WithWindowSize(64, 16), steep.WithTimeout(5*time.Second))
	t.Cleanup(func() { h.QuitProgram() })
	return h
}

func TestComboMousePicks(t *testing.T) {
	t.Parallel()

	// A click on the field focuses it and opens the menu, and one on an
	// option picks it.
	h := driveCombo(t, NewCombo(services()...), 1)
	h.Wait("value  | text  | focus")
	h.Locate(reel.Contains("Search services")).LeftClick()
	h.Wait("billing-worker").Wait("focus service")
	h.Locate(reel.Contains("kube-bench")).LeftClick()
	h.Wait("value kube-bench | text kube-bench").WaitNot("billing-worker")
}

func TestComboMouseClickOutside(t *testing.T) {
	t.Parallel()

	// A click outside closes the menu, and a strict combo puts back the
	// value picked in place of text that isn't an option.
	c := NewCombo(services()...)
	c.SetValue("checkout-api")
	h := driveCombo(t, c, 1)
	h.Locate(reel.Contains("checkout-api")).LeftClick()
	h.Wait("billing-worker")
	h.Key("end").Type("bil").Wait("text checkout-apibil")
	h.Locate(reel.Contains("other")).LeftClick()
	h.WaitNot("billing-worker").Wait("value checkout-api | text checkout-api | focus other")
}

func TestComboTypes(t *testing.T) {
	t.Parallel()

	// Typing narrows the menu, enter picks the best match, and tab takes
	// the ghost text of the one under the cursor.
	c := NewCombo(services()...)
	h := driveCombo(t, c, 1)
	h.Locate(reel.Contains("Search services")).LeftClick()
	h.Wait("billing-worker")
	h.Type("kbn").Wait("kube-bench").WaitNot("billing-worker")
	h.Key("enter").Wait("value k8s-bundle-ctl")
	h.Key("ctrl+u").Type("che").Wait("checkout-api")
	h.Key("tab").Wait("value checkout-api | text checkout-api | focus service")
}
