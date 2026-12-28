// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package toast

import (
	"strings"
	"testing"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// clock is the time a stack reads, which a test moves on.
type clock struct{ t time.Time }

func (c *clock) now() time.Time      { return c.t }
func (c *clock) add(d time.Duration) { c.t = c.t.Add(d) }

// still returns a theme for the tests at the given color depth. Its motion
// is off, so toasts come and go at once.
func still(depth style.Depth) *style.Theme {
	return style.New(style.Derive(style.Colors{}, depth), style.WithMotion(anim.Off))
}

// newStack returns a stack drawn as v, and the clock it reads.
func newStack(v Variant) (*Stack, *clock) {
	c := &clock{t: time.Unix(1_700_000_000, 0)}
	s := New(bloom.New()).Styles(StylesFor(still(style.Depth16), v))
	s.now = c.now
	return s, c
}

// titles returns the titles of the toasts that are shown, oldest first.
func titles(s *Stack) []string {
	var out []string
	for _, it := range s.shown() {
		out = append(out, it.t.title)
	}
	return out
}

// tick sends s the last tick it asked for, as when the tick's time comes.
func tick(s *Stack) {
	s.Update(tickMsg{s: s, gen: s.gen})
}

// screen returns the page with s's toasts over it, w by h cells,
// without styles.
func screen(r *bloom.Root, s *Stack, w, h int) string {
	return ansi.Strip(r.Render(w, h, s.Attach(bloom.Text("page"))))
}

func TestShowStacksNewestNearestTheEdge(t *testing.T) {
	t.Parallel()

	s, _ := newStack(Card)
	s.Show(Info("first"))
	s.Show(Success("second"))
	out := screen(bloom.New(), s, 50, 14)
	if a, b := strings.Index(out, "first"), strings.Index(out, "second"); a < 0 || b < a {
		t.Fatalf("at the bottom, the newest isn't below:\n%s", out)
	}
	s.Position(bloom.Start, bloom.Start)
	out = screen(bloom.New(), s, 50, 14)
	if a, b := strings.Index(out, "first"), strings.Index(out, "second"); b < 0 || a < b {
		t.Fatalf("at the top, the newest isn't above:\n%s", out)
	}
	if !strings.HasPrefix(strings.Split(out, "\n")[1], " ╭") {
		t.Fatalf("not in the top left corner:\n%s", out)
	}
}

func TestDuplicatesCountUp(t *testing.T) {
	t.Parallel()

	s, c := newStack(Card)
	s.Show(Error("Connection lost").Detail("retrying"))
	c.add(3 * time.Second)
	s.Show(Error("Connection lost").Detail("retrying"))
	s.Show(Error("Connection lost").Detail("retrying"))
	if s.Len() != 1 {
		t.Fatalf("%d toasts, want 1", s.Len())
	}
	if out := screen(bloom.New(), s, 50, 8); !strings.Contains(out, "Connection lost ×3") {
		t.Fatalf("no count:\n%s", out)
	}
	// Counting a toast up restarts its time.
	if left := s.items[0].remaining(c.now()); left != s.durations.Error {
		t.Fatalf("%v left, want %v", left, s.durations.Error)
	}
	// A toast that says something else is added.
	s.Show(Error("Connection lost").Detail("gave up"))
	if s.Len() != 2 {
		t.Fatalf("%d toasts, want 2", s.Len())
	}
}

func TestIDChangesInPlace(t *testing.T) {
	t.Parallel()

	s, _ := newStack(Card)
	s.Show(Loading("Publishing").ID("pub"))
	s.Show(Info("other"))
	if it := s.items[0]; it.spin == nil || it.total != 0 {
		t.Fatalf("a loading toast has a spinner and no countdown: %+v", it)
	}
	s.Show(Success("Published").ID("pub"))
	if got := titles(s); len(got) != 2 || got[0] != "Published" {
		t.Fatalf("titles %v, want the loading toast changed in place", got)
	}
	if it := s.items[0]; it.spin != nil || it.total != s.durations.Default {
		t.Fatalf("a settled toast has no spinner, and a countdown: %+v", it)
	}
}

func TestMaxDropsTheOldest(t *testing.T) {
	t.Parallel()

	s, _ := newStack(Card)
	s.Max(2)
	for _, n := range []string{"one", "two", "three"} {
		s.Show(Info(n))
	}
	s.Update(nil)
	if got := strings.Join(titles(s), ","); got != "two,three" {
		t.Fatalf("shown %q, want two,three", got)
	}

	// A loading toast was pushed out, and its promise settles while it's on
	// its way out. The result comes back as the newest toast, and the most
	// that can be shown still holds.
	cmd := s.Promise(Loading("Publishing"), func() Toast { return Success("Published") })
	s.Show(Info("four"))
	s.Show(Info("five"))
	batch := cmd().(tea.BatchMsg)
	s.Update(batch[len(batch)-1]())
	if got := strings.Join(titles(s), ","); got != "five,Published" {
		t.Fatalf("shown %q, want five,Published", got)
	}
}

func TestExpires(t *testing.T) {
	t.Parallel()

	s, c := newStack(Card)
	s.Max(0)
	s.Show(Info("info"))
	s.Show(Error("error"))
	s.Show(Info("with an action").Action("Undo", key.New("t.undo", "undo", "u"), nil))
	s.Show(Info("forever").Duration(-1))

	for _, step := range []struct {
		after time.Duration
		want  string
	}{
		{3 * time.Second, "info,error,with an action,forever"},
		{2 * time.Second, "error,with an action,forever"},
		{4 * time.Second, "with an action,forever"},
		{2 * time.Second, "forever"},
		{time.Hour, "forever"},
	} {
		c.add(step.after)
		tick(s)
		if got := strings.Join(titles(s), ","); got != step.want {
			t.Fatalf("shown %q, want %q", got, step.want)
		}
	}

	// Durations left at zero use Default.
	s, c = newStack(Card)
	s.Max(0).Durations(Durations{Default: 2 * time.Second})
	s.Show(Error("error"))
	s.Show(Info("with an action").Action("Undo", key.New("t.undo", "undo", "u"), nil))
	c.add(2 * time.Second)
	tick(s)
	if got := titles(s); len(got) != 0 {
		t.Fatalf("shown %q, want none", got)
	}
}

func TestPauses(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name          string
		pause, resume func(*Stack)
	}{
		{"hover", func(s *Stack) { s.setHover(true) }, func(s *Stack) { s.setHover(false) }},
		{"blur", func(s *Stack) { s.Update(tea.BlurMsg{}) }, func(s *Stack) { s.Update(tea.FocusMsg{}) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s, c := newStack(Card)
			s.Show(Info("info"))
			c.add(time.Second)
			tc.pause(s)
			if cmd := s.schedule(); cmd != nil {
				t.Fatal("a paused stack asks for ticks")
			}
			c.add(time.Minute)
			tick(s)
			if s.Len() != 1 {
				t.Fatal("expired while paused")
			}
			tc.resume(s)
			c.add(2900 * time.Millisecond)
			tick(s)
			if s.Len() != 1 {
				t.Fatal("expired too soon after it went on")
			}
			c.add(200 * time.Millisecond)
			tick(s)
			if s.Len() != 0 {
				t.Fatal("didn't expire")
			}
		})
	}
}

