// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package palette

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"sync"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// search is a mode whose page loads a command for each line of lines
// that has the query, a line at a time, noting the queries it was asked
// for.
type search struct {
	mu    sync.Mutex
	lines []string
	fail  error
	asked []string
	ctxs  []context.Context // of each load
}

func (s *search) page() Page {
	return Page{Title: "Search", Placeholder: "Search lines", Empty: "Nothing found", Load: s.load}
}

func (s *search) load(ctx context.Context, q string, send func(...Command)) error {
	s.mu.Lock()
	s.asked, s.ctxs = append(s.asked, q), append(s.ctxs, ctx)
	s.mu.Unlock()
	if s.fail != nil {
		return s.fail
	}
	for _, l := range s.lines {
		if q != "" && !strings.Contains(l, q) {
			continue
		}
		send(Command{ID: l, Title: l})
	}
	return nil
}

func searchRig() (*rig, *search) {
	r := newRig(72, 20)
	s := &search{lines: []string{"alpha one", "beta two", "gamma three"}}
	r.p.Mode("/", "search", s.page)
	r.draw()
	return r, s
}

// What a page loads streams in, the spinner on the query's row until it's
// all there.
func TestLoadStreams(t *testing.T) {
	t.Parallel()

	r, s := searchRig()
	r.hold = true
	r.key(":").typing("/")
	if !r.p.Loading() {
		t.Fatal("not loading")
	}
	requireScreen(t, r, []string{"Searching"}, "Nothing found")
	r.release()
	if r.p.Loading() {
		t.Fatal("still loading")
	}
	requireScreen(t, r, []string{"alpha one", "beta two", "gamma three"}, "Searching")
	r.typing("two")
	requireScreen(t, r, []string{"beta two"}, "alpha one", "gamma three")
	if got := s.asked[len(s.asked)-1]; got != "two" {
		t.Fatalf("asked %q last", got)
	}
	r.key("esc").typing("zz")
	requireScreen(t, r, []string{"Nothing found"})
}

// Only the last load counts: what one asked before it sends is dropped,
// and its context canceled.
func TestLoadStale(t *testing.T) {
	t.Parallel()

	r, s := searchRig()
	r.hold = true
	r.key(":").typing("/").typing("o")
	if len(r.held) < 2 {
		t.Fatalf("held %d", len(r.held))
	}
	r.release()
	// The first load's line is dropped; the last's waited for next, and
	// streamed in.
	requireScreen(t, r, []string{"alpha one", "beta two"}, "gamma three")
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ctxs[0].Err() == nil {
		t.Fatal("the first load's context wasn't canceled")
	}
}

// A load that fails says why, after the commands.
func TestLoadFails(t *testing.T) {
	t.Parallel()

	r, s := searchRig()
	s.fail = errors.New("index unavailable")
	r.key(":").typing("/")
	requireScreen(t, r, []string{"index unavailable"}, "Searching")
	if r.p.command(r.p.cursor()) != nil {
		t.Fatal("cursor on the failed row runs")
	}
}

// Closing stops a load on its way.
func TestLoadClose(t *testing.T) {
	t.Parallel()

	r, _ := searchRig()
	r.hold = true
	r.key(":").typing("/")
	r.key("esc").key("esc")
	if r.p.IsOpen() || r.p.Loading() {
		t.Fatalf("open %v, loading %v", r.p.IsOpen(), r.p.Loading())
	}
	r.release()
	if r.p.IsOpen() {
		t.Fatal("reopened")
	}
}

// tried is a page that loads a command of each name, which previews with a
// command of its own, noting it in shown once that runs.
func tried(shown *string, page func() Page, names ...string) Page {
	return Page{Title: "Tried", Load: func(_ context.Context, q string, send func(...Command)) error {
		for _, n := range names {
			n += q
			send(Command{
				ID: n, Title: n, Page: page,
				Preview: func() tea.Cmd { return func() tea.Msg { *shown = n; return nil } },
			})
		}
		return nil
	}}
}

// Going back to a page that loads asks again, in place of what it had.
func TestLoadBack(t *testing.T) {
	t.Parallel()

	r := newRig(72, 20)
	var shown string
	r.run(r.p.OpenPage(tried(&shown, func() Page { return Page{Title: "Sub"} }, "hit")))
	for range 2 {
		r.key("enter")
		if r.p.Page() != "Sub" {
			t.Fatalf("page %q", r.p.Page())
		}
		r.key("esc")
	}
	if n := strings.Count(r.draw(), "hit"); n != 1 {
		t.Fatalf("listed %d times:\n%s", n, r.draw())
	}
}

// Each command the cursor comes to is previewed, one loaded in the place
// of another too, and the command a preview returns runs.
func TestLoadPreviews(t *testing.T) {
	t.Parallel()

	r := newRig(72, 20)
	var shown string
	r.run(r.p.OpenPage(tried(&shown, nil, "one-", "two-")))
	if shown != "" {
		t.Fatalf("shown %q as it opened", shown)
	}
	r.key("down")
	if shown != "two-" {
		t.Fatalf("shown %q", shown)
	}
	r.key("a")
	if shown != "one-a" {
		t.Fatalf("shown %q", shown)
	}
	r.key("b")
	if shown != "one-ab" {
		t.Fatalf("shown %q", shown)
	}
}

// Tab leaves a command loaded for the query as it is, under the cursor, as
// typing its title would load others.
func TestLoadComplete(t *testing.T) {
	t.Parallel()

	r, _ := searchRig()
	r.key(":").typing("/").key("down")
	requireScreen(t, r, []string{"beta two"}, "tab complete")
	r.key("tab")
	if c := r.p.command(r.p.cursor()); r.p.Query() != "" || c == nil || c.Title != "beta two" {
		t.Fatalf("query %q, cursor on %+v", r.p.Query(), c)
	}
}

// Moved by the wheel while commands stream in, the cursor stays.
func TestLoadMoved(t *testing.T) {
	t.Parallel()

	r := newRig(72, 20)
	ch := make(chan struct{})
	first := make([]Command, 30)
	for i := range first {
		first[i] = Command{ID: strconv.Itoa(i), Title: "row " + strconv.Itoa(i)}
	}
	open := r.p.OpenPage(Page{Title: "Slow", Commands: first, Load: func(_ context.Context, _ string, send func(...Command)) error {
		<-ch
		send(Command{ID: "late", Title: "late"})
		return nil
	}})
	r.draw()
	for y, line := range strings.Split(r.draw(), "\n") {
		if strings.Contains(line, "row 1") {
			r.ui.Update(tea.MouseWheelMsg{X: 20, Y: y, Button: tea.MouseWheelDown})
			break
		}
	}
	r.draw()
	at := r.p.cursor()
	if at == "c0" {
		t.Fatal("the wheel left the cursor")
	}
	close(ch)
	r.run(open)
	if got := r.p.cursor(); got != at {
		t.Fatalf("cursor on %q, was on %q", got, at)
	}
}
