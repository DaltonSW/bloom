// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package input

import (
	"errors"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// harness draws an input w cells wide with a root, as a program does, and
// gives it messages through the root, keys routed with Root.Key.
type harness struct {
	t   *testing.T
	r   *bloom.Root
	in  *Text
	w   int
	out string // the frame last drawn, without styles
}

// plain styles mark ghost text as ~, a cell each, and pad the field a cell
// either side, so the text drawn shows them without colors; the terminal
// cursor shows as _ over its cell.
func plain() Styles {
	st := lipgloss.NewStyle()
	cells := func(r string) func(string) string {
		return func(s string) string { return strings.Repeat(r, ansi.StringWidth(s)) }
	}
	s := StylesFor(style.New(style.Derive(style.Colors{}, style.DepthNone)).Scope, Inset)
	s.Field, s.Focused, s.Invalid, s.InvalidFocused, s.Disabled = st.Padding(0, 1), st.Padding(0, 1), st.Padding(0, 1), st.Padding(0, 1), st.Padding(0, 1)
	s.Ghost = st.Transform(cells("~"))
	s.AcceptHint = false
	return s
}

func newHarness(t *testing.T, in *Text, w int) *harness {
	t.Helper()
	hs := &harness{t: t, r: bloom.New(bloom.WithClickDelay(false)), in: in.Styles(plain()), w: w}
	hs.draw()
	return hs
}

func (hs *harness) draw() {
	hs.out = screen(hs.r.View(hs.w, 3, hs.in))
}

// send gives each message to the root, a key through Root.Key, and anything
// else to the input's Update, as a program does, drawing after each.
func (hs *harness) send(msgs ...tea.Msg) {
	for _, msg := range msgs {
		hs.r.Update(msg)
		if k, ok := msg.(tea.KeyPressMsg); ok {
			hs.r.Key(k)
		} else {
			hs.in.Update(msg, hs.r.Frame())
		}
		hs.draw()
	}
}

func (hs *harness) typed(s string) {
	for _, r := range s {
		hs.send(tea.KeyPressMsg{Code: r, Text: string(r)})
	}
}

func (hs *harness) want(want string) {
	hs.t.Helper()
	if hs.out != want {
		hs.t.Fatalf("drew\n%s\nwant\n%s", hs.out, want)
	}
}

// screen is v's content without styles, with the terminal cursor, when it
// shows, drawn as _ over the cell it's on. Trailing spaces on each line,
// and trailing empty lines, are dropped.
func screen(v tea.View) string {
	lines := strings.Split(ansi.Strip(v.Content), "\n")
	if c := v.Cursor; c != nil && c.Y >= 0 && c.Y < len(lines) {
		l := lines[c.Y]
		if w := ansi.StringWidth(l); w <= c.X {
			l += strings.Repeat(" ", c.X-w+1)
		}
		lines[c.Y] = ansi.Cut(l, 0, c.X) + "_" + ansi.Cut(l, c.X+1, ansi.StringWidth(l))
	}
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " ")
	}
	return strings.TrimRight(strings.Join(lines, "\n"), "\n")
}

var (
	left      = tea.KeyPressMsg{Code: tea.KeyLeft}
	right     = tea.KeyPressMsg{Code: tea.KeyRight}
	shiftLeft = tea.KeyPressMsg{Code: tea.KeyLeft, Mod: tea.ModShift}
	home      = tea.KeyPressMsg{Code: tea.KeyHome}
	tab       = tea.KeyPressMsg{Code: tea.KeyTab}
	enter     = tea.KeyPressMsg{Code: tea.KeyEnter}
	esc       = tea.KeyPressMsg{Code: tea.KeyEscape}
	ctrlZ     = tea.KeyPressMsg{Code: 'z', Mod: tea.ModCtrl}
)

// run runs cmd, and the commands of the batches it returns, giving back the
// messages they send.
func run(cmd tea.Cmd) []tea.Msg {
	if cmd == nil {
		return nil
	}
	switch msg := cmd().(type) {
	case tea.BatchMsg:
		var out []tea.Msg
		for _, c := range msg {
			out = append(out, run(c)...)
		}
		return out
	case nil:
		return nil
	default:
		return []tea.Msg{msg}
	}
}

func TestTypingAndCursor(t *testing.T) {
	in := NewText().Placeholder("path")
	in.Blur()
	hs := newHarness(t, in, 20)
	hs.want(" path")
	in.Focus()
	hs.draw()
	hs.want(" _ath") // the cursor on the placeholder's first cell
	hs.typed("kv/app")
	hs.want(" kv/app_")
	hs.send(left, left, shiftLeft, shiftLeft)
	hs.want(" kv_app")
	if got, ok := hs.r.Selection(); !ok || got != "/a" {
		t.Fatalf("the root sees the input's selection: %q, %v", got, ok)
	}
}

