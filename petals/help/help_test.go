// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package help

import (
	"slices"
	"strings"
	"testing"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/feedback"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// lastLine returns the last line of s.
func lastLine(s string) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	return lines[len(lines)-1]
}

// run runs cmd, and gives the messages it sends to the root's Update, as a
// program would. A command that sends the root a message, such as the one
// from [bloom.Root.RunNext], is therefore handled.
func (a *testApp) run(cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	msg := cmd()
	if batch, ok := msg.(tea.BatchMsg); ok {
		for _, c := range batch {
			a.run(c)
		}
		return
	}
	// Draw a frame between one message and the next, as a program does.
	a.render(80, 20)
	a.run(a.ui.Update(msg))
}

func TestBarLists(t *testing.T) {
	t.Parallel()

	a := newTestApp(style.Default().Scope, Dots)
	got := lastLine(strip(a.render(120, 3)))
	want := "up up · down down · enter open · d delete · g g first · q quit · / filter · tab next · ? help"
	if got != want {
		t.Fatalf("bar:\n got %q\nwant %q", got, want)
	}

	// Delete works only while a file is selected, so without one it's
	// left out.
	a.sel = false
	if bar := lastLine(strip(a.render(120, 3))); strings.Contains(bar, "delete") {
		t.Fatalf("an inactive binding is in the bar: %q", bar)
	}
}

func TestBarDrops(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name     string
		width    int
		annotate func(*Hint)
		want     string
	}{
		{
			name: "from-the-end", width: 50,
			want: "up up · down down · enter open · d delete · ? more",
		},
		{
			name: "dimmed-first", width: 53, annotate: denyDelete,
			want: "up up · down down · enter open · g g first · ? more",
		},
		{
			name: "weight", width: 50,
			annotate: func(h *Hint) {
				if h.ID == "app.quit" {
					h.Weight = 1
				}
			},
			want: "up up · down down · enter open · q quit · ? more",
		},
		{
			name: "secondary", width: 120,
			annotate: func(h *Hint) { h.Secondary = strings.HasPrefix(h.ID, "focus.") || h.ID == "files.top" },
			want:     "up up · down down · enter open · d delete · q quit · / filter · ? help",
		},
		{name: "toggle-alone", width: 8, want: "? more"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a := newTestApp(style.Default().Scope, Dots)
			a.annotate(tc.annotate)
			if got := lastLine(strip(a.render(tc.width, 3))); got != tc.want {
				t.Fatalf("bar at %d:\n got %q\nwant %q", tc.width, got, tc.want)
			}
		})
	}
}

// TestBarNoToggle checks that without the toggle, a bar that leaves hints
// out ends with "…".
func TestBarNoToggle(t *testing.T) {
	t.Parallel()

	a := newTestApp(style.Default().Scope, Dots)
	km := DefaultKeyMap()
	km.Toggle = km.Toggle.WithDisabled(true)
	a.keys.KeyMap(km)
	if got, want := lastLine(strip(a.render(40, 3))), "up up · down down · enter open · …"; got != want {
		t.Fatalf("bar:\n got %q\nwant %q", got, want)
	}
	if got, want := lastLine(strip(a.render(200, 3))), "tab next"; !strings.HasSuffix(got, want) {
		t.Fatalf("bar that fits ends with %q, not %q", got, want)
	}
}

func TestHints(t *testing.T) {
	t.Parallel()

	a := newTestApp(style.Default().Scope, Dots)
	a.annotate(denyDelete)
	a.render(80, 3)
	var ids []string
	for _, h := range a.bar.Hints() {
		ids = append(ids, h.ID)
		if h.ID == "files.delete" && (h.Status != feedback.Denied || h.Why != "needs write access") {
			t.Fatalf("delete isn't annotated: %+v", h)
		}
	}
	want := []string{"files.up", "files.down", "files.open", "files.delete", "files.top", "app.quit", "app.find", "focus.next"}
	if !slices.Equal(ids, want) {
		t.Fatalf("hints:\n got %v\nwant %v", ids, want)
	}
}

