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

// term is a program that steep drives through a terminal, with a
// [bloom.Root] that routes keys and the mouse. It has a field with the
// focus, and the toasts over it. A line at the bottom shows whether the
// toasts' time is paused, whether the focus is in them, and which action
// ran last.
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
	return a.ui.ViewSize(a.w, a.h, a.s.Attach(page))
}

func TestMouse(t *testing.T) {
	t.Parallel()

	f := &bloom.Focus{}
	f.Set("field")
	ui := bloom.New(bloom.WithFocus(f))
	s := New(ui).Styles(StylesFor(still(style.Depth16), Card)).Focus(f).Margin(2)
	a := &term{ui: ui, focus: f, s: s}
	h := steep.NewHarness(t, a, steep.WithWindowSize(60, 20), steep.WithTimeout(5*time.Second))
	t.Cleanup(func() { h.QuitProgram() })

	// The pointer over a toast pauses the time and shows the toast's ×. A
	// click on the × dismisses the toast.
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

	// A click outside the toasts gives the focus back.
	h.SendProgram(showMsg{Warning("Disk almost full")})
	h.Wait("Disk almost full").Key("alt+t").Wait("in=true")
	h.Locate(reel.Contains("field")).LeftClick()
	h.Wait("in=false")
}

// showMsg makes the program show a toast, because the test can't call the
// stack directly while the program runs.
type showMsg struct{ t Toast }
