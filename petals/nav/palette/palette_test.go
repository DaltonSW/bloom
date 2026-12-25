// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package palette

import (
	"os"
	"slices"
	"strings"
	"testing"

	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/petals/help"
	tea "charm.land/bubbletea/v2"
)

func TestMain(m *testing.M) {
	// The rig runs the commands handlers return; with motion off, the Root
	// asks for no frames of its own.
	anim.SetMotion(anim.Off)
	os.Exit(m.Run())
}

// requireScreen fails t unless the screen of r has each of want, and none
// of the not.
func requireScreen(t *testing.T, r *rig, want []string, not ...string) {
	t.Helper()
	s := r.draw()
	for _, w := range want {
		if !strings.Contains(s, w) {
			t.Fatalf("no %q on the screen:\n%s", w, s)
		}
	}
	for _, n := range not {
		if strings.Contains(s, n) {
			t.Fatalf("%q on the screen:\n%s", n, s)
		}
	}
}

// theme is the rig's theme, which a page of themes previews and picks.
type theme struct {
	current, shown string
	reverted       int
}

// page is the page of themes, the current one checked, each tried on as
// the cursor rests on it.
func (th *theme) page() Page {
	var cmds []Command
	for _, name := range []string{"Light", "Dark", "Dusk"} {
		cmds = append(cmds, Command{
			ID: "theme." + name, Title: name, Current: name == th.current,
			Preview: func() tea.Cmd { th.shown = name; return nil },
			Run:     func() tea.Cmd { th.current, th.shown = name, name; return nil },
		})
	}
	return Page{
		Title: "Theme", Placeholder: "Pick a theme", Commands: cmds,
		Revert: func() tea.Cmd { th.shown = th.current; th.reverted++; return nil },
	}
}

// withTheme gives r a command that opens a page of themes, Dark in use.
func withTheme(r *rig) *theme {
	th := &theme{current: "Dark", shown: "Dark"}
	r.p.Commands(Command{ID: "app.theme", Title: "Theme", Group: "Preferences", Page: th.page})
	r.draw()
	return th
}

// The first page lists the actions of the bindings in effect, each with
// its key and where it's from, but for those help leaves out, and the
// palette's own.
func TestListsActions(t *testing.T) {
	t.Parallel()

	r := newRig(72, 20)
	r.key(":")
	if !r.p.IsOpen() {
		t.Fatal("not open")
	}
	requireScreen(t, r,
		[]string{"Search commands", "Actions", "Save", "File", "ctrl+s", "Toggle sidebar", "View", "ctrl+b", "Quit"},
		"Down", "palette.")
	var ids []string
	for _, c := range r.p.Actions() {
		ids = append(ids, c.ID)
	}
	if want := []string{"file.save", "app.quit", "view.sidebar", "file.delete"}; !sameSet(ids, want) {
		t.Fatalf("actions %v, want %v", ids, want)
	}
}

func sameSet(a, b []string) bool {
	a, b = slices.Clone(a), slices.Clone(b)
	slices.Sort(a)
	slices.Sort(b)
	return slices.Equal(a, b)
}

// An action the palette runs, it runs in the frame drawn without it.
func TestRunsAction(t *testing.T) {
	t.Parallel()

	r := newRig(72, 20)
	var ran []string
	r.p.OnRun(func(c Command) tea.Cmd { ran = append(ran, c.ID); return nil })
	r.key(":").typing("sidebar")
	requireScreen(t, r, []string{"Toggle sidebar"}, "Save")
	r.key("enter")
	if r.p.IsOpen() {
		t.Fatal("still open")
	}
	if !slices.Equal(r.ran, []string{"sidebar"}) || !slices.Equal(ran, []string{"view.sidebar"}) {
		t.Fatalf("ran %v, OnRun %v", r.ran, ran)
	}
	requireScreen(t, r, []string{"app"}, "Search commands")
}

// A command that can't run stays listed with why, and enter leaves it be.
func TestDisabledStaysListed(t *testing.T) {
	t.Parallel()

	r := newRig(72, 20)
	r.readOnly = true
	r.key(":").typing("delete")
	requireScreen(t, r, []string{"Delete", "read-only mode is on"})
	r.key("enter")
	if !r.p.IsOpen() || len(r.ran) > 0 {
		t.Fatalf("open %v, ran %v", r.p.IsOpen(), r.ran)
	}
}

