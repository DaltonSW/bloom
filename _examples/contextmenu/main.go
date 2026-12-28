// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Command contextmenu shows right click menus over a mock file list: one for
// a file, and one for the empty space below the files.
//
// A menu is an overlay.Float that opens where the right button was released.
// It flips to the left of the pointer, or above it, when it would run off
// the screen. It closes on a click outside it, on escape, or once one of its
// items is clicked. The click that closes a menu still reaches the node
// under it, so a right click on another file moves the menu there.
//
// Keys: esc closes the menu, q quits. Everything else is the mouse.
//
// The styles are made from a bloom/style theme in styles.go, and the app's
// key bindings are in keys.go. The menu, in menu.go, uses the key bindings
// of its float.
package main

import (
	"cmp"
	"fmt"
	"os"
	"path"
	"slices"
	"strings"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/_examples/internal/theme"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/on"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	tint "github.com/lrstanley/bubbletint/v2"
)

// screenID names the node that covers the whole screen. The menu is placed
// inside it.
const screenID bloom.ID = "screen"

type file struct {
	name string
	size string
}

type model struct {
	ui   *bloom.Root
	st   styles
	keys keys

	menu menu

	files    []*file // pointers, so that the selected file can be found again after sorting
	selected int
	created  int // the number of files made with "New file", used to name the next one
	status   string
}

func newModel() *model {
	m := &model{
		st:   newStyles(theme.New(tint.TintTokyoNightStorm, colorprofile.TrueColor)),
		keys: defaultKeys(),
		files: []*file{
			{"main.go", "2.1 kB"},
			{"model.go", "4.8 kB"},
			{"view.go", "3.3 kB"},
			{"update.go", "1.7 kB"},
			{"styles.go", "920 B"},
			{"go.mod", "312 B"},
		},
		status: "right click a file, or the empty space below the files",
	}
	m.ui = bloom.New(bloom.WithTheme(m.st.theme))
	m.menu = newMenu(m.ui, m.st, screenID)
	return m
}

func (m *model) Init() tea.Cmd { return m.ui.Init() }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return m, m.ui.Update(msg)
}

func (m *model) View() tea.View {
	return m.ui.View(m.layout())
}

// fileMenu returns the items of the menu for the file at index i.
func (m *model) fileMenu(i int) []action {
	f := m.files[i]
	return []action{
		{label: "Open", run: func() { m.status = "opened " + f.name }},
		{label: "Duplicate", run: func() {
			ext := path.Ext(f.name)
			name := strings.TrimSuffix(f.name, ext) + " copy" + ext
			m.files = slices.Insert(m.files, i+1, &file{name, f.size})
			m.selected, m.status = i+1, "duplicated "+f.name
		}},
		{label: "Copy path", run: func() { m.status = "copied ~/project/" + f.name }},
		rule,
		{label: "Delete", danger: true, run: func() {
			m.files = slices.Delete(m.files, i, i+1)
			m.selected = min(m.selected, len(m.files)-1)
			m.status = "deleted " + f.name
		}},
	}
}

// listMenu returns the items of the menu for the empty space below
// the files.
func (m *model) listMenu() []action {
	return []action{
		{label: "New file", run: func() {
			m.created++
			m.files = append(m.files, &file{fmt.Sprintf("untitled-%d.txt", m.created), "0 B"})
			m.selected, m.status = len(m.files)-1, "created "+m.files[len(m.files)-1].name
		}},
		{label: "Sort by name", run: func() {
			var sel *file
			if m.selected >= 0 {
				sel = m.files[m.selected]
			}
			slices.SortStableFunc(m.files, func(a, b *file) int { return cmp.Compare(a.name, b.name) })
			m.selected, m.status = slices.Index(m.files, sel), "sorted by name"
		}},
	}
}

// layout places the files above the status line, and the menu over both
// while it is open. The app's bindings go on the outermost node, and the
// menu's go on its layer.
func (m *model) layout() bloom.Child {
	rows := make([]bloom.Child, 0, len(m.files)+1)
	for i, f := range m.files {
		st, hover := m.st.item, m.st.hovered
		if i == m.selected {
			st, hover = m.st.selected, m.st.selHover
		}
		label := fmt.Sprintf("%-20s %8s", f.name, f.size)
		rows = append(rows, bloom.Text(label).Style(st).HoverStyle(hover).On(
			on.Click(func() tea.Cmd {
				m.selected, m.status = i, "selected "+f.name
				return nil
			}),
			// A right click selects the file too, as file managers do.
			on.RightClickAt(func(e on.Event) tea.Cmd {
				m.selected, m.status = i, "selected "+f.name
				return m.menu.open(e.Screen, m.fileMenu(i)...)
			}),
		))
	}
	rows = append(rows, bloom.Space())

	base := bloom.Column(
		bloom.Fill(bloom.Box(m.st.panel, bloom.Column(rows...)).
			On(on.RightClickAt(func(e on.Event) tea.Cmd { return m.menu.open(e.Screen, m.listMenu()...) }))),
		bloom.Text(" "+m.status).Style(m.st.status).Truncate(),
	)
	// The overlay is there even while the menu is closed. The files have no
	// IDs, so between frames they are matched by their position in the tree.
	// Removing the overlay would change that position, and a click that
	// closes the menu on press would no longer find its file on release.
	var layers []bloom.LayerNode
	if m.menu.isOpen() {
		layers = append(layers, m.menu.Layer())
	}
	return bloom.Overlay(base.ID(screenID), layers...).Keys(key.Do(m.keys.Quit, func() tea.Cmd { return tea.Quit }))
}

func main() {
	if _, err := tea.NewProgram(newModel()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