// TestBarRebound checks that the bar shows a rebound key, and that only the
// new key works.
func TestBarRebound(t *testing.T) {
	t.Parallel()

	km, err := key.NewMap(map[string][]string{"help.toggle": {"f1"}})
	if err != nil {
		t.Fatal(err)
	}
	a := newTestApp(style.Default().Scope, Dots)
	a.ui = bloom.New(bloom.WithFocus(&a.focus), bloom.WithKeymap(km))
	a.bar = NewBar(a.ui)
	a.keys = NewOverlay(a.ui).Rebind(km)
	if got := lastLine(strip(a.render(200, 3))); !strings.HasSuffix(got, "f1 help") {
		t.Fatalf("bar doesn't show the rebound toggle: %q", got)
	}
	a.run(a.press("?"))
	if a.keys.IsOpen() {
		t.Fatal("? opened help, rebound to f1")
	}
	a.run(func() tea.Cmd { cmd, _ := a.ui.Key(tea.KeyPressMsg{Code: tea.KeyF1}); return cmd }())
	if !a.keys.IsOpen() {
		t.Fatal("f1 didn't open help")
	}
}

func TestOverlay(t *testing.T) {
	t.Parallel()

	a := newTestApp(style.Default().Scope, Dots)
	a.render(80, 20)
	a.run(a.press("?"))
	if !a.keys.IsOpen() {
		t.Fatal("? didn't open the overlay")
	}
	out := strip(a.render(80, 20))
	for _, want := range []string{"Keys", "Files", "App", "g g    first", "?  help"} {
		if !strings.Contains(out, want) {
			t.Fatalf("overlay lacks %q:\n%s", want, out)
		}
	}

	// Typing filters by label or key. "q" goes into the filter rather
	// than quitting.
	for _, k := range []string{"q", "u"} {
		a.run(a.press(k))
	}
	out = strip(a.render(80, 20))
	if !strings.Contains(out, "quit") || strings.Contains(out, "delete") || len(a.ran) > 0 {
		t.Fatalf("filtering for %q:\n%s\nran %v", "qu", out, a.ran)
	}

	// Enter runs the first match, after the overlay has closed.
	a.run(a.press("enter"))
	if a.keys.IsOpen() || !slices.Equal(a.ran, []string{"app.quit"}) {
		t.Fatalf("enter: open %v, ran %v", a.keys.IsOpen(), a.ran)
	}
}

// TestOverlayRunsKey checks that a query that is exactly a key runs that
// key's binding, even if the label of an earlier one matches.
func TestOverlayRunsKey(t *testing.T) {
	t.Parallel()

	a := newTestApp(style.Default().Scope, Dots)
	a.render(80, 20)
	a.run(a.press("?"))
	a.render(80, 20)
	a.run(a.press("d")) // "down" has a d too, and is listed first
	a.render(80, 20)
	a.run(a.press("enter"))
	if !slices.Equal(a.ran, []string{"files.delete"}) {
		t.Fatalf("ran %v, want files.delete", a.ran)
	}
}

// TestOverlayEsc checks that esc clears the filter first, and then closes
// the overlay.
func TestOverlayEsc(t *testing.T) {
	t.Parallel()

	a := newTestApp(style.Default().Scope, Dots)
	a.render(80, 20)
	a.run(a.press("?"))
	a.render(80, 20)
	a.run(a.press("x"))
	a.render(80, 20)
	a.run(a.press("esc"))
	if !a.keys.IsOpen() || a.keys.filter.Value() != "" {
		t.Fatalf("first esc: open %v, filter %q", a.keys.IsOpen(), a.keys.filter.Value())
	}
	a.render(80, 20)
	a.run(a.press("esc"))
	if a.keys.IsOpen() {
		t.Fatal("second esc didn't close the overlay")
	}
}

