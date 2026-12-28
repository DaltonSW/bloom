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

// appKeys are the bindings of the app that the tests put under the palette.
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

// still returns st with the palette opening and closing at once, because the
// tests don't draw the frames of an animation.
func still(st Styles) Styles {
	st.Open, st.Close = style.Transition{}, style.Transition{}
	return st
}

// rig is a palette over an app with a few bindings of its own, in a Root
// with a w×h screen. It records what ran.
type rig struct {
	ui   *bloom.Root
	p    *Model
	keys appKeys
	w, h int
	ran  []string
	// hold keeps messages with loaded commands in held, instead of giving
	// them to the palette, as though they haven't arrived yet. release
	// delivers them.
	hold bool
	held []tea.Msg
	// readOnly makes the app's annotation block delete.
	readOnly bool
}

func newRig(w, h int) *rig { return newRigWith(w, h, DefaultStyles(style.Default().Scope)) }

// newRigWith returns a rig with a palette in the styles st, made still.
func newRigWith(w, h int, st Styles) *rig {
	r := &rig{ui: bloom.New(), keys: defaultAppKeys(), w: w, h: h}
	r.p = New(r.ui).Styles(still(st)).LoadDelay(0).
		Annotate(func(h *help.Hint) {
			if h.ID == r.keys.Delete.ID && r.readOnly {
				h.Status, h.Why = feedback.ReadOnly, "read-only mode is on"
			}
		})
	// The spinner would wait for frames that the rig doesn't draw, so
	// drop them.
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

// typing types s, with one key press for each letter.
func (r *rig) typing(s string) *rig {
	for _, c := range s {
		r.key(string(c))
	}
	return r
}

// run runs cmd and the commands that follow from it. It gives each message
// to the Root and the palette, as a program does.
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

// update gives msg to the Root and the palette, as a program does, and draws
// the screen. It ignores the command the Root returns, which only asks for
// frames, because the bindings the tests run return no commands.
func (r *rig) update(msg tea.Msg) {
	r.ui.Update(msg)
	cmd, _ := r.p.Update(msg, r.ui.Frame())
	r.run(cmd)
	r.draw()
}

// release gives the palette the held messages, in the order they arrived.
func (r *rig) release() {
	held := r.held
	r.held, r.hold = nil, false
	for _, msg := range held {
		r.update(msg)
	}
}

// click presses and releases the left button at x, y, runs the commands the
// handlers return, and draws the screen.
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

// clickOn clicks the first cell of the first s on the screen. It fails t if
// s isn't there.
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

// screen returns s without its styles or the spaces at the ends of
// its lines.
func screen(s string) string {
	lines := strings.Split(ansi.Strip(s), "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " ")
	}
	return strings.TrimRight(strings.Join(lines, "\n"), "\n")
}

// press returns a press of the key k, such as "enter", "down" or a letter.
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

// noColor returns a scope with no color, where only text attributes
// mark state.
func noColor() style.Scope {
	return style.New(style.Derive(style.Colors{}, style.DepthNone)).Scope
}

// depths returns the color depths that frames are drawn in: a true color
// theme with its own colors, the terminal's 16 colors, and no color.
func depths() map[string]style.Scope {
	return map[string]style.Scope{
		"truecolor": style.New(style.Derive(style.Colors{
			Bg: lipgloss.Color("#1a1b26"), Fg: lipgloss.Color("#c0caf5"), Paint: true,
		}, style.DepthTrue)).Scope,
		"16":      style.Default().Scope,
		"nocolor": noColor(),
	}
}
