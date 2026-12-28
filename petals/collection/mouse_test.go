// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package collection

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"bloomfx.dev/bloom"
	tea "charm.land/bubbletea/v2"
	"getsteep.dev/steep"
	"getsteep.dev/steep/reel"
	"getsteep.dev/steep/reel/vt"
	uv "github.com/charmbracelet/ultraviolet"
)

// term is a program around a collection, for steep to drive through a
// terminal. A Root routes its keys and the mouse.
//
// The line under the collection says where the cursor is, and what the
// collection last sent, or a string message that a test's hook sent. With
// focus set, it also says whether the collection has focus. The program runs
// concurrently with the tests, so they read the collection only from the
// screen.
type term struct {
	ui    *bloom.Root
	list  *Model
	w, h  int
	last  string
	focus bool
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
	case ExpandMsg:
		a.last = fmt.Sprintf("expanded %s %v", msg.Key, msg.Expanded)
	case DropMsg:
		a.last = fmt.Sprintf("dropped %s in %q before %q at %d", strings.Join(msg.Keys, ","), msg.Parent, msg.Before, msg.Index)
	case string: // sent by a test's own hook
		a.last = msg
	}
	return a, cmd
}

func (a *term) View() tea.View {
	at, last := "none", "-"
	if r, ok := a.list.Cursor(); ok {
		at = r.Key
	}
	if a.last != "" {
		last = a.last
	}
	if a.focus {
		last += map[bool]string{true: " | focused", false: " | blurred"}[a.list.Focused()]
	}
	status := bloom.Text("on " + at + " | " + last)
	return a.ui.ViewSize(a.w, a.h, bloom.Column(bloom.Fill(a.list), bloom.Fixed(1, status)))
}

// drive runs m in a terminal w wide, with h rows for m and one more for the
// status line. The program quits when the test ends.
func drive(t *testing.T, m *Model, w, h int) *steep.Harness {
	t.Helper()
	return driveIn(t, bloom.New(), m, w, h)
}

// driveIn is like [drive], with m in ui.
func driveIn(t *testing.T, ui *bloom.Root, m *Model, w, h int) *steep.Harness {
	t.Helper()
	return driveTerm(t, &term{ui: ui, list: m}, w, h)
}

// driveFocus is like [driveIn], and the status line also says whether m has
// focus.
func driveFocus(t *testing.T, ui *bloom.Root, m *Model, w, h int) *steep.Harness {
	t.Helper()
	return driveTerm(t, &term{ui: ui, list: m, focus: true}, w, h)
}

// driveTerm is like [drive], and runs a.
func driveTerm(t *testing.T, a *term, w, h int) *steep.Harness {
	t.Helper()
	hs := steep.NewHarness(t, a,
		steep.WithWindowSize(w, h+1), steep.WithTimeout(5*time.Second))
	t.Cleanup(func() { hs.QuitProgram() })
	return hs
}

func words() Items {
	return Strings("alpha", "bravo", "charlie", "delta", "echo", "foxtrot", "golf", "hotel")
}

func TestMouse(t *testing.T) {
	t.Parallel()

	h := drive(t, New(words()), 40, 4)
	h.Wait("on alpha | -")
	h.Locate(reel.Contains("charlie")).LeftClick()
	h.Wait("on charlie | activated charlie")

	// The wheel moves the cursor, scrolling as little as it can.
	h.Locate(reel.Contains("bravo")).Wheel(vt.MouseWheelDown)
	h.Wait("on foxtrot |").WaitNot("bravo")
	h.AssertSnapshot()
}

func TestMouseScrollbar(t *testing.T) {
	t.Parallel()

	// Dragging the thumb down scrolls the rows, and the cursor moves to a
	// row in sight.
	h := drive(t, New(words()), 40, 4)
	thumb := h.Locate(reel.Contains("┃"))
	thumb.LeftDrag(thumb.Offset(0, 2))
	h.WaitNot("on alpha |").WaitNot("alpha")
	lines := strings.Split(strings.TrimRight(h.View(), "\n"), "\n")
	status := strings.Fields(lines[len(lines)-1])
	if len(status) < 2 || !strings.Contains(strings.Join(lines[:len(lines)-1], "\n"), status[1]) {
		t.Fatalf("the cursor, %v, isn't on a row in sight:\n%s", status, h.View())
	}
}