func TestUnfocusedIgnoresKeys(t *testing.T) {
	in := NewText()
	in.Blur()
	hs := newHarness(t, in, 20)
	if _, used := in.Update(tea.KeyPressMsg{Code: 'a', Text: "a"}, hs.r.Frame()); used {
		t.Fatal("a blurred input took a key")
	}
	if _, used := in.Update(tea.PasteMsg{Content: "a"}, hs.r.Frame()); used {
		t.Fatal("a blurred input took a paste")
	}
	if _, used := hs.r.Key(tea.KeyPressMsg{Code: 'a', Text: "a"}); used || in.Value() != "" {
		t.Fatal("a blurred input took a key through Root.Key")
	}
}

func TestScrolling(t *testing.T) {
	in := NewText()
	hs := newHarness(t, in, 10) // 8 cells inside the padding, the last kept for the caret
	hs.typed("abcdefghijkl")
	hs.want(" fghijkl_")
	hs.send(home)
	hs.want(" _bcdefg")
	// Moving right within sight doesn't scroll.
	hs.send(right, right)
	hs.want(" ab_defg")
	// Set from the program, the end of the value is in sight at once.
	in.SetValue("0123456789")
	hs.draw()
	hs.want(" 3456789_")
}

func TestPaste(t *testing.T) {
	in := NewText().Limit(12)
	hs := newHarness(t, in, 30)
	hs.send(tea.PasteMsg{Content: "\x1b[1mone\x1b[0m\r\ntwo\tthree\n"})
	if got, want := in.Value(), "one two thre"; got != want {
		t.Fatalf("pasted %q, want %q", got, want)
	}
	hs.want(" one two thre_")
}

func TestGhost(t *testing.T) {
	in := NewText().Suggest(Complete("kv/payments/api", "kv/payments/db"))
	hs := newHarness(t, in, 30)
	hs.typed("kv/pay")
	hs.want(" kv/pay_~~~~~~~~")
	hs.send(tab)
	hs.want(" kv/payments/api_")

	// Right takes it too, only at the end; elsewhere, it moves.
	in.SetValue("")
	hs.typed("kv/payments/d")
	hs.want(" kv/payments/d_")
	hs.send(left)
	hs.want(" kv/payments/_") // no ghost text away from the end
	hs.send(right)
	hs.want(" kv/payments/d_")
	hs.send(right)
	hs.want(" kv/payments/db_")

	// tab without ghost text is left to the owner, to move the focus.
	if _, used := in.Update(tab, hs.r.Frame()); used {
		t.Fatal("tab without ghost text must reach the owner")
	}
}

// A click on the ghost text takes it.
func TestClickGhost(t *testing.T) {
	in := NewText().Suggest(Complete("deploy/api"))
	hs := newHarness(t, in, 30)
	hs.typed("dep")
	hs.r.ClickAt(8, 0)
	hs.draw()
	if got := in.Value(); got != "deploy/api" {
		t.Fatalf("got %q", got)
	}
}

func TestChangeAndSubmit(t *testing.T) {
	in := NewText().SetID("name")
	hs := newHarness(t, in, 20)
	cmd, _ := hs.r.Key(tea.KeyPressMsg{Code: 'a', Text: "a"})
	if got := run(cmd); len(got) != 1 || got[0] != (ChangeMsg{ID: "name", Value: "a"}) {
		t.Fatalf("typing sent %v", got)
	}
	hs.r.Key(left)
	cmd, _ = hs.r.Key(left)
	if got := run(cmd); len(got) != 0 {
		t.Fatalf("moving the caret sent %v", got)
	}
	cmd, _ = hs.r.Key(enter)
	if got := run(cmd); len(got) != 1 || got[0] != (SubmitMsg{ID: "name", Value: "a"}) {
		t.Fatalf("enter sent %v", got)
	}

	var changed []string
	in.OnChange(func(msg ChangeMsg) tea.Cmd { changed = append(changed, msg.Value); return nil })
	hs.typed("b")
	if strings.Join(changed, ",") != "ba" {
		t.Fatalf("OnChange saw %v", changed)
	}
}