// TestOverlayInactive checks that the overlay lists a binding that doesn't
// work now, marked as unavailable, and that enter passes over it.
func TestOverlayInactive(t *testing.T) {
	t.Parallel()

	a := newTestApp(style.Default().Scope, Dots)
	a.sel = false
	a.render(80, 20)
	a.run(a.press("?"))
	out := strip(a.render(80, 20))
	if !strings.Contains(out, "∅ d") {
		t.Fatalf("overlay doesn't mark delete unavailable:\n%s", out)
	}
	a.run(a.press("d"))
	a.render(80, 20)
	a.run(a.press("enter"))
	if !slices.Equal(a.ran, []string{"files.down"}) {
		t.Fatalf("ran %v, want files.down, the next match", a.ran)
	}
}

// TestOverlayScrolls checks that the overlay scrolls when its keys don't
// fit, and stops at their end.
func TestOverlayScrolls(t *testing.T) {
	t.Parallel()

	a := newTestApp(style.Default().Scope, Dots)
	a.render(24, 12)
	a.run(a.press("?"))
	top := strip(a.render(24, 12))
	if !strings.Contains(top, "Files") || strings.Contains(top, "shift+tab") {
		t.Fatalf("overlay at its top:\n%s", top)
	}
	for range 30 {
		a.run(a.press("down"))
		a.render(24, 12)
	}
	end := strip(a.render(24, 12))
	if !strings.Contains(end, "shift+tab") || a.keys.offset > 20 {
		t.Fatalf("overlay scrolled to its end, offset %d:\n%s", a.keys.offset, end)
	}
}

func TestScopeName(t *testing.T) {
	t.Parallel()

	m := NewOverlay(bloom.New())
	for _, tc := range []struct {
		s    bloom.KeyScope
		want string
	}{
		{bloom.KeyScope{ID: "x", Bindings: []bloom.KeyBinding{{Binding: key.New("files.up", "up", "up")}}}, "Files"},
		{bloom.KeyScope{ID: "panel"}, "Panel"},
		{bloom.KeyScope{}, ""},
	} {
		if got := m.scopeName(tc.s); got != tc.want {
			t.Errorf("scopeName(%v) = %q, want %q", tc.s.ID, got, tc.want)
		}
	}
	m.ScopeName(func(s bloom.KeyScope) string {
		if s.ID == "mine" {
			return "Mine"
		}
		return ""
	})
	if got := m.scopeName(bloom.KeyScope{ID: "mine"}); got != "Mine" {
		t.Errorf("ScopeName's name: %q", got)
	}
	if got := m.scopeName(bloom.KeyScope{ID: "panel"}); got != "Panel" {
		t.Errorf("ScopeName's \"\" doesn't fall back to the default: %q", got)
	}
}

// TestOverlayToggleCloses checks that the toggle closes the overlay while
// the filter is empty, and is typed into the filter once it has text.
func TestOverlayToggleCloses(t *testing.T) {
	t.Parallel()

	a := newTestApp(style.Default().Scope, Dots)
	a.render(80, 20)
	a.run(a.press("?"))
	a.render(80, 20)
	a.run(a.press("?"))
	if a.keys.IsOpen() {
		t.Fatal("? didn't close the overlay, its filter empty")
	}
	a.render(80, 20)
	a.run(a.press("?"))
	for _, k := range []string{"x", "?"} {
		a.render(80, 20)
		a.run(a.press(k))
	}
	if !a.keys.IsOpen() || a.keys.filter.Value() != "x?" {
		t.Fatalf("? after text: open %v, filter %q", a.keys.IsOpen(), a.keys.filter.Value())
	}
}

