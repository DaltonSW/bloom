// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Command keymap is a tour of bloom/key. Every key is a binding with an ID,
// put on the node it belongs to. Each component declares its own, in its
// own file: the file list (files.go), the filter (filter.go), the confirm
// dialog (confirm.go), and the app's on the root (here). Root.Key gives a
// key press to the focused node, then to the nodes it is inside, so the
// panel on the right (help.go), made from Root.Bindings, always shows what
// works now, by scope, and changes as the focus moves.
//
// The filter captures text, so typing "q" there types it rather than
// quitting, while ctrl+c, a priority binding, still quits. "g g" and
// "space f" are sequences: the footer shows the keys pressed so far, and the
// help petal's which-key lists what comes next, once a sequence waits. ctrl+k swaps in a keymap of other keys by ID,
// such as from a config file, and every binding follows; ctrl+g changes the
// glyphs keys are written in, program-wide, and ctrl+l how they're drawn:
// as keycaps, in brackets, or bare.
package main

import (
	"fmt"
	"os"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/_examples/internal/theme"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/help"
	"bloomfx.dev/petals/input"
	tea "charm.land/bubbletea/v2"
)

// The IDs of the nodes keys go to.
const (
	paneFiles  bloom.ID = "files"
	paneFilter bloom.ID = "filter"
	dialogOpen bloom.ID = "confirm"
)

// appKeys are the app's own bindings, on the root, so they work wherever the
// focus is, unless something inside takes the key first.
type appKeys struct {
	Quit, Exit, Glyphs, Kbd, Keymap, Find, Files key.Binding
}

func defaultAppKeys() appKeys {
	return appKeys{
		Quit:   key.New("app.quit", "quit", "q"),
		Exit:   key.New("app.exit", "quit", "ctrl+c").WithPriority().WithHidden(),
		Glyphs: key.New("app.glyphs", "glyphs", "ctrl+g").WithPriority(),
		Kbd:    key.New("app.kbd", "key style", "ctrl+l").WithPriority(),
		Keymap: key.New("app.keymap", "keymap", "ctrl+k").WithPriority(),
		Find:   key.New("app.find", "filter", "space f", "/"),
		Files:  key.New("app.files", "files", "space e"),
	}
}

var _ = key.Register(defaultAppKeys())

// keymaps are the user's keymaps, by binding ID, as a config file would
// have them. The second is emacs-like. IDs from every component mix freely.
var keymaps = []struct {
	name      string
	overrides map[string][]string
}{
	{name: "defaults"},
	{name: "emacs", overrides: map[string][]string{
		"files.up":     {"ctrl+p", "up"},
		"files.down":   {"ctrl+n", "down"},
		"files.top":    {"alt+<", "home"},
		"files.bottom": {"alt+>", "end"},
		"app.quit":     {"ctrl+x ctrl+c"},
		"app.find":     {"ctrl+s"},
		"app.files":    {"ctrl+x d"},
	}},
}

var glyphSets = []struct {
	name string
	g    key.GlyphSet
}{
	{"text", key.Text},
	{"symbols", key.Symbols},
	{"compact", key.Compact},
}

var startFiles = []string{
	"README.md", "go.mod", "bloom.go", "focus.go", "keys.go",
	"layer.go", "mouse.go", "root.go", "text.go", "viewport.go",
}

type model struct {
	ui    *bloom.Root
	focus bloom.Focus
	km    *key.Map
	look  *look
	keys  appKeys
	w, h  int

	keymap, glyphs int
	status         string

	files  *fileList
	filter *input.Text
	dialog *confirmDialog
	help   *helpPanel
	which  *help.WhichKey
}

func newModel() *model {
	m := &model{
		km:     &key.Map{},
		look:   newLook(),
		keys:   defaultAppKeys(),
		status: "tab moves the focus · the panel shows what works now",
	}
	m.ui = bloom.New(bloom.WithFocus(&m.focus), bloom.WithKeymap(m.km))
	m.files = newFileList(paneFiles, m.look, &m.focus, startFiles)
	m.filter = newFilter(paneFilter, m.look, &m.focus, m.files.SetQuery)
	m.dialog = newConfirmDialog(dialogOpen, m.look)
	m.help = &helpPanel{ui: m.ui, look: m.look}
	// The which-key draws keys as the rest of the app does, in the corner.
	m.which = help.NewWhichKey(m.ui).StylesFunc(func() help.WhichKeyStyles {
		st := help.WhichKeyStylesFor(m.look.theme.Scope, help.Popup)
		st.Hints.Kbd = m.look.keys(m.look.theme.On(style.Overlay), style.Idle)
		return st
	})
	m.focus.Set(paneFiles)
	key.SetGlyphs(glyphSets[m.glyphs].g)
	return m
}