// Annotate leaves a binding out by hiding it, and Keymap(false) all of
// them.
func TestAnnotateHides(t *testing.T) {
	t.Parallel()

	r := newRig(72, 20)
	r.p.Annotate(func(h *help.Hint) { h.Hidden = h.ID == r.keys.Quit.ID })
	r.key(":")
	requireScreen(t, r, []string{"Save"}, "Quit")
	r.key("esc")

	r.p.Keymap(false).Commands(Command{ID: "x", Title: "Only mine", Run: r.did("mine")})
	r.key(":")
	requireScreen(t, r, []string{"Only mine"}, "Save")
}

// Typing matches titles best first, and keywords and the detail for less;
// enter runs the best of all.
func TestMatches(t *testing.T) {
	t.Parallel()

	r := newRig(72, 20)
	r.p.Commands(
		Command{ID: "a", Title: "Open settings", Group: "App", Run: r.did("settings")},
		Command{ID: "b", Title: "Night light", Keywords: []string{"dark"}, Group: "App", Run: r.did("night")},
	)
	r.key(":").typing("tsb")
	if got := r.p.command(r.p.cursor()); got == nil || got.ID != r.keys.Sidebar.ID {
		t.Fatalf("cursor on %+v", got)
	}
	for range 3 {
		r.key("backspace")
	}
	r.typing("dark")
	requireScreen(t, r, []string{"Night light"}, "Open settings")
	r.key("enter")
	if !slices.Equal(r.ran, []string{"night"}) {
		t.Fatalf("ran %v", r.ran)
	}

	r.key(":").typing("zzzz")
	requireScreen(t, r, []string{"No matches"})
}

// The commands run lately go first while nothing's typed, latest first,
// up to as many as Recent keeps.
func TestRecent(t *testing.T) {
	t.Parallel()

	r := newRig(72, 24)
	r.p.Recent(2)
	for _, q := range []string{"quit", "sidebar", "save"} {
		r.key(":").typing(q).key("enter")
	}
	if got := r.p.RecentIDs(); !slices.Equal(got, []string{"file.save", "view.sidebar"}) {
		t.Fatalf("recent %v", got)
	}
	r.key(":")
	s := r.draw()
	recent, save, actions := strings.Index(s, "Recent"), strings.Index(s, "Save"), strings.Index(s, "Actions")
	if recent < 0 || save < recent || actions < save {
		t.Fatalf("recent not first:\n%s", s)
	}
	if r.p.f != nil {
		t.Fatal("the last query's match is still lit")
	}
	// Enter on the first page runs the latest.
	r.key("enter")
	if r.ran[len(r.ran)-1] != "save" {
		t.Fatalf("ran %v", r.ran)
	}

	r.p.SetRecent("nope", "app.quit")
	r.key(":")
	if got := r.p.command(r.p.cursor()); got == nil || got.ID != "app.quit" {
		t.Fatalf("cursor on %+v", got)
	}
}

// A page opens in place of the first, the cursor on the current choice;
// each previews as the cursor rests on it, and going back puts it back,
// and what was typed.
func TestPagePreviewRevert(t *testing.T) {
	t.Parallel()

	r := newRig(72, 20)
	th := withTheme(r)
	r.key(":").typing("theme").key("enter")
	if r.p.Page() != "Theme" || r.p.Query() != "" {
		t.Fatalf("page %q, query %q", r.p.Page(), r.p.Query())
	}
	requireScreen(t, r, []string{"Theme", "Pick a theme", "● Dark"})
	if th.shown != "Dark" {
		t.Fatalf("shown %q as it opened", th.shown)
	}
	r.key("down")
	if th.shown != "Dusk" {
		t.Fatalf("shown %q", th.shown)
	}
	r.key("esc")
	if r.p.Page() != "" || r.p.Query() != "theme" || th.shown != "Dark" || th.reverted != 1 {
		t.Fatalf("page %q, query %q, shown %q, reverted %d", r.p.Page(), r.p.Query(), th.shown, th.reverted)
	}

	// Picked, it runs, and stays.
	r.key("enter").key("up").key("up")
	if th.shown != "Light" {
		t.Fatalf("shown %q", th.shown)
	}
	r.key("enter")
	if r.p.IsOpen() || th.current != "Light" || th.reverted != 1 {
		t.Fatalf("open %v, current %q, reverted %d", r.p.IsOpen(), th.current, th.reverted)
	}

	// Closed from the page, it's put back.
	r.key(":").typing("theme").key("enter").key("down")
	if th.shown != "Dark" {
		t.Fatalf("shown %q", th.shown)
	}
	r.p.Close()
	if th.shown != "Light" || th.reverted != 2 {
		t.Fatalf("shown %q, reverted %d", th.shown, th.reverted)
	}
}

