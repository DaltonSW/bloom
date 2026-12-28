// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

package menu

import (
	"image"
	"strings"
	"time"
	"unicode/utf8"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/feedback"
	"bloomfx.dev/petals/internal/redraw"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// fileItems returns the menu of a file that the tests use: shortcuts, a
// submenu, an item that can't be picked, a check, and a danger item.
func fileItems() []Item {
	return []Item{
		{ID: "open", Label: "Open", Binding: key.New("file.open", "open", "enter")},
		{ID: "tab", Label: "Open in new tab", Binding: key.New("file.tab", "open in tab", "ctrl+t")},
		{ID: "copy", Label: "Copy path", Binding: key.New("file.copy", "copy path", "y")},
		{Label: "Sort by", Items: []Item{
			{ID: "name", Label: "Name", Kind: Radio, On: true},
			{ID: "modified", Label: "Modified", Kind: Radio},
			{ID: "size", Label: "Size", Kind: Radio},
			Separator(),
			{ID: "desc", Label: "Descending", Kind: Check},
		}},
		Separator(),
		{ID: "rename", Label: "Rename", Binding: key.New("file.rename", "rename", "f2"), Status: feedback.ReadOnly, Why: "read-only"},
		{ID: "hidden", Label: "Show hidden", Kind: Check, On: true},
		Separator(),
		{ID: "delete", Label: "Delete…", Binding: key.New("file.delete", "delete", "delete"), Danger: true},
	}
}

// still returns st with menus that open and close at once, because no
// program runs here to draw the frames of a fade.
func still(st Styles) Styles {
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

// press returns the press of key k, for example "enter", "ctrl+t" or a
// letter.
func press(k string) tea.KeyPressMsg {
	codes := map[string]rune{
		"enter": tea.KeyEnter, "esc": tea.KeyEscape, "tab": tea.KeyTab,
		"up": tea.KeyUp, "down": tea.KeyDown, "left": tea.KeyLeft, "right": tea.KeyRight,
		"home": tea.KeyHome, "end": tea.KeyEnd, "pgup": tea.KeyPgUp, "pgdown": tea.KeyPgDown,
		"delete": tea.KeyDelete, "f2": tea.KeyF2, "menu": tea.KeyMenu,
	}
	if k == "space" {
		return tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}
	}
	if c, ok := codes[k]; ok {
		return tea.KeyPressMsg{Code: c}
	}
	if rest, ok := strings.CutPrefix(k, "ctrl+"); ok {
		r, _ := utf8.DecodeRuneInString(rest)
		return tea.KeyPressMsg{Code: r, Mod: tea.ModCtrl}
	}
	r, _ := utf8.DecodeRuneInString(k)
	return tea.KeyPressMsg{Code: r, Text: k}
}

// rig is a menu in a Root with a w×h screen. The menu is the context menu of
// the whole screen, or with trigger set, attached to that.
type rig struct {
	ui      *bloom.Root
	m       *Model
	w, h    int
	trigger bloom.Child
	clock   time.Time
	picked  []string  // the IDs of the items picked
	waiting []tea.Msg // what the menu sends itself after a delay
}

func newRig(m *Model, w, h int) *rig {
	r := &rig{ui: bloom.New(), m: m, w: w, h: h, clock: time.Unix(1000, 0)}
	m.Styles(still(m.styles.Get()))
	m.now = func() time.Time { return r.clock }
	m.after = func(_ time.Duration, msg tea.Msg) tea.Cmd {
		r.waiting = append(r.waiting, msg)
		return nil
	}
	r.draw()
	return r
}

func (r *rig) layout() bloom.Child {
	if r.trigger != nil {
		return bloom.Column(bloom.Auto(bloom.Row(bloom.Auto(r.m.Attach(r.trigger)))), bloom.Fill(nil))
	}
	return r.m.Area(bloom.Fill(nil))
}

func (r *rig) render() string { return r.ui.Render(r.w, r.h, r.layout()) }

// draw draws the screen and returns it without its styles.
func (r *rig) draw() string { return screen(r.render()) }

// keys presses each of ks, routed by Root.Key, and draws the screen after
// each.
func (r *rig) keys(ks ...string) *rig {
	for _, k := range ks {
		cmd, _ := r.ui.Key(press(k))
		r.run(cmd)
		r.draw()
	}
	return r
}

// openAt opens the menu at the cell x, y.
func (r *rig) openAt(x, y int) *rig {
	r.run(r.m.OpenAt(image.Pt(x, y)))
	r.draw()
	return r
}

// open opens the menu beside what it's attached to.
func (r *rig) open() *rig {
	r.run(r.m.Open())
	r.draw()
	return r
}

// rest gives the menu what it sent itself after a delay, as when the pointer
// rests on an item.
func (r *rig) rest() {
	waiting := r.waiting
	r.waiting = nil
	for _, msg := range waiting {
		cmd, _ := r.m.Update(msg, r.ui.Frame())
		r.run(cmd)
	}
	r.draw()
}

// run runs cmd and records the items picked.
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
	case PickMsg:
		r.picked = append(r.picked, msg.Item.ID)
	}
}

// lit returns the label of the highlighted item that keys act on, or "".
func (r *rig) lit() string {
	if !r.m.IsOpen() {
		return ""
	}
	l := r.m.levels[r.m.active()]
	if j := l.cursor(); r.m.lit > 0 && j >= 0 {
		return l.items[j].Label
	}
	return ""
}

// depths returns a scope for each color depth the frames are drawn in: true
// color with a theme of its own, the terminal's 16 colors, and no color.
func depths() map[string]style.Scope {
	return map[string]style.Scope{
		"truecolor": style.New(style.Derive(style.Colors{
			Bg: lipgloss.Color("#1a1b26"), Fg: lipgloss.Color("#c0caf5"), Paint: true,
		}, style.DepthTrue)).Scope,
		"16":      style.Default().Scope,
		"nocolor": style.New(style.Derive(style.Colors{}, style.DepthNone)).Scope,
	}
}