func (m *model) Init() tea.Cmd { return m.ui.Init() }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd := m.ui.Update(msg)
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
	case tea.KeyPressMsg:
		// Every key goes through the layout's bindings. A model can take a
		// key before this, or handle what's left after it.
		kcmd, _ := m.ui.Key(msg)
		return m, tea.Batch(cmd, kcmd)
	case tea.PasteMsg, tea.ClipboardMsg:
		// Text the terminal pastes goes to the filter, while it has focus.
		fcmd, _ := m.filter.Update(msg, m.ui.Frame())
		return m, tea.Batch(cmd, fcmd)

	// What the components tell the app.
	case filterDoneMsg:
		m.focus.Set(paneFiles)
	case openMsg:
		m.dialog.Ask(msg.name)
		m.focus.Push(dialogOpen)
	case answerMsg:
		m.dialog.Close()
		m.focus.Pop()
		m.status = "didn't open " + msg.name
		if msg.yes {
			m.status = "opened " + msg.name
		}
	case statusMsg:
		m.status = string(msg)
	}
	return m, cmd
}

func (m *model) View() tea.View {
	v := m.ui.View(m.w, m.h, m.layout())
	v.AltScreen = true
	v.WindowTitle = "bloom/key"
	v.ForegroundColor, v.BackgroundColor = theme.Colors(m.look.theme)
	return v
}

func main() {
	if _, err := tea.NewProgram(newModel()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func (m *model) cycleKeymap() tea.Cmd {
	m.keymap = (m.keymap + 1) % len(keymaps)
	// One Set rebinds every binding with an ID it has, in every component.
	if err := m.km.Set(keymaps[m.keymap].overrides); err != nil {
		m.status = err.Error()
		return nil
	}
	m.status = "keymap: " + keymaps[m.keymap].name
	return nil
}

func (m *model) cycleGlyphs() tea.Cmd {
	m.glyphs = (m.glyphs + 1) % len(glyphSets)
	key.SetGlyphs(glyphSets[m.glyphs].g)
	return nil
}

func (m *model) cycleKbd() tea.Cmd {
	m.look.kbd = (m.look.kbd + 1) % len(kbdLooks)
	return nil
}

func (m *model) handlers() []key.Handler {
	focus := func(id bloom.ID) func() tea.Cmd {
		return func() tea.Cmd { m.focus.Set(id); return nil }
	}
	return []key.Handler{
		key.Do(m.keys.Quit, func() tea.Cmd { return tea.Quit }),
		key.Do(m.keys.Exit, func() tea.Cmd { return tea.Quit }),
		key.Do(m.keys.Find, focus(paneFilter)),
		key.Do(m.keys.Files, focus(paneFiles)),
		key.Do(m.keys.Keymap, m.cycleKeymap),
		key.Do(m.keys.Glyphs, m.cycleGlyphs),
		key.Do(m.keys.Kbd, m.cycleKbd),
	}
}

// layout is a header, the filter and the files beside the help panel, and
// a footer, with the dialog and the which-key over them. The app's
// bindings go on the outermost node.
func (m *model) layout() bloom.Child {
	t := m.look.theme
	setting := func(name, value string) bloom.Child {
		return bloom.Row(bloom.Text(name+" ").Style(t.Muted()), bloom.Text(value).Style(t.Heading()))
	}
	head := bloom.Row(
		bloom.Text(" bloom/key ").Style(t.Tone(style.Primary, style.Solid, style.Idle)),
		setting("keymap", keymaps[m.keymap].name),
		setting("glyphs", glyphSets[m.glyphs].name),
		setting("keys", kbdLooks[m.look.kbd].name),
	).Gap(3)

	footer := bloom.Text(m.status).Style(t.Subtle())
	if p := m.ui.Pending(); p != "" {
		// The keys of the sequence pressed so far.
		footer = bloom.Text("keys: " + key.Format(p) + " …").Style(t.ToneText(style.Warning).Bold(true))
	}

	page := bloom.Box(t.Fill().Padding(1, 2), bloom.Column(
		bloom.Fixed(1, head),
		bloom.Fixed(1, nil),
		bloom.Fill(bloom.Row(
			bloom.Fixed(30, bloom.Column(m.filter, bloom.Fixed(1, nil), bloom.Fill(m.files))),
			bloom.Fill(m.help),
		).Gap(2)),
		bloom.Fixed(1, nil),
		bloom.Fixed(1, footer),
	))

	var layers []bloom.LayerNode
	if m.dialog.IsOpen() {
		layers = append(layers, m.dialog.Layer())
	}
	return m.which.Attach(bloom.Overlay(page, layers...).ID("app").Keys(m.handlers()...))
}