// Backspace goes back a page with nothing typed, and deletes otherwise.
func TestBackspace(t *testing.T) {
	t.Parallel()

	r := newRig(72, 20)
	withTheme(r)
	r.key(":").typing("theme").key("enter").typing("du")
	r.key("backspace")
	if r.p.Page() != "Theme" || r.p.Query() != "d" {
		t.Fatalf("page %q, query %q", r.p.Page(), r.p.Query())
	}
	r.key("backspace").key("backspace")
	if r.p.Page() != "" || r.p.Query() != "theme" {
		t.Fatalf("page %q, query %q", r.p.Page(), r.p.Query())
	}
	// On the first page, it's the query's.
	r.key("backspace")
	if !r.p.IsOpen() || r.p.Query() != "them" {
		t.Fatalf("open %v, query %q", r.p.IsOpen(), r.p.Query())
	}
}

// The command a preview returns runs, also as typing moves the cursor back
// to the first match.
func TestPreviewRuns(t *testing.T) {
	t.Parallel()

	r := newRig(72, 20)
	var shown string
	var cmds []Command
	for _, n := range []string{"aa", "ab", "ac"} {
		cmds = append(cmds, Command{ID: n, Title: n, Preview: func() tea.Cmd {
			return func() tea.Msg { shown = n; return nil }
		}})
	}
	r.run(r.p.OpenPage(Page{Title: "Page", Commands: cmds}))
	r.draw()
	r.key("down").key("down")
	if shown != "ac" {
		t.Fatalf("shown %q", shown)
	}
	r.key("a")
	if shown != "aa" {
		t.Fatalf("shown %q", shown)
	}
}

// A command run on a page over another puts back what that one previewed.
func TestNestedRunReverts(t *testing.T) {
	t.Parallel()

	r := newRig(72, 20)
	th := &theme{current: "Dark", shown: "Dark"}
	p := th.page()
	p.Commands = append(p.Commands, Command{ID: "more", Title: "More", Page: func() Page {
		return Page{Title: "More", Commands: []Command{{ID: "x", Title: "Other", Run: r.did("other")}}}
	}})
	r.run(r.p.OpenPage(p))
	r.draw()
	r.key("down").key("down").key("enter").key("enter")
	if !slices.Equal(r.ran, []string{"other"}) || th.shown != "Dark" || th.reverted != 1 {
		t.Fatalf("ran %v, shown %q, reverted %d", r.ran, th.shown, th.reverted)
	}
}

// Commands of no group are set apart from the group before them.
func TestUngrouped(t *testing.T) {
	t.Parallel()

	r := newRig(72, 20)
	r.p.Keymap(false).Commands(
		Command{ID: "a", Title: "In it", Group: "Group"}, Command{ID: "b", Title: "On its own"},
	)
	r.key(":")
	if n := r.p.list.Len(); n != 4 {
		t.Fatalf("%d rows, want a heading, a command, a line, and a command:\n%s", n, r.draw())
	}
}

// A page opened alone closes the palette going back.
func TestOpenPage(t *testing.T) {
	t.Parallel()

	r := newRig(72, 20)
	th := &theme{current: "Dusk", shown: "Dusk"}
	r.run(r.p.OpenPage(th.page()))
	requireScreen(t, r, []string{"Theme", "● Dusk"}, "Actions")
	r.key("up")
	r.key("esc")
	if r.p.IsOpen() || th.shown != "Dusk" {
		t.Fatalf("open %v, shown %q", r.p.IsOpen(), th.shown)
	}
}

// goTo is a mode's page of places to go.
func goTo(r *rig) func() Page {
	return func() Page {
		return Page{Title: "Go to", Placeholder: "Go to a file", Commands: []Command{
			{ID: "readme", Title: "README.md", Run: r.did("readme")},
			{ID: "release", Title: "release.md", Run: r.did("release")},
			{ID: "todo", Title: "todo.md", Run: r.did("todo")},
		}}
	}
}

