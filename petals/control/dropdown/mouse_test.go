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

// term is a program around a select, for steep to drive through a
// terminal: a field "other" in the top-left corner, and the select below
// it, at y. A Root routes its keys and the mouse, and the line at the
// bottom says what the select has picked, what the page shows, and what
// has the focus. Tests read the select only from the screen, as the
// program runs apart from them.
type term struct {
	ui    *bloom.Root
	focus *bloom.Focus
	s     *Select[string]
	y     int
	w, h  int
	page  string // what the page shows, from the select's messages
}

func (a *term) Init() tea.Cmd { return nil }

func (a *term) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd := a.ui.Update(msg)
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.w, a.h = msg.Width, msg.Height
	case tea.KeyPressMsg:
		kcmd, _ := a.ui.Key(msg)
		cmd = tea.Batch(cmd, kcmd)
	case PreviewMsg[string]:
		a.page = msg.Value
	case ChangeMsg[string]:
		a.page = msg.Value
	}
	// Root.Key gave the select its keys; it's given every other message.
	if _, ok := msg.(tea.KeyPressMsg); ok {
		msg = nil
	}
	scmd, _ := a.s.Update(msg, a.ui.Frame())
	return a, tea.Batch(cmd, scmd)
}

func (a *term) View() tea.View {
	v, _ := a.s.Value()
	return a.ui.View(a.w, a.h, bloom.Column(
		bloom.Fixed(1, bloom.Row(bloom.Fixed(5, bloom.Text("other").ID("other").Focusable().On(on.Click(func() tea.Cmd { return nil }))))),
		bloom.Fixed(a.y, nil),
		bloom.Fixed(1, bloom.Row(bloom.Fixed(2, nil), bloom.Fixed(24, a.s))),
		bloom.Fill(nil),
		bloom.Fixed(1, bloom.Text("value "+v+" | page "+a.page+" | focus "+string(a.focus.Current()))),
	))
}

// drive runs s in a 48×16 terminal, its field on row y+1, with the program
// quit when the test ends.
func drive(t *testing.T, s *Select[string], y int) *steep.Harness {
	t.Helper()
	fc := &bloom.Focus{}
	s.SetID("region").FocusFrom(fc)
	h := steep.NewHarness(t, &term{ui: bloom.New(bloom.WithFocus(fc)), focus: fc, s: s, y: y},
		steep.WithWindowSize(48, 16), steep.WithTimeout(5*time.Second))
	t.Cleanup(func() { h.QuitProgram() })
	return h
}

func TestMousePicks(t *testing.T) {
	t.Parallel()

	// A click on the field opens the menu, and one on an option picks it;
	// opened again, at once, the menu shows again.
	s := New(regions()...)
	s.SetValue("eu-central-1")
	h := drive(t, s, 1)
	h.Wait("value eu-central-1")
	h.Locate(reel.Contains("Frankfurt")).LeftClick()
	h.Wait("Mumbai")
	h.Locate(reel.Contains("Paris")).LeftClick()
	h.Wait("value eu-west-3 | page eu-west-3").WaitNot("Mumbai")
	h.Locate(reel.Contains("Paris")).LeftClick()
	h.Wait("Mumbai")
	h.Locate(reel.Contains("Paris")).LeftClick()
	h.WaitNot("Mumbai")
	h.Locate(reel.Contains("Paris")).LeftClick()
	h.Wait("Mumbai")
}

func TestMouseClickOutside(t *testing.T) {
	t.Parallel()

	// A click outside the menu closes it without a pick, putting the value
	// previewed back, and focuses what it was on.
	s := New(regions()...).Preview(true)
	s.SetValue("eu-west-1")
	h := drive(t, s, 1)
	h.Locate(reel.Contains("Dublin")).LeftClick()
	h.Wait("Mumbai")
	h.Key("down")
	h.Wait("page eu-central-1")
	h.Locate(reel.Contains("other")).LeftClick()
	h.WaitNot("Mumbai").Wait("value eu-west-1 | page eu-west-1 | focus other")
}

func TestMouseClear(t *testing.T) {
	t.Parallel()

	// The clear button clears the value, without opening the menu.
	s := New(regions()...).Clearable(true)
	s.SetValue("eu-west-1")
	h := drive(t, s, 1)
	h.Locate(reel.Contains("×")).LeftClick()
	h.Wait("Choose…").Wait("value  |")
	h.WaitNot("Mumbai")
}

func TestOpensAbove(t *testing.T) {
	t.Parallel()

	// Near the bottom, with no room below it, the menu opens above the
	// field, and the keys still pick from it.
	s := New(regions()...)
	s.SetValue("eu-west-1")
	h := drive(t, s, 11)
	h.Locate(reel.Contains("Dublin")).LeftClick()
	h.Wait("Mumbai")
	h.AssertSnapshot()
	h.Key("up")
	h.Key("enter")
	h.WaitNot("Mumbai").Wait("value eu-west-1")
	h.Key("down").Wait("Mumbai")
	h.Key("down").Key("enter")
	h.WaitNot("Mumbai").Wait("value eu-central-1")
}

func TestTabCloses(t *testing.T) {
	t.Parallel()

	// Tab moves the focus out of an open select, closing its menu and
	// putting the value back.
	s := New(regions()...).Preview(true)
	s.SetValue("eu-west-1")
	h := drive(t, s, 1)
	h.Locate(reel.Contains("Dublin")).LeftClick()
	h.Wait("Mumbai")
	h.Key("down").Wait("page eu-central-1")
	h.Key("tab")
	h.WaitNot("Mumbai").Wait("value eu-west-1 | page eu-west-1 | focus other")
}
