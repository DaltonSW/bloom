// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package input

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// areaHarness draws an area w×h cells with a root, as a program does, and
// gives it messages through the root, keys routed with Root.Key.
type areaHarness struct {
	t    *testing.T
	r    *bloom.Root
	a    *Area
	w, h int
	out  string // the frame last drawn, without styles
}

func newAreaHarness(t *testing.T, a *Area, w, h int) *areaHarness {
	t.Helper()
	hs := &areaHarness{t: t, r: bloom.New(bloom.WithClickDelay(false)), a: a.Styles(plain()), w: w, h: h}
	hs.draw()
	return hs
}

func (hs *areaHarness) draw() {
	hs.out = screen(hs.r.View(hs.w, hs.h, hs.a))
}

// send gives each message to the root, a key through Root.Key, and anything
// else to the area's Update, as a program does, drawing after each. It
// returns the messages the commands send.
func (hs *areaHarness) send(msgs ...tea.Msg) []tea.Msg {
	var out []tea.Msg
	for _, msg := range msgs {
		hs.r.Update(msg)
		if k, ok := msg.(tea.KeyPressMsg); ok {
			cmd, _ := hs.r.Key(k)
			out = append(out, run(cmd)...)
		} else {
			cmd, _ := hs.a.Update(msg, hs.r.Frame())
			out = append(out, run(cmd)...)
		}
		hs.draw()
	}
	return out
}

// typed types s a key at a time, a newline with enter.
func (hs *areaHarness) typed(s string) {
	for _, r := range s {
		if r == '\n' {
			hs.send(enter)
			continue
		}
		hs.send(tea.KeyPressMsg{Code: r, Text: string(r)})
	}
}

func (hs *areaHarness) want(want string) {
	hs.t.Helper()
	if hs.out != want {
		hs.t.Fatalf("drew\n%s\nwant\n%s", hs.out, want)
	}
}

// rows returns how many rows the area's field was drawn.
func (hs *areaHarness) rows() int {
	hs.t.Helper()
	r, ok := hs.r.Frame().Rect(hs.a.ID())
	if !ok {
		hs.t.Fatal("the field wasn't drawn")
	}
	return r.Dy()
}

// The field grows with its lines from its least rows to its most, and then
// scrolls, keeping the caret in sight.
func TestAreaGrows(t *testing.T) {
	hs := newAreaHarness(t, NewArea().Rows(2, 4), 20, 10)
	if got := hs.rows(); got != 2 {
		t.Fatalf("an empty area is %d rows, want its least, 2", got)
	}
	hs.typed("a\nb\nc")
	if got := hs.rows(); got != 3 {
		t.Fatalf("three lines are %d rows", got)
	}
	hs.typed("\nd\ne")
	if got := hs.rows(); got != 4 {
		t.Fatalf("five lines are %d rows, want its most, 4", got)
	}
	// The scrollbar takes the field's last column.
	hs.want(" b\n c                 ┃\n d                 ┃\n e_                ┃")

	// Back up to the top, which scrolls to it.
	hs.send(up, up, up, up)
	hs.want(" a_                ┃\n b                 ┃\n c                 ┃\n d")
}

// Given less room than its least rows, the field shrinks to it, its frame
// whole, down to a row, and scrolls.
func TestAreaShrinks(t *testing.T) {
	st := plain()
	st.Field = st.Field.Border(lipgloss.NormalBorder())
	st.Focused, st.Invalid, st.InvalidFocused, st.Disabled = st.Field, st.Field, st.Field, st.Field
	a := NewArea().Rows(4, 6).SetValue("one\ntwo\nthree")
	a.Blur()
	draw := func(h int) string {
		r := bloom.New()
		r.View(12, h, bloom.Column(bloom.Auto(a.Styles(st))))
		return screen(r.View(12, h, bloom.Column(bloom.Auto(a.Styles(st)))))
	}
	if got, want := draw(10), "┌──────────┐\n│ one      │\n│ two      │\n│ three    │\n│          │\n└──────────┘"; got != want {
		t.Fatalf("with room, drew\n%s\nwant its 4 rows\n%s", got, want)
	}
	if got, want := draw(4), "┌──────────┐\n│ two      │\n│ three    ┃\n└──────────┘"; got != want {
		t.Fatalf("in 4 rows, drew\n%s\nwant\n%s", got, want)
	}
	if got, want := draw(3), "┌──────────┐\n│ three    ┃\n└──────────┘"; got != want {
		t.Fatalf("in 3 rows, drew\n%s\nwant a row of text\n%s", got, want)
	}
}

