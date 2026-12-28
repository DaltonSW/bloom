// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Command contextmenu shows right click menus over a mock file list: one for
// a file, and one for the empty space below the files, with a submenu.
//
// Both are the same menu petal, given its items as it opens where the right
// button was released. It flips to the left of the pointer, or above it, when
// it would run off the screen. The click that closes a menu still reaches the
// node under it, so a right click on another file moves the menu there.
//
// Keys: the arrows move through the open menu, enter picks an item, the first
// letters of an item find it, esc closes the menu, and q quits.
//
// The styles are made from a bloom/style theme in styles.go, and the app's
// key bindings are in keys.go.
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
	"bloomfx.dev/bloom/fx"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/on"
	"bloomfx.dev/petals/feedback"
	"bloomfx.dev/petals/nav/menu"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	tint "github.com/lrstanley/bubbletint/v2"
)

type file struct {
	name string
	size string
}

type model struct {
	ui   *bloom.Root
	st   styles
	keys keys

	menu *menu.Model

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
	m.menu = menu.New().Decorate(func(l bloom.LayerNode) bloom.LayerNode {
		return l.Shadow(1, 1, fx.Dim{Amount: 0.6})
	})
	return m
}

func (m *model) Init() tea.Cmd { return m.ui.Init() }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd := m.ui.Update(msg)
	mcmd, _ := m.menu.Update(msg, m.ui.Frame())
	return m, tea.Batch(cmd, mcmd)
}

func (m *model) View() tea.View {
	return m.ui.View(m.layout())
}

// say returns a function for a menu item that only sets the status line.
func (m *model) say(status string) func() tea.Cmd {
	return func() tea.Cmd { m.status = status; return nil }
}

// fileMenu returns the items of the menu for the file at index i.
func (m *model) fileMenu(i int) []menu.Item {
	f := m.files[i]
	return []menu.Item{
		{Label: "Open", Run: m.say("opened " + f.name)},
		{Label: "Duplicate", Run: func() tea.Cmd {
			ext := path.Ext(f.name)
			name := strings.TrimSuffix(f.name, ext) + " copy" + ext
			m.files = slices.Insert(m.files, i+1, &file{name, f.size})
			m.selected, m.status = i+1, "duplicated "+f.name
			return nil
		}},
		{Label: "Copy path", Run: m.say("copied ~/project/" + f.name)},
		menu.Separator(),
		{Label: "Rename", Status: feedback.ReadOnly, Why: "read-only"},
		{Label: "Delete", Binding: m.keys.Delete, Danger: true, Run: func() tea.Cmd {
			m.files = slices.Delete(m.files, i, i+1)
			m.selected = min(m.selected, len(m.files)-1)
			m.status = "deleted " + f.name
			return nil
		}},
	}
}

// listMenu returns the items of the menu for the empty space below
// the files.
func (m *model) listMenu() []menu.Item {
	return []menu.Item{
		{Label: "New file", Run: func() tea.Cmd {
			m.created++
			m.files = append(m.files, &file{fmt.Sprintf("untitled-%d.txt", m.created), "0 B"})
			m.selected, m.status = len(m.files)-1, "created "+m.files[len(m.files)-1].name
			return nil
		}},
		{Label: "Sort by", Items: []menu.Item{
			{Label: "Name", Run: m.sort("name", func(a, b *file) int { return cmp.Compare(a.name, b.name) })},
			{Label: "Type", Run: m.sort("type", func(a, b *file) int { return cmp.Compare(path.Ext(a.name), path.Ext(b.name)) })},
		}},
	}
}

// sort returns a function that sorts the files with by, and keeps the same
// file selected.
func (m *model) sort(name string, by func(a, b *file) int) func() tea.Cmd {
	return func() tea.Cmd {
		var sel *file
		if m.selected >= 0 {
			sel = m.files[m.selected]
		}
		slices.SortStableFunc(m.files, by)
		m.selected, m.status = slices.Index(m.files, sel), "sorted by "+name
		return nil
	}
}

// layout places the files above the status line, with the menu over both.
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
				return m.menu.SetItems(m.fileMenu(i)...).OpenAt(e.Screen)
			}),
		))
	}
	rows = append(rows, bloom.Space())

	list := bloom.Box(m.st.panel, bloom.Column(rows...)).On(on.RightClickAt(func(e on.Event) tea.Cmd {
		return m.menu.SetItems(m.listMenu()...).OpenAt(e.Screen)
	}))
	return bloom.Box(lipgloss.NewStyle(), m.menu.Attach(bloom.Column(
		bloom.Fill(list),
		bloom.Text(" "+m.status).Style(m.st.status).Truncate(),
	))).Keys(key.Do(m.keys.Quit, func() tea.Cmd { return tea.Quit }))
}

func main() {
	if _, err := tea.NewProgram(newModel()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
