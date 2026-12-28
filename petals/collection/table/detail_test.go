// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package table

import (
	"strings"
	"testing"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/on"
	"bloomfx.dev/bloom/style"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// opens returns the tests' table with two lines of details for each row,
// except stopped services, which can't be opened. If drawn isn't nil, it
// counts how many times details are drawn.
func opens(drawn *int) *Model[*svc] {
	return newTable().Openable(func(s *svc) bool { return s.Status != "stopped" }).
		Detail(func(s *svc) bloom.Child {
			if drawn != nil {
				*drawn++
			}
			return bloom.Text("about " + s.Name + "\nin " + s.Region)
		})
}

// opened returns the OpenMsgs in ms.
func opened(ms []tea.Msg) []OpenMsg[*svc] {
	var out []OpenMsg[*svc]
	for _, msg := range ms {
		if o, ok := msg.(OpenMsg[*svc]); ok {
			out = append(out, o)
		}
	}
	return out
}

func TestDetail(t *testing.T) {
	t.Parallel()

	drawn := 0
	u := newUI(t, opens(&drawn), 56, 12)
	if drawn != 0 {
		t.Fatalf("drew %d details with none open", drawn)
	}
	got := opened(u.keys("down", "o"))
	if len(got) != 1 || got[0].Key != "auth-service" || !got[0].Open || !u.m.Opened("auth-service") {
		t.Fatalf("opened: %+v", got)
	}
	want := strings.TrimPrefix(`
    NAME            STATUS     OWNER  REGION       CPU
───────────────────────────────────────────────────────
  ▸ api-gateway     running    mara   eu-west      62%
▎ ▾ auth-service    running    joel   us-east      34%
  │ about auth-service
  │ in us-east
  ▸ billing-worker  degraded   priya  eu-west      91%
  ▸ search-index    deploying  tomas  ap-south     48%
    notifier        stopped    -      us-east       0%
  ▸ ledger-sync     running    priya  eu-west      12%
───────────────────────────────────────────────────────
    6 rows                                      Σ 247%`, "\n")
	if s := u.draw(); s != want {
		t.Fatalf("got:\n%s\nwant:\n%s", s, want)
	}
	if got = opened(u.keys("o")); len(got) != 1 || got[0].Open || u.m.Opened("auth-service") {
		t.Fatalf("closed: %+v", got)
	}

	// A row without details can't be opened by the key or by ToggleOpen.
	u.m.SetCursor("notifier")
	if got = opened(u.keys("o")); len(got) != 0 || u.m.ToggleOpen("notifier") != nil || u.m.Opened("notifier") {
		t.Fatalf("opened one with none: %+v", got)
	}
}

func TestDetailMouse(t *testing.T) {
	t.Parallel()

	pressed := 0
	m := opens(nil).Selection(SelectMultiple)
	m.Detail(func(s *svc) bloom.Child {
		return bloom.Column(
			bloom.Text("about "+s.Name),
			bloom.Text("[restart]").On(on.Click(func() tea.Cmd { pressed++; return nil })),
		)
	})
	u := newUI(t, m, 60, 16)

	// A click on the arrow opens its row and moves the cursor to it, but
	// doesn't mark it.
	_, y := at(u.draw(), "billing-worker")
	x, _ := at(u.draw(), "▸")
	if got := opened(u.click(x, y)); len(got) != 1 || got[0].Key != "billing-worker" || cursorKey(m) != "billing-worker" {
		t.Fatalf("opened %+v, cursor on %s", got, cursorKey(m))
	}
	// Two more quick clicks close and open the row, and do nothing else.
	u.click(x, y)
	for _, msg := range u.click(x, y) {
		if _, ok := msg.(ActivateMsg[*svc]); ok {
			t.Fatal("a double click on the arrow activated the row")
		}
	}
	if !m.Opened("billing-worker") || m.SelectedLen() != 0 {
		t.Fatalf("open %v, %d marked", m.Opened("billing-worker"), m.SelectedLen())
	}

	// A click on the details moves the cursor to the row and marks nothing. A
	// button in the details gets its own clicks.
	u.keys("up")
	x, y = at(u.draw(), "about billing")
	u.click(x, y)
	if cursorKey(m) != "billing-worker" || m.SelectedLen() != 0 {
		t.Fatalf("cursor on %s, %d marked", cursorKey(m), m.SelectedLen())
	}
	u.keys("home")
	x, y = at(u.draw(), "about billing")
	msgs(u.root.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft, Mod: tea.ModShift}))
	msgs(u.root.Update(tea.MouseReleaseMsg{X: x, Y: y, Button: tea.MouseLeft, Mod: tea.ModShift}))
	if cursorKey(m) != "billing-worker" || m.SelectedLen() != 0 {
		t.Fatalf("shift: cursor on %s, %d marked", cursorKey(m), m.SelectedLen())
	}
	x, y = at(u.draw(), "[restart]")
	u.click(x, y)
	if pressed != 1 || m.SelectedLen() != 0 {
		t.Fatalf("pressed %d, %d marked", pressed, m.SelectedLen())
	}

	// A drag that starts on the details marks rows from their row on.
	u.keys("home")
	x, y = at(u.draw(), "about billing")
	_, to := at(u.draw(), "notifier")
	msgs(u.root.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft}))
	for ; y <= to; y++ {
		msgs(u.root.Update(tea.MouseMotionMsg{X: x, Y: y, Button: tea.MouseLeft}))
		u.draw()
	}
	msgs(u.root.Update(tea.MouseReleaseMsg{X: x, Y: to, Button: tea.MouseLeft}))
	if got := strings.Join(m.Selected(), " "); got != "billing-worker search-index notifier" {
		t.Fatalf("marked %s", got)
	}
}

