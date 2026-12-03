// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package table

import (
	"regexp"
	"strconv"
	"testing"
	"time"

	"bloomfx.dev/bloom"
	tea "charm.land/bubbletea/v2"
	"getsteep.dev/steep"
	"getsteep.dev/steep/reel"
	"getsteep.dev/steep/reel/vt"
)

// term is a program around a table, for steep to drive through a terminal:
// a Root routes its keys and the mouse, and the line under it says where
// the cursor is, the column sorted by, and what the table last sent.
type term struct {
	ui    *bloom.Root
	focus bloom.Focus
	table *Model[*svc]
	w, h  int
	last  string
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
	case ActivateMsg[*svc]:
		a.last = "activated " + msg.Key
	case EditMsg[*svc]:
		a.last = "edited " + msg.Key + "=" + msg.Value
		msg.Row.Owner = msg.Value
	}
	return a, cmd
}

func (a *term) View() tea.View {
	last := "-"
	if a.last != "" {
		last = a.last
	}
	c, desc := a.table.Sorted()
	status := bloom.Text("on " + cursorKey(a.table) + ":" + strconv.Itoa(a.table.CursorColumn()) +
		" | by " + strconv.Itoa(c) + map[bool]string{true: "v", false: "^"}[desc] +
		" | w " + strconv.Itoa(a.table.Width(0)) + " | " + last)
	return a.ui.View(a.w, a.h, bloom.Column(bloom.Fill(a.table), bloom.Fixed(1, status)))
}

// drive runs m, with the model's focus on it, in a w×h terminal, h rows of
// it and the status line, with the program quit when the test ends.
func drive(t *testing.T, m *Model[*svc], w, h int) *steep.Harness {
	t.Helper()
	a := &term{table: m}
	a.ui = bloom.New(bloom.WithFocus(&a.focus))
	m.SetID("table").FocusFrom(&a.focus).Focus()
	hs := steep.NewHarness(t, a, steep.WithWindowSize(w, h+1), steep.WithTimeout(5*time.Second))
	t.Cleanup(func() { hs.QuitProgram() })
	return hs
}

func TestMouseSort(t *testing.T) {
	t.Parallel()

	// A click on a title sorts by it, then reversed, then as given.
	h := drive(t, newTable(), 60, 8)
	h.Wait("by -1^")
	h.Locate(reel.Contains("CPU")).LeftClick()
	h.Wait("by 4^").Wait("CPU ▲")
	h.Locate(reel.Contains("CPU")).LeftClick()
	h.Wait("by 4v").Wait("CPU ▼")
	h.Locate(reel.Contains("CPU")).LeftClick()
	h.Wait("by -1^").WaitNot("▼")

	// OWNER has no comparison: a click on it sorts nothing.
	h.Locate(reel.Contains("OWNER")).LeftClick()
	h.WaitSettle().Wait("by -1^")
}

func TestMouseResize(t *testing.T) {
	t.Parallel()

	// The NAME column's edge is in the pad after its title: dragging it
	// sets the column's width, and a double click gives it back.
	h := drive(t, newTable(), 60, 8)
	h.Wait("w 0 |")
	name := h.Locate(reel.Contains("NAME"))
	edge := name.Offset(len("billing-worker"), 0) // past the widest name
	edge.Hover()
	h.Locate(reel.Matches(regexp.MustCompile(`NAME {10}┃`))) // a handle shows where the edge is
	edge.LeftDrag(edge.Offset(-4, 0))
	h.Wait("w 10 |").Wait("billing-w…")
	edge = edge.Offset(-4, 0)
	edge.LeftClick()
	edge.LeftClick()
	h.Wait("w 0 |").Wait("billing-worker")
}

func TestMouseCells(t *testing.T) {
	t.Parallel()

	// With a cell cursor, a click takes the cursor to the cell, and a
	// double click on one that can be edited edits it; enter keeps the
	// value typed.
	h := drive(t, newTable().Cursor(CursorCell), 60, 8)
	h.Wait("on api-gateway:0")
	h.Locate(reel.Nth(2, reel.Contains("eu-west"))).LeftClick()
	h.Wait("on billing-worker:3")
	joel := h.Locate(reel.Contains("joel"))
	joel.LeftClick()
	joel.LeftClick()
	h.Wait("on auth-service:2")
	h.Key("ctrl+u").Type("ana").Key("enter")
	h.Wait("edited auth-service=ana").Wait("ana")

	// A double click elsewhere activates the row.
	gw := h.Locate(reel.Contains("api-gateway"))
	gw.LeftClick()
	gw.LeftClick()
	h.Wait("activated api-gateway")
}

func TestMouseScrollColumns(t *testing.T) {
	t.Parallel()

	// Too narrow for every column, the name stays pinned while the wheel
	// sideways, or a click on the marks, scrolls the others.
	h := drive(t, newTable(), 26, 8)
	h.Wait("STATUS").WaitNot("CPU")
	h.Locate(reel.Contains("joel")).Wheel(vt.MouseWheelRight)
	h.Wait("◂").WaitNot("STATUS")
	h.Locate(reel.Contains("◂")).LeftClick()
	h.Wait("STATUS").WaitNot("◂")
	for range 3 {
		h.Locate(reel.Contains("▸")).LeftClick()
	}
	h.Wait("CPU").Wait("NAME").WaitNot("▸")
}
