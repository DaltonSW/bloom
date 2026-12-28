// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Command tooltips shows bloom's tooltips on a view of deployments.
//
// The toolbar's icon buttons say what they do. When the pointer rests on
// one, its tooltip shows after a moment, and the next button's then shows at
// once. Most tooltips place themselves where they hide the least. The
// settings button asks for its right side.
//
// Images too long for their column are cut with "…", and unfold in place
// while the pointer is over them. The unfolded text covers the status beside
// it, but closes once the pointer moves along the row onto that status. A
// status that needs explaining has a tooltip of its own, which finds empty
// space to go in. A failed one is drawn in red. The secret column is cut
// too, but is marked NoTooltip, so it never shows in full.
//
// Tooltips can go to the status line instead, which holds a TooltipSink. The
// selected row's image is pinned open, so it shows in full as the keyboard
// moves the selection. Tab moves the focus along the toolbar, which shows
// each button's tooltip.
//
// Keys: tab and shift+tab move the focus along the toolbar, enter and space
// press the focused button, up and down (or k and j) move the selection, t
// sends tooltips to the status line and back, esc clears the selection and
// the focus, q quits. A click on a row selects it.
//
// Each key is a binding with an ID, on the node it belongs to. The app's are
// in keys.go, and go on the outermost node. The table's are in table.go, and
// go on the table. The table takes no focus, so its keys work wherever the
// focus is. The status line lists the keys from the bindings. The styles are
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
	"bloomfx.dev/petals/nav"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	tint "github.com/lrstanley/bubbletint/v2"
)

type model struct {
	ui   *bloom.Root
	st   styles
	keys keys

	table table
	tools []*control.Button

	focus bloom.Focus
	tips  bloom.Tooltips
	sink  bool // whether tooltips go to the status line
	note  string
	line  *nav.StatusBar
	hints *help.Bar // lists the keys, on the status line
}

func newModel() *model {
	m := &model{
		st:   newStyles(theme.New(tint.TintCatppuccinMocha, colorprofile.TrueColor)),
		keys: defaultKeys(),
		note: "prod-eu-1 · 6 services",
	}
	// Tab moves the focus only if no binding in the layout takes the
	// key first.
	m.ui = bloom.New(
		bloom.WithTheme(m.st.theme),
		bloom.WithFocus(&m.focus),
		bloom.WithTooltips(m.tips),
	)
	m.table = table{st: m.st, keys: defaultTableKeys(), selected: -1}
	m.tools = newTools(&m.focus, m.press)
	m.line = nav.NewStatusBar()
	m.hints = help.NewBar(m.ui).Annotate(func(h *help.Hint) {
		// The hint on the status line already mentions tab, so leave the
		// focus keys out of the help bar.
		h.Secondary = h.Secondary || h.ID == m.ui.FocusKeys().Next.ID || h.ID == m.ui.FocusKeys().Press.ID
	})
	return m
}

func (m *model) Init() tea.Cmd { return m.ui.Init() }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return m, m.ui.Update(msg)
}

func (m *model) View() tea.View {
	// Place the toolbar above the table, and the status line at the bottom.
	// The app's bindings go on the outermost node.
	v := m.ui.View(bloom.Column(
		bloom.Box(m.st.page, bloom.Column(
			toolbar{st: &m.st, buttons: m.tools, note: m.note},
			bloom.Fixed(1, nil),
			&m.table,
		)),
		bloom.Space(),
		m.statusLine(),
	).Keys(m.handlers()...))
	v.ReportFocus = true
	return v
}

// statusLine fills the line at the bottom. Its left side is a TooltipSink
// while tooltips go there, and otherwise a hint. Its right side lists the
// keys, from their bindings.
func (m *model) statusLine() *nav.StatusBar {
	left := nav.Segment{Text: "hover an icon, or press " + m.ui.FocusKeys().Next.HelpKey(), MinWidth: 10}
	if m.sink {
		left = nav.Segment{Child: bloom.TooltipSink(), MinWidth: 10}
	}
	return m.line.Left(left).Right(nav.Segment{Child: m.hints, MinWidth: 10, Weight: 1})
}

// handlers returns the handlers of the app's bindings. The label of the
// tooltips binding says where tooltips go, and the status line shows it.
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

// press runs the action of the toolbar button with the given ID.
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
