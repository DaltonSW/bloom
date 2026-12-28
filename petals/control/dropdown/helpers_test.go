// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package dropdown

import (
	"strings"
	"time"
	"unicode/utf8"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/internal/redraw"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// regions returns the options for the tests: two groups, with details, a
// hint, and one option that can't be picked.
func regions() []Option[string] {
	return []Option[string]{
		{Value: "eu-west-1", Label: "Dublin", Detail: "eu-west-1", Group: "Europe", Hint: "Ireland, three zones"},
		{Value: "eu-central-1", Label: "Frankfurt", Detail: "eu-central-1", Group: "Europe"},
		{Value: "eu-west-3", Label: "Paris", Detail: "eu-west-3", Group: "Europe"},
		{Value: "ap-south-1", Label: "Mumbai", Detail: "ap-south-1", Group: "Asia Pacific"},
		{Value: "ap-northeast-2", Label: "Seoul", Group: "Asia Pacific", Disabled: true, Why: "no quota"},
	}
}

// still returns st with a menu that opens and closes at once, because no
// program runs here to draw the frames of a fade.
func still(st SelectStyles) SelectStyles {
	st.Float.Open, st.Float.Close = style.Transition{}, style.Transition{}
	return st
}

// screen returns s without its styles, and without the spaces at the ends of
// its lines.
func screen(s string) string {
	lines := strings.Split(ansi.Strip(s), "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " ")
	}
	return strings.TrimRight(strings.Join(lines, "\n"), "\n")
}

// press returns the press of key k, for example "enter", "down" or a letter.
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
	case "space":
		return tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}
	}
	r, _ := utf8.DecodeRuneInString(k)
	return tea.KeyPressMsg{Code: r, Text: k}
}

// rig is a select in a Root, laid out y rows down a w×h screen. sent holds
// the messages the select sent.
type rig struct {
	ui    *bloom.Root
	focus *bloom.Focus
	s     *Select[string]
	w, h  int
	y     int
	sent  []tea.Msg
	// layoutW is the width of the select's slot. The default is 24.
	layoutW int
}

func newRig(s *Select[string], w, h, y int) *rig {
	fc := &bloom.Focus{}
	r := &rig{ui: bloom.New(bloom.WithFocus(fc)), focus: fc, s: s, w: w, h: h, y: y, layoutW: 24}
	s.FocusFrom(fc).Styles(still(s.st()))
	// Commands run at once in these tests, so don't wait for a redraw.
	s.after = func(time.Duration) tea.Cmd { return nil }
	s.Focus()
	r.draw()
	return r
}

func (r *rig) layout() bloom.Child {
	return bloom.Column(
		bloom.Fixed(r.y, nil),
		bloom.Auto(bloom.Row(bloom.Fixed(2, nil), bloom.Fixed(r.layoutW, r.s))),
		bloom.Fill(nil),
	)
}

// draw draws the screen and returns it without its styles.
func (r *rig) draw() string { return screen(r.ui.Render(r.w, r.h, r.layout())) }

// key presses k, routed by Root.Key, and draws the screen.
func (r *rig) key(k string) *rig {
	cmd, _ := r.ui.Key(press(k))
	r.run(cmd)
	r.draw()
	return r
}

// run runs cmd and the commands that follow from it. It gives every
// message to the select, as a program does, and records the messages the
// select sent.
func (r *rig) run(cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	switch msg := cmd().(type) {
	case nil, redraw.Msg:
	case tea.BatchMsg:
		for _, c := range msg {
			r.run(c)
		}
	default:
		if _, ok := msg.(PreviewMsg[string]); ok {
			r.sent = append(r.sent, msg)
		}
		if _, ok := msg.(ChangeMsg[string]); ok {
			r.sent = append(r.sent, msg)
		}
		c, _ := r.s.Update(msg, r.ui.Frame())
		r.run(c)
	}
}

// take returns the messages the select sent since the last call to take.
func (r *rig) take() []tea.Msg {
	out := r.sent
	r.sent = nil
	return out
}

// noColor returns a scope with no color, where only attributes show state.
func noColor() style.Scope {
	return style.New(style.Derive(style.Colors{}, style.DepthNone)).Scope
}

// depths returns a scope for each color depth the frames are drawn in: true
// color with a theme of its own, the terminal's 16 colors, and no color.
func depths() map[string]style.Scope {
	return map[string]style.Scope{
		"truecolor": style.New(style.Derive(style.Colors{
			Bg: lipgloss.Color("#1a1b26"), Fg: lipgloss.Color("#c0caf5"), Paint: true,
		}, style.DepthTrue)).On(style.Surface),
		"16":      style.Default().Scope,
		"nocolor": noColor(),
	}
}
