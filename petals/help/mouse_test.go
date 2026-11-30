// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package help

import (
	"testing"
	"time"

	"bloomfx.dev/bloom/style"
	"getsteep.dev/steep"
	"getsteep.dev/steep/reel"
)

// drive runs a with steep, in a 72×14 terminal, with the program quit when
// the test ends.
func drive(t *testing.T, a *testApp) *steep.Harness {
	t.Helper()
	h := steep.NewHarness(t, a, steep.WithWindowSize(72, 14), steep.WithTimeout(5*time.Second))
	t.Cleanup(func() { h.QuitProgram() })
	return h
}

// A click on a hint runs its binding, as its key does.
func TestMouseRunsHint(t *testing.T) {
	t.Parallel()

	h := drive(t, newTestApp(style.Default().Scope, Dots))
	h.Wait("? more")
	h.Locate(reel.Contains("enter open")).LeftClick()
	h.Wait("ran: files.open")
}

// A hint that can't run says why under the pointer, and still runs its
// binding when clicked, whose handler says why too.
func TestMouseDeniedTooltip(t *testing.T) {
	t.Parallel()

	a := newTestApp(style.Default().Scope, Dots)
	a.annotate(func(h *Hint) {
		denyDelete(h)
		if h.ID == "files.delete" {
			h.Weight = 1
		}
	})
	h := drive(t, a)
	h.Wait("⊘ d delete")
	h.Locate(reel.Contains("⊘ d delete")).Hover()
	h.Wait("needs write access")
	h.Locate(reel.Contains("⊘ d delete")).LeftClick()
	h.Wait("ran: files.delete")
}

// The toggle's hint opens the overlay, a click on a row runs it, and a
// click outside closes it.
func TestMouseOverlay(t *testing.T) {
	t.Parallel()

	h := drive(t, newTestApp(style.Default().Scope, Dots))
	h.Locate(reel.Contains("? more")).LeftClick()
	h.Wait("Keys").Wait("Files")
	h.Locate(reel.Contains("first")).LeftClick()
	h.WaitNot("Keys").Wait("ran: files.top")

	h.Locate(reel.Contains("? more")).LeftClick()
	h.Wait("Keys")
	h.LeftClick(0, 0)
	h.WaitNot("Keys").Wait("ran: files.top")
}

// Each key of a group's hint runs its own binding when clicked.
func TestMouseGroup(t *testing.T) {
	t.Parallel()

	a := newTestApp(style.Default().Scope, Dots)
	a.files.Up = a.files.Up.WithGroup("move")
	a.files.Down = a.files.Down.WithGroup("move")
	h := drive(t, a)
	h.Wait("up/down move")
	h.Locate(reel.Contains("up/")).LeftClick()
	h.Wait("ran: files.up")
	h.Locate(reel.Contains("down")).LeftClick()
	h.Wait("ran: files.up files.down")
}
