// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Command standard shows the usual shape of a Bubble Tea program built with
// bloom: a sidebar, a reader, and a status bar.
//
// Each part is a different kind of component. The sidebar builds its own
// layout with a Layout method, the reader is a plain component with a View
// string, and the status bar is a Layout of one line that sizes itself.
//
// The model keeps the sidebar by value, as components often are. A click on
// a page therefore sends a message for Update to handle. A click handler
// that changed the sidebar directly would only change a copy.
//
// The files are organized as in the other examples. styles.go makes the
// styles from a bloom/style theme, keys.go has the app's key bindings, and
// each component has a file of its own. This file has the model, which keeps
// the components and places them in View.
package main

import (
	"fmt"
	"os"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/_examples/internal/theme"
	"bloomfx.dev/bloom/key"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	tint "github.com/lrstanley/bubbletint/v2"
)

// pages are the pages the sidebar lists and the reader shows.
var pages = []string{"Home", "Settings", "About"}

type model struct {
	ui   *bloom.Root
	st   styles
	keys keys

	sidebar sidebar
	reader  reader
	status  statusbar
}

func newModel() *model {
	m := &model{st: newStyles(theme.New(tint.TintEverforestDarkMed, colorprofile.TrueColor)), keys: defaultKeys()}
	m.ui = bloom.New(bloom.WithTheme(m.st.theme))
	m.sidebar = sidebar{st: m.st}
	m.status = statusbar{st: m.st, msg: "click a page, or " + m.keys.Quit.HelpKey() + " to quit"}
	return m
}

func (m *model) Init() tea.Cmd { return m.ui.Init() }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd := m.ui.Update(msg)
	switch msg := msg.(type) {
	case openMsg:
		m.sidebar.selected, m.reader.page = int(msg), int(msg)
		m.status.msg = "opened " + pages[msg]
	}
	return m, cmd
}

func (m *model) View() tea.View {
	// The layout is simple enough to build here. Most of the examples have a
	// larger screen, and build its layout in a method of its own.
	return m.ui.View(bloom.Column(
		bloom.Fill(bloom.Row(
			// The sidebar is placed by pointer, so that the tree doesn't
			// copy the sidebar and its styles every frame.
			bloom.Fixed(20, &m.sidebar).Collapsible(1),
			bloom.Fill(bloom.Box(m.st.page, bloom.View(&m.reader))).Min(30),
		)),
		m.status,
	).Keys(key.Do(m.keys.Quit, func() tea.Cmd { return tea.Quit })))
}

func main() {
	if _, err := tea.NewProgram(newModel()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