// With no most rows, the field grows into the room it's given.
func TestAreaFills(t *testing.T) {
	a := NewArea().Rows(1, 0)
	r := bloom.New()
	r.Render(20, 10, bloom.Column(bloom.Text("title"), bloom.Fill(a)))
	if rect, _ := r.Frame().Rect(a.ID()); rect.Dy() != 9 {
		t.Fatalf("the field is %d rows, want the 9 left", rect.Dy())
	}
}

// Lines wrap at words, and up and down move by the rows they wrap to,
// keeping to the caret's column.
func TestAreaWraps(t *testing.T) {
	hs := newAreaHarness(t, NewArea().Rows(1, 5), 14, 6)
	hs.typed("alpha beta gamma delta")
	hs.want(" alpha beta\n gamma delta_")
	hs.send(up)
	hs.want(" alpha beta _\n gamma delta")
	hs.send(tea.KeyPressMsg{Code: tea.KeyHome}, down)
	hs.want(" alpha beta\n _amma delta")
	if got := hs.a.Editor().Cursor(); got != (bloom.Pos{Col: len("alpha beta ")}) {
		t.Fatalf("down from the start of a row: caret at %+v", got)
	}

	// Without wrapping, a line is a row, scrolled sideways.
	hs = newAreaHarness(t, NewArea().Rows(1, 5).Wrap(bloom.WrapNone), 14, 6)
	hs.typed("alpha beta gamma")
	hs.want("  beta gamma_")
}

// Enter starts a line, and alt+enter submits a valid value.
func TestAreaSubmit(t *testing.T) {
	hs := newAreaHarness(t, NewArea().SetID("notes").Required(true), 20, 6)
	if msgs := hs.send(altEnter); len(msgs) != 0 || !hs.a.ShowsErr() {
		t.Fatalf("a blank required area sent %v, showing its error: %v", msgs, hs.a.ShowsErr())
	}
	hs.want(" _\n\n\nrequired           ✗")
	hs.typed("one\ntwo")
	msgs := hs.send(altEnter)
	if !slices.Contains(msgs, tea.Msg(SubmitMsg{ID: "notes", Value: "one\ntwo"})) {
		t.Fatalf("alt+enter sent %v", msgs)
	}
}

// Submit comes before the editing keys, so bound to enter, enter sends the
// value, and shift+enter starts a line.
func TestAreaSubmitOnEnter(t *testing.T) {
	km := DefaultAreaKeyMap()
	km.Submit = km.Submit.WithKeys("enter")
	km.Edit.Newline = km.Edit.Newline.WithKeys("shift+enter")
	var sent []string
	a := NewArea().KeyMap(km).OnSubmit(func(m SubmitMsg) tea.Cmd { sent = append(sent, m.Value); return nil })
	hs := newAreaHarness(t, a, 20, 6)
	hs.typed("hi")
	hs.send(tea.KeyPressMsg{Code: tea.KeyEnter, Mod: tea.ModShift})
	hs.typed("there")
	hs.send(enter)
	if want := []string{"hi\nthere"}; !slices.Equal(sent, want) {
		t.Fatalf("sent %q, want %q", sent, want)
	}
}

// Pasted text keeps its lines and tabs.
func TestAreaPaste(t *testing.T) {
	hs := newAreaHarness(t, NewArea(), 20, 6)
	hs.send(tea.PasteMsg{Content: "a\r\n\tb\rc"})
	if got := hs.a.Value(); got != "a\n\tb\nc" {
		t.Fatalf("pasted %q", got)
	}
}

func TestAreaChange(t *testing.T) {
	hs := newAreaHarness(t, NewArea().SetID("notes"), 20, 6)
	hs.typed("a")
	msgs := hs.send(enter)
	if !slices.Contains(msgs, tea.Msg(ChangeMsg{ID: "notes", Value: "a\n"})) {
		t.Fatalf("enter sent %v", msgs)
	}
	if hs.send(up) != nil {
		t.Fatal("moving the caret sent a change")
	}
}

// The placeholder wraps, with the cursor on its first cell while focused.
func TestAreaPlaceholder(t *testing.T) {
	hs := newAreaHarness(t, NewArea().Rows(2, 4).Placeholder("what the reviewer should know"), 20, 6)
	hs.want(" _hat the reviewer\n should know")
	hs.typed("x")
	hs.want(" x_")
}

