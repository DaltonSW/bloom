// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Command standard is the usual shape of a Bubble Tea program: a sidebar, a
// reader, and a status bar. The sidebar builds its own layout with Layout,
// the reader is a plain component with a View string, and the status bar
// sizes itself. The sidebar is kept by value, as components often are, so
// a click on a page sends a message for Update to handle, rather than
// changing the sidebar in the handler, which would only change a copy.
//
// The example is laid out as the others are: the styles are made from a
// bloom/style theme in styles.go, the app's key bindings are in keys.go,
// each component is in a file of its own, and this file has the model,
// which keeps the components and places them in View.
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
	w, h int

	sidebar sidebar
	reader  reader
	status  statusbar
}

func newModel() *model {
	m := &model{st: newStyles(theme.New(tint.TintEverforestDarkMed, colorprofile.TrueColor)), keys: defaultKeys()}
	m.ui = bloom.New(bloom.WithColors(theme.Colors(m.st.theme)))
	m.sidebar = sidebar{st: m.st}
	m.status = statusbar{st: m.st, msg: "click a page, or " + m.keys.Quit.HelpKey() + " to quit"}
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
		// Keys go to the bindings of the layout, here only the app's own.
		kcmd, _ := m.ui.Key(msg)
		return m, tea.Batch(cmd, kcmd)
	case openMsg:
		m.sidebar.selected, m.reader.page = int(msg), int(msg)
		m.status.msg = "opened " + pages[msg]
	}
	return m, cmd
}

func (m *model) View() tea.View {
	// The layout is simple enough to build here. A screen with more to it
	// builds its layout in a method of its own, as most of the examples do.
	v := m.ui.View(m.w, m.h, bloom.Column(
		bloom.Fill(bloom.Row(
			// The sidebar is placed by pointer, so that the tree doesn't copy it,
			// and its styles, every frame.
			bloom.Fixed(20, &m.sidebar).Collapsible(1),
			bloom.Fill(bloom.Box(m.st.page, bloom.View(&m.reader))).Min(30),
		)),
		m.status,
	).Keys(key.Do(m.keys.Quit, func() tea.Cmd { return tea.Quit })))
	v.AltScreen = true
	// The terminal takes the theme's colors, where terminals let programs
	// set them.
	v.ForegroundColor, v.BackgroundColor = theme.Colors(m.st.theme)
	return v
}

func main() {
	if _, err := tea.NewProgram(newModel()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
