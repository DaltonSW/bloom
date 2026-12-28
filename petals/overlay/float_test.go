// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package overlay

import (
	"fmt"
	"image"
	"slices"
	"strings"
	"testing"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/on"
	"bloomfx.dev/bloom/style"
	tea "charm.land/bubbletea/v2"
	"getsteep.dev/steep/snapshot"
	"github.com/charmbracelet/x/ansi"
)

// still returns the default styles without motion, so a frame shows the
// float at once.
func still() Styles {
	st := DefaultStyles(style.Default())
	st.Open, st.Close = style.Transition{}, style.Transition{}
	return st
}

// scene is a w×h screen with a button "btn" at x, y, which toggles f, and a
// focusable field "other" in the top-left corner.
type scene struct {
	ui      *bloom.Root
	focus   bloom.Focus
	f       *Float
	content bloom.Child
	x, y    int
}

func newScene(x, y int, content bloom.Child) *scene {
	s := &scene{x: x, y: y, content: content}
	s.ui = bloom.New(bloom.WithFocus(&s.focus))
	s.f = New(nil, "btn").Styles(still()).Focus(&s.focus)
	return s
}

func (s *scene) layout() bloom.Child {
	button := bloom.Text("[open]").ID("btn").Focusable().On(on.Press(s.f.Toggle))
	return bloom.Column(
		bloom.Fixed(1, bloom.Row(bloom.Fixed(5, bloom.Text("other").ID("other").Focusable()))),
		bloom.Fixed(s.y-1, nil),
		bloom.Fixed(1, bloom.Row(bloom.Fixed(s.x, nil), bloom.Fixed(6, s.f.Attach(button, s.content)))),
	)
}

func (s *scene) render(w, h int) string { return s.ui.Render(w, h, s.layout()) }

// click presses and releases the left button at x, y. It returns the
// commands of the handlers that ran.
func (s *scene) click(x, y int) tea.Cmd {
	return tea.Batch(
		s.ui.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft}),
		s.ui.Update(tea.MouseReleaseMsg{X: x, Y: y, Button: tea.MouseLeft}),
	)
}

// closed runs cmd, and returns the ClosedMsg it sends, if there is one.
func closed(cmd tea.Cmd) (ClosedMsg, bool) {
	if cmd == nil {
		return ClosedMsg{}, false
	}
	switch msg := cmd().(type) {
	case ClosedMsg:
		return msg, true
	case tea.BatchMsg:
		for _, c := range msg {
			if m, ok := closed(c); ok {
				return m, true
			}
		}
	}
	return ClosedMsg{}, false
}

func menu(items ...string) bloom.Child {
	rows := make([]bloom.Child, len(items))
	for i, it := range items {
		rows[i] = bloom.Text(it).ID(bloom.ID("item-" + it)).Focusable()
	}
	return bloom.Column(rows...)
}

func TestAttachFlipsAndToggles(t *testing.T) {
	t.Parallel()

	// There is room below the button at row 2, but not at row 8.
	for _, tt := range []struct {
		y    int
		want image.Rectangle
	}{
		{2, image.Rect(4, 3, 4+5, 3+4)},
		{8, image.Rect(4, 4, 4+5, 4+4)},
	} {
		s := newScene(4, tt.y, menu("one", "two"))
		s.render(30, 10)
		s.click(5, tt.y)
		if !s.f.IsOpen() {
			t.Fatal("a click on the button didn't open the float")
		}
		s.render(30, 10)
		if got, ok := s.ui.Frame().Rect(s.f.ID()); !ok || got != tt.want {
			t.Errorf("button at row %d: float at %v (%v), want %v", tt.y, got, ok, tt.want)
		}

		// A click on the button closes the float again. The click must not
		// count as a click outside, which would close the float and then
		// open it once more.
		s.click(5, tt.y)
		if s.f.IsOpen() {
			t.Errorf("button at row %d: a second click on the button left the float open", tt.y)
		}
	}
}

