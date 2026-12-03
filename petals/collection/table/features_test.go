// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package table

import (
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/style"
	tea "charm.land/bubbletea/v2"
)

func byRegion(s *svc) string { return s.Region }

func TestFold(t *testing.T) {
	t.Parallel()

	m := newTable().GroupBy(byRegion).Footer(true)
	u := newUI(t, m, 60, 14)
	// z on a row folds its group, onto its heading; the footer still counts
	// the rows inside.
	u.keys("z")
	screen := u.draw()
	if g, ok := m.onHeading(); !ok || g != "eu-west" || !m.Folded("eu-west") {
		t.Fatalf("cursor on %q, folded %v; want eu-west's heading, folded", g, m.Folded("eu-west"))
	}
	if strings.Contains(screen, "billing-worker") || !strings.Contains(screen, "▸ eu-west · 3") ||
		!strings.Contains(screen, "6 rows") || !strings.Contains(screen, "Σ 247%") {
		t.Fatalf("eu-west isn't folded, or the footer lost its rows:\n%s", screen)
	}
	// Right on the heading shows its rows, and left folds it again; enter
	// toggles it.
	u.keys("right")
	if m.Folded("eu-west") || !strings.Contains(u.draw(), "billing-worker") {
		t.Fatalf("right didn't show eu-west's rows:\n%s", u.draw())
	}
	u.keys("left")
	if !m.Folded("eu-west") {
		t.Fatal("left didn't fold eu-west")
	}
	u.keys("enter")
	if m.Folded("eu-west") {
		t.Fatal("enter didn't show eu-west's rows")
	}
	// Z folds them all, and again shows them all.
	u.keys("Z")
	if got := names(m); len(got) != 0 {
		t.Fatalf("Z left rows shown: %v", got)
	}
	u.keys("Z")
	if got := names(m); len(got) != 6 {
		t.Fatalf("Z again showed %v", got)
	}
	// A click on a heading folds it.
	x, y := at(u.draw(), "us-east · 2")
	u.click(x, y)
	if !m.Folded("us-east") || strings.Contains(u.draw(), "auth-service") {
		t.Fatalf("a click didn't fold us-east:\n%s", u.draw())
	}
	// A second click straight after shows its rows again, with a selection
	// of many too, where two clicks are also the rows' double click.
	m.Selection(SelectMultiple)
	x, y = at(u.draw(), "us-east · 2")
	u.click(x, y)
	if m.Folded("us-east") {
		t.Fatalf("a second click didn't show us-east's rows:\n%s", u.draw())
	}
	u.click(x, y)
	if !m.Folded("us-east") {
		t.Fatalf("a third click didn't fold us-east:\n%s", u.draw())
	}
	// The filter shows the rows it matches in a folded group, under their
	// heading.
	m.Filter("notif")
	if got := names(m); !slices.Equal(got, []string{"notifier"}) {
		t.Fatalf("filter shows %v, want notifier", got)
	}
	m.ClearFilter()
	// Folded stays folded as the rows are given again.
	m.SetRows(svcs())
	if !m.Folded("us-east") || slices.Contains(names(m), "auth-service") {
		t.Fatalf("us-east unfolded with new rows: %v", names(m))
	}
}

func TestFoldKeysOnly(t *testing.T) {
	t.Parallel()

	// Left and right on a heading are the table's: the rows' own, which
	// expand and collapse, are off, and so out of the help.
	m := newTable().GroupBy(byRegion)
	u := newUI(t, m, 60, 14)
	u.keys("up")
	for _, sc := range u.root.Bindings() {
		for _, b := range sc.Bindings {
			if (b.ID == "collection.expand" || b.ID == "collection.collapse") && b.Enabled() {
				t.Fatalf("%s is on", b.ID)
			}
		}
	}
}

func TestFoldBeforeGroups(t *testing.T) {
	t.Parallel()

	m := newTable().Fold("ap-south", true).GroupBy(byRegion)
	if got := names(m); slices.Contains(got, "search-index") || len(got) != 5 {
		t.Fatalf("ap-south isn't folded: %v", got)
	}
}

func TestMarkGroup(t *testing.T) {
	t.Parallel()

	var sel SelectMsg
	m := newTable().GroupBy(byRegion).Selection(SelectMultiple).
		OnSelect(func(msg SelectMsg) tea.Cmd { sel = msg; return nil })
	u := newUI(t, m, 60, 14)
	// Space on a heading marks its rows, which is all that's counted.
	u.keys("up")
	if g, ok := m.onHeading(); !ok || g != "eu-west" {
		r, _ := m.Collection().Cursor()
		t.Fatalf("cursor on %q, want eu-west's heading", r.Key)
	}
	u.keys("space")
	want := []string{"api-gateway", "billing-worker", "ledger-sync"}
	if got := m.Selected(); !slices.Equal(got, want) {
		t.Fatalf("selected %v, want %v", got, want)
	}
	if !slices.Equal(sel.Keys, want) {
		t.Fatalf("OnSelect had %v, want %v", sel.Keys, want)
	}
	if screen := u.draw(); !strings.Contains(screen, "3 selected") || !strings.Contains(screen, "■  ▾ eu-west") {
		t.Fatalf("not 3 selected, with the heading marked:\n%s", screen)
	}
	// One of them unmarked leaves the heading partly marked.
	u.keys("down", "space")
	if screen := u.draw(); !strings.Contains(screen, "▪  ▾ eu-west") || !strings.Contains(screen, "2 selected") {
		t.Fatalf("heading not partly marked:\n%s", screen)
	}
}

