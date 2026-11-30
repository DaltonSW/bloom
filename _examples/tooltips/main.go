// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Command tooltips is a deployments view whose tooltips come from bloom.
// The toolbar's icon buttons say what they do: the pointer resting on one
// shows its tooltip after a moment, and the next one along shows at once.
// Most place themselves where they hide the least, and the settings button
// asks for its right side. Images too long for their column are cut with
// "…", and unfold in place while the pointer is over them: moving on along
// the row, onto the status the unfold covers, closes it. A status that
// needs explaining has a tooltip of its own, which finds empty space to go
// in, and a failed one is drawn in red. The secret column is cut too, but is
// marked NoTooltip, so it never shows in full.
//
// Tooltips can go to the status line instead, which holds a TooltipSink.
// The selected row's image is pinned open, so it shows in full as the
// selection moves with the keyboard, and tab moves the focus along the
// toolbar, which shows each button's tooltip.
//
// Keys: tab and shift+tab move the focus along the toolbar, enter and space
// press the focused button, up and down (or k and j) move the selection, t
// sends tooltips to the status line and back, esc clears the selection and
// the focus, q quits.
// A click on a row selects it.
//
// Each key is a binding with an ID, on the node it belongs to: the app's in
// keys.go, on the outermost node, and the table's in table.go, on the
// table. The table takes no focus, so its keys reach it wherever the focus
// is. The status line lists the keys from the bindings, and the styles are
// made from a bloom/style theme in styles.go.
package main

import (
	"fmt"
	"os"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/_examples/internal/theme"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/petals/control"
	"bloomfx.dev/petals/help"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	tint "github.com/lrstanley/bubbletint/v2"
)

type model struct {
	ui   *bloom.Root
	st   styles
	keys keys
	w, h int

	table table
	tools []*control.Button

	focus bloom.Focus
	tips  bloom.Tooltips
	sink  bool // tooltips go to the status line
	note  string
	bar   *help.Bar // the keys, on the status line
}

func newModel() *model {
	m := &model{
		st:   newStyles(theme.New(tint.TintCatppuccinMocha, colorprofile.TrueColor)),
		keys: defaultKeys(),
		note: "prod-eu-1 · 6 services",
	}
	// Root.Key moves the focus with tab, after the layout's bindings.
	m.ui = bloom.New(
		bloom.WithColors(theme.Colors(m.st.theme)),
		bloom.WithFocus(&m.focus),
		bloom.WithTooltips(m.tips),
	)
	m.table = table{st: m.st, keys: defaultTableKeys(), selected: -1}
	m.tools = newTools(m.st.theme, &m.focus, m.press)
	m.bar = help.NewBar(m.ui).Styles(m.st.keys).Annotate(func(h *help.Hint) {
		// The hint beside the keys says tab.
		h.Secondary = h.Secondary || h.ID == m.ui.FocusKeys().Next.ID || h.ID == m.ui.FocusKeys().Press.ID
	})
	return m
}

// Init does not return the root's Init, which asks the terminal for its
// colors: the theme's are used instead.
func (m *model) Init() tea.Cmd { return nil }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmds := []tea.Cmd{m.ui.Update(msg)}
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
	case tea.KeyPressMsg:
		// Keys go to the bindings of the layout, and then move the focus, or
		// press the focused button.
		kcmd, _ := m.ui.Key(msg)
		cmds = append(cmds, kcmd)
	}
	return m, tea.Batch(cmds...)
}

func (m *model) View() tea.View {
	// The toolbar and the table, with the status line at the bottom. The
	// app's bindings go on the outermost node.
	v := m.ui.View(m.w, m.h, bloom.Column(
		bloom.Box(m.st.page, bloom.Column(
			toolbar{st: &m.st, buttons: m.tools, note: m.note},
			bloom.Fixed(1, nil),
			&m.table,
		)),
		bloom.Space(),
		statusline{st: &m.st, bar: m.bar, focusKeys: m.ui.FocusKeys(), sink: m.sink},
	).Keys(m.handlers()...))
	v.AltScreen = true
	// The terminal takes the theme's colors, where terminals let programs
	// set them, and reports focus, which tooltips close on losing.
	v.ForegroundColor, v.BackgroundColor = theme.Colors(m.st.theme)
	v.ReportFocus = true
	return v
}

// handlers are the app's bindings. The tooltips' says where they go, in
// its label, which the status line shows.
func (m *model) handlers() []key.Handler {
	tips := m.keys.Tips
	tips.Label = "tips: float"
	if m.sink {
		tips.Label = "tips: sink"
	}
	return []key.Handler{
		key.Do(m.keys.Clear, func() tea.Cmd {
			m.table.selected = -1
			m.focus.Clear()
			return nil
		}),
		key.Do(tips, func() tea.Cmd {
			m.sink = !m.sink
			mode := bloom.TipDefault
			if m.sink {
				mode = bloom.TipSink
			}
			m.tips.Explicit, m.tips.Truncated = mode, mode
			m.ui.SetTooltips(m.tips)
			return nil
		}),
		key.Do(m.keys.Quit, func() tea.Cmd { return tea.Quit }),
	}
}

// press runs the toolbar button with ID id.
func (m *model) press(id bloom.ID) tea.Cmd {
	name := "every service"
	if m.table.selected >= 0 {
		name = deployments[m.table.selected].service
	}
	switch id {
	case actionRefresh:
		m.note = "refreshed just now"
	case actionDeploy:
		m.note = "deploying " + name
	case actionRollback:
		m.note = "rolling back " + name
	case actionStop:
		m.note = "stopping " + name
	case actionSettings:
		m.note = "no settings yet"
	}
	return nil
}

func main() {
	if _, err := tea.NewProgram(newModel()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
