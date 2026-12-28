// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package palette

import (
	"slices"
	"testing"

	"bloomfx.dev/bloom/style"
)

// TestClickRuns checks that a click on a row runs its command.
func TestClickRuns(t *testing.T) {
	t.Parallel()

	r := newRig(72, 20)
	r.key(":").clickOn(t, "Toggle sidebar")
	if r.p.IsOpen() || !slices.Equal(r.ran, []string{"sidebar"}) {
		t.Fatalf("open %v, ran %v", r.p.IsOpen(), r.ran)
	}
}

// TestClickOutside checks that a click outside the palette closes it, and
// reverts what it previewed.
func TestClickOutside(t *testing.T) {
	t.Parallel()

	r := newRig(72, 20)
	th := withTheme(r)
	r.key(":").typing("theme").key("enter").key("down")
	r.click(0, r.h-1)
	if r.p.IsOpen() || th.shown != "Dark" || len(r.ran) > 0 {
		t.Fatalf("open %v, shown %q, ran %v", r.p.IsOpen(), th.shown, r.ran)
	}
}

// TestClickCrumb checks that a click on a row opens the command's page, and
// that a click on an earlier page's title goes back to that page.
func TestClickCrumb(t *testing.T) {
	t.Parallel()

	r := newRig(72, 20)
	th := &theme{current: "Dark", shown: "Dark"}
	settings := func() Page {
		return Page{Title: "Settings", Commands: []Command{{ID: "theme", Title: "Colors", Page: th.page}}}
	}
	r.p.Commands(Command{ID: "settings", Title: "Settings", Page: settings})
	r.draw()
	r.key(":").clickOn(t, "Settings")
	r.clickOn(t, "Colors")
	if r.p.Page() != "Theme" {
		t.Fatalf("page %q", r.p.Page())
	}
	r.key("down").clickOn(t, "Settings")
	if r.p.Page() != "Settings" || th.shown != "Dark" {
		t.Fatalf("page %q, shown %q", r.p.Page(), th.shown)
	}
}

// TestClickMode checks that a click on a mode opens it, on a sheet's edge
// and on a dialog's tab. In a dialog, what's typed is kept when switching
// from one mode to another, and back to the first page.
func TestClickMode(t *testing.T) {
	t.Parallel()

	r := newRigWith(72, 20, StylesFor(style.Default().Scope, Sheet))
	r.p.Mode("@", "go to", goTo(r))
	r.key(":").clickOn(t, "@ go to")
	if r.p.Page() != "Go to" {
		t.Fatalf("page %q", r.p.Page())
	}
	requireScreen(t, r, []string{"README.md", "todo.md"})

	r = newRig(72, 20)
	s := &search{lines: []string{"save it", "leave it"}}
	r.p.Mode("@", "go to", goTo(r)).Mode("/", "search", s.page)
	r.key(":").typing("save").clickOn(t, "@ Go to")
	if r.p.Page() != "Go to" || r.p.Query() != "save" {
		t.Fatalf("page %q, query %q", r.p.Page(), r.p.Query())
	}
	requireScreen(t, r, []string{"No matches"})
	r.clickOn(t, "/ Search")
	if r.p.Page() != "Search" || r.p.Query() != "save" {
		t.Fatalf("page %q, query %q", r.p.Page(), r.p.Query())
	}
	requireScreen(t, r, []string{"save it"}, "leave it")
	r.clickOn(t, "All")
	if r.p.Page() != "" || r.p.Query() != "save" || len(r.p.stack) != 1 {
		t.Fatalf("page %q, query %q", r.p.Page(), r.p.Query())
	}
	requireScreen(t, r, []string{"Save  File"}, "save it")
}
