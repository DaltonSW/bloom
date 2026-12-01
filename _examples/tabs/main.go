// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Command tabs is a tour of the tabs petal. Underlined tabs at the top
// switch between three pages: every look of tabs side by side, an editor's
// files, closable, some with unsaved changes, more than fit, and a sidebar
// of settings down the left.
//
// The page's tabs take [ and ], and 1 to 3, wherever the focus is. Every
// other set of tabs takes the model's focus, so tab and a click move
// between them, and the arrows switch tabs while one has focus. The line at
// the bottom says what changed last, beside the keys that work now, from
// the help petal.
//
// Keys: [ and ] switch pages, as do 1 to 3; tab and shift+tab move the
// focus, the arrows, home and end switch tabs, ctrl+w closes the editor's
// file, ctrl+n opens another, and ctrl+c quits. A click switches tabs, a
// click on × or a middle click closes a file, and the wheel switches tabs.
package main

import (
	"fmt"
	"os"
	"strconv"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/_examples/internal/theme"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/help"
	"bloomfx.dev/petals/nav"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	tint "github.com/lrstanley/bubbletint/v2"
)

// keys are the app's bindings.
type keys struct {
	Open, Quit key.Binding
}

func defaultKeys() keys {
	return keys{
		Open: key.New("app.open", "open file", "ctrl+n"),
		Quit: key.New("app.quit", "quit", "ctrl+c").WithPriority().WithOrder(1),
	}
}

var _ = key.Register(defaultKeys())

// page is one of the pages the top tabs switch between.
type page int

const (
	pageLooks page = iota
	pageEditor
	pageSidebar
)

// captioned is tabs, under a caption saying how they look.
type captioned struct {
	caption string
	tabs    *nav.Tabs[string]
}

type model struct {
	ui    *bloom.Root
	focus bloom.Focus
	theme *style.Theme
	keys  keys
	w, h  int

	pages    *nav.Tabs[page]
	looks    []captioned       // one in each look, on the first page
	border   *nav.Tabs[string] // on the box's border
	files    *nav.Tabs[string]
	settings *nav.Tabs[string]
	opened   int // files opened with ctrl+n

	bar  *help.Bar
	last string
}

// services are the tabs of the looks page.
func services() []nav.Tab[string] {
	return []nav.Tab[string]{
		{Value: "services", Label: "Services"},
		{Value: "deploys", Label: "Deploys", Badge: "3", Tone: style.Warning},
		{Value: "logs", Label: "Logs"},
		{Value: "settings", Label: "Settings"},
	}
}

// files are the editor's files, at first.
func files() []nav.Tab[string] {
	names := []string{
		"main.go", "go.mod", "README.md", "tabs.go", "tabs_test.go", "layout.go",
		"styles.go", "keys.go", "doc.go", "Taskfile.yaml",
	}
	tabs := make([]nav.Tab[string], len(names))
	for i, n := range names {
		tabs[i] = nav.Tab[string]{Value: n, Label: n, Closable: true, Tip: "~/src/petals/nav/" + n}
	}
	tabs[1].Modified = true
	tabs[4].Modified = true
	return tabs
}

func newModel() *model {
	t := theme.New(tint.TintTokyoNight, colorprofile.TrueColor)
	m := &model{theme: t, keys: defaultKeys(), last: "-"}
	m.ui = bloom.New(
		bloom.WithColors(theme.Colors(t)),
		bloom.WithFocus(&m.focus),
		bloom.WithTooltips(bloom.Tooltips{}),
	)
	sc := t.Scope

	m.pages = nav.NewTabs(
		nav.Tab[page]{Value: pageLooks, Label: "Looks"},
		nav.Tab[page]{Value: pageEditor, Label: "Editor", Badge: "2", Tone: style.Warning},
		nav.Tab[page]{Value: pageSidebar, Label: "Sidebar"},
	).Styles(nav.TabsStylesFor(sc, nav.Underline, style.Primary)).
		OnChange(func(msg nav.TabMsg[page]) tea.Cmd {
			m.focus.Clear()
			m.last = "page: " + msg.Value.label()
			return nil
		})

	for _, l := range []struct {
		look    nav.TabsLook
		caption string
	}{
		{nav.Pill, "pill"},
		{nav.CompactPill, "compact pill, which makes room for the active tab"},
		{nav.Folder, "folder"},
		{nav.Powerline, "powerline"},
	} {
		tabs := m.newTabs(l.look.String(), nav.TabsStylesFor(sc, l.look, style.Primary), services()...)
		m.looks = append(m.looks, captioned{caption: l.caption, tabs: tabs})
	}
	pill := m.looks[0].tabs.Tabs()
	pill[3].Disabled, pill[3].Why = true, "Settings need admin"
	m.border = m.newTabs("on-border", nav.TabsStylesFor(sc, nav.OnBorder, style.Primary), services()...)

	m.files = m.newTabs("file", nav.TabsStylesFor(sc, nav.Underline, style.Secondary), files()...).
		OnClose(func(msg nav.CloseMsg[string]) tea.Cmd {
			m.files.Remove(msg.Index)
			m.last = "closed: " + msg.Value
			m.countModified()
			return nil
		})
	// The editor's tabs close with ctrl+w wherever the focus is on its page.
	fkm := nav.DefaultTabsKeyMap().FocusedOnly()
	fkm.Close.Disabled = false
	m.files.KeyMap(fkm)

	m.settings = m.newTabs("settings", nav.TabsStylesFor(sc, nav.Vertical, style.Primary),
		nav.Tab[string]{Value: "general", Label: "General"},
		nav.Tab[string]{Value: "network", Label: "Network", Badge: "2", Tone: style.Danger},
		nav.Tab[string]{Value: "storage", Label: "Storage"},
		nav.Tab[string]{Value: "security", Label: "Security", Disabled: true, Why: "Ask an admin"},
		nav.Tab[string]{Value: "billing", Label: "Billing"},
		nav.Tab[string]{Value: "about", Label: "About"},
	)

	m.bar = help.NewBar(m.ui).Styles(help.DefaultBarStyles(sc))
	return m
}