// Line numbers and a prompt are drawn before each row, a number only on
// a line's first.
func TestAreaGutters(t *testing.T) {
	a := NewArea().Rows(1, 5).LineNumbers(true).Prompt("> ").SetValue("one\ntwo three four")
	a.Blur()
	hs := newAreaHarness(t, a, 16, 6)
	hs.want(" 1 > one\n 2 > two three\n   > four")

	// A prompt for a line's first row, and another for those it wraps to.
	a.PromptFunc(2, func(row bloom.GutterRow) string {
		if row.Continued {
			return ". "
		}
		return "$ "
	})
	hs.draw()
	hs.want(" 1 $ one\n 2 $ two three\n   . four")

	// An empty area has a line, numbered and prompted before it's typed in.
	b := NewArea().Rows(1, 5).LineNumbers(true).Prompt("> ")
	b.Blur()
	newAreaHarness(t, b, 16, 6).want(" 1 >")
}

// A click places the caret on the row under it, and the wheel scrolls.
func TestAreaMouse(t *testing.T) {
	var focus bloom.Focus
	a := NewArea().SetID("notes").FocusFrom(&focus).Rows(2, 2).SetValue("one\ntwo\nthree\nfour")
	hs := newAreaHarness(t, a, 20, 4)
	hs.r = bloom.New(bloom.WithClickDelay(false), bloom.WithFocus(&focus))
	hs.draw()
	hs.want(" three\n four              ┃")
	hs.r.ClickAt(3, 0) // the field's padding, then "th"
	hs.draw()
	if !a.Focused() {
		t.Fatal("a click must focus the area")
	}
	hs.want(" th_ee\n four              ┃")

	hs.send(tea.MouseWheelMsg{X: 3, Y: 0, Button: tea.MouseWheelUp})
	hs.want(" one               ┃\n two")

	// Up and down keep to the column the click put the caret at.
	hs.send(down)
	hs.want(" three\n fo_r              ┃")
}

func TestAreaValidation(t *testing.T) {
	var focus bloom.Focus
	a := NewArea().SetID("notes").FocusFrom(&focus).Rows(1, 2).
		Validate(func(v string) error {
			if strings.Contains(v, "TODO") {
				return errors.New("no TODOs")
			}
			return nil
		})
	focus.Set("notes")
	hs := newAreaHarness(t, a, 20, 4)
	hs.r = bloom.New(bloom.WithFocus(&focus))
	hs.draw()
	hs.typed("TODO")
	if a.ShowsErr() {
		t.Fatal("the error shows while the value is first typed")
	}
	focus.Clear()
	hs.draw()
	hs.want(" TODO\nno TODOs           ✗")
}

func TestAreaDisabled(t *testing.T) {
	a := NewArea().SetValue("fixed").Disabled(true)
	a.Focus()
	if a.Focused() {
		t.Fatal("a disabled area took focus")
	}
	hs := newAreaHarness(t, a, 20, 4)
	hs.r.ClickAt(3, 0)
	hs.send(tea.KeyPressMsg{Code: 'a', Text: "a"}, enter)
	if a.Focused() || a.Value() != "fixed" {
		t.Fatalf("a disabled area was focused or edited: %q", a.Value())
	}
}

// The node's bindings take no key twice.
func TestAreaHandlersDontConflict(t *testing.T) {
	a := NewArea()
	if cs := key.HandlerConflicts(a.handlers(func() *bloom.Frame { return nil })...); len(cs) > 0 {
		t.Fatal(cs)
	}
}

// With its scrollbars off, the area draws none, and one drawn outside it,
// on a box around it, follows its text.
func TestAreaOuterScrollbar(t *testing.T) {
	a := NewArea().Rows(2, 2).HideScrollbar(true).Styles(plain()).SetValue("one\ntwo\nthree\nfour")
	a.Blur()
	view := func(r *bloom.Root) string {
		return screen(r.View(12, 4, bloom.Box(lipgloss.NewStyle().Border(lipgloss.NormalBorder()), a).
			Edge(bloom.Right, bloom.Stretch, bloom.ScrollbarOf(a.TextID()))))
	}
	r := bloom.New()
	view(r) // the first frame places the viewport, for the scrollbar to follow
	if got, want := view(r), "┌──────────┐\n│ three    │\n│ four     ┃\n└──────────┘"; got != want {
		t.Fatalf("drew\n%s\nwant\n%s", got, want)
	}

	a.HideScrollbar(false)
	view(r)
	if got := view(r); !strings.Contains(got, "four    ┃") {
		t.Fatalf("with its scrollbars on, the area drew no scrollbar of its own:\n%s", got)
	}
}
