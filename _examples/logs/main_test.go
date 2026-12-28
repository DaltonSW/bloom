// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package main

import (
	"regexp"
	"testing"
	"time"

	"bloomfx.dev/bloom/_examples/internal/clip"
	"bloomfx.dev/bloom/_examples/internal/demo"
	"bloomfx.dev/petals/help"
	tea "charm.land/bubbletea/v2"
	"getsteep.dev/steep"
	"getsteep.dev/steep/reel"
	"getsteep.dev/steep/reel/effects"
	"getsteep.dev/steep/reel/vt"
)

func init() { clip.Native = false }

func TestLogs(t *testing.T) {
	t.Parallel()

	m := newModel()
	h := steep.NewHarness(t, m, demo.Options("logs", 110, 24, effects.Mouse())...)

	// The log starts at its end, and follows lines as they are added.
	h.Wait("server.log").Wait("· following").Wait("250001 lines").Wait("250003 lines").Sleep(demo.Hold(600 * time.Millisecond))

	// Scrolled up, the log stays where it is while lines are added.
	h.Key("pgup").Key("pgup").WaitNot("· following").Sleep(demo.Hold(800 * time.Millisecond))

	// With wrapping off, lines are cut off and scroll sideways. The top line
	// stays at the top.
	h.Key("w").Wait("cut off").Sleep(demo.Hold(500 * time.Millisecond))
	h.Key("right").Key("right").Key("right").Sleep(demo.Hold(600 * time.Millisecond))
	h.Key("w").Wait("wrapping at words").Sleep(demo.Hold(500 * time.Millisecond))

	// A search marks its matches. n and N move between them through the whole
	// log, and wrap around.
	h.Key("/").Type("timeout", reel.Delay(60*time.Millisecond)).Sleep(demo.Hold(300 * time.Millisecond))
	// Each line holds at most one match, so every move goes to another line.
	h.Key("enter").Wait(`"timeout" on line`).Sleep(demo.Hold(800 * time.Millisecond))
	first := foundLine(t, h)
	h.Key("n").WaitFor(reel.NotMatches(onLine(first))).Sleep(demo.Hold(500 * time.Millisecond))
	second := foundLine(t, h)
	h.Key("n").WaitFor(reel.NotMatches(onLine(second))).Sleep(demo.Hold(500 * time.Millisecond))
	h.Key("N").WaitFor(reel.Matches(onLine(second))).Sleep(demo.Hold(500 * time.Millisecond))

	// Go to the start of a quarter of a million lines, and turn line numbers
	// off and on.
	h.Key("g").Wait("line 1 of").Sleep(demo.Hold(800 * time.Millisecond))
	h.Key("#").Sleep(demo.Hold(500 * time.Millisecond))
	h.Key("#").Sleep(demo.Hold(300 * time.Millisecond))

	// The wheel scrolls the log three rows a step. Each step scrolls from the
	// position in the last frame drawn, so steps sent together would count as
	// one. The selection below would then start on a row that is still
	// moving. Each step therefore waits for the one before to be drawn, which
	// shows when the line it scrolled off the top is gone.
	at := h.Locate(reel.Contains("14:00:00.137"))
	for _, off := range []string{"14:00:00.274", "14:00:00.685", "14:00:00.959"} {
		at.Wheel(vt.MouseWheelDown).WaitNot(off).Sleep(demo.Hold(150 * time.Millisecond))
	}
	h.Sleep(demo.Hold(500 * time.Millisecond))

	// A selection across the rows of a wrapped line is copied as one line.
	at = h.Locate(reel.Contains("payments: dial tcp"))
	at.LeftDrag(at.Offset(30, 1), reel.Delay(30*time.Millisecond)).Wait(`selected "payments: dial tcp`).Sleep(demo.Hold(800 * time.Millisecond))
	h.Key("ctrl+c").Wait(`copied "payments: dial tcp`).Sleep(demo.Hold(600 * time.Millisecond))

	h.Key("esc").Key("G").Wait("· following").Sleep(demo.Hold(800 * time.Millisecond))
	h.Key("q")
	h.WaitFinished()

	if !m.log.pos.AtEnd() || m.log.buf.Len() <= preloaded {
		t.Fatalf("finished at %+v with %d lines", m.log.pos, m.log.buf.Len())
	}
}

// The footer shows the key that clears the search only while there is a
// search to clear.
func TestClearHint(t *testing.T) {
	t.Parallel()

	m := newModel()
	quiet := func() bool {
		h := help.Hint{Binding: m.log.keys.Clear}
		m.annotate(&h)
		return h.Secondary
	}
	if !quiet() {
		t.Error("the hint shows before any search")
	}
	m.log.query.SetValue("timeout")
	m.log.findQuery()
	if quiet() {
		t.Error("the hint doesn't show during a search")
	}
	m.Update(tea.WindowSizeMsg{Width: 110, Height: 24})
	m.View()
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.log.re != nil {
		t.Fatal("esc didn't clear the search")
	}
	if !quiet() {
		t.Error("the hint still shows after the search was cleared")
	}
}

// foundRe matches the status line of a search for "timeout", and captures the
// line number of the match.
var foundRe = regexp.MustCompile(`"timeout" on line (\d+)`)

// foundLine returns the number of the line that the search for "timeout" last
// found.
func foundLine(t *testing.T, h *steep.Harness) string {
	t.Helper()
	m := foundRe.FindStringSubmatch(h.View())
	if m == nil {
		t.Fatalf("no match found:\n%s", h.View())
	}
	return m[1]
}

// onLine returns a pattern for the status line of a search for "timeout" that
// found line n.
func onLine(n string) *regexp.Regexp {
	return regexp.MustCompile(`"timeout" on line ` + n + `\b`)
}
