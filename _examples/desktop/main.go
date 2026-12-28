// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Command desktop demonstrates windows as layers, in a small desktop
// environment. Windows can be:
//
//   - dragged by their title bars, and stay where they are dropped
//   - resized from their bottom right corners
//   - brought to the front with a click
//   - minimized to a taskbar
//   - maximized with a double click on the title
//   - snapped to half of the screen by dragging them against its left or
//     right edge, or made to fill it by dragging them against the top
//   - closed
//
// The desktop starts up behind a splash. A start menu on the taskbar opens
// apps and logs out, which shuts the desktop down behind the splash again. A
// settings app changes the theme.
//
// Each part of the desktop is a component of its own, in internal:
//
//   - theme: the styles, made from the bloom/style theme of a tint. The model
//     and every component keep a copy. A theme.ChangeMsg, passed down through
//     Update, gives each of them the new styles.
//   - wm: the window manager. It keeps the windows, draws each as a layer of
//     the desktop's overlay, and moves, resizes, and snaps them. It also has
//     the key bindings for the window in front.
//   - apps: the apps the windows show, and the desktop's icons.
//   - calc: the calculator app.
//   - taskbar and startmenu: the bar along the bottom, and its start menu.
//   - splash: the splash, and the desktop turning on and off behind it.
//
// This file has the model. It keeps the components and places them in View.
// It also handles the messages in which they ask for something, for example
// to launch an app or to change the theme.
//
// Keys: tab brings the next window to the front; the arrows move the window
// in front, and shift with the arrows resizes it; f maximizes it, m minimizes
// it, and w closes it. Package wm binds these keys, on the window in front. 1
// to 4 open the apps, q logs out, and ctrl+c quits at once. These are bound
// in keys.go, on the outermost node.
package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/_examples/desktop/internal/apps"
	"bloomfx.dev/bloom/_examples/desktop/internal/calc"
	"bloomfx.dev/bloom/_examples/desktop/internal/splash"
	"bloomfx.dev/bloom/_examples/desktop/internal/startmenu"
	"bloomfx.dev/bloom/_examples/desktop/internal/taskbar"
	"bloomfx.dev/bloom/_examples/desktop/internal/theme"
	"bloomfx.dev/bloom/_examples/desktop/internal/wm"
	"bloomfx.dev/bloom/key"
	tea "charm.land/bubbletea/v2"
)

type model struct {
	ui   *bloom.Root
	st   theme.Styles
	keys keys

	splash *splash.Splash
	wm     *wm.Manager
	icons  *apps.Icons
	menu   *startmenu.Menu
	bar    *taskbar.Taskbar
	// calc is the only calculator. The model keeps it, so that its sum
	// survives while its window is closed.
	calc *calc.Calc

	paper string  // the wallpaper, made for the desktop's size
	start tea.Cmd // opens the first windows
}

// windowKey identifies a window by its app and file, so that each app, or
// each file in notes, opens in one window only.
type windowKey struct {
	app  apps.App
	file string // the file a notes window has open
}

func newModel() *model {
	m := &model{st: theme.NewStyles(theme.Tints[0]), keys: defaultKeys()}
	m.ui = bloom.New(bloom.WithTheme(m.st.Theme))
	m.splash = splash.New().SetStyles(m.st)
	m.wm = wm.New(m.ui.Frame, m.say).SetStyles(m.st)
	// The windows take no keys while the desktop is shutting down.
	m.wm.Active = func() bool { return !m.splash.Off() }
	m.icons = apps.NewIcons().SetStyles(m.st)
	m.menu = startmenu.New().SetStyles(m.st)
	m.bar = taskbar.New(m.wm, m.menu).SetStyles(m.st)
	m.calc = calc.New() // open gives it its styles when its window opens

	m.start = tea.Batch(m.open(apps.Files, ""), m.open(apps.Notes, "README.md"), m.open(apps.Calc, ""))
	m.wm.Raise(m.wm.Windows()[1])
	m.say("drag a title to move a window, or its ◢ to resize it; " +
		m.wm.Keys().Cycle.HelpKey() + " cycles; " + m.keys.Logout.HelpKey() + " logs out")
	return m
}

