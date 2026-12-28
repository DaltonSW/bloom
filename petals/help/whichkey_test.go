// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package help

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/feedback"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"getsteep.dev/steep"
	"getsteep.dev/steep/reel"
	"getsteep.dev/steep/snapshot"
)

// whichApp is a small app like an editor, with "space" as its leader key.
// "space" opens groups of git and window keys, and the focused buffer has
// its own "g" keys.
type whichApp struct {
	ui    *bloom.Root
	w, h  int
	focus bloom.Focus
	which *WhichKey
	ran   []string
	dirty bool // whether the buffer has changes, which git commit needs
	keys  []key.Binding
	buf   []key.Binding
}

func newWhichApp(sc style.Scope, shape Shape) *whichApp {
	a := &whichApp{dirty: true}
	a.ui = bloom.New(bloom.WithFocus(&a.focus), bloom.WithTooltips(bloom.Tooltips{Delay: time.Millisecond}))
	st := WhichKeyStylesFor(sc, shape)
	st.Open, st.Close = style.Transition{}, style.Transition{} // at once
	a.which = NewWhichKey(a.ui).Styles(st).Delay(0).
		Group("space w", "window").
		Near(a.focus.Current)
	a.keys = []key.Binding{
		key.New("files.find", "find file", "space f"),
		key.New("files.recent", "recent files", "space r"),
		key.New("git.status", "status", "space g s"),
		key.New("git.commit", "commit", "space g c"),
		key.New("git.push", "push", "space g p"),
		key.New("git.blame", "blame line", "space g b l"),
		key.New("window.split", "split", "space w v"),
		key.New("window.close", "close", "space w q"),
		key.New("app.quit", "quit", "space q", "ctrl+q"),
		key.New("app.Quit", "quit all", "space Q"),
	}
	a.buf = []key.Binding{
		key.New("buffer.top", "first line", "g g"),
		key.New("buffer.end", "last line", "g e"),
		key.New("buffer.goto", "go to line", "g"),
	}
	a.focus.Set("buffer")
	return a
}

func (a *whichApp) do(id string) func() tea.Cmd {
	return func() tea.Cmd { a.ran = append(a.ran, id); return nil }
}

func (a *whichApp) layout() bloom.Child {
	var hs, bs []key.Handler
	for _, b := range a.keys {
		h := key.Do(b, a.do(b.ID))
		if b.ID == "git.commit" {
			h = h.When(func() bool { return a.dirty })
		}
		hs = append(hs, h)
	}
	for _, b := range a.buf {
		bs = append(bs, key.Do(b, a.do(b.ID)))
	}
	buffer := bloom.Text("package main\n\nfunc main() {}").ID("buffer").Focusable().Keys(bs...)
	return a.which.Attach(bloom.Box(lipgloss.NewStyle(), bloom.Column(bloom.Fill(buffer))).ID("app").Keys(hs...))
}

func (a *whichApp) Init() tea.Cmd { return nil }

func (a *whichApp) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd := a.ui.Update(msg)
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.w, a.h = msg.Width, msg.Height
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			return a, tea.Quit
		}
	}
	return a, cmd
}

func (a *whichApp) View() tea.View {
	ran := "ran: -"
	if len(a.ran) > 0 {
		ran = "ran: " + strings.Join(a.ran, " ")
	}
	return a.ui.ViewSize(a.w, a.h, bloom.Column(bloom.Fill(a.layout()), bloom.Fixed(1, bloom.Text(ran))))
}

// render draws the app at w by h, twice, so that the bindings it reads are
// those of a frame already drawn.
func (a *whichApp) render(w, h int) string {
	a.ui.Render(w, h, a.layout())
	return a.ui.Render(w, h, a.layout())
}

// press gives the app each key, as its Update would. It draws the app before
// each one.
func (a *whichApp) press(w, h int, keys ...string) {
	for _, k := range keys {
		a.render(w, h)
		st, _ := key.Parse(k)
		a.ui.Key(st[0].Msg())
	}
}

func TestWhichKeyEntries(t *testing.T) {
	t.Parallel()
	a := newWhichApp(style.Default().Scope, Sheet)
	a.render(60, 12)
	a.ui.SetPending("space")
	a.render(60, 12)

	entries, self := a.which.Entries(a.ui.Bindings(), "space")
	if self != nil {
		t.Errorf("a binding on space itself: %q", self.ID)
	}
	var got []string
	for _, e := range entries {
		s := e.Key + " "
		if e.IsGroup() {
			s += fmt.Sprintf("+%s(%d)", e.Group, e.Size)
		} else {
			s += e.Hint.ID
		}
		got = append(got, s)
	}
	want := []string{"f files.find", "g +git(4)", "q app.quit", "Q app.Quit", "r files.recent", "w +window(2)"}
	if !slices.Equal(got, want) {
		t.Errorf("entries\n got %q\nwant %q", got, want)
	}

	// A group with one binding is named for that binding's label. An
	// inactive binding is unavailable.
	a.dirty = false
	a.render(60, 12)
	entries, _ = a.which.Entries(a.ui.Bindings(), "space g")
	for _, e := range entries {
		switch e.Key {
		case "b":
			if e.Group != "blame line" || e.Size != 1 {
				t.Errorf("b: group %q of %d", e.Group, e.Size)
			}
		case "c":
			if e.Hint.Status != feedback.Unavailable {
				t.Errorf("commit with nothing to commit: %v", e.Hint.Status)
			}
		}
	}

	// A binding on exactly the keys pressed so far is self, and the longer
	// sequences are still listed.
	entries, self = a.which.Entries(a.ui.Bindings(), "g")
	if self == nil || self.ID != "buffer.goto" {
		t.Errorf("self = %v, want buffer.goto", self)
	}
	if len(entries) != 2 || entries[0].Key != "e" || entries[1].Key != "g" {
		t.Errorf("entries after g: %v", entries)
	}
}

