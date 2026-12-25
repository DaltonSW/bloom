// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package palette

import (
	"strings"
	"testing"
	"unicode/utf8"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/feedback"
	"bloomfx.dev/petals/help"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// appKeys are the bindings of the tests' app, on its root.
type appKeys struct {
	Save, Quit, Sidebar, Delete, Move key.Binding
}

func defaultAppKeys() appKeys {
	return appKeys{
		Save:    key.New("file.save", "save", "ctrl+s"),
		Quit:    key.New("app.quit", "quit", "q"),
		Sidebar: key.New("view.sidebar", "toggle sidebar", "ctrl+b"),
		Delete:  key.New("file.delete", "delete", "d"),
		Move:    key.New("list.down", "down", "j").WithHidden(),
	}
}

// still is st opening and closing at once, as a Root rendered without a
// program's frames draws it.
func still(st Styles) Styles {
	st.Open, st.Close = style.Transition{}, style.Transition{}
	return st
}

// rig is a palette over an app with a few bindings of its own, in a Root
// of a w×h screen, with what ran.
type rig struct {
	ui   *bloom.Root
	p    *Model
	keys appKeys
	w, h int
	ran  []string
	// hold keeps the commands streamed in held, rather than giving them to
	// the palette, until release, as though they're still on their way.
	hold bool
	held []tea.Msg
	// readOnly blocks delete, as the app's annotation says.
	readOnly bool
}

func newRig(w, h int) *rig { return newRigWith(w, h, DefaultStyles(style.Default().Scope)) }

// newRigWith is a rig of a palette in st, made still.
func newRigWith(w, h int, st Styles) *rig {
	r := &rig{ui: bloom.New(), keys: defaultAppKeys(), w: w, h: h}
	r.p = New(r.ui).Styles(still(st)).LoadDelay(0).
		Annotate(func(h *help.Hint) {
			if h.ID == r.keys.Delete.ID && r.readOnly {
				h.Status, h.Why = feedback.ReadOnly, "read-only mode is on"
			}
		})
	// The spinner's beats wait for frames the rig doesn't draw.
	r.p.spin = func() tea.Cmd { r.p.spinner.Start(); return nil }
	r.draw()
	return r
}

func (r *rig) did(name string) func() tea.Cmd {
	return func() tea.Cmd { r.ran = append(r.ran, name); return nil }
}

func (r *rig) layout() bloom.Child {
	page := bloom.Text("app").ID("page")
	return r.p.Attach(bloom.Overlay(page).ID("app").Keys(
		key.Do(r.keys.Save, r.did("save")),
		key.Do(r.keys.Quit, r.did("quit")),
		key.Do(r.keys.Sidebar, r.did("sidebar")),
		key.Do(r.keys.Delete, r.did("delete")),
		key.Do(r.keys.Move, r.did("down")),
	))
}

// draw draws the screen, and returns it without its styles.
func (r *rig) draw() string { return screen(r.render()) }

// render draws the screen, with its styles.
func (r *rig) render() string { return r.ui.Render(r.w, r.h, r.layout()) }

// key presses k, as Root.Key routes it, and draws the screen.
func (r *rig) key(k string) *rig {
	cmd, _ := r.ui.Key(press(k))
	// The program draws the frame before the commands' messages arrive.
	r.draw()
	r.run(cmd)
	return r
}

// typing types s, a key a letter.
func (r *rig) typing(s string) *rig {
	for _, c := range s {
		r.key(string(c))
	}
	return r
}

// run runs cmd and what it leads to, giving the Root and the palette each
// message, as a program passes them every message.
func (r *rig) run(cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	switch msg := cmd().(type) {
	case nil:
	case tea.BatchMsg:
		for _, c := range msg {
			r.run(c)
		}
	case streamMsg:
		if r.hold {
			r.held = append(r.held, msg)
			return
		}
		r.update(msg)
	default:
		r.update(msg)
	}
}

// update gives msg to the Root and the palette, as a program does, and
// draws the screen. What the Root returns, its frames' ticks, is left:
// the bindings the tests run return nothing.
func (r *rig) update(msg tea.Msg) {
	r.ui.Update(msg)
	cmd, _ := r.p.Update(msg, r.ui.Frame())
	r.run(cmd)
	r.draw()
}

// release gives the palette the commands held, as they arrive.
func (r *rig) release() {
	held := r.held
	r.held, r.hold = nil, false
	for _, msg := range held {
		r.update(msg)
	}
}

// click presses and releases the left button at x, y, running the
// handlers' commands, and draws the screen.
func (r *rig) click(x, y int) {
	for _, msg := range []tea.Msg{
		tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft},
		tea.MouseReleaseMsg{X: x, Y: y, Button: tea.MouseLeft},
	} {
		cmd := r.ui.Update(msg)
		r.draw()
		r.run(cmd)
	}
	r.draw()
}

// clickOn clicks the first cell of the first s on the screen, failing t
// if there's none.
func (r *rig) clickOn(t *testing.T, s string) {
	t.Helper()
	for y, line := range strings.Split(r.draw(), "\n") {
		if before, _, ok := strings.Cut(line, s); ok {
			r.click(ansi.StringWidth(before), y)
			return
		}
	}
	t.Fatalf("no %q on the screen:\n%s", s, r.draw())
}

// screen is s without its styles, the spaces at the ends of its lines
// trimmed.
func screen(s string) string {
	lines := strings.Split(ansi.Strip(s), "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " ")
	}
	return strings.TrimRight(strings.Join(lines, "\n"), "\n")
}

// press is the key k pressed, such as "enter", "down" or a letter.
func press(k string) tea.KeyPressMsg {
	switch k {
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown}
	case "up":
		return tea.KeyPressMsg{Code: tea.KeyUp}
	case "backspace":
		return tea.KeyPressMsg{Code: tea.KeyBackspace}
	case "tab":
		return tea.KeyPressMsg{Code: tea.KeyTab}
	case "ctrl+s":
		return tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl}
	}
	r, _ := utf8.DecodeRuneInString(k)
	return tea.KeyPressMsg{Code: r, Text: k}
}

// noColor is a scope with no color, where only attributes mark state.
func noColor() style.Scope {
	return style.New(style.Derive(style.Colors{}, style.DepthNone)).Scope
}

// depths are the color depths frames are drawn in: a true color theme of
// its own, the terminal's 16 colors, and none.
func depths() map[string]style.Scope {
	return map[string]style.Scope{
		"truecolor": style.New(style.Derive(style.Colors{
			Bg: lipgloss.Color("#1a1b26"), Fg: lipgloss.Color("#c0caf5"), Paint: true,
		}, style.DepthTrue)).Scope,
		"16":      style.Default().Scope,
		"nocolor": noColor(),
	}
}