func TestMeasure(t *testing.T) {
	t.Parallel()

	rows := big(10)
	rows[9].Name = strings.Repeat("x", 40) // past a sample of 5
	m := New(columns()...).Key(func(s *svc) string { return s.Name }).Measure(5).SetRows(rows)
	if w := m.natural[0]; w >= 40 {
		t.Fatalf("measured %d from 5 rows, want the 10th left out", w)
	}
	m.Measure(0)
	if w := m.natural[0]; w != 40 {
		t.Fatalf("measured %d from every row, want 40", w)
	}
}

func TestJoined(t *testing.T) {
	t.Parallel()

	sc := style.Default().Scope
	m := newTable().Styles(Joined(Boxed(Ruled(DefaultStyles(sc)), sc))).Footer(true)
	lines := strings.Split(newUI(t, m, 60, 14).draw(), "\n")
	top, head, foot := lines[0], lines[2], lines[len(lines)-3]
	if !strings.Contains(top, "┬") || !strings.HasPrefix(head, "├") || !strings.HasSuffix(head, "┤") ||
		!strings.HasPrefix(foot, "├") || !strings.Contains(foot, "┴") {
		t.Fatalf("lines not joined to the box:\n%s", strings.Join(lines, "\n"))
	}
	// The lines between columns run on down under the rows to the footer.
	if under := lines[len(lines)-4]; strings.Count(under, "│") < 4 {
		t.Fatalf("lines stop under the rows: %q", under)
	}

	// Without Joined, the box stays as it is.
	m.Styles(Boxed(Ruled(DefaultStyles(sc)), sc))
	if screen := newUI(t, m, 60, 14).draw(); strings.ContainsAny(screen, "├┤┬") {
		t.Fatalf("joined without Joined:\n%s", screen)
	}
}

// clock is a clock a test moves on.
type clock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *clock) add(d time.Duration) {
	c.mu.Lock()
	c.now = c.now.Add(d)
	c.mu.Unlock()
}

func TestShimmer(t *testing.T) {
	t.Parallel()

	if !anim.Animates() {
		t.Skip("motion is off")
	}
	c := &clock{now: time.Unix(0, 0)}
	m := New(columns()...).Footer(true).Styles(Shimmering(DefaultStyles(style.Default().Scope)))
	m.shimmer = anim.NewTicker(anim.FPS(20), anim.Clock(c.Now))
	u := newUI(t, m, 50, 8)
	cmd := m.Loading(true)
	if cmd == nil {
		t.Fatal("no command to shimmer")
	}
	if strings.Contains(u.draw(), "▒") {
		t.Fatal("shining before a frame")
	}
	// A frame on, the band has come in from the left.
	c.add(400 * time.Millisecond)
	next, used := m.Update(cmd(), nil)
	if !used || next == nil {
		t.Fatal("the frame wasn't taken, or asked for no next")
	}
	if screen := u.draw(); !strings.Contains(screen, "▒") {
		t.Fatalf("no shine:\n%s", screen)
	}
	// With rows, it stops.
	m.SetRows(svcs())
	c.add(50 * time.Millisecond)
	if last, _ := m.Update(next(), nil); last != nil {
		t.Fatal("still shimmering with rows")
	}
}