func TestPromise(t *testing.T) {
	t.Parallel()

	s, _ := newStack(Card)
	cmd := s.Promise(Loading("Publishing"), func() Toast { return Success("Published") })
	if got := titles(s); len(got) != 1 || got[0] != "Publishing" || !s.items[0].t.loading {
		t.Fatalf("shown %v, want the loading toast", got)
	}
	// The work is the batch's last command.
	batch, ok := cmd().(tea.BatchMsg)
	if !ok {
		t.Fatalf("not a batch: %T", cmd())
	}
	s.Update(batch[len(batch)-1]())
	if got := titles(s); len(got) != 1 || got[0] != "Published" || s.items[0].t.loading {
		t.Fatalf("shown %v, want the loading toast settled", got)
	}
}

// keyed returns a Root that routes keys with a focus, that focus, and a
// func that draws s over a page. The page has a focusable field, which has
// the focus.
func keyed(s *Stack) (*bloom.Root, *bloom.Focus, func() string) {
	f := &bloom.Focus{}
	r := bloom.New(bloom.WithFocus(f))
	s.Focus(f)
	f.Set("field")
	draw := func() string {
		page := bloom.Column(bloom.Fixed(1, bloom.Text("field").ID("field").Focusable()))
		return ansi.Strip(r.Render(60, 24, s.Attach(page)))
	}
	draw()
	return r, f, draw
}

func press(r *bloom.Root, k string) tea.Cmd {
	strokes, err := key.Parse(k)
	if err != nil {
		panic(err)
	}
	cmd, _ := r.Key(strokes[0].Msg())
	return cmd
}

// In a stack at the top, the newest toast is the top one, so the order that
// up and down follow is reversed.
func TestFocusKeysAtTheTop(t *testing.T) {
	t.Parallel()

	s, _ := newStack(Card)
	s.Position(bloom.End, bloom.Start)
	r, f, draw := keyed(s)
	s.Show(Info("one"))
	s.Show(Info("two"))
	draw()
	press(r, "alt+t")
	draw()
	press(r, "down")
	if !f.Is(s.cardID(s.items[0])) {
		t.Fatalf("down didn't move to the toast below, the older: %q", f.Current())
	}
	press(r, "up")
	if !f.Is(s.cardID(s.items[1])) {
		t.Fatalf("up didn't move to the toast above, the newer: %q", f.Current())
	}
}

