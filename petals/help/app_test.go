// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package help

import (
	"strings"
	"time"
	"unicode/utf8"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/feedback"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// testApp is a small app with help: a list of files, focused, with its
// keys, the app's keys around it, the bar under it, and the overlay over
// it all.
type testApp struct {
	ui    *bloom.Root
	w, h  int
	focus bloom.Focus
	bar   *Bar
	keys  *Overlay
	ran   []string
	sel   bool // whether a file is selected, for delete
	files struct {
		Up, Down, Open, Delete, Top key.Binding
	}
	app struct {
		Quit, Find key.Binding
	}
}

func newTestApp(sc style.Scope, look Look) *testApp {
	a := &testApp{sel: true}
	a.ui = bloom.New(bloom.WithFocus(&a.focus), bloom.WithTooltips(bloom.Tooltips{Delay: time.Millisecond}))
	a.files.Up = key.New("files.up", "up", "up", "k")
	a.files.Down = key.New("files.down", "down", "down", "j")
	a.files.Open = key.New("files.open", "open", "enter")
	a.files.Delete = key.New("files.delete", "delete", "d")
	a.files.Top = key.New("files.top", "first", "g g")
	a.app.Quit = key.New("app.quit", "quit", "q")
	a.app.Find = key.New("app.find", "filter", "/")
	a.bar = NewBar(a.ui).Styles(BarStylesFor(sc, look))
	a.keys = NewOverlay(a.ui).Styles(DefaultOverlayStyles(sc))
	a.focus.Set("files")
	return a
}

func (a *testApp) do(id string) func() tea.Cmd {
	return func() tea.Cmd { a.ran = append(a.ran, id); return nil }
}

func (a *testApp) layout() bloom.Child {
	files := bloom.Text("README.md\ngo.mod").ID("files").Focusable().Keys(
		key.Do(a.files.Up, a.do("files.up")),
		key.Do(a.files.Down, a.do("files.down")),
		key.Do(a.files.Open, a.do("files.open")),
		key.Do(a.files.Delete, a.do("files.delete")).When(func() bool { return a.sel }),
		key.Do(a.files.Top, a.do("files.top")),
	)
	page := bloom.Column(bloom.Fill(files), bloom.Fixed(1, a.bar))
	return a.keys.Attach(bloom.Box(lipgloss.NewStyle(), page).ID("app").Keys(
		key.Do(a.app.Quit, a.do("app.quit")),
		key.Do(a.app.Find, a.do("app.find")),
	))
}

// annotate has the bar and the overlay annotate hints with fn.
func (a *testApp) annotate(fn func(*Hint)) {
	a.bar.Annotate(fn)
	a.keys.Annotate(fn)
}

func (a *testApp) Init() tea.Cmd { return nil }

// Update is the app's, for steep to drive: a Root routes its keys and the
// mouse.
func (a *testApp) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd := a.ui.Update(msg)
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.w, a.h = msg.Width, msg.Height
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			return a, tea.Quit
		}
		kcmd, _ := a.ui.Key(msg)
		cmd = tea.Batch(cmd, kcmd)
	}
	return a, cmd
}

// View draws the app, with what it ran on its last line.
func (a *testApp) View() tea.View {
	ran := "ran: -"
	if len(a.ran) > 0 {
		ran = "ran: " + strings.Join(a.ran, " ")
	}
	return a.ui.View(a.w, a.h, bloom.Column(bloom.Fill(a.layout()), bloom.Fixed(1, bloom.Text(ran))))
}

// render draws the app at w by h, and again, as bindings are read as the
// frame before has them.
func (a *testApp) render(w, h int) string {
	a.ui.Render(w, h, a.layout())
	return a.ui.Render(w, h, a.layout())
}

// press gives the app a key, as its Update would.
func (a *testApp) press(k string) tea.Cmd {
	cmd, _ := a.ui.Key(keyPress(k))
	return cmd
}

// keyPress returns the key press of k, a key as [key.Valid] takes it.
func keyPress(k string) tea.KeyPressMsg {
	switch k {
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}
	case "up":
		return tea.KeyPressMsg{Code: tea.KeyUp}
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown}
	case "backspace":
		return tea.KeyPressMsg{Code: tea.KeyBackspace}
	}
	r, _ := utf8.DecodeRuneInString(k)
	return tea.KeyPressMsg{Code: r, Text: k}
}

// strip strips s of its styles and of the spaces that end its lines.
func strip(s string) string {
	lines := strings.Split(ansi.Strip(s), "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " ")
	}
	return strings.Join(lines, "\n")
}

// denyDelete marks delete as denied.
func denyDelete(h *Hint) {
	if h.ID == "files.delete" {
		h.Status, h.Why = feedback.Denied, "needs write access"
	}
}
