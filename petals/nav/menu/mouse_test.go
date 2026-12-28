// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package menu

import (
	"testing"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/on"
	"bloomfx.dev/petals/control"
	"bloomfx.dev/petals/overlay"
	tea "charm.land/bubbletea/v2"
	"getsteep.dev/steep"
	"getsteep.dev/steep/reel"
)

// term is a program that steep drives through a terminal. It has a button
// with a menu on the first line, and under it a page with a context menu. The
// last line says what the user did last, and what closed a menu.
//
// The program runs separately from the tests, so they read the menus only
// from the screen.
type term struct {
	ui          *bloom.Root
	focus       *bloom.Focus
	more        *control.Button
	button, ctx *Model
	last        string
	closed      string // why a menu last closed
}

func newTerm() *term {
	fc := &bloom.Focus{}
	a := &term{
		ui: bloom.New(bloom.WithFocus(fc)), focus: fc, last: "ready",
		button: New(Item{ID: "one", Label: "First"}, Item{ID: "two", Label: "Second"}).FocusFrom(fc),
		ctx:    New(fileItems()...).FocusFrom(fc),
	}
	a.more = control.NewButton("More").FocusFrom(fc).OnPress(a.button.Toggle)
	return a
}

func (a *term) Init() tea.Cmd { return a.ui.Init() }

func (a *term) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmds := []tea.Cmd{a.ui.Update(msg)}
	switch msg := msg.(type) {
	case PickMsg:
		a.last = "picked " + msg.Item.ID
	case overlay.ClosedMsg:
		if msg.Reason != overlay.Closed {
			a.closed = msg.Reason.String()
		}
	}
	for _, m := range []*Model{a.button, a.ctx} {
		cmd, _ := m.Update(msg, a.ui.Frame())
		cmds = append(cmds, cmd)
	}
	return a, tea.Batch(cmds...)
}

func (a *term) View() tea.View {
	return a.ui.View(bloom.Column(
		bloom.Auto(bloom.Row(bloom.Auto(a.button.Attach(a.more)))),
		bloom.Fill(a.ctx.Area(bloom.Column(
			bloom.Fixed(1, bloom.Text("file").On(on.Click(func() tea.Cmd { a.last = "clicked file"; return nil }))),
			bloom.Fill(nil),
		))),
		bloom.Fixed(1, bloom.Text("last: "+a.last+" | closed by: "+a.closed)),
	))
}

func drive(t *testing.T) *steep.Harness {
	t.Helper()
	h := steep.NewHarness(t, newTerm(), steep.WithWindowSize(64, 18), steep.WithTimeout(5*time.Second))
	t.Cleanup(func() { h.QuitProgram() })
	return h.Wait("last: ready")
}

func TestMouseContext(t *testing.T) {
	t.Parallel()

	// The menu's corner is at the pointer. Resting on an item opens its
	// submenu, and a click picks from it.
	h := drive(t)
	h.RightClick(4, 3).Wait("Copy path")
	if at := h.Locate(reel.Contains("╭")); at.X != 4 || at.Y != 3 {
		t.Errorf("the menu is at %d, %d, want 4, 3:\n%s", at.X, at.Y, h.View())
	}
	h.Locate(reel.Contains("Sort by")).Hover()
	h.Wait("Modified")
	h.Locate(reel.Contains("Modified")).LeftClick()
	h.Wait("last: picked modified").WaitNot("Copy path")

	// The radio it switched is still on when the menu opens again. A click
	// opens a submenu at once.
	h.RightClick(4, 3).Wait("Copy path")
	h.Locate(reel.Contains("Sort by")).LeftClick()
	h.Wait("● Modified")
}

func TestMouseOutside(t *testing.T) {
	t.Parallel()

	// A click outside closes the menu and its submenu, and still reaches what
	// it's on. A right click opens the menu somewhere else.
	h := drive(t)
	h.RightClick(30, 3).Wait("Copy path")
	h.Locate(reel.Contains("Sort by")).LeftClick()
	h.Wait("Modified")
	// Wait for the menu at its new place, not the one that is closing.
	h.RightClick(4, 5).WaitNot("Modified").Wait("\n    ╭").Wait("Copy path")
	h.Locate(reel.Contains("file")).LeftClick()
	h.WaitNot("Copy path").Wait("last: clicked file | closed by: click outside")
}

func TestMouseKeepsOpen(t *testing.T) {
	t.Parallel()

	// A click on an item that can't be picked, or on a separator, does
	// nothing. Esc then closes the menu.
	h := drive(t)
	h.RightClick(4, 3).Wait("Copy path")
	rename := h.Locate(reel.Contains("Rename"))
	rename.LeftClick()
	rename.Offset(0, -1).LeftClick()
	h.Key("down").Wait("last: ready").Wait("Copy path")
	h.Key("esc").WaitNot("Copy path").Wait("closed by: escape")
}

func TestButton(t *testing.T) {
	t.Parallel()

	// The button opens its menu, closes it, and opens it again.
	h := drive(t)
	h.Locate(reel.Contains("More")).LeftClick()
	h.Wait("Second")
	h.Locate(reel.Contains("More")).LeftClick()
	h.WaitNot("Second")
	h.Locate(reel.Contains("More")).LeftClick()
	h.Wait("Second")
	h.Key("down").Key("enter")
	h.WaitNot("Second").Wait("last: picked two")

	// The button has kept the focus, so enter opens the menu again.
	h.Key("enter").Wait("Second")
	h.Key("esc").WaitNot("Second")
}