// TestBarWhileOpen checks that the bar lists the overlay's keys while it's
// open. The filter's editing keys and the scrolling keys are hidden, and so
// is ? once the filter would type it.
func TestBarWhileOpen(t *testing.T) {
	t.Parallel()

	a := newTestApp(style.Default().Scope, Dots)
	a.render(100, 20)
	a.run(a.press("?"))
	if got, want := lastLine(strip(a.render(100, 20))), "esc close · tab next · ? help"; got != want {
		t.Fatalf("bar with the overlay open:\n got %q\nwant %q", got, want)
	}
	a.run(a.press("d"))
	if got, want := lastLine(strip(a.render(100, 20))), "esc clear · enter run first match · tab next"; got != want {
		t.Fatalf("bar with the filter typed in:\n got %q\nwant %q", got, want)
	}
}

// TestBarNatural checks that in a slot sized by its content, such as a box's
// edge, the bar takes only the width its hints need, and leaves hints out if
// they don't fit.
func TestBarNatural(t *testing.T) {
	t.Parallel()

	a := newTestApp(style.Default().Scope, Plain)
	a.bar.Styles(func() BarStyles {
		st := BarStylesFor(style.Default().Scope, Plain)
		st.Bar = st.Bar.Padding(0, 1)
		return st
	}())
	dialog := func() bloom.Child {
		body := bloom.Text("Delete go.mod?").ID("files").Focusable().Keys(
			key.Do(key.New("files.open", "yes", "y"), a.do("yes")),
			key.Do(key.New("files.up", "no", "n"), a.do("no")),
		)
		return bloom.Box(lipgloss.NewStyle().Border(lipgloss.NormalBorder()), body).Edge(bloom.Bottom, bloom.End, a.bar)
	}
	for _, tc := range []struct {
		w    int
		want string
	}{
		{60, "└────────────────────────────────── y yes  n no  tab next ─┘"},
		{40, "└────────────── y yes  n no  tab next ─┘"},
		{24, "└───── y yes  n no  … ─┘"},
	} {
		a.ui.Render(tc.w, 3, dialog())
		if got := lastLine(strip(a.ui.Render(tc.w, 3, dialog()))); got != tc.want {
			t.Errorf("at %d:\n got %q\nwant %q", tc.w, got, tc.want)
		}
	}
}

// TestBarMoreAnnotated checks that the binding the bar ends with is
// annotated too, and is left out if that makes it Secondary.
func TestBarMoreAnnotated(t *testing.T) {
	t.Parallel()

	a := newTestApp(style.Default().Scope, Dots)
	a.annotate(func(h *Hint) {
		if h.ID == DefaultKeyMap().Toggle.ID {
			h.Secondary = true
		}
	})
	if got := lastLine(strip(a.render(200, 3))); strings.Contains(got, "?") {
		t.Fatalf("the toggle, annotated out, is in the bar: %q", got)
	}
	a.annotate(func(h *Hint) {
		if h.ID == DefaultKeyMap().Toggle.ID {
			h.Label = "keys"
		}
	})
	if got := lastLine(strip(a.render(200, 3))); !strings.HasSuffix(got, "? keys") {
		t.Fatalf("the toggle isn't relabeled: %q", got)
	}
}