func TestEscapeGivesFocusBack(t *testing.T) {
	t.Parallel()

	s := newScene(4, 2, menu("one", "two"))
	s.render(30, 10)
	s.focus.Set("btn")
	s.f.Open()
	s.render(30, 10)

	// The focus moves into the float, onto an item. Esc there closes the
	// float, and gives the focus back to the button.
	s.focus.Set("item-two")
	s.render(30, 10)
	cmd, used := s.ui.Key(tea.KeyPressMsg{Code: tea.KeyEscape})
	if !used || s.f.IsOpen() {
		t.Fatalf("esc: used %v, float open %v", used, s.f.IsOpen())
	}
	if msg, ok := closed(cmd); !ok || msg.Reason != Escape || msg.ID != s.f.ID() {
		t.Errorf("esc sent %+v (%v), want a close for escape from %q", msg, ok, s.f.ID())
	}
	if got := s.focus.Current(); got != "btn" {
		t.Errorf("focus on %q after esc, want the button", got)
	}

	// If keys aren't routed through the root, HandleKey takes esc.
	s.f.Open()
	if ucmd, uused := s.f.HandleKey(tea.KeyPressMsg{Code: tea.KeyEscape}, s.ui.Frame()); !uused || s.f.IsOpen() {
		t.Fatalf("HandleKey with esc: used %v, float open %v", uused, s.f.IsOpen())
	} else if msg, _ := closed(ucmd); msg.Reason != Escape {
		t.Errorf("HandleKey with esc sent %+v", msg)
	}

	// When the owner closes the float, the focus goes back too.
	s.f.Open()
	s.focus.Set("item-one")
	if msg, _ := closed(s.f.Close()); msg.Reason != Closed || s.focus.Current() != "btn" {
		t.Errorf("Close sent %+v, and left the focus on %q", msg, s.focus.Current())
	}
}

func TestFocusLeft(t *testing.T) {
	t.Parallel()

	s := newScene(4, 2, menu("one", "two"))
	update := func() tea.Cmd {
		cmd, _ := s.f.Update(nil, s.ui.Frame())
		return cmd
	}
	s.render(30, 10)
	s.focus.Set("btn")
	s.f.Open()

	// Before the float is drawn, the focus moves onto its first item,
	// which the frame doesn't have. The next frame decides whether that
	// is outside.
	s.focus.Set("item-one")
	if update() != nil || !s.f.IsOpen() {
		t.Fatal("the focus moving onto an item before the float was drawn closed it")
	}
	s.render(30, 10)

	// Tab goes through the float's items, and then out of the float. That
	// closes the float, and leaves the focus where tab took it.
	s.ui.Key(tea.KeyPressMsg{Code: tea.KeyTab})
	if update() != nil || !s.focus.Is("item-two") {
		t.Fatalf("tab inside the float: open %v, focus on %q", s.f.IsOpen(), s.focus.Current())
	}
	s.render(30, 10)
	s.ui.Key(tea.KeyPressMsg{Code: tea.KeyTab})
	msg, ok := closed(update())
	if !ok || msg.Reason != FocusLeft || s.f.IsOpen() || !s.focus.Is("other") {
		t.Fatalf("tab out of the float: sent %+v (%v), open %v, focus on %q", msg, ok, s.f.IsOpen(), s.focus.Current())
	}

	// The focus can go back to what opened the float without closing it.
	s.focus.Set("btn")
	s.f.Open()
	s.render(30, 10)
	s.focus.Set("item-one")
	update()
	s.focus.Set("btn")
	if update() != nil || !s.f.IsOpen() {
		t.Error("the focus back on the button closed the float")
	}

	// The float also closes when the program moves the focus.
	s.focus.Set("other")
	if msg, ok = closed(update()); !ok || msg.Reason != FocusLeft || s.f.IsOpen() {
		t.Errorf("the focus set elsewhere: sent %+v (%v), open %v", msg, ok, s.f.IsOpen())
	}

	// A layout that is only solved, for example to get a size, doesn't draw
	// the float. The focus on its first item still waits for a frame.
	s.focus.Set("btn")
	s.f.Open()
	bloom.Solve(30, 10, s.layout())
	s.focus.Set("item-one")
	if update() != nil || !s.f.IsOpen() {
		t.Error("the focus moving onto an item of a float only solved closed it")
	}
	s.render(30, 10)
	update()
	s.f.Close()

	// Once the float is drawn, a node that no frame has shown yet, such as
	// one in a dialog that just opened, is outside it.
	s.focus.Set("btn")
	s.f.Open()
	s.render(30, 10)
	s.focus.Set("dialog-field")
	if msg, ok = closed(update()); !ok || msg.Reason != FocusLeft {
		t.Errorf("the focus moving onto a node not drawn yet sent %+v (%v)", msg, ok)
	}

	// Before the float is drawn, moving the focus onto a node that the frame
	// has outside the float closes it.
	s.focus.Set("btn")
	s.f.Open()
	s.focus.Set("other")
	if msg, ok = closed(update()); !ok || msg.Reason != FocusLeft {
		t.Errorf("the focus moving out before the float was drawn sent %+v (%v)", msg, ok)
	}
}

