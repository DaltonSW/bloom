// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package toast

import (
	"fmt"
	"testing"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	tea "charm.land/bubbletea/v2"
	"getsteep.dev/steep"
	"getsteep.dev/steep/reel"
)

// term is a program around a stack, for steep to drive through a terminal:
// a field with the focus, the toasts over it, and a line at the bottom
// saying whether their time stands still, whether the focus is in them,
// and the last action run. A Root routes keys and the mouse.
type term struct {
	ui    *bloom.Root
	focus *bloom.Focus
	s     *Stack
	w, h  int
	ran   string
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
	case showMsg:
		cmd = tea.Batch(cmd, a.s.Show(msg.t))
	}
	scmd, _ := a.s.Update(msg)
	return a, tea.Batch(cmd, scmd)
}

func (a *term) View() tea.View {
	status := fmt.Sprintf("paused=%t in=%t ran=%s", a.s.paused(), a.s.Focused(), a.ran)
	page := bloom.Column(
		bloom.Fixed(1, bloom.Text("field").ID("field").Focusable()),
		bloom.Fill(nil),
		bloom.Fixed(1, bloom.Text(status)),
	)
	return a.ui.View(a.w, a.h, a.s.Attach(page))
}

func TestMouse(t *testing.T) {
	t.Parallel()

	f := &bloom.Focus{}
	f.Set("field")
	s := New().Styles(StylesFor(still(style.Depth16), Card)).Focus(f).Margin(2)
	a := &term{ui: bloom.New(bloom.WithFocus(f)), focus: f, s: s}
	h := steep.NewHarness(t, a, steep.WithWindowSize(60, 20), steep.WithTimeout(5*time.Second))
	t.Cleanup(func() { h.QuitProgram() })

	// The pointer over a toast stops the time, and shows its ×, whose
	// click dismisses it.
	h.SendProgram(showMsg{Info("Build cache warmed").Duration(time.Minute)})
	h.Wait("Build cache warmed").Wait("paused=false")
	h.Locate(reel.Contains("Build cache")).Hover()
	h.Wait("paused=true").Wait("×")
	h.Locate(reel.Contains("paused=")).Hover()
	h.Wait("paused=false").WaitNot("×")
	h.Locate(reel.Contains("Build cache")).Hover()
	h.Locate(reel.Contains("×")).LeftClick()
	h.WaitNot("Build cache warmed")

	// A click on an action runs it.
	h.SendProgram(showMsg{Neutral("Moved a.txt").Action("Undo", key.New("t.undo", "undo", "u"), func() tea.Cmd {
		a.ran = "undo"
		return nil
	})})
	h.Locate(reel.Contains("Undo")).LeftClick()
	h.Wait("ran=undo").WaitNot("Moved a.txt")

	// A click elsewhere gives the focus back.
	h.SendProgram(showMsg{Warning("Disk almost full")})
	h.Wait("Disk almost full").Key("alt+t").Wait("in=true")
	h.Locate(reel.Contains("field")).LeftClick()
	h.Wait("in=false")
}

// showMsg shows a toast from the program, as the test can't touch it.
type showMsg struct{ t Toast }
