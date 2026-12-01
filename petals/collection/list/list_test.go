// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package list

import (
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/collection"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// msgs runs cmd and the commands it batches, returning their messages.
func msgs(cmd tea.Cmd) []tea.Msg {
	if cmd == nil {
		return nil
	}
	msg := cmd()
	if b, ok := msg.(tea.BatchMsg); ok {
		var out []tea.Msg
		for _, c := range b {
			out = append(out, msgs(c)...)
		}
		return out
	}
	if msg == nil {
		return nil
	}
	return []tea.Msg{msg}
}

// last returns the last message of type T in ms.
func last[T any](ms []tea.Msg) (T, bool) {
	slices.Reverse(ms)
	return find[T](ms)
}

// find returns the first message of type T in ms.
func find[T any](ms []tea.Msg) (T, bool) {
	for _, m := range ms {
		if v, ok := m.(T); ok {
			return v, true
		}
	}
	var zero T
	return zero, false
}

func press(s string) tea.KeyPressMsg {
	switch s {
	case "up":
		return tea.KeyPressMsg{Code: tea.KeyUp}
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown}
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "space":
		return tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}
	case "home":
		return tea.KeyPressMsg{Code: tea.KeyHome}
	case "backspace":
		return tea.KeyPressMsg{Code: tea.KeyBackspace}
	}
	r, _ := utf8.DecodeRuneInString(s)
	return tea.KeyPressMsg{Code: r, Text: s}
}

// ui is a list on screen in a Root, which routes its keys.
type ui struct {
	t    *testing.T
	root *bloom.Root
	m    *Model
}

func newUI(t *testing.T, m *Model, opts ...bloom.Option) *ui {
	t.Helper()
	u := &ui{t: t, root: bloom.New(opts...), m: m}
	u.draw()
	return u
}

func (u *ui) draw() string { return u.root.Render(40, 10, u.m) }

// keys presses each key in turn, through the Root, drawing the list after
// each, and returns the messages of what they ran.
func (u *ui) keys(ks ...string) []tea.Msg {
	u.t.Helper()
	var out []tea.Msg
	for _, k := range ks {
		cmd, _ := u.root.Key(press(k))
		out = append(out, msgs(cmd)...)
		u.draw()
	}
	return out
}

func services() Items {
	return Items{
		Heading("Deployed"),
		{Key: "gw", Title: "api-gateway", Detail: "ok · 12 replicas", Hint: "v2.4.1"},
		{Key: "router", Title: "apps-router", Hint: "v1.9.0", Badge: "new", Tone: style.Info},
		{Key: "ledger", Title: "ledger-sync", Detail: "degraded · 3/5 ready"},
		Separator(),
		Heading("Staging"),
		{Key: "mock", Title: "api-mock", Disabled: true, Reason: "read-only"},
		{Key: "drop", Title: "drop-tables", Danger: true, Hint: "d"},
	}
}

func cursorKey(m *Model) string {
	_, k, _ := m.Cursor()
	return k
}

func TestFilterTyping(t *testing.T) {
	t.Parallel()

	u := newUI(t, New(services()))
	if got := cursorKey(u.m); got != "gw" {
		t.Fatalf("starts on %q, want the first item, past the heading", got)
	}
	// / opens the filter, which then types the keys the rows bind, such as
	// j, and space, while the arrows still move the cursor.
	u.keys("/", "a", "p", "j")
	if !u.m.Filtering() || u.m.Query() != "apj" {
		t.Fatalf("filtering %v, query %q", u.m.Filtering(), u.m.Query())
	}
	u.keys("backspace")
	if shown, total := u.m.Matched(); shown != 3 || total != 5 {
		t.Fatalf("matched %d of %d, want 3 of 5", shown, total)
	}
	if got := cursorKey(u.m); got != "gw" {
		t.Fatalf("cursor on %q, want the first match", got)
	}
	u.keys("down")
	if got := cursorKey(u.m); got != "router" || u.m.Query() != "ap" {
		t.Fatalf("down: cursor on %q, query %q", got, u.m.Query())
	}

	// Enter applies the filter: it stays, and the keys move the rows again.
	if ms := u.keys("enter"); len(ms) != 0 || u.m.Filtering() || u.m.Query() != "ap" {
		t.Fatalf("enter: filtering %v, query %q, sent %v", u.m.Filtering(), u.m.Query(), ms)
	}
	u.keys("k")
	if got := cursorKey(u.m); got != "gw" {
		t.Fatalf("k, with the filter applied, left the cursor on %q", got)
	}
	// Enter activates now, and esc clears the filter.
	if msg, ok := find[ActivateMsg](u.keys("enter")); !ok || msg.Key != "gw" || msg.ID != u.m.ID() || msg.Item.Hint != "v2.4.1" {
		t.Fatalf("enter, on the rows: %+v %v", msg, ok)
	}
	u.keys("esc")
	if u.m.Query() != "" || u.m.Len() != len(services()) {
		t.Fatalf("esc: query %q, %d rows", u.m.Query(), u.m.Len())
	}
}

