// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package toast

import (
	"strconv"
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

// The toast pushed out is the oldest one that isn't in use and has no actions.
func TestMaxSparesToastsInUse(t *testing.T) {
	t.Parallel()

	retry := func(title string) Toast { return Error(title).Action("Retry", key.Binding{}, nil) }
	hover := func(at int) func(*Stack) { return func(s *Stack) { s.items[at].hovered = true } }
	for _, tc := range []struct {
		name  string
		max   int
		shown []Toast
		use   func(*Stack)
		want  string
	}{
		{"with an action", 2, []Toast{retry("one"), Info("two")}, nil, "one,new"},
		{"all with actions", 2, []Toast{retry("one"), retry("two")}, nil, "two,new"},
		{"hovered", 2, []Toast{Info("one"), Info("two")}, hover(0), "one,new"},
		{"hovered before an action", 2, []Toast{Info("one"), retry("two")}, hover(0), "one,new"},
		{"focused", 2, []Toast{Info("one"), Info("two")}, func(s *Stack) { s.Enter(); s.move(-1) }, "one,new"},
		{"no other", 1, []Toast{retry("one")}, hover(0), "new"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s, _ := newStack(Card)
			s.Max(tc.max).Focus(&bloom.Focus{})
			for _, o := range tc.shown {
				s.Show(o)
			}
			if tc.use != nil {
				tc.use(s)
			}
			s.Show(Info("new"))
			if got := strings.Join(titles(s), ","); got != tc.want {
				t.Fatalf("shown %q, want %q", got, tc.want)
			}
		})
	}
}

// queued returns a stack that shows two toasts at once, and was sent n,
// titled "1" and up.
func queued(n int) (*Stack, *clock) {
	s, c := newStack(Card)
	s.Max(2).Queue(true)
	for i := range n {
		s.Show(Info(strconv.Itoa(i + 1)))
	}
	return s, c
}

// wantQueue fails the test unless the titles of the toasts shown and of those
// that wait, oldest first, are as given.
func wantQueue(t *testing.T, s *Stack, shown, waiting string) {
	t.Helper()
	var wait []string
	for _, it := range s.waiting {
		wait = append(wait, it.t.title)
	}
	if a, b := strings.Join(titles(s), ","), strings.Join(wait, ","); a != shown || b != waiting {
		t.Fatalf("shown %q and waiting %q, want %q and %q", a, b, shown, waiting)
	}
	if s.Len() != len(titles(s)) || s.Waiting() != len(wait) {
		t.Fatalf("Len %d and Waiting %d, want %d and %d", s.Len(), s.Waiting(), len(titles(s)), len(wait))
	}
}

func TestQueue(t *testing.T) {
	t.Parallel()

	s, c := queued(5)
	wantQueue(t, s, "1,2", "3,4,5")
	if out := screen(bloom.New(), s, 50, 14); !strings.Contains(out, "+3 more") {
		t.Fatalf("no count of those waiting:\n%s", out)
	}

	// The time of a toast that waits starts when it's shown.
	c.add(3 * time.Second)
	s.Dismiss("")
	wantQueue(t, s, "2,3", "4,5")
	if left := s.items[len(s.items)-1].remaining(c.now()); left != s.durations.Default {
		t.Fatalf("%v left as it's shown, want %v", left, s.durations.Default)
	}
	c.add(time.Second)
	tick(s)
	wantQueue(t, s, "3,4", "5")
	c.add(3 * time.Second)
	tick(s)
	wantQueue(t, s, "4,5", "")
	if out := screen(bloom.New(), s, 50, 14); strings.Contains(out, "more") {
		t.Fatalf("a count with none waiting:\n%s", out)
	}
	c.add(time.Second)
	tick(s)
	wantQueue(t, s, "5", "")
	c.add(3 * time.Second)
	tick(s)
	wantQueue(t, s, "", "")
}

// Toasts that wait come in on their own after ones without a countdown, which
// leave no tick behind.
func TestQueueStartsTheTime(t *testing.T) {
	t.Parallel()

	s, c := newStack(Card)
	s.Max(1).Queue(true)
	s.Show(Info("sticky").ID("sticky").Duration(-1))
	s.Show(Info("next"))
	gen := s.gen
	s.Dismiss("sticky")
	wantQueue(t, s, "next", "")
	if s.gen == gen || s.items[len(s.items)-1].since.IsZero() {
		t.Fatal("the time of the toast that came in isn't running")
	}
	c.add(s.durations.Default)
	tick(s)
	wantQueue(t, s, "", "")
}

