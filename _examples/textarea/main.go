// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Command textarea is a tour of the text area petal, in three of its looks:
// a commit message with its label, counter and scrollbar on its border,
// which grows from 4 rows to 6 and then scrolls; notes with a placeholder in
// a filled well, which grows from 1 row to 4; and a hosts file with line
// numbers, whose lines don't wrap but scroll sideways, drawn without a frame
// of its own, in a box of the app's that has its scrollbars.
//
// Each area takes the model's focus, so tab and a click move between them,
// and Root.Key routes keys to the focused one. What the terminal pastes goes
// to the focused area's Update. The line under the areas says what they
// last sent, and the help petal's bar the keys that work there. Every key
// opens on ? or f1: an area types "?", so while one has focus, the bar
// offers f1, the key that still opens them.
//
// Keys: tab and shift+tab move the focus; f1, or ? outside an area, opens
// every key; enter starts a line, and alt+enter submits; the arrows, home
// and end, and pgup and pgdown move the caret, shift with a move selects,
// ctrl+z and ctrl+y undo and redo, and ctrl+c quits. A click places the
// caret, a drag selects, the wheel scrolls, and the scrollbar drags.
package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/_examples/internal/theme"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/help"
	"bloomfx.dev/petals/input"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	tint "github.com/lrstanley/bubbletint/v2"
)

// keys are the app's bindings, on the outermost node.
type keys struct {
	Quit key.Binding
}

func defaultKeys() keys {
	return keys{
		// A priority binding, so it quits from inside an area too.
		// Last in the help bar, and the last it leaves out.
		Quit: key.New("app.quit", "quit", "ctrl+c").WithPriority().WithOrder(1).WithWeight(1),
	}
}

var _ = key.Register(defaultKeys())

// The areas' IDs, which the model's focus moves between.
const (
	fieldMessage bloom.ID = "message"
	fieldNotes   bloom.ID = "notes"
	fieldHosts   bloom.ID = "hosts"
)

const hosts = `127.0.0.1   localhost
::1         localhost ip6-localhost ip6-loopback
10.0.4.12   api.internal.example.com api
10.0.4.13   db.internal.example.com db`

type model struct {
	ui    *bloom.Root
	focus bloom.Focus
	theme *style.Theme
	keys  keys
	w, h  int

	message, notes, hosts *input.Area
	areas                 []*input.Area
	last                  string
	bar                   *help.Bar     // the keys, under the areas
	help                  *help.Overlay // every key, on ?
}

func newModel() *model {
	t := theme.New(tint.TintTokyoNight, colorprofile.TrueColor)
	m := &model{theme: t, keys: defaultKeys(), last: "-"}
	m.ui = bloom.New(bloom.WithColors(theme.Colors(t)), bloom.WithFocus(&m.focus))

	area := func(id bloom.ID, look input.Look) *input.Area {
		return input.NewArea().SetID(id).FocusFrom(&m.focus).Styles(input.StylesFor(t.Scope, look))
	}
	m.message = area(fieldMessage, input.Boxed).Label("Commit message").Rows(4, 6).
		Limit(500).Counter(true).Required(true).
		Validate(func(v string) error {
			if subject, _, _ := strings.Cut(v, "\n"); len(subject) > 50 {
				return errors.New("keep the subject to 50 characters")
			}
			return nil
		})
	m.notes = area(fieldNotes, input.Inset).Label("Notes").Rows(1, 4).
		Placeholder("Anything the reviewer should know…")
	m.hosts = area(fieldHosts, input.Inline).Rows(3, 5).HideScrollbar(true).
		LineNumbers(true).Wrap(bloom.WrapNone).SetValue(hosts)
	m.areas = []*input.Area{m.message, m.notes, m.hosts}
	m.focus.Set(fieldMessage)
	m.bar = help.NewBar(m.ui).Styles(help.DefaultBarStyles(t.Scope))
	hk := help.DefaultKeyMap()
	hk.Toggle = hk.Toggle.WithKeys("?", "f1")
	m.help = help.NewOverlay(m.ui).KeyMap(hk).Styles(help.DefaultOverlayStyles(t.Scope))
	return m
}