func TestFilterEscWhileTyping(t *testing.T) {
	t.Parallel()

	u := newUI(t, New(services()))
	u.keys("/", "l", "e", "esc")
	if u.m.Filtering() || u.m.Query() != "" {
		t.Fatalf("esc while typing: filtering %v, query %q", u.m.Filtering(), u.m.Query())
	}
	// Home goes to the caret while typing, and to the rows after.
	u.keys("down", "down")
	u.keys("/", "home")
	if got := cursorKey(u.m); got != "ledger" {
		t.Fatalf("home, typing, moved the cursor to %q", got)
	}
}

func TestFilterKeepsGroups(t *testing.T) {
	t.Parallel()

	m := New(services()).Filter("a")
	var got []string
	for j := range m.Len() {
		got = append(got, m.Collection().Row(j).Key)
	}
	// The best matches first in each group, under its heading.
	if !slices.Contains(got, "Deployed") || !slices.Contains(got, "Staging") || slices.Contains(got, "") {
		t.Fatalf("shown %v, want both headings, and no separator", got)
	}
	m.FilterHeadings(false)
	if m.Collection().Row(0).Item.Inert {
		t.Fatal("a heading shows with FilterHeadings off")
	}
}

func TestNotFilterable(t *testing.T) {
	t.Parallel()

	m := New(services()).Filterable(false)
	u := newUI(t, m)
	u.keys("/")
	if m.Filtering() {
		t.Fatal("/ opened the filter, with Filterable off")
	}
	m.Typeahead(true)
	u.draw()
	u.keys("l")
	if got := cursorKey(m); got != "ledger" {
		t.Fatalf("typing ahead to l: on %q", got)
	}
}

func TestSelection(t *testing.T) {
	t.Parallel()

	m := New(services()).Selection(SelectMultiple)
	u := newUI(t, m)
	msg, ok := last[SelectMsg](u.keys("space", "down", "space"))
	if !ok || !slices.Equal(msg.Keys, []string{"gw", "router"}) || msg.ID != m.ID() {
		t.Fatalf("select: %+v %v", msg, ok)
	}
	if got := m.count(); got != "2 selected" {
		t.Fatalf("count %q", got)
	}
	// Marks stay through a filter, and the count with them.
	u.keys("/", "l", "e", "enter")
	if got := m.count(); got != "2 selected" || !m.IsSelected("gw") {
		t.Fatalf("count %q, filtered", got)
	}
	m.SetSource(services()[:2])
	if got := m.count(); got != "1 selected" {
		t.Fatalf("count %q, once router is gone", got)
	}
	// What's counted is the new source's.
	if shown, total := m.Matched(); shown != 0 || total != 1 {
		t.Fatalf("matched %d of %d, filtered, in the new source", shown, total)
	}
	m.ClearFilter()
	if m.Len() != 2 {
		t.Fatalf("%d rows unfiltered", m.Len())
	}
	if shown, total := m.Matched(); shown != 1 || total != 1 {
		t.Fatalf("matched %d of %d, unfiltered, in the new source", shown, total)
	}
	m.Selection(SelectSingle)
	if got := m.count(); got != "" {
		t.Fatalf("count %q, in a single selection", got)
	}
}

func TestSelectSpaceTypesInFilter(t *testing.T) {
	t.Parallel()

	m := New(services()).Selection(SelectMultiple)
	u := newUI(t, m)
	u.keys("/", "a", "space")
	if len(m.Selected()) != 0 || m.filter.Value() != "a " {
		t.Fatalf("space while typing: selected %v, value %q", m.Selected(), m.filter.Value())
	}
}