// newTabs returns tabs of tabs, named name, in st, which take the model's
// focus, leave the page's keys to the page's tabs, and say what they
// switched to.
func (m *model) newTabs(name string, st nav.TabsStyles, tabs ...nav.Tab[string]) *nav.Tabs[string] {
	return nav.NewTabs(tabs...).Styles(st).FocusFrom(&m.focus).
		KeyMap(nav.DefaultTabsKeyMap().FocusedOnly()).
		OnChange(func(msg nav.TabMsg[string]) tea.Cmd {
			m.last = name + ": " + msg.Value
			return nil
		})
}

func (p page) label() string {
	switch p {
	case pageLooks:
		return "looks"
	case pageEditor:
		return "editor"
	case pageSidebar:
		return "sidebar"
	}
	return "page " + strconv.Itoa(int(p))
}

// countModified shows how many files have unsaved changes on the editor's
// page tab.
func (m *model) countModified() {
	n := 0
	for _, f := range m.files.Tabs() {
		if f.Modified {
			n++
		}
	}
	m.pages.Tabs()[pageEditor].Badge = ""
	if n > 0 {
		m.pages.Tabs()[pageEditor].Badge = strconv.Itoa(n)
	}
}

// open opens another file, made active.
func (m *model) open() tea.Cmd {
	m.opened++
	name := fmt.Sprintf("untitled-%d.go", m.opened)
	m.files.SetTabs(append(m.files.Tabs(), nav.Tab[string]{Value: name, Label: name, Closable: true, Modified: true})...)
	m.files.SetValue(name)
	m.last = "opened: " + name
	m.countModified()
	return nil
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
		// Keys go to the bindings of the layout: the focused tabs', the
		// page tabs' and the app's, then the focus keys.
		kcmd, _ := m.ui.Key(msg)
		return m, tea.Batch(cmd, kcmd)
	}
	return m, cmd
}

func (m *model) View() tea.View {
	v := m.ui.View(m.w, m.h, m.layout())
	v.AltScreen = true
	v.MouseMode = tea.MouseModeAllMotion
	v.ForegroundColor, v.BackgroundColor = theme.Colors(m.theme)
	return v
}

func (m *model) caption(s string) bloom.Child {
	return bloom.Text(s).Style(m.theme.Subtle().Italic(true))
}

func (m *model) layout() bloom.Child {
	var body bloom.Child
	pg, _ := m.pages.Value()
	switch pg {
	case pageLooks:
		body = m.looksPage()
	case pageEditor:
		body = m.editorPage()
	case pageSidebar:
		body = m.sidebarPage()
	}
	return bloom.Column(
		m.pages,
		bloom.Fill(bloom.Box(lipgloss.NewStyle().Padding(1, 2), body)),
		bloom.Fixed(1, bloom.Row(bloom.Text(" "+m.last+" ·").Style(m.theme.Muted()), bloom.Fill(m.bar)).Gap(1)),
	).Keys(key.Do(m.keys.Quit, func() tea.Cmd { return tea.Quit }))
}

func (m *model) looksPage() bloom.Child {
	rows := make([]bloom.Child, 0, 2*len(m.looks)+2)
	for _, l := range m.looks {
		rows = append(rows, m.caption(l.caption), l.tabs)
	}
	showing, _ := m.border.Value()
	box := bloom.Box(m.theme.Frame(style.Neutral, style.Idle).Padding(0, 1), bloom.Text("showing "+showing).Style(m.theme.Muted())).
		Edge(bloom.Top, bloom.Start, m.border)
	rows = append(rows, m.caption("on-border"), bloom.Fixed(3, box))
	return bloom.Column(rows...)
}

func (m *model) editorPage() bloom.Child {
	v, ok := m.files.Value()
	text := "no files open: ctrl+n opens one"
	if ok {
		text = "// " + v
	}
	return bloom.Column(
		m.caption("closable, with unsaved changes, more than fit"),
		m.files,
		bloom.Fixed(1, nil),
		bloom.Text(text).Style(m.theme.Muted()),
	).Keys(key.Do(m.keys.Open, m.open))
}

func (m *model) sidebarPage() bloom.Child {
	v, _ := m.settings.Value()
	return bloom.Row(
		bloom.Fixed(18, bloom.Column(m.caption("vertical"), bloom.Fill(m.settings))),
		bloom.Fill(bloom.Box(m.theme.Frame(style.Neutral, style.Idle).Padding(0, 1),
			bloom.Text("the "+v+" settings").Style(m.theme.Muted()))),
	).Gap(2)
}

func main() {
	if _, err := tea.NewProgram(newModel()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