// Init does not return the root's Init, which asks the terminal for its
// colors: the theme's are used instead.
func (m *model) Init() tea.Cmd { return nil }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd := m.ui.Update(msg)
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
	case tea.KeyPressMsg:
		// Keys go to the bindings of the layout: the focused area's, then
		// the app's, then the focus keys.
		kcmd, _ := m.ui.Key(msg)
		return m, tea.Batch(cmd, kcmd)
	case input.ChangeMsg:
		m.last = fmt.Sprintf("%s: %d lines", msg.ID, strings.Count(msg.Value, "\n")+1)
	case input.SubmitMsg:
		m.last = fmt.Sprintf("%s: submitted", msg.ID)
	}
	// Anything else, such as text the terminal pastes, goes to the focused
	// area, or to the filter of every key, while it's open.
	for _, a := range m.areas {
		if acmd, used := a.Update(msg, m.ui.Frame()); used {
			cmd = tea.Batch(cmd, acmd)
		}
	}
	hcmd, _ := m.help.Update(msg, m.ui.Frame())
	return m, tea.Batch(cmd, hcmd)
}

func (m *model) View() tea.View {
	v := m.ui.View(m.w, m.h, m.layout())
	v.AltScreen = true
	v.ForegroundColor, v.BackgroundColor = theme.Colors(m.theme)
	return v
}

func (m *model) layout() bloom.Child {
	caption := func(s string) bloom.Child {
		return bloom.Text(s).Style(m.theme.Subtle().Italic(true)).Truncate()
	}
	// On a short screen, a column shrinks the last of its children first,
	// down to its least: each area keeps its frame and a row, which it
	// scrolls, so those above it shrink too.
	areas := bloom.Column(
		caption("boxed · grows from 4 rows to 6, then scrolls · counter"),
		bloom.Auto(m.message).Min(3),
		bloom.Fixed(1, nil),
		caption("inset · placeholder · grows from 1 row to 4"),
		bloom.Auto(m.notes).Min(2),
		bloom.Fixed(1, nil),
		caption("line numbers · lines scroll sideways · in the app's own box"),
		bloom.Auto(m.hostsBox()).Min(3),
	)
	return m.help.Attach(bloom.Column(
		bloom.Fill(bloom.Box(lipgloss.NewStyle().Padding(1, 2), bloom.Row(bloom.Fill(areas).Max(60)))),
		// What the areas last sent, cut short before the keys are, then
		// the keys, from the bindings.
		bloom.Fixed(1, bloom.Row(
			bloom.Fill(bloom.Text(" "+m.last).Style(m.theme.Muted()).Truncate()),
			bloom.Auto(m.bar),
		).Gap(2)),
	).Keys(key.Do(m.keys.Quit, func() tea.Cmd { return tea.Quit })))
}

// hostsBox is the hosts area in a box of the app's, its border lit while
// the area has focus, with the area's title and its scrollbars, which
// follow its text, on the border.
func (m *model) hostsBox() bloom.Child {
	state := style.Idle
	if m.hosts.Focused() {
		state = style.Focus
	}
	sc := m.theme.Scope
	box := sc.Frame(style.Neutral, state).Padding(0, 1)
	// The thumb in the border's color, so it follows the focus as the
	// border does.
	bars := bloom.ScrollbarStyle{ThumbStyle: lipgloss.NewStyle().Foreground(box.GetBorderTopForeground())}
	return bloom.Box(box, m.hosts).
		Edge(bloom.Top, bloom.Start, bloom.Text(" /etc/hosts ").Style(sc.Filled(sc.Text()))).
		Edge(bloom.Right, bloom.Stretch, bloom.ScrollbarOf(m.hosts.TextID()).Style(bars)).
		Edge(bloom.Bottom, bloom.Stretch, bloom.ScrollbarOf(m.hosts.TextID()).Horizontal().Style(bars))
}

func main() {
	if _, err := tea.NewProgram(newModel()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
