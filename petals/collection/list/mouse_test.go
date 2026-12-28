// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package list

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"bloomfx.dev/bloom"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"getsteep.dev/steep"
	"getsteep.dev/steep/reel"
	"getsteep.dev/steep/reel/vt"
)

// term is a program around a list, for steep to drive through a terminal. A
// Root routes its keys and the mouse. The line under the list says where the
// cursor is, what the list last sent, and the filter's query.
type term struct {
	ui    *bloom.Root
	focus bloom.Focus
	list  *Model
	w, h  int
	last  string
}

func (a *term) Init() tea.Cmd { return nil }

func (a *term) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd := a.ui.Update(msg)
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.w, a.h = msg.Width, msg.Height
	case ActivateMsg:
		a.last = "activated " + msg.Key
	case SelectMsg:
		a.last = "selected " + strings.Join(msg.Keys, ",")
	}
	return a, cmd
}

func (a *term) View() tea.View {
	at, last := cursorKey(a.list), "-"
	if a.last != "" {
		last = a.last
	}
	q := a.list.Query()
	if a.list.Filtering() {
		q += "_"
	}
	status := bloom.Text("on " + at + " | " + last + " | q=" + q)
	return a.ui.ViewSize(a.w, a.h, bloom.Column(bloom.Fill(a.list), bloom.Fixed(1, status)))
}

// drive runs m, with the model's focus on it, in a terminal w wide, with h
// rows for m and one more for the status line. The program quits when the
// test ends.
func drive(t *testing.T, m *Model, w, h int) *steep.Harness {
	t.Helper()
	a := &term{list: m}
	a.ui = bloom.New(bloom.WithFocus(&a.focus))
	m.SetID("list").FocusFrom(&a.focus).Focus()
	hs := steep.NewHarness(t, a, steep.WithWindowSize(w, h+1), steep.WithTimeout(5*time.Second))
	t.Cleanup(func() { hs.QuitProgram() })
	return hs
}

func TestMouse(t *testing.T) {
	t.Parallel()

	h := drive(t, New(services()), 60, 8)
	h.Wait("on gw | - | q=")
	h.Locate(reel.Contains("ledger-sync")).LeftClick()
	h.Wait("on ledger | activated ledger")

	// A drag takes the cursor along, and the wheel moves it.
	h.Locate(reel.Contains("api-gateway")).LeftDrag(h.Locate(reel.Contains("drop-tables")))
	h.Wait("on drop |")
	h.Locate(reel.Contains("api-gateway")).Wheel(vt.MouseWheelUp)
	h.Wait("on ledger |")
}

func TestMouseFilterLine(t *testing.T) {
	t.Parallel()

	// After enter applied the filter, a press on its line opens it for
	// typing again.
	h := drive(t, New(services()), 60, 8)
	h.Key("/").Key("l").Key("e").Key("enter").Wait("q=le").WaitNot("q=le_")
	h.Locate(reel.Contains("/ le")).LeftClick()
	h.Wait("q=le_")
	h.Key("d").Wait("q=led_")
	h.Key("esc").Wait("on gw | - | q=")
}

func TestMouseMarks(t *testing.T) {
	t.Parallel()

	h := drive(t, New(services()).Selection(SelectMultiple).Title("Services"), 60, 9)
	// A drag over rows sends a selection message for each row, in any order,
	// so check what's marked on the screen instead.
	h.Locate(reel.Contains("api-gateway")).LeftDrag(h.Locate(reel.Contains("ledger-sync")))
	h.Wait("3 selected").Wait("on ledger |").Wait("[x] ledger-sync")
}

// outside is a list in a box that the program draws, with the list's
// scrollbar on the box's right border instead of beside the rows.
type outside struct{ l *Model }

func (o outside) Layout(ctx bloom.Context) bloom.Child {
	box := lipgloss.NewStyle().Border(lipgloss.NormalBorder())
	return bloom.Box(box, o.l).Edge(bloom.Right, bloom.Stretch, o.l.Scrollbar(ctx))
}

func TestMouseScrollbarOutside(t *testing.T) {
	t.Parallel()

	var many Items
	for i := range 30 {
		many = append(many, Item{Key: "k" + strconv.Itoa(i), Title: "item " + strconv.Itoa(i)})
	}
	m := New(many).HideScrollbar(true)
	a := &term{list: m}
	a.ui = bloom.New(bloom.WithFocus(&a.focus))
	m.SetID("list").FocusFrom(&a.focus).Focus()
	h := steep.NewHarness(t, &framed{term: a}, steep.WithWindowSize(30, 9), steep.WithTimeout(5*time.Second))
	t.Cleanup(func() { h.QuitProgram() })

	// The thumb is on the border. Dragging it scrolls the rows, and the
	// cursor moves to a row in sight.
	h.Wait("item 0").Wait("on k0 |")
	thumb := h.Locate(reel.Contains("┃"))
	if thumb.X != 29 {
		t.Fatalf("thumb at column %d, want the border's, 29:\n%s", thumb.X, h.View())
	}
	thumb.LeftDrag(thumb.Offset(0, 4))
	h.WaitNot("item 0 ").WaitNot("on k0 |")
}

// framed is term with its list in a box that the program draws.
type framed struct{ *term }

func (f *framed) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	_, cmd := f.term.Update(msg)
	return f, cmd
}

func (f *framed) View() tea.View {
	status := bloom.Text("on " + cursorKey(f.list) + " |")
	return f.ui.ViewSize(f.w, f.h, bloom.Column(bloom.Fill(outside{f.list}), bloom.Fixed(1, status)))
}