func TestValidation(t *testing.T) {
	var submitted []string
	var focus bloom.Focus
	in := NewText().SetID("port").FocusFrom(&focus).Required(true).
		Validate(func(v string) error {
			if len(v) > 3 {
				return errors.New("too long")
			}
			return nil
		}).
		OnSubmit(func(msg SubmitMsg) tea.Cmd { submitted = append(submitted, msg.Value); return nil })
	focus.Set("port")
	hs := newHarness(t, in, 20)
	hs.r = bloom.New(bloom.WithFocus(&focus))
	hs.draw()

	hs.typed("1234")
	if in.Err() == nil || in.ShowsErr() {
		t.Fatalf("the error is known but not shown while typing: %v, shown %v", in.Err(), in.ShowsErr())
	}
	hs.want(" 1234_")

	// It shows once the focus leaves, with the mark at the end of the field,
	// and the error under it.
	focus.Set("elsewhere")
	hs.draw()
	hs.want(" 1234             ✗\ntoo long")

	// Back, it stays as the value changes, until the value is valid.
	focus.Set("port")
	hs.typed("5")
	hs.want(" 12345_           ✗\ntoo long")
	hs.send(enter)
	if len(submitted) != 0 {
		t.Fatalf("submitted an invalid value: %v", submitted)
	}
	hs.send(home, tea.KeyPressMsg{Code: tea.KeyDelete}, tea.KeyPressMsg{Code: tea.KeyDelete})
	hs.want(" _45")
	hs.send(enter)
	if strings.Join(submitted, ",") != "345" {
		t.Fatalf("submitted %v", submitted)
	}

	// Required: blank is an error, which enter shows.
	in.SetValue("")
	if !errors.Is(in.Err(), ErrRequired) {
		t.Fatalf("got %v", in.Err())
	}
	hs.send(enter)
	hs.want(" _                ✗\nrequired")
}

func TestSetErrSurvivesSubmit(t *testing.T) {
	var submitted int
	in := NewText().SetValue("taken").
		OnSubmit(func(SubmitMsg) tea.Cmd { submitted++; return nil })
	hs := newHarness(t, in, 20)
	in.SetErr(errors.New("name taken"))
	in.Required(true) // validating again keeps it, as the value didn't change
	in.Editor().SelectAll()
	hs.send(tea.PasteMsg{Content: "taken"}) // and so does the same value pasted
	hs.send(enter)
	if submitted != 0 || in.Err() == nil {
		t.Fatalf("a value SetErr turned away was submitted: %d, err %v", submitted, in.Err())
	}
	hs.typed("x")
	hs.send(enter)
	if submitted != 1 {
		t.Fatal("an edit must clear SetErr's error")
	}
	in.SetErr(errors.New("name taken"))
	in.SetValue(in.Value())
	if in.Err() != nil {
		t.Fatal("SetValue must clear SetErr's error, even with the same value")
	}
}

func TestRestrictAndPattern(t *testing.T) {
	in := NewText().Restrict(unicode.IsDigit).Limit(4).Counter(true)
	hs := newHarness(t, in, 20)
	hs.typed("1a2b3c4d5")
	hs.want(" 1234_          4/4")

	in = NewText().Pattern(regexp.MustCompile(`^[a-z-]*$`))
	hs = newHarness(t, in, 20)
	hs.typed("Api Gw")
	hs.want(" piw_")
}

func TestClear(t *testing.T) {
	in := NewText().Clearable(true).SetValue("feat/petals")
	hs := newHarness(t, in, 20)
	hs.want(" feat/petals_     ×")
	hs.r.ClickAt(18, 0)
	hs.draw()
	hs.want(" _")
	hs.send(ctrlZ)
	hs.want(" feat/petals_     ×")
	hs.send(esc)
	hs.want(" _")
	// With nothing to clear, esc is left to the owner, such as to close a
	// dialog.
	if _, used := in.Update(esc, hs.r.Frame()); used {
		t.Fatal("esc in an empty input must reach the owner")
	}
}

func TestKeys(t *testing.T) {
	var done []string
	b := func(id string, keys ...string) key.Binding { return key.New(id, id, keys...) }
	km := DefaultKeyMap()
	km.Submit = km.Submit.WithDisabled(true)
	in := NewText().Clearable(true).KeyMap(km).Keys(
		key.Do(b("test.done", "esc", "enter"), func() tea.Cmd { done = append(done, "done"); return nil }),
		key.Do(b("test.q", "q"), func() tea.Cmd { done = append(done, "q"); return nil }),
	)
	hs := newHarness(t, in, 20)
	// A letter is typed, rather than reaching the handlers after the
	// input's, and esc clears before it ends the editing.
	hs.typed("q")
	hs.send(esc)
	hs.want(" _")
	hs.send(esc, enter)
	if !slices.Equal(done, []string{"done", "done"}) {
		t.Fatalf("the input's own keys must come first, got %q", done)
	}
	// Through Update too, as with a program that routes keys itself.
	if _, used := in.Update(esc, hs.r.Frame()); !used || len(done) != 3 {
		t.Fatal("Update must give keys to the added handlers")
	}
	// And only while the input has focus.
	in.Blur()
	hs.draw()
	hs.send(esc)
	if len(done) != 3 {
		t.Fatal("the added handlers must not take keys without focus")
	}
}

