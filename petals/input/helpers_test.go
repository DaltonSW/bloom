// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package input

import (
	"strings"

	"bloomfx.dev/bloom/style"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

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

// keys the tests press.
var (
	left      = tea.KeyPressMsg{Code: tea.KeyLeft}
	right     = tea.KeyPressMsg{Code: tea.KeyRight}
	shiftLeft = tea.KeyPressMsg{Code: tea.KeyLeft, Mod: tea.ModShift}
	home      = tea.KeyPressMsg{Code: tea.KeyHome}
	tab       = tea.KeyPressMsg{Code: tea.KeyTab}
	enter     = tea.KeyPressMsg{Code: tea.KeyEnter}
	esc       = tea.KeyPressMsg{Code: tea.KeyEscape}
	ctrlZ     = tea.KeyPressMsg{Code: 'z', Mod: tea.ModCtrl}
	up        = tea.KeyPressMsg{Code: tea.KeyUp}
	down      = tea.KeyPressMsg{Code: tea.KeyDown}
	altEnter  = tea.KeyPressMsg{Code: tea.KeyEnter, Mod: tea.ModAlt}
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