// TestBarGroup checks that the bindings of a group are shown as one hint
// with their keys and the group's label, in the place of the first of them.
func TestBarGroup(t *testing.T) {
	t.Parallel()

	a := newTestApp(style.Default().Scope, Dots)
	a.files.Up = a.files.Up.WithGroup("move")
	a.files.Down = a.files.Down.WithGroup("move")
	a.files.Delete = a.files.Delete.WithGroup("move")
	a.annotate(func(h *Hint) {
		if h.ID == "files.delete" {
			h.Weight = 2
		}
	})
	got := lastLine(strip(a.render(120, 3)))
	want := "up/down/d move · enter open · g g first · q quit · / filter · tab next · ? help"
	if got != want {
		t.Fatalf("bar:\n got %q\nwant %q", got, want)
	}
	hs := a.bar.Hints()
	if g := hs[0]; g.ID != "files.up" || len(g.Members) != 3 || g.Weight != 2 || g.Help != "up/down/d" {
		t.Fatalf("group: %+v", g)
	}

	// A member that doesn't work now is left out of the group's hint.
	a.sel = false
	if bar := lastLine(strip(a.render(120, 3))); !strings.HasPrefix(bar, "up/down move · ") {
		t.Fatalf("bar without delete: %q", bar)
	}

	// Annotate can take a binding out of its group.
	a.annotate(func(h *Hint) {
		if h.ID == "files.down" {
			h.Group = ""
		}
	})
	if bar := lastLine(strip(a.render(120, 3))); !strings.HasPrefix(bar, "up move · down down · ") {
		t.Fatalf("bar with down ungrouped: %q", bar)
	}

	// The overlay lists each member on its own.
	a.ui.Run(DefaultKeyMap().Toggle.ID)
	if view := strip(a.render(120, 20)); strings.Contains(view, "move") {
		t.Fatalf("the overlay joins a group:\n%s", view)
	}
}

// TestBarSecondary checks that a secondary binding is left to the overlay,
// unless Annotate makes the bar show it.
func TestBarSecondary(t *testing.T) {
	t.Parallel()

	a := newTestApp(style.Default().Scope, Dots)
	a.files.Top = a.files.Top.WithSecondary()
	if bar := lastLine(strip(a.render(120, 3))); strings.Contains(bar, "first") {
		t.Fatalf("a secondary binding is in the bar: %q", bar)
	}
	a.ui.Run(DefaultKeyMap().Toggle.ID)
	if view := strip(a.render(120, 20)); !strings.Contains(view, "first") {
		t.Fatalf("a secondary binding isn't in the overlay:\n%s", view)
	}
	a.ui.Run(DefaultKeyMap().Toggle.ID)
	a.annotate(func(h *Hint) {
		if h.ID == "files.top" {
			h.Secondary = false
		}
	})
	if bar := lastLine(strip(a.render(120, 3))); !strings.Contains(bar, "g g first") {
		t.Fatalf("a secondary binding Annotate shows isn't in the bar: %q", bar)
	}
}

// TestBarGroupJoin checks what goes between the keys of a group's hint.
// Arrows have no separator, and neither do keycaps, which pass an empty one.
func TestBarGroupJoin(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		keys []string
		sep  string
		want string
	}{
		{[]string{"↑", "↓"}, "/", "↑↓"},
		{[]string{"n", "N"}, "/", "n/N"},
		{[]string{"pgup", "pgdown"}, "/", "pgup/pgdown"},
		{[]string{"1", "2"}, "", "12"},
		{[]string{"[", "]"}, "/", "[/]"},
		{[]string{"↑/k", "↓/j"}, "/", "↑↓"},
	} {
		var g Hint
		for _, k := range tc.keys {
			var m Hint
			m.Keys, m.Help = []string{"x"}, k
			g.join(m, tc.sep)
		}
		if g.Help != tc.want {
			t.Errorf("%q: got %q, want %q", tc.keys, g.Help, tc.want)
		}
	}
}

// TestOrder checks that the bar and the overlay list hints by their order,
// lowest first. Hints with the same order are in the order keys reach them,
// and a group has the lowest order of its members.
func TestOrder(t *testing.T) {
	t.Parallel()

	a := newTestApp(style.Default().Scope, Dots)
	a.app.Quit = a.app.Quit.WithOrder(1)
	a.app.Find = a.app.Find.WithOrder(-1)
	a.files.Up = a.files.Up.WithGroup("move")
	a.files.Down = a.files.Down.WithGroup("move").WithOrder(-2)
	got := lastLine(strip(a.render(120, 3)))
	want := "up/down move · / filter · enter open · d delete · g g first · tab next · q quit · ? help"
	if got != want {
		t.Fatalf("bar:\n got %q\nwant %q", got, want)
	}

	a.ui.Run(DefaultKeyMap().Toggle.ID)
	view := strip(a.render(120, 20))
	if i, j := strings.Index(view, "filter"), strings.Index(view, "quit"); i < 0 || j < 0 || i > j {
		t.Fatalf("overlay lists quit before filter:\n%s", view)
	}
}