func TestEvents(t *testing.T) {
	t.Parallel()

	var moved, activated []string
	m := New(services()).
		OnMove(func(e Event) tea.Cmd { moved = append(moved, e.Item.Title); return nil }).
		OnActivate(func(e Event) tea.Cmd { activated = append(activated, e.Key); return nil })
	u := newUI(t, m)
	u.keys("down", "enter")
	if !slices.Equal(moved, []string{"apps-router"}) || !slices.Equal(activated, []string{"router"}) {
		t.Fatalf("moved %v, activated %v", moved, activated)
	}
	// A disabled item isn't activated.
	m.SetCursor("mock")
	u.keys("enter")
	if len(activated) != 1 {
		t.Fatalf("activated %v", activated)
	}
}

func TestSharedFocus(t *testing.T) {
	t.Parallel()

	// The list is drawn as one with its own focus is, focused or blurred,
	// as the model's focus reaches it, with no word from the program.
	like := func(focused, filtering bool) string {
		ref := New(services())
		if filtering {
			ref.OpenFilter().Filter("x")
		}
		if !focused {
			ref.Blur()
		}
		return bloom.New().Render(40, 10, ref)
	}

	var focus bloom.Focus
	m := New(services()).SetID("svc").FocusFrom(&focus)
	u := newUI(t, m, bloom.WithFocus(&focus))
	if m.Focused() || u.draw() != like(false, false) {
		t.Fatal("drawn focused before the focus is on it")
	}
	u.keys("down")
	if got := cursorKey(m); got != "gw" {
		t.Fatalf("down, unfocused, moved to %q", got)
	}
	focus.Set("svc")
	if u.draw() != like(true, false) {
		t.Fatal("the rows don't look focused with the list")
	}
	u.keys("down")
	if got := cursorKey(m); got != "router" {
		t.Fatalf("down, focused: on %q", got)
	}
	u.keys("/", "x")
	if m.Query() != "x" {
		t.Fatalf("query %q", m.Query())
	}
	m.SetCursor("gw")
	if v := u.root.View(40, 10, m); v.Cursor == nil {
		t.Fatal("no caret in the open filter")
	}

	// The open filter, and the rows, follow the focus as it leaves, and
	// the caret goes; a paste no longer goes to the filter.
	focus.Clear()
	if u.draw() != like(false, true) {
		t.Fatal("the filter or the rows look focused once the list lost it")
	}
	if v := u.root.View(40, 10, m); v.Cursor != nil {
		t.Fatal("the caret shows in the filter of a list without focus")
	}
	if _, used := m.Update(tea.PasteMsg{Content: "y"}, nil); used || m.Query() != "x" {
		t.Fatalf("a paste reached the filter of a list without focus: %q", m.Query())
	}
	focus.Set("svc")
	if u.draw() != like(true, true) {
		t.Fatal("the filter doesn't look focused again with the list")
	}
}

func TestOwnRouting(t *testing.T) {
	t.Parallel()

	// A program that routes keys itself gives them to Update.
	m := New(services())
	for _, k := range []string{"/", "l", "e", "enter", "enter"} {
		m.Update(press(k), nil)
	}
	if m.Query() != "le" || m.Filtering() {
		t.Fatalf("query %q, filtering %v", m.Query(), m.Filtering())
	}
	cmd, used := m.Update(press("enter"), nil)
	if msg, ok := find[ActivateMsg](msgs(cmd)); !used || !ok || msg.Key != "ledger" {
		t.Fatalf("enter: %+v %v", msg, ok)
	}
	if _, pasted := m.Update(tea.PasteMsg{Content: "x"}, nil); pasted {
		t.Fatal("a paste was used without the filter open")
	}
}

func TestRebind(t *testing.T) {
	t.Parallel()

	var km key.Map
	if err := km.Set(map[string][]string{"list.filter": {"f"}, "collection.down": {"n"}}); err != nil {
		t.Fatal(err)
	}
	m := New(services()).Rebind(&km)
	u := newUI(t, m)
	u.keys("n")
	if got := cursorKey(m); got != "router" {
		t.Fatalf("n: on %q", got)
	}
	u.keys("/")
	if m.Filtering() {
		t.Fatal("/ opened the filter, rebound to f")
	}
	u.keys("f", "n")
	if !m.Filtering() || m.Query() != "n" {
		t.Fatalf("f n: filtering %v, query %q", m.Filtering(), m.Query())
	}

	// A keymap changed later, such as from a settings screen, rebinds the
	// rows too.
	u.keys("esc")
	if err := km.Set(map[string][]string{"list.filter": {"f"}, "collection.down": {"m"}}); err != nil {
		t.Fatal(err)
	}
	u.draw()
	m.SetCursor("gw")
	u.keys("m")
	if got := cursorKey(m); got != "router" {
		t.Fatalf("m, rebound later: on %q", got)
	}
}