func TestOnDismissFocusLeft(t *testing.T) {
	t.Parallel()

	s := newScene(4, 2, menu("one", "two"))
	var asked []Reason
	s.f.OnDismiss(func(r Reason) bool { asked = append(asked, r); return false })
	s.render(30, 10)
	s.focus.Set("btn")
	s.f.Open()
	s.render(30, 10)
	s.focus.Set("other")
	// fn is asked once, and not again until the focus moves again.
	for range 2 {
		if cmd, _ := s.f.Update(nil, s.ui.Frame()); cmd != nil || !s.f.IsOpen() {
			t.Fatal("OnDismiss didn't keep the float open as the focus left")
		}
	}
	if want := []Reason{FocusLeft}; !slices.Equal(asked, want) {
		t.Errorf("OnDismiss asked about %v, want %v once", asked, want)
	}
}

func TestAnchorGone(t *testing.T) {
	t.Parallel()

	ui := bloom.New()
	f := New(nil, "line-2").Styles(still()).Side(bloom.Right, bloom.Start)
	lines := make([]bloom.Child, 6)
	for i := range lines {
		lines[i] = bloom.Text(fmt.Sprintf("line %d", i)).ID(bloom.ID(fmt.Sprintf("line-%d", i)))
	}
	layout := func(offset int) bloom.Child {
		var layers []bloom.LayerNode
		if f.IsOpen() {
			layers = append(layers, f.Layer(bloom.Text("note")))
		}
		return bloom.Overlay(bloom.Column(bloom.Fixed(3, bloom.Scroll(bloom.Column(lines...), offset))), layers...)
	}

	f.Open()
	// A frame drawn before the float's layer is in one must not count as its
	// anchor being gone.
	ui.Render(30, 10, layout(0))
	if cmd, _ := f.Update(nil, ui.Frame()); cmd != nil || !f.IsOpen() {
		t.Fatal("closed on the first frame")
	}
	ui.Render(30, 10, layout(1))
	f.Update(nil, ui.Frame())
	ui.Render(30, 10, layout(3))
	cmd, _ := f.Update(nil, ui.Frame())
	if msg, ok := closed(cmd); f.IsOpen() || !ok || msg.Reason != AnchorGone {
		t.Fatalf("anchor scrolled away: open %v, sent %+v (%v)", f.IsOpen(), msg, ok)
	}
}