func TestMouseScrollbarKeepsCursor(t *testing.T) {
	t.Parallel()

	// The cursor is on charlie, which is still in sight after the scrollbar
	// is dragged down a little. The rows scroll, and the cursor stays.
	h := drive(t, New(words()), 40, 4)
	h.Key("down").Key("down").Wait("on charlie |")
	thumb := h.Locate(reel.Contains("┃"))
	thumb.LeftDrag(thumb.Offset(0, 1))
	h.WaitNot("alpha").Wait("on charlie |")
}

func TestMouseFree(t *testing.T) {
	t.Parallel()

	// In a free collection, the wheel scrolls the rows and leaves the
	// cursor.
	h := drive(t, New(words()).Free(true), 40, 4)
	h.Locate(reel.Contains("bravo")).Wheel(vt.MouseWheelDown)
	h.Wait("golf").WaitNot("bravo").Wait("on alpha | -")
}

func TestMouseSkipsDisabled(t *testing.T) {
	t.Parallel()

	// A click on a row the cursor passes over does nothing. The cursor then
	// moves on from where it was.
	h := drive(t, New(Items{{Text: "alpha"}, {Text: "bravo", Disabled: true}, {Text: "charlie"}}).SkipDisabled(true), 40, 3)
	h.Locate(reel.Contains("bravo")).LeftClick()
	h.Key("down").Wait("on charlie | -")
}

func TestMouseMultiple(t *testing.T) {
	t.Parallel()

	h := drive(t, New(Strings("alpha", "bravo", "charlie", "delta")).Selection(SelectMultiple), 40, 4)
	h.Locate(reel.Contains("alpha")).LeftClick().Wait("selected alpha")
	h.Locate(reel.Contains("charlie")).LeftClick().Wait("selected alpha,charlie")

	// Shift with a click marks a range from the last click. steep's terminal
	// sends no modifiers with a click, so the click is sent straight to the
	// program.
	at := h.Locate(reel.Contains("delta"))
	mouse := uv.Mouse{X: at.X, Y: at.Y, Button: uv.MouseLeft, Mod: uv.ModShift}
	h.SendProgram(uv.MouseClickEvent(mouse)).SendProgram(uv.MouseReleaseEvent(mouse))
	h.Wait("selected alpha,charlie,delta")

	// A click on the check toggles the mark too.
	h.Locate(reel.Contains("alpha")).Offset(-3, 0).LeftClick()
	h.Wait("selected charlie,delta")
	h.AssertSnapshot()
}

func TestMouseCheckAfterReload(t *testing.T) {
	t.Parallel()

	// Moving onto bravo replaces the items with ones that don't include it,
	// so a click on its check selects nothing.
	m := New(Strings("alpha", "bravo", "charlie")).Selection(SelectMultiple)
	m.OnMove(func(e Event) tea.Cmd {
		if e.Key == "bravo" {
			m.SetSource(Strings("alpha", "charlie"))
		}
		return nil
	})
	h := drive(t, m, 40, 3)
	h.Locate(reel.Contains("bravo")).Offset(-3, 0).LeftClick()
	h.WaitNot("bravo").Wait("| -")
}

func TestMouseKeepsOwnFocus(t *testing.T) {
	t.Parallel()

	// Only the program focuses a collection that keeps its own focus. A
	// click moves the cursor, and leaves the collection blurred.
	m := New(Strings("alpha", "bravo")).ActivateOnDoubleClick(true)
	m.Blur()
	h := driveFocus(t, bloom.New(), m, 40, 2)
	h.Locate(reel.Contains("bravo")).LeftClick()
	h.Wait("on bravo | - | blurred")
}

func TestMouseFocusesFromRoot(t *testing.T) {
	t.Parallel()

	// If the collection uses the model's focus, the Root focuses it on a
	// click.
	var focus bloom.Focus
	m := New(Strings("alpha", "bravo")).SetID("list").FocusFrom(&focus).ActivateOnDoubleClick(true)
	h := driveFocus(t, bloom.New(bloom.WithFocus(&focus)), m, 40, 2)
	h.Wait("on alpha | - | blurred")
	h.Locate(reel.Contains("bravo")).LeftClick()
	h.Wait("on bravo | - | focused")
}