func TestFocusKeys(t *testing.T) {
	t.Parallel()

	s, c := newStack(Card)
	r, f, draw := keyed(s)
	acted := 0
	s.Show(Info("one").Action("Open", key.New("t.open", "open", "o"), func() tea.Cmd { acted++; return nil }))
	s.Show(Info("two"))
	s.Show(Info("three"))
	draw()

	press(r, "alt+t")
	if !s.Focused() || !f.Is(s.cardID(s.items[2])) {
		t.Fatalf("alt+t didn't focus the newest: %q", f.Current())
	}
	draw()
	// The toasts' time is paused while the focus is in them.
	c.add(time.Hour)
	tick(s)
	if s.Len() != 3 {
		t.Fatal("expired while focused")
	}
	press(r, "up")
	draw()
	if !f.Is(s.cardID(s.items[1])) {
		t.Fatalf("up didn't move to the toast above: %q", f.Current())
	}
	if out := draw(); !strings.Contains(out, "┃ i two") {
		t.Fatalf("the focused toast isn't drawn heavy:\n%s", out)
	}
	// Dismissing a toast moves the focus to the next older one.
	press(r, "x")
	s.Update(nil)
	draw()
	if got := strings.Join(titles(s), ","); got != "one,three" || !f.Is(s.cardID(s.items[0])) {
		t.Fatalf("shown %q, focus %q: want one,three, on one", got, f.Current())
	}
	press(r, "enter")
	s.Update(nil)
	draw()
	if acted != 1 || s.Len() != 1 {
		t.Fatalf("enter ran %d actions, %d toasts left", acted, s.Len())
	}
	if !f.Is(s.cardID(s.items[0])) {
		t.Fatalf("the focus didn't move to the last toast: %q", f.Current())
	}
	press(r, "esc")
	draw()
	if s.Focused() || !f.Is("field") {
		t.Fatalf("esc didn't give the focus back: %q", f.Current())
	}
	// The focus also goes back when the last toast goes.
	press(r, "alt+t")
	draw()
	press(r, "x")
	s.Update(nil)
	draw()
	if s.Focused() || !f.Is("field") || s.Len() != 0 {
		t.Fatalf("the last toast going didn't give the focus back: %q", f.Current())
	}
}

func TestActionKeysWorkAnywhere(t *testing.T) {
	t.Parallel()

	s, _ := newStack(Card)
	r, f, draw := keyed(s)
	undo := key.New("t.undo", "undo", "u")
	var ran []string
	var dismissed []DismissedMsg
	s.Show(Neutral("Moved a").Action("Undo", undo, func() tea.Cmd { ran = append(ran, "a"); return nil }))
	s.Show(Neutral("Moved b").Action("Undo", undo, func() tea.Cmd { ran = append(ran, "b"); return nil }))
	draw()

	// The newest toast's action runs and dismisses it, wherever the
	// focus is.
	cmd := press(r, "u")
	if strings.Join(ran, ",") != "b" || !f.Is("field") {
		t.Fatalf("ran %v, focus %q", ran, f.Current())
	}
	for _, m := range run(cmd) {
		if d, ok := m.(DismissedMsg); ok {
			dismissed = append(dismissed, d)
		}
	}
	if len(dismissed) != 1 || dismissed[0].Reason != Acted {
		t.Fatalf("dismissed %+v, want one, acted", dismissed)
	}
	s.Update(nil)
	draw()
	press(r, "u")
	if strings.Join(ran, ",") != "b,a" {
		t.Fatalf("ran %v", ran)
	}
	s.Update(nil)
	draw()
	press(r, "u")
	if len(ran) != 2 {
		t.Fatalf("ran %v with no toast", ran)
	}
}

// run runs cmd and the commands in any batch it returns, and collects their
// messages. A tick among them blocks until its time comes.
func run(cmd tea.Cmd) []tea.Msg {
	if cmd == nil {
		return nil
	}
	m := cmd()
	b, ok := m.(tea.BatchMsg)
	if !ok {
		return []tea.Msg{m}
	}
	var out []tea.Msg
	for _, c := range b {
		out = append(out, run(c)...)
	}
	return out
}

func TestClear(t *testing.T) {
	t.Parallel()

	s, _ := newStack(Pill)
	s.Show(Info("a"))
	s.Show(Info("b").ID("b"))
	s.Dismiss("b")
	s.Update(nil)
	if got := strings.Join(titles(s), ","); got != "a" {
		t.Fatalf("shown %q, want a", got)
	}
	s.Clear()
	s.Update(nil)
	if s.Visible() {
		t.Fatal("cleared, but still visible")
	}
}