func TestWhichKeyGroupFirst(t *testing.T) {
	t.Parallel()
	a := newWhichApp(style.Default().Scope, Columns)
	a.render(60, 12)
	entries, _ := a.which.Entries(a.ui.Bindings(), "space")
	var got []string
	for _, e := range entries {
		got = append(got, e.Key)
	}
	if want := []string{"g", "w", "f", "q", "Q", "r"}; !slices.Equal(got, want) {
		t.Errorf("keys %q, want %q", got, want)
	}
}

func TestWhichKeyKeys(t *testing.T) {
	t.Parallel()
	a := newWhichApp(style.Default().Scope, Sheet)
	const w, h = 72, 12

	a.press(w, h, "space")
	if !a.which.IsOpen() {
		t.Fatal("not open after space")
	}
	s := strip(a.render(w, h))
	for _, want := range []string{"space", "+git", "find file", "esc cancel"} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q:\n%s", want, s)
		}
	}
	a.press(w, h, "g")
	s = strip(a.render(w, h))
	if !strings.Contains(s, "space › g") || !strings.Contains(s, "backspace back") {
		t.Errorf("not in git:\n%s", s)
	}
	a.press(w, h, "backspace")
	if p := a.ui.Pending(); p != "space" {
		t.Errorf("back left %q", p)
	}
	a.press(w, h, "g", "p")
	if a.which.IsOpen() || !slices.Equal(a.ran, []string{"git.push"}) {
		t.Errorf("open %v, ran %q", a.which.IsOpen(), a.ran)
	}
	a.press(w, h, "space", "esc")
	if a.which.IsOpen() {
		t.Error("open after esc")
	}
}

// TestWhichKeyDelay checks that the which-key waits for its delay, and that
// ? opens it at once.
func TestWhichKeyDelay(t *testing.T) {
	t.Parallel()
	a := newWhichApp(style.Default().Scope, Sheet)
	a.which.Delay(time.Hour)
	a.press(60, 12, "space")
	if a.which.IsOpen() {
		t.Fatal("open before the delay")
	}
	a.press(60, 12, "?")
	if !a.which.IsOpen() || a.ui.Pending() != "space" {
		t.Fatalf("? didn't open it: pending %q", a.ui.Pending())
	}
}

// driveWhich runs a with steep in a 72×14 terminal. It quits the program
// when the test ends.
func driveWhich(t *testing.T, a *whichApp) *steep.Harness {
	t.Helper()
	h := steep.NewHarness(t, a, steep.WithWindowSize(72, 14), steep.WithTimeout(5*time.Second))
	t.Cleanup(func() { h.QuitProgram() })
	return h
}

// TestWhichKeyMouse checks that the which-key opens after its delay. A click
// on a group opens it, a click on a crumb goes back to it, and a click on an
// entry runs it.
func TestWhichKeyMouse(t *testing.T) {
	t.Parallel()
	a := newWhichApp(style.Default().Scope, Sheet)
	a.which.Delay(20 * time.Millisecond)
	h := driveWhich(t, a)
	h.Wait("package main")
	h.Key("space").Wait("+git")
	h.Locate(reel.Contains("+git")).LeftClick()
	h.Wait("space › g").Wait("blame line")
	h.Locate(reel.Contains("space")).LeftClick()
	h.WaitNot("space › g").Wait("+window")
	h.Locate(reel.Contains("find file")).LeftClick()
	h.WaitNot("+window").Wait("ran: files.find")

	// A click outside closes the which-key.
	h.Key("space").Wait("+git")
	h.LeftClick(0, 0)
	h.WaitNot("+git")
	h.Key("g").Key("e").Wait("ran: files.find buffer.end")
}

func TestWhichKeyFrames(t *testing.T) {
	t.Parallel()
	for depth, sc := range depths() {
		for _, shape := range []struct {
			name  string
			shape Shape
		}{{"sheet", Sheet}, {"popup", Popup}, {"columns", Columns}} {
			for _, tc := range []struct {
				name string
				w, h int
				keys []string
			}{
				{name: "wide", w: 72, h: 14, keys: []string{"space"}},
				{name: "narrow", w: 30, h: 14, keys: []string{"space"}},
				{name: "short", w: 30, h: 7, keys: []string{"space"}},
				{name: "group", w: 72, h: 14, keys: []string{"space", "g"}},
				{name: "self", w: 72, h: 14, keys: []string{"g"}},
			} {
				t.Run(fmt.Sprintf("%s-%s-%s", depth, shape.name, tc.name), func(t *testing.T) {
					t.Parallel()
					a := newWhichApp(sc, shape.shape)
					a.dirty = false
					a.press(tc.w, tc.h, tc.keys...)
					snapshot.RequireEqual(t, a.render(tc.w, tc.h))
				})
			}
		}
	}
}
