// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package overlay

import (
	"testing"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/on"
	tea "charm.land/bubbletea/v2"
	"getsteep.dev/steep"
	"getsteep.dev/steep/reel"
)

// term is a program around a float, for steep to drive through a terminal.
// It has a field "other" in the top-left corner, and below that a button
// "[open]" that toggles the float, a menu of "one" and "two". A Root routes
// its keys and the mouse.
//
// The bottom line says whether the float is open, what has the focus, and
// why the float last closed. Tests read the float's state only from the
// screen, because the program runs separately from them.
type term struct {
	ui    *bloom.Root
	focus *bloom.Focus
	f     *Float
	w, h  int
	last  string
}

func (a *term) Init() tea.Cmd { return nil }

func (a *term) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd := a.ui.Update(msg)
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.w, a.h = msg.Width, msg.Height
	case ClosedMsg:
		a.last = "closed: " + msg.Reason.String()
	}
	fcmd, _ := a.f.Update(msg, a.ui.Frame())
	return a, tea.Batch(cmd, fcmd)
}

func (a *term) View() tea.View {
	state := "shut"
	if a.f.IsOpen() {
		state = "open"
	}
	last := "-"
	if a.last != "" {
		last = a.last
	}
	button := bloom.Text("[open]").ID("btn").Focusable().On(on.Press(a.f.Toggle))
	return a.ui.ViewSize(a.w, a.h, bloom.Column(
		bloom.Fixed(1, bloom.Row(bloom.Fixed(5, bloom.Text("other").ID("other").Focusable()))),
		bloom.Fixed(1, nil),
		bloom.Fixed(1, bloom.Row(bloom.Fixed(4, nil), bloom.Fixed(6, a.f.Attach(button, menu("one", "two"))))),
		bloom.Fill(nil),
		bloom.Fixed(1, bloom.Text(state+" | focus "+string(a.focus.Current())+" | "+last)),
	))
}

// drive runs f in a 48×10 terminal. It quits the program when the test ends.
func drive(t *testing.T, f *Float) *steep.Harness {
	t.Helper()
	fc := &bloom.Focus{}
	f.Styles(still()).Focus(fc)
	h := steep.NewHarness(t, &term{ui: bloom.New(bloom.WithFocus(fc)), focus: fc, f: f},
		steep.WithWindowSize(48, 10), steep.WithTimeout(5*time.Second))
	t.Cleanup(func() { h.QuitProgram() })
	return h
}

func TestMouseToggles(t *testing.T) {
	t.Parallel()

	// A click on the button opens the float below it, and another closes it.
	// The second click must not count as a click outside, which would close
	// the float and then open it again.
	h := drive(t, New(nil, "btn"))
	h.Wait("shut | focus  | -")
	h.Locate(reel.Contains("[open]")).LeftClick()
	h.Wait("open |").Wait("two")
	h.AssertSnapshot()
	h.Locate(reel.Contains("[open]")).LeftClick()
	h.Wait("shut |").WaitNot("two").Wait("closed: closed")
}

func TestMouseClickOutside(t *testing.T) {
	t.Parallel()

	// A click on the float leaves it open. A click on the field elsewhere
	// closes it, and leaves the focus where the click put it.
	h := drive(t, New(nil, "btn"))
	h.Locate(reel.Contains("[open]")).LeftClick()
	h.Locate(reel.Contains("two")).LeftClick()
	h.Wait("open | focus item-two")
	h.Locate(reel.Contains("other")).LeftClick()
	h.Wait("shut | focus other | closed: click outside").WaitNot("two")
}

func TestMouseEscape(t *testing.T) {
	t.Parallel()

	// Esc on an item in the float closes the float, and gives the focus back
	// to the button that opened it.
	h := drive(t, New(nil, "btn"))
	h.Locate(reel.Contains("[open]")).LeftClick()
	h.Locate(reel.Contains("one")).LeftClick()
	h.Wait("open | focus item-one")
	h.Key("esc")
	h.Wait("shut | focus btn | closed: escape").WaitNot("two")
}

func TestMouseOnDismiss(t *testing.T) {
	t.Parallel()

	// When OnDismiss keeps the float open, it stays open on esc and on a
	// click outside, which still focuses what it was on. The float's button
	// still closes it.
	h := drive(t, New(nil, "btn").OnDismiss(func(Reason) bool { return false }))
	h.Locate(reel.Contains("[open]")).LeftClick()
	h.Locate(reel.Contains("one")).LeftClick()
	h.Key("esc")
	h.Locate(reel.Contains("other")).LeftClick()
	h.Wait("open | focus other | -").Wait("two")
	h.Locate(reel.Contains("[open]")).LeftClick()
	h.Wait("shut |").Wait("closed: closed")
}