func TestOnDismiss(t *testing.T) {
	t.Parallel()

	s := newScene(4, 2, menu("one", "two"))
	var asked []Reason
	keep := true
	s.f.OnDismiss(func(r Reason) bool {
		asked = append(asked, r)
		return !keep
	})
	s.render(30, 10)
	s.focus.Set("btn")
	s.f.Open()
	s.render(30, 10)
	s.focus.Set("item-two")
	s.render(30, 10)

	// When fn keeps the float open, esc is still used, sends nothing, and
	// leaves the focus where it is.
	cmd, used := s.ui.Key(tea.KeyPressMsg{Code: tea.KeyEscape})
	if _, sent := closed(cmd); !used || sent || !s.f.IsOpen() {
		t.Fatalf("esc kept open: used %v, sent a close %v, open %v", used, sent, s.f.IsOpen())
	}
	if got := s.focus.Current(); got != "item-two" {
		t.Errorf("focus on %q after esc kept the float open, want it left", got)
	}
	if _, uused := s.f.HandleKey(tea.KeyPressMsg{Code: tea.KeyEscape}, s.ui.Frame()); !uused || !s.f.IsOpen() {
		t.Errorf("HandleKey with esc kept open: used %v, open %v", uused, s.f.IsOpen())
	}
	if _, sent := closed(s.click(1, 0)); sent || !s.f.IsOpen() {
		t.Errorf("a click outside closed a float kept open")
	}
	if want := []Reason{Escape, Escape, ClickOutside}; !slices.Equal(asked, want) {
		t.Errorf("OnDismiss asked about %v, want %v", asked, want)
	}

	// fn isn't asked when the owner closes the float.
	asked = nil
	if msg, ok := closed(s.f.Close()); !ok || msg.Reason != Closed || s.f.IsOpen() || asked != nil {
		t.Errorf("Close: sent %+v (%v), open %v, asked about %v", msg, ok, s.f.IsOpen(), asked)
	}

	// Once fn returns true, the next esc closes the float.
	keep = false
	s.f.Open()
	s.render(30, 10)
	ecmd, _ := s.f.HandleKey(tea.KeyPressMsg{Code: tea.KeyEscape}, s.ui.Frame())
	if msg, ok := closed(ecmd); !ok || msg.Reason != Escape || s.f.IsOpen() {
		t.Errorf("esc let go: sent %+v (%v), open %v", msg, ok, s.f.IsOpen())
	}
}

func TestOnDismissAnchorGone(t *testing.T) {
	t.Parallel()

	ui := bloom.New()
	f := New(nil, "line-0").Styles(still()).Side(bloom.Right, bloom.Start).
		OnDismiss(func(Reason) bool { return false })
	lines := make([]bloom.Child, 6)
	for i := range lines {
		lines[i] = bloom.Text(fmt.Sprintf("line %d", i)).ID(bloom.ID(fmt.Sprintf("line-%d", i)))
	}
	layout := func(offset int) bloom.Child {
		return bloom.Overlay(bloom.Column(bloom.Fixed(3, bloom.Scroll(bloom.Column(lines...), offset))), f.Layer(bloom.Text("note")))
	}
	f.Open()
	ui.Render(30, 10, layout(0))
	f.Update(nil, ui.Frame())
	ui.Render(30, 10, layout(3))
	gcmd, _ := f.Update(nil, ui.Frame())
	if msg, ok := closed(gcmd); !ok || msg.Reason != AnchorGone {
		t.Errorf("anchor gone with OnDismiss: sent %+v (%v), want a close", msg, ok)
	}
}

func TestMax(t *testing.T) {
	t.Parallel()

	help := bloom.Text("press enter to deploy the api to every region")
	s := newScene(4, 2, help)
	s.f.Max(16, 0).Open()
	got := ansi.Strip(s.render(30, 10))
	// The box's 2 borders leave 14 cells for the text, which wraps to
	// 4 lines.
	if r, _ := s.ui.Frame().Rect(s.f.ID()); r != image.Rect(4, 3, 20, 9) {
		t.Errorf("float at %v, want 16 wide, as tall as its text wraps to:\n%s", r, got)
	}

	// Short content keeps its own size.
	s = newScene(4, 2, bloom.Text("ok"))
	s.f.Max(16, 6).Open()
	s.render(30, 10)
	if r, _ := s.ui.Frame().Rect(s.f.ID()); r != image.Rect(4, 3, 8, 6) {
		t.Errorf("float at %v, want its natural size", r)
	}
}