func TestContext(t *testing.T) {
	t.Parallel()

	var got []ContextMsg[*svc]
	m := newTable().GroupBy(byRegion).Footer(true).OnContext(func(msg ContextMsg[*svc]) tea.Cmd {
		got = append(got, msg)
		return nil
	})
	u := newUI(t, m, 60, 16)
	last := func(target Target) ContextMsg[*svc] {
		t.Helper()
		if len(got) == 0 || got[len(got)-1].Target != target {
			t.Fatalf("got %+v, want target %d", got, target)
		}
		return got[len(got)-1]
	}

	screen := u.draw()
	x, y := at(screen, "STATUS")
	u.rightClick(x, y)
	if e := last(TargetHeader); e.Column != 1 || e.Key != "" || e.X != x || e.Y != y {
		t.Fatalf("header: %+v", e)
	}
	x, y = at(screen, "ledger-sync")
	u.rightClick(x, y)
	if e := last(TargetRow); e.Key != "ledger-sync" || e.Group != "eu-west" || cursorKey(m) != "ledger-sync" {
		t.Fatalf("row: %+v, cursor on %q", e, cursorKey(m))
	}
	x, y = at(screen, "us-east · 2")
	u.rightClick(x, y)
	if e := last(TargetGroup); e.Group != "us-east" || e.Key != "" {
		t.Fatalf("group: %+v", e)
	}
	x, y = at(screen, "Σ 247%")
	u.rightClick(x, y)
	if e := last(TargetFooter); e.Column != 4 {
		t.Fatalf("footer: %+v", e)
	}
	x, y = at(screen, "6 rows")
	u.rightClick(x, y-3) // the room under the rows
	last(TargetEmpty)

	// With a cell cursor, a right click on a cell moves the cursor to it.
	m.Cursor(CursorCell)
	x, y = at(u.draw(), "joel")
	u.rightClick(x, y)
	if e := last(TargetCell); e.Key != "auth-service" || e.Column != 2 || m.CursorColumn() != 2 {
		t.Fatalf("cell: %+v, column %d", e, m.CursorColumn())
	}
	// The key asks for the menu of the cell under the cursor, under it,
	// from the start of the cell: its pad, before the text.
	u.keys("shift+f10")
	if e := last(TargetCell); e.Key != "auth-service" || e.Column != 2 || e.X != x-1 || e.Y != y+1 {
		t.Fatalf("key: %+v, want under %d,%d", e, x-1, y)
	}

	// Without OnContext, a right click goes on.
	m.OnContext(nil)
	n := len(got)
	u.rightClick(x, y)
	u.keys("shift+f10")
	if len(got) != n {
		t.Fatalf("context without OnContext: %+v", got[n:])
	}
}

func TestScrollbar(t *testing.T) {
	t.Parallel()

	sc := style.Default().Scope
	m := New(columns()...).Key(func(s *svc) string { return s.Name }).SetRows(big(8)).Footer(true).
		Styles(Joined(Boxed(Ruled(DefaultStyles(sc)), sc)))
	u := newUI(t, m, 50, 10)
	// right is the last cell of each line, where the bar is on the border.
	right := func() []string {
		lines := strings.Split(u.draw(), "\n")
		out := make([]string, len(lines))
		for i, line := range lines {
			r := []rune(line)
			out[i] = string(r[len(r)-1])
		}
		return out
	}
	// The bar's on the border beside the rows, lines 3 to 6, and not by the
	// header or the footer.
	want := []string{"╮", "│", "┤", "┃", "┃", "│", "│", "┤", "│", "╯"}
	if got := right(); !slices.Equal(got, want) {
		t.Fatalf("right border %q, want %q:\n%s", got, want, u.draw())
	}

	// Where it's scrolled to is the program's to read, and set.
	v, ok := m.Scrolled(u.root.Frame())
	if !ok || v.First != 0 || v.Visible != 4 || v.Count != 8 {
		t.Fatalf("scrolled %+v, %v; want the first 4 of 8", v, ok)
	}
	m.ScrollTo(4, u.root.Frame())
	want = []string{"╮", "│", "┤", "│", "│", "┃", "┃", "┤", "│", "╯"}
	if got := right(); !slices.Equal(got, want) {
		t.Fatalf("scrolled to the end, right border %q, want %q:\n%s", got, want, u.draw())
	}
	if end, _ := m.Scrolled(u.root.Frame()); end.First != 4 || cursorKey(m) != "service-4" {
		t.Fatalf("scrolled %+v, cursor on %q; want from 4, the cursor along", end, cursorKey(m))
	}

	// Hidden, it's the program's to place.
	m.HideScrollbar(true)
	if strings.Contains(u.draw(), "┃") {
		t.Fatalf("a scrollbar while hidden:\n%s", u.draw())
	}
}

func TestFooterOptional(t *testing.T) {
	t.Parallel()

	// CPU has a footer of its own, so it shows until told otherwise.
	m := newTable()
	if !strings.Contains(newUI(t, m, 60, 12).draw(), "Σ 247%") {
		t.Fatal("no footer for CPU's")
	}
	if screen := newUI(t, m.Footer(false), 60, 12).draw(); strings.Contains(screen, "Σ") || strings.Contains(screen, "6 rows") {
		t.Fatalf("a footer, turned off:\n%s", screen)
	}
	// Without a column's, it shows only once asked for.
	plain := New(columns()[:2]...).Key(func(s *svc) string { return s.Name }).SetRows(svcs())
	if strings.Contains(newUI(t, plain, 60, 12).draw(), "6 rows") {
		t.Fatal("a footer not asked for")
	}
	if !strings.Contains(newUI(t, plain.Footer(true), 60, 12).draw(), "6 rows") {
		t.Fatal("no footer, asked for")
	}
}
