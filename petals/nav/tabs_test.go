// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package nav

import (
	"slices"
	"strings"
	"testing"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/on"
	"bloomfx.dev/bloom/style"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// harness draws tabs with a root that has the model's focus, as a program
// does. It gives keys to Root.Key, and other messages to Root.Update.
type harness struct {
	t      *testing.T
	r      *bloom.Root
	focus  bloom.Focus
	tabs   *Tabs[string]
	events []string
	w, h   int
	out    string
}

func newHarness(t *testing.T, tabs *Tabs[string], look TabsLook) *harness {
	t.Helper()
	h := &harness{t: t, tabs: tabs, w: 60, h: 8}
	h.r = bloom.New(bloom.WithFocus(&h.focus), bloom.WithClickDelay(false))
	sc := style.New(style.Derive(style.Colors{}, style.DepthNone)).Scope
	tabs.FocusFrom(&h.focus).Styles(still(TabsStylesFor(sc, look, style.Primary))).
		OnChange(func(m TabMsg[string]) tea.Cmd {
			h.events = append(h.events, m.Value)
			return nil
		}).
		OnClose(func(m CloseMsg[string]) tea.Cmd {
			h.events = append(h.events, "close "+m.Value)
			return nil
		})
	h.draw()
	return h
}

func (h *harness) draw() { h.out = screen(h.r.Render(h.w, h.h, h.tabs)) }

// send gives msgs to the root, with key presses going to Root.Key. It
// reports whether the last key press was used.
func (h *harness) send(msgs ...tea.Msg) bool {
	used := false
	for _, msg := range msgs {
		if k, ok := msg.(tea.KeyPressMsg); ok {
			_, used = h.r.Key(k)
		} else {
			h.r.Update(msg)
		}
		h.draw()
	}
	return used
}

func (h *harness) want(events ...string) {
	h.t.Helper()
	if !slices.Equal(h.events, events) {
		h.t.Fatalf("got %q, want %q", h.events, events)
	}
}

// at returns the column and row of s on screen.
func (h *harness) at(s string) (x, y int) {
	h.t.Helper()
	for y, line := range strings.Split(h.out, "\n") {
		if before, _, ok := strings.Cut(line, s); ok {
			return ansi.StringWidth(before), y
		}
	}
	h.t.Fatalf("%q isn't on screen:\n%s", s, h.out)
	return 0, 0
}

func TestTabsKeysAnywhere(t *testing.T) {
	t.Parallel()

	h := newHarness(t, NewTabs(sample()...), Underline)
	if v, _ := h.tabs.Value(); v != "services" {
		t.Fatalf("starts on %q, want the first", v)
	}

	// ] and [ wrap around, and skip disabled tabs.
	h.send(letter(']'), letter(']'), letter(']'), letter(']'))
	h.want("deploys", "logs", "settings", "services")
	h.send(letter('['))
	h.want("deploys", "logs", "settings", "services", "settings")

	// A digit switches to its tab. One past the last tab does nothing.
	h.send(letter('2'))
	h.want("deploys", "logs", "settings", "services", "settings", "deploys")
	if h.send(letter('9')) {
		t.Fatal("9 was used, with five tabs")
	}
	if h.send(letter('5')) {
		t.Fatal("5 was used, for a tab that's disabled")
	}

	// ctrl+w asks to close the active tab, but only if it's closable.
	if h.send(ctrlW) {
		t.Fatal("ctrl+w was used on a tab that isn't closable")
	}
	h.send(letter('3'), ctrlW)
	h.want("deploys", "logs", "settings", "services", "settings", "deploys", "logs", "close logs")
	if len(h.tabs.Tabs()) != 5 {
		t.Fatal("the tabs closed one themselves")
	}

	// Without focus, the arrows are left to the nodes around the tabs.
	if h.send(arrowRight) {
		t.Fatal("right was used without focus")
	}
}

func TestTabsKeysFocused(t *testing.T) {
	t.Parallel()

	h := newHarness(t, NewTabs(sample()...), Underline)
	h.tabs.Focus()
	h.send(arrowRight, arrowRight, arrowRight)
	h.want("deploys", "logs", "settings")
	// At the last tab that can be switched to, the key is passed on.
	if h.send(arrowRight) {
		t.Fatal("right at the last tab was used")
	}
	h.send(home, end, arrowLeft)
	h.want("deploys", "logs", "settings", "services", "settings", "logs")
	// Up and down are left to the nodes around tabs laid out across.
	if h.send(arrowDown) {
		t.Fatal("down was used by tabs laid out across")
	}

	v := newHarness(t, NewTabs(sample()...), Vertical)
	v.tabs.Focus()
	v.send(arrowDown, arrowDown, arrowUp)
	v.want("deploys", "logs", "deploys")
	if v.send(arrowRight) {
		t.Fatal("right was used by tabs laid out down")
	}
}

func TestTabsHandleKey(t *testing.T) {
	t.Parallel()

	// A program that routes keys itself passes them to HandleKey.
	tabs := NewTabs(sample()...)
	var got []string
	tabs.OnChange(func(m TabMsg[string]) tea.Cmd { got = append(got, m.Value); return nil })
	if _, used := tabs.HandleKey(arrowRight); used {
		t.Fatal("used right without focus")
	}
	if _, used := tabs.HandleKey(letter(']')); !used {
		t.Fatal("didn't use ]")
	}
	tabs.Focus()
	if _, used := tabs.HandleKey(arrowRight); !used {
		t.Fatal("didn't use right with focus")
	}
	if _, used := tabs.HandleKey(letter('x')); used {
		t.Fatal("used a key it has no binding for")
	}
	if !slices.Equal(got, []string{"deploys", "logs"}) {
		t.Fatalf("got %q", got)
	}
}

func TestTabsMsgs(t *testing.T) {
	t.Parallel()

	// Without OnChange and OnClose, the tabs send a message instead.
	tabs := NewTabs(sample()...)
	msg := tabs.Next()()
	if m, ok := msg.(TabMsg[string]); !ok || m.Value != "deploys" || m.Index != 1 || m.ID != tabs.ID() {
		t.Fatalf("got %#v", msg)
	}
	msg = tabs.Close(3)()
	if m, ok := msg.(CloseMsg[string]); !ok || m.Value != "settings" || m.Index != 3 {
		t.Fatalf("got %#v", msg)
	}
	if tabs.Close(0) != nil || tabs.Switch(4) != nil || tabs.Switch(1) != nil {
		t.Fatal("closed one that isn't closable, or switched to one disabled or active")
	}
}

func TestTabsMouse(t *testing.T) {
	t.Parallel()

	h := newHarness(t, NewTabs(sample()...), Underline)
	x, y := h.at("Logs")
	h.send(click(x, y)...)
	// The pointer is over Logs, so its close mark shows in place of its
	// modified mark. The close mark of Settings is right after its label.
	x, y = h.at("Settings")
	h.send(click(x+len("Settings "), y)...)
	x, y = h.at("Deploys")
	h.send(middle(x, y)...) // not closable
	h.send(middle(h.at("Logs"))...)
	h.want("logs", "close settings", "close logs")

	// A click on the rule under a tab switches to it too.
	x, _ = h.at("Services")
	h.send(click(x, 1)...)
	// The wheel switches to the tab before or after, and stops at the ends.
	h.send(wheel(x, 0, true), wheel(x, 0, true), wheel(x, 0, false))
	h.want("logs", "close settings", "close logs", "services", "deploys", "logs", "deploys")

	// A click on a disabled tab doesn't switch.
	h.send(click(h.at("Admin"))...)
	h.want("logs", "close settings", "close logs", "services", "deploys", "logs", "deploys")
}

func TestTabsCloseHover(t *testing.T) {
	t.Parallel()

	// A tab with changes shows its modified mark, and shows the close mark
	// instead under the pointer.
	h := newHarness(t, NewTabs(sample()...), Pill)
	if !strings.Contains(h.out, "Logs ●") {
		t.Fatalf("no mark of changes:\n%s", h.out)
	}
	x, y := h.at("Logs")
	h.send(tea.MouseMotionMsg{X: x, Y: y})
	if !strings.Contains(h.out, "Logs ×") {
		t.Fatalf("no close mark under the pointer:\n%s", h.out)
	}
}

func TestTabsOverflow(t *testing.T) {
	t.Parallel()

	tabs := NewTabs(sample()...)
	h := newHarness(t, tabs, Underline)
	h.w = 30
	h.draw()
	if !strings.Contains(h.out, "›") || strings.Contains(h.out, "‹") || strings.Contains(h.out, "Settings") {
		t.Fatalf("want the first tabs and a marker after them:\n%s", h.out)
	}
	// The active tab always shows, with a marker on each side that has more.
	tabs.Select(3)
	h.draw()
	if !strings.Contains(h.out, "Settings") || !strings.Contains(h.out, "‹") {
		t.Fatalf("want the active tab, and a marker before it:\n%s", h.out)
	}
	// A click on a marker switches to the nearest tab it hides, which is
	// Deploys because Logs shows.
	h.send(click(h.at("‹"))...)
	h.want("deploys")

	// Tabs laid out down show as many as fit in the height, and say how many
	// more there are.
	v := newHarness(t, NewTabs(sample()...).Select(2), Vertical)
	v.h = 3
	v.draw()
	if !strings.Contains(v.out, "↑ 2") || !strings.Contains(v.out, "↓ 2") {
		t.Fatalf("want how many more on each side:\n%s", v.out)
	}
	v.send(click(v.at("↓ 2"))...)
	v.send(click(v.at("↑ 3"))...)
	v.want("settings", "logs")
}

func TestTabsRemove(t *testing.T) {
	t.Parallel()

	value := func(tabs *Tabs[string]) string { v, _ := tabs.Value(); return v }
	tabs := NewTabs(sample()...).Select(2)

	tabs.Remove(0)
	if value(tabs) != "logs" || tabs.Index() != 1 {
		t.Fatalf("removing a tab before the active one made %q active", value(tabs))
	}
	// When the active tab is removed, the one after it becomes active.
	tabs.Remove(1)
	if value(tabs) != "settings" {
		t.Fatalf("got %q, want the one after", value(tabs))
	}
	// At the end, the one before becomes active, skipping disabled tabs.
	tabs.Remove(1)
	if value(tabs) != "deploys" {
		t.Fatalf("got %q, want the one before", value(tabs))
	}
	tabs.Remove(0).Remove(0)
	if _, ok := tabs.Value(); ok || tabs.Index() != -1 {
		t.Fatal("with no tabs, one is active")
	}

	// SetTabs keeps the active tab by its value.
	tabs = NewTabs(sample()...).Select(3)
	tabs.SetTabs(slices.Clone(sample()[2:])...)
	if value(tabs) != "settings" || tabs.Index() != 1 {
		t.Fatalf("got %q at %d", value(tabs), tabs.Index())
	}
}

// TestTabsCompactPill checks that a compact pill pads only the active tab,
// by a cell on either side, and keeps it a cell away from its neighbors. The
// tabs after the active one move over to make room, and those before it
// stay. The row is equally wide whichever tab is active.
func TestTabsCompactPill(t *testing.T) {
	t.Parallel()

	tabs := NewTabs(sample()...)
	h := newHarness(t, tabs, CompactPill)
	labels := []string{"Services", "Deploys", "Logs", "Settings", "Admin"}
	where := func() []int {
		xs := make([]int, len(labels))
		for i, l := range labels {
			xs[i], _ = h.at(l)
		}
		return xs
	}
	rest := []int{0, 9, 19, 26, 37} // without padding, each label is a cell after the last
	width := bloom.Measure(60, 1, tabs).W
	for i := range 4 {
		tabs.Select(i)
		h.draw()
		got := where()
		for k, x := range got {
			want := rest[k]
			if k >= i {
				want++ // the pill's padding before the active tab
			}
			if k > i {
				want++ // and after it
			}
			if x != want {
				t.Fatalf("with tab %d active, labels at %v:\n%s", i, got, h.out)
			}
		}
		if w := bloom.Measure(60, 1, tabs).W; w != width {
			t.Fatalf("with tab %d active, %d cells wide, want %d", i, w, width)
		}
	}
}

func TestTabsPassAtEnds(t *testing.T) {
	t.Parallel()

	// Past the last tab, the wheel is left to the nodes around the tabs.
	tabs := NewTabs(sample()...).Select(3)
	if cmd := tabs.wheel(0, 1); !isPass(cmd) {
		t.Fatal("the wheel past the last tab wasn't passed on")
	}
}

func isPass(cmd tea.Cmd) bool { return cmd != nil && cmd() == on.Pass() }

func TestTabsFocusedOnly(t *testing.T) {
	t.Parallel()

	// Only the keys that need the tabs to have focus work.
	h := newHarness(t, NewTabs(sample()...), Underline)
	h.tabs.KeyMap(DefaultTabsKeyMap().FocusedOnly())
	h.draw()
	for _, k := range []tea.KeyPressMsg{letter(']'), letter('['), letter('2'), ctrlW} {
		if h.send(k) {
			t.Fatalf("%s was used, with only the focused keys", k)
		}
	}
	h.tabs.Focus()
	h.send(arrowRight)
	h.want("deploys")
}

func TestTabsLabelFromValue(t *testing.T) {
	t.Parallel()

	// A tab without a label is named by its value.
	h := newHarness(t, NewTabs(Tab[string]{Value: "main.go"}, Tab[string]{Value: "mod", Label: "go.mod"}), Underline)
	h.draw()
	if !strings.Contains(h.out, "main.go") || !strings.Contains(h.out, "go.mod") || strings.Contains(h.out, "mod ") {
		t.Fatalf("want each tab named:\n%s", h.out)
	}
}