// TestAnchorGoneGivesFocusBack checks what happens to the focus on an item
// of a float that is hidden with its anchor. It goes back to what had it
// when the float opened.
func TestAnchorGoneGivesFocusBack(t *testing.T) {
	t.Parallel()

	var fc bloom.Focus
	ui := bloom.New(bloom.WithFocus(&fc))
	f := New(nil, "line-2").Styles(still()).Side(bloom.Right, bloom.Start).Focus(&fc)
	lines := make([]bloom.Child, 6)
	for i := range lines {
		lines[i] = bloom.Text(fmt.Sprintf("line %d", i)).ID(bloom.ID(fmt.Sprintf("line-%d", i))).Focusable()
	}
	layout := func(offset int) bloom.Child {
		return bloom.Overlay(bloom.Column(bloom.Fixed(3, bloom.Scroll(bloom.Column(lines...), offset))),
			f.Layer(bloom.Text("note").ID("note").Focusable()))
	}
	fc.Set("line-2")
	f.Open()
	ui.Render(30, 10, layout(0))
	f.Update(nil, ui.Frame())
	fc.Set("note")
	ui.Render(30, 10, layout(3))
	if cmd, _ := f.Update(nil, ui.Frame()); cmd == nil || f.IsOpen() {
		t.Fatal("the float didn't close once its anchor scrolled away")
	}
	if got := fc.Current(); got != "line-2" {
		t.Errorf("focus on %q once the anchor scrolled away, want it back on line-2", got)
	}
}

// TestLongListScrolls checks a float with more rows than fit on either side
// of its anchor. It must be as tall as the room on the side with more, and a
// scrolled list in it must show the rows that fit.
func TestLongListScrolls(t *testing.T) {
	t.Parallel()

	rows := make([]bloom.Child, 30)
	for i := range rows {
		rows[i] = bloom.Text(fmt.Sprintf("row %02d", i))
	}
	s := newScene(4, 3, bloom.Scroll(bloom.Column(rows...), 0))
	s.f.Open()
	got := ansi.Strip(s.render(30, 10))
	// There are 6 rows below the button at row 3: the box's 2 lines and 4
	// rows of the list.
	if r, _ := s.ui.Frame().Rect(s.f.ID()); r != image.Rect(4, 4, 12, 10) {
		t.Errorf("float at %v, want below the button, 6 rows tall", r)
	}
	if !strings.Contains(got, "row 03") || strings.Contains(got, "row 04") {
		t.Errorf("the list didn't show its first 4 rows:\n%s", got)
	}
}

// TestLooks checks the float's variants against steep snapshots in a few
// sizes, in the default theme's 16 colors. To rewrite the snapshots, run it
// with UPDATE_SNAPSHOTS=true.
func TestLooks(t *testing.T) {
	t.Parallel()

	card := bloom.Column(bloom.Text("Deploy api"), bloom.Text("to prod-eu-1"))
	variants := []struct {
		name string
		set  func(f *Float)
	}{
		{"flush", func(*Float) {}},
		{"gap", func(f *Float) { f.Gap(1) }},
		{"arrow", func(f *Float) { f.Side(bloom.Bottom, bloom.Center).Gap(1).Arrow(true) }},
		{"right", func(f *Float) { f.Side(bloom.Right, bloom.Center).Arrow(true) }},
		{"triangle", func(f *Float) {
			st := still()
			st.Arrow = bloom.Arrow{Up: "▲", Down: "▼", Left: "◀", Right: "▶", Outside: true}
			f.Styles(st).Side(bloom.Bottom, bloom.Center).Gap(1).Arrow(true)
		}},
	}
	for _, v := range variants {
		for _, size := range []image.Point{{36, 12}, {24, 6}} {
			t.Run(fmt.Sprintf("%s-%dx%d", v.name, size.X, size.Y), func(t *testing.T) {
				t.Parallel()
				s := newScene(6, size.Y/2, card)
				v.set(s.f)
				s.f.Open()
				snapshot.RequireEqual(t, s.render(size.X, size.Y))
			})
		}
	}
}