// TestDetailFollows checks that open rows follow their keys as the rows
// change, until the rows are gone.
func TestDetailFollows(t *testing.T) {
	t.Parallel()

	m := opens(nil).Open("ledger-sync", true).Open("api-gateway", true)
	u := newUI(t, m, 60, 24)
	has := func(want ...string) {
		t.Helper()
		s := u.draw()
		if n := strings.Count(s, "about "); n != len(want) {
			t.Fatalf("%d open, want %v:\n%s", n, want, s)
		}
		for _, name := range want {
			_, row := at(s, name)
			if _, y := at(s, "about "+name); y != row+1 {
				t.Fatalf("%s isn't under its row:\n%s", name, s)
			}
		}
	}
	has("ledger-sync", "api-gateway")
	m.SortBy(4, true)
	has("ledger-sync", "api-gateway")
	m.Filter("ledger")
	has("ledger-sync")
	m.ClearFilter()
	m.GroupBy(byRegion).Fold("eu-west", true)
	has()
	m.Fold("eu-west", false)
	has("ledger-sync", "api-gateway")
	m.GroupBy(nil).SetRows(svcs()[1:]) // api-gateway is gone
	has("ledger-sync")
	m.SetRows(svcs())
	has("ledger-sync")
	m.OpenAll(true)
	has("api-gateway", "auth-service", "billing-worker", "search-index", "ledger-sync")
	m.OpenAll(false)
	has()
	m.OpenAll(true).Detail(nil)
	if s := u.draw(); strings.Contains(s, "▾") || strings.Contains(s, "about") {
		t.Fatalf("open without details:\n%s", s)
	}
}

// TestDetailLook checks the table's look around an open row. The cursor's
// fill covers only the row's own line, the lines between columns resume
// below the details, and the opened row and its details scroll into sight.
func TestDetailLook(t *testing.T) {
	t.Parallel()

	sc := style.Default().Scope
	m := opens(nil).Styles(StylesFor(sc, Inverted, Compact)).Ruled(true).Open("api-gateway", true).Footer(false)
	u := newUI(t, m, 62, 14)
	raw := strings.Split(u.root.Render(62, 14, m), "\n")
	if row, under := raw[2], raw[3]; !strings.Contains(row, "\x1b[7") && !strings.Contains(row, ";7") || strings.Contains(under, "7m") {
		t.Fatalf("fill:\n%q\n%q", row, under)
	}
	lines := strings.Split(u.draw(), "\n")
	for y, line := range lines[2:] {
		want := 4
		if y == 1 || y == 2 {
			want = 1 // the details, with only their own line down the left
		}
		if n := strings.Count(line, "│"); n != want {
			t.Fatalf("line %d has %d lines down it, want %d:\n%s", y+2, n, want, strings.Join(lines, "\n"))
		}
	}

	// A row opened at the bottom edge scrolls into sight with its details.
	u = newUI(t, opens(nil).Footer(false), 60, 6)
	u.keys("down", "down", "down", "o")
	if s := u.draw(); !strings.Contains(s, "▾ search-index") || !strings.Contains(s, "in ap-south") {
		t.Fatalf("not in sight:\n%s", s)
	}
}

// TestDetailMenu checks that the menu key opens the menu directly under the
// cursor's row, even with open rows above it, and that a right click on
// details counts as one on their row.
func TestDetailMenu(t *testing.T) {
	t.Parallel()

	var got ContextMsg[*svc]
	m := opens(nil).Open("api-gateway", true).Open("auth-service", true).
		OnContext(func(msg ContextMsg[*svc]) tea.Cmd { got = msg; return nil })
	u := newUI(t, m, 60, 16)
	u.keys("down", "down", "shift+f10")
	_, y := at(u.draw(), "billing-worker")
	if got.Key != "billing-worker" || got.Y != y+1 {
		t.Fatalf("menu for %s at %d, want %d", got.Key, got.Y, y+1)
	}
	x, y := at(u.draw(), "about auth")
	u.rightClick(x, y)
	if got.Target != TargetRow || got.Key != "auth-service" || cursorKey(m) != "auth-service" {
		t.Fatalf("right click: %+v", got)
	}
}

// TestDetailSizes checks details as wide as the table: text that wraps, and
// a table given a fixed height.
func TestDetailSizes(t *testing.T) {
	t.Parallel()

	inner := newTable().Footer(false)
	m := newTable().Footer(false).Open("api-gateway", true).Detail(func(*svc) bloom.Child {
		return bloom.Column(
			bloom.Text(strings.Repeat("word ", 20)),
			bloom.Fixed(4, bloom.Box(lipgloss.NewStyle(), inner)),
		)
	})
	s := ansi.Strip(bloom.Render(60, 20, m))
	if n := strings.Count(s, "word"); n != 20 {
		t.Fatalf("%d words:\n%s", n, s)
	}
	// The table inside shows its header, the rule, and two of its rows.
	if strings.Count(s, "NAME") != 2 || strings.Count(s, "auth-service") != 2 || strings.Count(s, "billing-worker") != 1 {
		t.Fatalf("inner table:\n%s", s)
	}
}