// Intercept's handlers come before the input's own, so one takes a letter
// it would type, while its When holds.
func TestIntercept(t *testing.T) {
	closed := 0
	in := NewText()
	in.Intercept(key.Do(key.New("test.close", "close", "?"), func() tea.Cmd { closed++; return nil }).
		When(func() bool { return in.Value() == "" }))
	hs := newHarness(t, in, 20)
	hs.typed("?")
	if closed != 1 || in.Value() != "" {
		t.Fatalf("? on an empty input: closed %d, value %q", closed, in.Value())
	}
	hs.typed("a?")
	if closed != 1 || in.Value() != "a?" {
		t.Fatalf("? after text: closed %d, value %q", closed, in.Value())
	}
}

func TestMouse(t *testing.T) {
	var focus bloom.Focus
	in := NewText().SetID("path").FocusFrom(&focus).SetValue("secret/team-a")
	hs := newHarness(t, in, 20)
	hs.r = bloom.New(bloom.WithClickDelay(false), bloom.WithFocus(&focus))
	hs.draw()
	hs.r.ClickAt(4, 0) // the field's padding, then "sec"
	hs.draw()
	if !in.Focused() {
		t.Fatal("a click must focus the input")
	}
	hs.want(" sec_et/team-a")

	// Drag from "t" of team to the end.
	hs.send(
		tea.MouseClickMsg{X: 8, Y: 0, Button: tea.MouseLeft},
		tea.MouseMotionMsg{X: 14, Y: 0, Button: tea.MouseLeft},
		tea.MouseReleaseMsg{X: 14, Y: 0, Button: tea.MouseLeft},
	)
	if got := in.Editor().SelectedText(); got != "team-a" {
		t.Fatalf("dragged over %q", got)
	}
}

// A click on the placeholder reaches the text under it.
func TestClickPlaceholder(t *testing.T) {
	in := NewText().Placeholder("e.g. team-a/app")
	in.Blur()
	hs := newHarness(t, in, 20)
	hs.r.ClickAt(5, 0)
	hs.draw()
	if !in.Focused() {
		t.Fatal("a click on the placeholder didn't focus the input")
	}
	hs.want(" _.g. team-a/app")
}

func TestWideGraphemes(t *testing.T) {
	in := NewText().SetValue("日本語")
	hs := newHarness(t, in, 20)
	hs.r.ClickAt(4, 0) // the right half of 本
	hs.draw()
	if got := in.Editor().Cursor().Col; got != len("日") {
		t.Fatalf("a click goes before the character under it: %d", got)
	}
}

func TestDisabled(t *testing.T) {
	in := NewText().SetValue("fixed").Disabled(true)
	in.Focus()
	if in.Focused() {
		t.Fatal("a disabled input took focus")
	}
	hs := newHarness(t, in, 20)
	hs.r.ClickAt(3, 0)
	hs.send(tea.KeyPressMsg{Code: 'a', Text: "a"})
	if in.Focused() || in.Value() != "fixed" {
		t.Fatalf("a disabled input was focused or edited: %q", in.Value())
	}
}

// Typing captures text, so a letter bound around the input is typed rather
// than running its binding, while chords still reach theirs.
func TestCapturesText(t *testing.T) {
	in := NewText()
	quit := key.New("app.quit", "quit", "q", "ctrl+q").WithPriority()
	quits := 0
	layout := bloom.Column(in).Keys(key.Do(quit, func() tea.Cmd { quits++; return nil }))
	r := bloom.New()
	r.Render(20, 1, layout)
	r.Key(tea.KeyPressMsg{Code: 'q', Text: "q"})
	r.Key(tea.KeyPressMsg{Code: 'q', Mod: tea.ModCtrl})
	if in.Value() != "q" || quits != 1 {
		t.Fatalf("typed %q, quit %d times", in.Value(), quits)
	}
}

func TestRebind(t *testing.T) {
	km, err := key.NewMap(map[string][]string{"input.accept": {"ctrl+space"}, "textedit.undo": {"ctrl+r"}})
	if err != nil {
		t.Fatal(err)
	}
	in := NewText().Rebind(km).Suggest(Complete("hello"))
	hs := newHarness(t, in, 20)
	hs.typed("he")
	hs.send(tab)
	hs.want(" he_~~")
	hs.send(tea.KeyPressMsg{Code: tea.KeySpace, Mod: tea.ModCtrl})
	hs.want(" hello_")
	hs.send(tea.KeyPressMsg{Code: 'r', Mod: tea.ModCtrl})
	hs.want(" he_~~")
}

// The node's bindings take no key twice.
func TestHandlersDontConflict(t *testing.T) {
	in := NewText().Clearable(true)
	if cs := key.HandlerConflicts(in.handlers(func() *bloom.Frame { return nil })...); len(cs) > 0 {
		t.Fatal(cs)
	}
}