// A mode's prefix, typed first, opens its page, matching what's typed
// after it; backspace with nothing after it goes back.
func TestModes(t *testing.T) {
	t.Parallel()

	r := newRig(72, 20)
	r.p.Mode("@", "go to", goTo(r))
	r.key(":")
	requireScreen(t, r, []string{"All  @ Go to"})
	r.typing("@re")
	if r.p.Page() != "Go to" || r.p.Query() != "re" {
		t.Fatalf("page %q, query %q", r.p.Page(), r.p.Query())
	}
	requireScreen(t, r, []string{"README.md", "release.md", "@ re"}, "todo.md")
	r.key("backspace").key("backspace").key("backspace")
	if r.p.Page() != "" || r.p.Query() != "" || !r.p.IsOpen() {
		t.Fatalf("page %q, query %q", r.p.Page(), r.p.Query())
	}
	r.key("esc")

	r.run(r.p.OpenMode("@", "tod"))
	requireScreen(t, r, []string{"todo.md"}, "README.md")
	r.key("enter")
	if !slices.Equal(r.ran, []string{"todo"}) {
		t.Fatalf("ran %v", r.ran)
	}
	if r.p.OpenMode("#", "") != nil || r.p.IsOpen() {
		t.Fatal("opened a mode of no prefix")
	}
}

// Tab types the title of the command under the cursor, shown after the
// query where it starts with it, and then opens its page, if it has one.
func TestComplete(t *testing.T) {
	t.Parallel()

	r := newRig(72, 24)
	withTheme(r)
	r.key(":").typing("toggle s")
	requireScreen(t, r, []string{"› toggle sidebar", "tab complete"})
	r.key("tab")
	if r.p.Query() != "Toggle sidebar" {
		t.Fatalf("query %q", r.p.Query())
	}
	// All typed, with no page to open, tab does nothing, not even move the
	// focus out of the query.
	requireScreen(t, r, nil, "tab complete")
	r.key("tab").key("backspace")
	if r.p.Query() != "Toggle sideba" {
		t.Fatalf("query %q", r.p.Query())
	}
	r.key("esc")

	// Matched some other way, there's nothing to show after the query.
	r.typing("thm")
	if g := r.p.ghost(); g != "" {
		t.Fatalf("ghost %q", g)
	}
	r.key("tab")
	if r.p.Query() != "Theme" || r.p.Page() != "" {
		t.Fatalf("query %q, page %q", r.p.Query(), r.p.Page())
	}
	r.key("tab")
	if r.p.Page() != "Theme" || r.p.Query() != "" {
		t.Fatalf("query %q, page %q", r.p.Query(), r.p.Page())
	}
}

// Of commands of one title, the one completed stays under the cursor, and
// one that starts with a mode's prefix doesn't open the mode.
func TestCompleteStays(t *testing.T) {
	t.Parallel()

	r := newRig(72, 24)
	r.p.Keymap(false).Mode("@", "go to", goTo(r)).Commands(
		Command{ID: "a", Title: "@types", Group: "One", Run: r.did("one")},
		Command{ID: "b", Title: "@types", Group: "Two", Run: r.did("two")},
	)
	r.key(":").typing("ty").key("down").key("tab")
	if r.p.Query() != "@types" || r.p.Page() != "" {
		t.Fatalf("query %q, page %q", r.p.Query(), r.p.Page())
	}
	r.key("enter")
	if !slices.Equal(r.ran, []string{"two"}) {
		t.Fatalf("ran %v", r.ran)
	}
}

// On a screen too short for all of a dialog, some of the commands and the
// query stay in sight.
func TestShort(t *testing.T) {
	t.Parallel()

	for _, h := range []int{18, 14, 12} {
		r := newRig(60, h)
		r.p.Mode("@", "go to", goTo(r))
		r.key(":")
		requireScreen(t, r, []string{"Search commands", "Save", "Quit", "╰"})
	}
}

// Pasted text goes into the query.
func TestPaste(t *testing.T) {
	t.Parallel()

	r := newRig(72, 20)
	r.key(":")
	r.update(tea.PasteMsg{Content: "sidebar"})
	if r.p.Query() != "sidebar" {
		t.Fatalf("query %q", r.p.Query())
	}
	requireScreen(t, r, []string{"Toggle sidebar"}, "Save")
}

// Rebound, the palette's keys follow the keymap given.
func TestRebind(t *testing.T) {
	t.Parallel()

	r := newRig(72, 20)
	km := DefaultKeyMap()
	km.Open = km.Open.WithKeys("ctrl+s")
	r.p.KeyMap(km)
	r.draw()
	r.key("ctrl+s")
	if !r.p.IsOpen() || len(r.ran) > 0 {
		t.Fatalf("open %v, ran %v", r.p.IsOpen(), r.ran)
	}
}