func TestQueueChangesWhileWaiting(t *testing.T) {
	t.Parallel()

	s, _ := queued(2)
	s.Show(Error("Connection lost"))
	s.Show(Loading("Publishing").ID("pub"))
	s.Show(Info("last"))

	// Repeats of a toast that waits, or that's shown, count it up.
	s.Show(Error("Connection lost"))
	s.Show(Info("1"))
	wantQueue(t, s, "1,2", "Connection lost,Publishing,last")
	if a, b := s.items[0].count, s.waiting[0].count; a != 2 || b != 2 {
		t.Fatalf("counts %d and %d, want 2 and 2", a, b)
	}
	// One with the ID of a toast that waits changes it in place.
	s.Show(Success("Published").ID("pub"))
	wantQueue(t, s, "1,2", "Connection lost,Published,last")

	s.Dismiss("")
	s.Dismiss("")
	wantQueue(t, s, "Connection lost,Published", "last")
	if out := screen(bloom.New(), s, 50, 14); !strings.Contains(out, "Connection lost ×2") || !strings.Contains(out, "✓ Published") {
		t.Fatalf("not shown as changed:\n%s", out)
	}
	if it := s.items[len(s.items)-1]; it.spin != nil || it.total != s.durations.Default {
		t.Fatalf("a settled toast has no spinner, and a countdown: %+v", it)
	}
}

// A toast on its way out isn't brought back past the most shown. One with its
// ID waits as any other does.
func TestQueueAfterLeaving(t *testing.T) {
	t.Parallel()

	s := New(bloom.New()).Max(1).Queue(true)
	s.Show(Info("one").ID("a"))
	s.Show(Info("two"))
	s.Dismiss("a")
	wantQueue(t, s, "two", "")
	if len(s.items) != 2 {
		t.Fatalf("%d toasts on screen, want one on its way out", len(s.items))
	}
	s.Show(Info("again").ID("a"))
	s.Show(Info("again").ID("a"))
	wantQueue(t, s, "two", "again")
	s.Dismiss("")
	wantQueue(t, s, "again", "")
	if got := s.items[len(s.items)-1].count; got != 2 {
		t.Fatalf("count %d, want 2", got)
	}
}

func TestQueueDismissAndClear(t *testing.T) {
	t.Parallel()

	s, _ := queued(3)
	s.Show(Info("4").ID("four"))
	msgs := run(s.Dismiss("four"))
	if len(msgs) != 1 || msgs[0] != (DismissedMsg{ID: "four", Reason: Dismissed}) {
		t.Fatalf("got %+v, want the toast dismissed", msgs)
	}
	wantQueue(t, s, "1,2", "3")
	msgs = run(s.Clear())
	if len(msgs) != 3 {
		t.Fatalf("got %+v, want three toasts dismissed", msgs)
	}
	wantQueue(t, s, "", "")
}

// Toasts that wait come in once there's room for more.
func TestQueueMaxChanges(t *testing.T) {
	t.Parallel()

	s, _ := queued(5)
	s.Max(3)
	s.Update(nil)
	wantQueue(t, s, "1,2,3", "4,5")
	// None is pushed out if fewer are allowed.
	s.Max(1)
	s.Update(nil)
	wantQueue(t, s, "1,2,3", "4,5")
	s.Max(0)
	s.Update(nil)
	wantQueue(t, s, "1,2,3,4,5", "")
}

// The focus stays in the stack as long as toasts wait, so the user can go
// through all of them with one key.
func TestQueueFocus(t *testing.T) {
	t.Parallel()

	s, _ := queued(0)
	s.Max(1)
	r, f, draw := keyed(s)
	ran := ""
	for _, n := range []string{"a", "b", "c"} {
		s.Show(Info(n).Action("Open", key.New("t.open", "open", "o"), func() tea.Cmd { ran += n; return nil }))
	}
	draw()
	press(r, "alt+t")
	for _, n := range []string{"a", "b", "c"} {
		draw()
		if it, _ := s.focused(); it == nil || it.t.title != n {
			t.Fatalf("%q doesn't have the focus: %q", n, f.Current())
		}
		press(r, "enter")
		s.Update(nil)
	}
	draw()
	if ran != "abc" || s.Focused() || !f.Is("field") {
		t.Fatalf("ran %q, focus %q: want abc, and the focus given back", ran, f.Current())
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