func TestMouseFocusOutsideScope(t *testing.T) {
	t.Parallel()

	// The focus is confined to a dialog's scope. The collection isn't in
	// that scope, so a click on it doesn't take the focus.
	var focus bloom.Focus
	focus.Push("dialog")
	m := New(Strings("alpha", "bravo")).SetID("list").FocusFrom(&focus).ActivateOnDoubleClick(true)
	h := driveFocus(t, bloom.New(bloom.WithFocus(&focus)), m, 40, 2)
	h.Locate(reel.Contains("bravo")).LeftClick()
	h.Wait("on bravo | - | blurred").WaitSettle()
	if got := h.View(); strings.Contains(got, "| focused") {
		t.Fatalf("the click took the focus:\n%s", got)
	}
}

func TestMouseTreeArrow(t *testing.T) {
	t.Parallel()

	h := drive(t, New(tree()), 40, 5)
	// The arrow is two cells left of the text, with a space between them.
	h.Locate(reel.Contains("src")).Offset(-2, 0).LeftClick()
	h.Wait("expanded src true").Wait("main.go")
}

func TestMouseTreeArrowAfterReload(t *testing.T) {
	t.Parallel()

	// Moving onto docs replaces the items, so the branch whose arrow was
	// clicked is gone.
	m := New(tree())
	m.OnMove(func(Event) tea.Cmd {
		m.SetSource(Strings("x-ray"))
		return nil
	})
	h := drive(t, m, 40, 5)
	h.Locate(reel.Contains("docs")).Offset(-2, 0).LeftClick()
	h.Wait("x-ray").Wait("on x-ray | -")
}

func TestMouseDrag(t *testing.T) {
	t.Parallel()

	// A drag takes the cursor along. It isn't a click, so nothing is
	// activated.
	h := drive(t, New(words()), 40, 4)
	from := h.Locate(reel.Contains("alpha"))
	from.LeftDrag(h.Locate(reel.Contains("charlie")))
	h.Wait("on charlie | -")

	// Past the bottom, onto the status line, the drag scrolls the rows one
	// at a time as the pointer moves.
	from = h.Locate(reel.Contains("delta"))
	from.LeftDrag(from.Offset(0, 1))
	h.Wait("on echo | -").WaitNot("alpha")
}

func TestMouseDragMarks(t *testing.T) {
	t.Parallel()

	// In a multiple selection, a drag marks every row from where it started,
	// on top of what's already marked.
	h := drive(t, New(Strings("alpha", "bravo", "charlie", "delta", "echo")).Selection(SelectMultiple), 60, 5)
	h.Locate(reel.Contains("echo")).LeftClick().Wait("selected echo")
	// A drag over rows sends a selection message for each row, in any order,
	// so check what's marked on the screen instead.
	h.Locate(reel.Contains("alpha")).LeftDrag(h.Locate(reel.Contains("charlie")))
	h.Wait("on charlie |").Wait("[x] alpha").Wait("[x] bravo").Wait("[x] charlie").Wait("[ ] delta").Wait("[x] echo")
}

func TestMouseDragWithinRow(t *testing.T) {
	t.Parallel()

	// A drag that stays on the row it started on acts as a click.
	h := drive(t, New(words()), 40, 4)
	at := h.Locate(reel.Contains("charlie"))
	at.LeftDrag(at.Offset(3, 0))
	h.Wait("on charlie | activated charlie")
}

func TestMouseDragOff(t *testing.T) {
	t.Parallel()

	h := drive(t, New(words()).Drag(false), 40, 4)
	h.Locate(reel.Contains("alpha")).LeftDrag(h.Locate(reel.Contains("charlie")))
	h.WaitSettle()
	if got := h.View(); !strings.Contains(got, "on alpha |") {
		t.Fatalf("a drag moved the cursor with Drag off:\n%s", got)
	}
}