func (m *model) Init() tea.Cmd {
	return tea.Batch(m.ui.Init(), m.start, m.splash.Start(), m.bar.Tick())
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmds := []tea.Cmd{m.ui.Update(msg)}
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		// The desktop is the screen above the taskbar.
		dw, dh := msg.Width, max(msg.Height-1, 0)
		m.wm.Resize(dw, dh)
		m.paper = wallpaper(dw, dh)
	case apps.LaunchMsg:
		cmds = append(cmds, m.launch(msg.App))
	case apps.OpenMsg:
		cmds = append(cmds, m.open(apps.Notes, msg.File))
	case theme.ChangeMsg:
		m.setTheme(*msg.Styles)
	case startmenu.LogoutMsg:
		cmds = append(cmds, m.logout())
	}

	// Each component takes every message too, for its animations and for the
	// styles of a new theme.
	cmds = append(cmds,
		m.splash.Update(msg), m.wm.Update(msg), m.icons.Update(msg), m.menu.Update(msg), m.bar.Update(msg),
	)
	if m.splash.Done() {
		return m, tea.Quit
	}
	return m, tea.Batch(cmds...)
}

func (m *model) View() tea.View {
	// From back to front: the wallpaper, the icons, then the windows, all
	// above the taskbar. The splash decides whether this shows.
	screen := m.splash.Screen(func() bloom.Child {
		return bloom.Column(
			bloom.Fill(bloom.Overlay(
				bloom.Text(m.paper).Style(m.st.Paper),
				append([]bloom.LayerNode{m.icons.Layer()}, m.wm.Layers()...)...,
			)),
			bloom.Fixed(1, m.bar),
		)
	})
	// The bindings go on a slot around the screen, which is the outermost
	// node, so that they work while the splash shows too.
	v := m.ui.View(bloom.Fill(screen).Keys(m.handlers()...))
	v.WindowTitle = "desktop"
	return v
}

// handlers returns the desktop's bindings. While the desktop is shutting
// down, only quitting works.
func (m *model) handlers() []key.Handler {
	on := func() bool { return !m.splash.Off() }
	hs := []key.Handler{
		key.Do(m.keys.Quit, func() tea.Cmd { return tea.Quit }),
		key.Do(m.keys.Logout, m.logout).When(on),
	}
	for i, a := range apps.All {
		hs = append(hs, key.Do(m.keys.Launch[i], func() tea.Cmd { return m.launch(a) }).When(on))
	}
	return hs
}

// say shows a message on the taskbar about what was done last.
func (m *model) say(status string) { m.bar.Status = status }

// launch opens app a. Notes opens with the README.
func (m *model) launch(a apps.App) tea.Cmd {
	if a == apps.Notes {
		return m.open(a, "README.md")
	}
	return m.open(a, "")
}

// open opens a window of app a. For notes, f is the file it shows. If such a
// window is already open, open brings it to the front instead.
func (m *model) open(a apps.App, f string) tea.Cmd {
	wk := windowKey{app: a, file: f}
	if w := m.wm.Find(wk); w != nil {
		return m.wm.Restore(w)
	}
	w := &wm.Window{Key: wk, Title: a.Name(), Glyph: a.Glyph(), Rect: a.Place(), Min: a.Min()}
	switch a {
	case apps.Files:
		w.Content = apps.NewFileList().SetStyles(m.st)
	case apps.Notes:
		notes := apps.NewNotepad(f).SetStyles(m.st)
		w.Title, w.Content, w.Scroll, w.Cascade = f, notes, notes.ScrollID(), true
	case apps.Calc:
		// Set the calculator's styles each time its window opens. While the
		// window is closed, the calculator gets no messages, so it misses
		// theme changes.
		w.Content = m.calc.SetStyles(m.st)
	case apps.Settings:
		w.Content = apps.NewSettings().SetStyles(m.st)
	}
	return m.wm.Open(w)
}

// setTheme switches the model and the root to a new theme. Update then passes
// the same message to each component, for its own copy of the styles.
func (m *model) setTheme(st theme.Styles) {
	m.st = st
	m.say("changed the theme to " + st.Tint.DisplayName)
	m.ui.SetTheme(st.Theme)
}

// logout shuts the desktop down. The desktop closes to the splash, whose
// progress bar runs back down, and then the program quits.
func (m *model) logout() tea.Cmd {
	if m.splash.Off() {
		return nil
	}
	return tea.Batch(m.menu.Hide(), m.splash.Shutdown())
}

// wallpaper returns a w×h field of dots, for the desktop's background.
func wallpaper(w, h int) string {
	var b strings.Builder
	for y := range h {
		for x := range w {
			if (x+y*3)%8 == 0 && y%2 == 0 {
				b.WriteString("·")
			} else {
				b.WriteByte(' ')
			}
		}
		if y < h-1 {
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func main() {
	p := tea.NewProgram(newModel(), tea.WithFilter(bloom.ThrottleMouse(10*time.Millisecond)))
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