func TestTypingKeys(t *testing.T) {
	t.Parallel()

	km := typingKeys(collection.DefaultKeyMap())
	if slices.Contains(km.Down.Keys, "j") || !slices.Contains(km.Down.Keys, "down") || km.Down.Help != "↓" {
		t.Fatalf("down: %v, help %q", km.Down.Keys, km.Down.Help)
	}
	for _, b := range []key.Binding{km.Activate, km.Toggle, km.Home, km.ClearSelection, km.SelectAll} {
		if b.Enabled() {
			t.Fatalf("%s is on while typing", b.ID)
		}
	}
}

func TestDetailLines(t *testing.T) {
	t.Parallel()

	long := Items{{Key: "n", Title: "notifier", Detail: "degraded: three of five replicas ready, two crash looping"}}
	for _, c := range []struct{ n, lines int }{{0, 1}, {1, 2}, {2, 3}, {9, 4}} {
		m := New(long).DetailLines(c.n)
		got := strings.Count(strings.TrimRight(ansi.Strip(bloom.Render(24, 8, m)), " \n"), "\n") + 1
		if got != c.lines {
			t.Fatalf("DetailLines(%d): %d lines, want %d:\n%s", c.n, got, c.lines, ansi.Strip(bloom.Render(24, 8, m)))
		}
	}
}

func TestRender(t *testing.T) {
	t.Parallel()

	var seen []Row
	m := New(services()).Filter("ap").Render(func(r Row) bloom.Child {
		seen = append(seen, r)
		return bloom.Text(r.Item.Hint)
	})
	bloom.Render(40, 10, m)
	if len(seen) == 0 || seen[0].Item.Key != "gw" || !seen[0].Cursor || len(seen[0].Matches) != 2 {
		t.Fatalf("rows drawn: %+v", seen)
	}
	if got := ansi.Strip(bloom.Render(40, 10, m)); !strings.Contains(got, "v2.4.1") || strings.Contains(got, "api-gateway") {
		t.Fatalf("drawn:\n%s", got)
	}
}

func TestScrollbarOnBorder(t *testing.T) {
	t.Parallel()

	sc := style.Default().Scope
	var many Items
	for i := range 30 {
		many = append(many, Item{Title: "item " + strconv.Itoa(i)})
	}
	lastCol := func(m *Model) string {
		var out strings.Builder
		for line := range strings.SplitSeq(ansi.Strip(bloom.Render(20, 8, m)), "\n") {
			r := []rune(line)
			out.WriteRune(r[len(r)-1])
		}
		return out.String()
	}
	// Boxed, the thumb is on the right border.
	if got := lastCol(New(many).Styles(Boxed(DefaultStyles(sc), sc))); !strings.HasPrefix(got, "╮┃") || !strings.HasSuffix(got, "│╯") {
		t.Fatalf("the border, down: %q", got)
	}
	// Without a box, it's in the last column, and hidden, in neither.
	if got := lastCol(New(many).Styles(DefaultStyles(sc))); !strings.HasPrefix(got, "┃") {
		t.Fatalf("the last column, down: %q", got)
	}
	if got := lastCol(New(many).Styles(Boxed(DefaultStyles(sc), sc)).HideScrollbar(true)); strings.Contains(got, "┃") {
		t.Fatalf("the border, hidden: %q", got)
	}
}

func TestOwnFocusInPane(t *testing.T) {
	t.Parallel()

	// A list that keeps its own focus, its frame and its rows, looks
	// focused only while the pane it's in has the model's.
	sc := style.Default().Scope
	inPane := func(m *Model, focused bool) string {
		var f bloom.Focus
		if focused {
			f.Set("pane")
		}
		r := bloom.New(bloom.WithFocus(&f))
		return r.Render(40, 10, bloom.Box(lipgloss.NewStyle(), m).ID("pane").Focusable())
	}
	focused := New(services()).Styles(Boxed(DefaultStyles(sc), sc))
	blurred := New(services()).Styles(Boxed(DefaultStyles(sc), sc))
	blurred.Blur()
	if inPane(focused, true) == inPane(blurred, true) {
		t.Fatal("focused and blurred look the same")
	}
	if inPane(focused, false) != inPane(blurred, true) {
		t.Fatal("drawn focused in a pane without the focus")
	}
}