// TestToggleInModal checks that the toggle opens the overlay from inside a
// modal layer, because it's a priority binding.
func TestToggleInModal(t *testing.T) {
	t.Parallel()

	a := newTestApp(style.Default().Scope, Dots)
	page := func() bloom.Child {
		dialog := bloom.Layer(bloom.Text("Delete?").ID("dialog").Focusable()).Modal()
		return a.keys.Attach(bloom.Overlay(a.layout(), dialog))
	}
	a.focus.Set("dialog")
	a.ui.Render(80, 10, page())
	a.ui.Render(80, 10, page())
	a.run(a.press("?"))
	if !a.keys.IsOpen() {
		t.Fatal("? doesn't open the overlay from a modal dialog")
	}
}

// TestHintOf checks that HintOf lists a binding unless the keymap or
// Annotate hides it, or other bindings take its keys.
func TestHintOf(t *testing.T) {
	t.Parallel()

	save := key.New("app.save", "save", "s")
	hide := func(h *Hint) { h.Hidden = true }
	for _, tc := range []struct {
		name     string
		b        bloom.KeyBinding
		annotate func(*Hint)
		listed   bool
		status   feedback.Status
	}{
		{name: "active", b: bloom.KeyBinding{Binding: save, Active: true}, listed: true, status: feedback.Allowed},
		{name: "inactive", b: bloom.KeyBinding{Binding: save}, listed: true, status: feedback.Unavailable},
		{name: "hidden", b: bloom.KeyBinding{Binding: save.WithHidden(), Active: true}},
		{name: "shadowed", b: bloom.KeyBinding{Binding: save, Active: true, Shadowed: true}},
		{name: "annotated-hidden", b: bloom.KeyBinding{Binding: save, Active: true}, annotate: hide},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			h, ok := HintOf(tc.b, "page", tc.annotate)
			if ok != tc.listed {
				t.Fatalf("listed: %v, want %v", ok, tc.listed)
			}
			if ok && (h.ID != save.ID || h.Scope != "page" || h.Status != tc.status) {
				t.Fatalf("hint: %+v", h)
			}
		})
	}
}

// TestAnnotateHides checks that Annotate can hide a binding from both the
// bar and the overlay.
func TestAnnotateHides(t *testing.T) {
	t.Parallel()

	a := newTestApp(style.Default().Scope, Dots)
	a.annotate(func(h *Hint) { h.Hidden = h.ID == "files.delete" })
	if bar := lastLine(strip(a.render(120, 3))); strings.Contains(bar, "delete") || !strings.Contains(bar, "open") {
		t.Errorf("bar: %q", bar)
	}
	a.run(a.press("?"))
	if s := strip(a.render(80, 20)); strings.Contains(s, "delete") || !strings.Contains(s, "open") {
		t.Errorf("overlay:\n%s", s)
	}
}

// TestWhichKeyAnnotateHides checks that Annotate can hide a binding from
// the which-key.
func TestWhichKeyAnnotateHides(t *testing.T) {
	t.Parallel()

	a := newWhichApp(style.Default().Scope, Sheet)
	a.which.Annotate(func(h *Hint) { h.Hidden = h.ID == "files.find" })
	a.render(60, 12)
	entries, _ := a.which.Entries(a.ui.Bindings(), "space")
	if len(entries) == 0 || slices.ContainsFunc(entries, func(e Entry) bool { return e.Key == "f" }) {
		t.Errorf("entries: %+v", entries)
	}
}
