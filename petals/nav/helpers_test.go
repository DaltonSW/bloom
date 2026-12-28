// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package nav

import (
	"strings"

	"bloomfx.dev/bloom/style"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// screen returns s without its styles or the spaces at the ends of
// its lines.
func screen(s string) string {
	lines := strings.Split(ansi.Strip(s), "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " ")
	}
	return strings.TrimRight(strings.Join(lines, "\n"), "\n")
}

// click returns a press and a release of the left button at x, y.
// middle does the same for the middle button, and wheel returns one
// turn of the wheel.
func click(x, y int) []tea.Msg {
	return []tea.Msg{
		tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft},
		tea.MouseReleaseMsg{X: x, Y: y, Button: tea.MouseLeft},
	}
}

func middle(x, y int) []tea.Msg {
	return []tea.Msg{
		tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseMiddle},
		tea.MouseReleaseMsg{X: x, Y: y, Button: tea.MouseMiddle},
	}
}

func wheel(x, y int, down bool) tea.Msg {
	b := tea.MouseWheelUp
	if down {
		b = tea.MouseWheelDown
	}
	return tea.MouseWheelMsg{X: x, Y: y, Button: b}
}

// letter returns a press of the key for r.
func letter(r rune) tea.KeyPressMsg { return tea.KeyPressMsg{Code: r, Text: string(r)} }

var (
	arrowUp    = tea.KeyPressMsg{Code: tea.KeyUp}
	arrowDown  = tea.KeyPressMsg{Code: tea.KeyDown}
	arrowLeft  = tea.KeyPressMsg{Code: tea.KeyLeft}
	arrowRight = tea.KeyPressMsg{Code: tea.KeyRight}
	home       = tea.KeyPressMsg{Code: tea.KeyHome}
	end        = tea.KeyPressMsg{Code: tea.KeyEnd}
	ctrlW      = tea.KeyPressMsg{Code: 'w', Mod: tea.ModCtrl}
)

// depths returns the color depths that frames are drawn in: a true color
// theme with its own colors, the terminal's 16 colors, and no color.
func depths() map[string]style.Scope {
	return map[string]style.Scope{
		"truecolor": style.New(style.Derive(style.Colors{
			Bg: lipgloss.Color("#1a1b26"), Fg: lipgloss.Color("#c0caf5"), Paint: true,
		}, style.DepthTrue)).Scope,
		"16":      style.New(style.Derive(style.Colors{}, style.Depth16)).Scope,
		"nocolor": style.New(style.Derive(style.Colors{}, style.DepthNone)).Scope,
	}
}

// still returns st with motion off, so the indicator is drawn under the
// active tab rather than on a layer that glides.
func still(st TabsStyles) TabsStyles {
	st.Glide = style.Transition{}
	return st
}

// sample returns the tabs the tests switch between. One has a badge, one is
// closable and has changes, one is only closable, and one is disabled.
func sample() []Tab[string] {
	return []Tab[string]{
		{Value: "services", Label: "Services"},
		{Value: "deploys", Label: "Deploys", Badge: "3", Tone: style.Warning},
		{Value: "logs", Label: "Logs", Closable: true, Modified: true},
		{Value: "settings", Label: "Settings", Closable: true},
		{Value: "admin", Label: "Admin", Disabled: true, Why: "admins only"},
	}
}
