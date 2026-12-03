// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Command dashboard is a service dashboard redrawn at up to 120 frames a
// second: a sidebar that springs open and shut, live sparklines, a log
// stream, a scrolling table, a confirmation dialog that slides up over a
// dimmed backdrop, and a toast for each cell effect. The status bar shows
// how long the layout engine took to draw the last frame.
//
// Keys: up/down select, enter restarts the selected service, tab moves
// focus, ctrl+b toggles the sidebar, 1-6 show a toast with each effect, ?
// lists every key, q quits. Everything can be clicked, the status bar's key
// hints too, which the help petal makes from the bindings. Each key is a
// bloom/key binding with an ID: the app's in keys.go, and each component's
// in its own file. The styles are made from a bloom/style theme in
// styles.go.
package main

import (
	"fmt"
	"os"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/_examples/internal/theme"
	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/style"
	"bloomfx.dev/petals/help"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	tint "github.com/lrstanley/bubbletint/v2"
)

var services = []string{
	"api", "auth", "billing", "cache", "gateway",
	"ingest", "mailer", "search", "storage", "worker",
}

// The IDs of the panes, for focus and layout animation.
const (
	paneSidebar bloom.ID = "sidebar"
	paneMain    bloom.ID = "main"
	paneTable   bloom.ID = "table"
	paneLogs    bloom.ID = "logs"
	paneDialog  bloom.ID = "dialog"
)

type tickMsg time.Time

type model struct {
	ui   *bloom.Root
	st   styles
	keys keys
	w, h int

	focus bloom.Focus
	bar   *help.Bar     // the status bar's key hints, made from the bindings
	help  *help.Overlay // every key, on ?
	frame int
	drawn time.Duration // time the last frame took to lay out and draw

	sidebar  sidebar
	logs     logs
	confirm  confirm // the restart dialog
	toast    toast
	requests *requests
}

func newModel() *model {
	m := &model{st: newStyles(theme.New(tint.TintAtomOneDark, colorprofile.TrueColor)), keys: defaultKeys()}
	m.ui = bloom.New(bloom.WithColors(theme.Colors(m.st.theme)), bloom.WithFocus(&m.focus))
	m.sidebar = sidebar{st: m.st, keys: defaultSidebarKeys(), open: true}
	m.logs = logs{st: m.st}
	m.requests = newRequests(&m.st, &m.sidebar.selected)
	m.confirm = newConfirm(m.st, &m.focus, m.closeDialog)
	m.toast = toast{
		st:   m.st,
		keys: defaultToastKeys(),
		shown: anim.NewPresence(
			anim.Duration(500*time.Millisecond),
			anim.Ease(anim.Linear),
			anim.FPS(120),
		),
	}
	m.bar = help.NewBar(m.ui).StylesFunc(m.barStyles).Annotate(m.annotate)
	m.help = help.NewOverlay(m.ui).StylesFunc(func() help.OverlayStyles {
		return help.DefaultOverlayStyles(m.st.theme.Scope)
	})
	m.focus.Set(paneTable)
	return m
}

func tick() tea.Cmd {
	return tea.Tick(time.Second/30, func(t time.Time) tea.Msg { return tickMsg(t) })
}

// Init does not return the root's Init, which asks the terminal for its
// colors: the theme's are used instead.
func (m *model) Init() tea.Cmd { return tick() }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmds := []tea.Cmd{m.ui.Update(msg)}
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
	case tickMsg:
		m.frame++
		m.requests.tick(m.frame)
		if m.frame%6 == 0 {
			at := time.Time(msg).Format("15:04:05")
			svc := services[m.frame%len(services)]
			m.logs.add(fmt.Sprintf("%s  %-8s %3dms  200 OK", at, svc, 8+m.frame%91))
		}
		cmds = append(cmds, tick())
	case tea.KeyPressMsg:
		// Keys go to the bindings of the layout: the dialog's while it has
		// the focus, and otherwise the app's, then the focus keys.
		kcmd, _ := m.ui.Key(msg)
		cmds = append(cmds, kcmd)
	}
	cmds = append(cmds, anim.Update(msg, &m.confirm.shown, &m.toast.shown))
	return m, tea.Batch(cmds...)
}

func (m *model) View() tea.View {
	start := time.Now()
	v := m.ui.View(m.w, m.h, m.layout())
	m.drawn = time.Since(start)
	v.AltScreen = true
	// The terminal takes the theme's background, where terminals let
	// programs set it.
	_, v.BackgroundColor = theme.Colors(m.st.theme)
	return v
}

// handlers are the app's bindings, with the sidebar's and the toast's,
// which go on the outermost node too: the sidebar's pane can take focus,
// while the selection works whichever pane has it, and the toast has no
// node while it's hidden.
func (m *model) handlers() []key.Handler {
	// In the order the status bar lists them.
	hs := m.sidebar.handlers()
	hs = append(hs,
		key.Do(m.keys.Restart, func() tea.Cmd {
			m.focus.Push(paneDialog)
			return m.confirm.open()
		}),
		key.Do(m.keys.Sidebar, func() tea.Cmd { m.sidebar.open = !m.sidebar.open; return nil }),
	)
	hs = append(hs, m.toast.handlers()...)
	return append(hs, key.Do(m.keys.Quit, func() tea.Cmd { return tea.Quit }))
}

// barStyles are the status bar's styles, on the raised layer it fills.
func (m *model) barStyles() help.BarStyles {
	st := help.BarStylesFor(m.st.theme.On(style.Raised), help.Dots)
	st.Bar = m.st.status
	return st
}

// annotate keeps the status bar short: the effects' keys read as one hint,
// "1-6 effects", and tab as "focus".
func (m *model) annotate(h *help.Hint) {
	effects := m.toast.keys.Effects
	switch h.ID {
	case effects[0].ID:
		h.Help, h.Label = effects[0].HelpKey()+"-"+effects[len(effects)-1].HelpKey(), "effects"
	case m.ui.FocusKeys().Next.ID:
		h.Label = "focus"
	default:
		for _, b := range effects[1:] {
			h.Secondary = h.Secondary || h.ID == b.ID
		}
	}
}

// closeDialog closes the restart dialog, restarting the selected service if
// restart is true.
func (m *model) closeDialog(restart bool) tea.Cmd {
	if restart {
		m.logs.add(fmt.Sprintf("restarting %s…", services[m.sidebar.selected]))
	}
	m.focus.Pop()
	return m.confirm.shown.Hide()
}

// layout places the components on the screen.
func (m *model) layout() bloom.Child {
	title := fmt.Sprintf("◆ fleet  ·  %d services  ·  %s", len(services), services[m.sidebar.selected])

	// The sidebar and the content beside it move together as the sidebar
	// springs open and shut.
	spring := []anim.Option{anim.Spring(14, 0.8), anim.FPS(120)}
	sidebarWidth := 0
	if m.sidebar.open {
		sidebarWidth = 22
	}
	sidebar := bloom.Fixed(sidebarWidth, bloom.Box(m.panel(paneSidebar), &m.sidebar)).
		ID(paneSidebar).
		Focusable().
		Collapsible(1).
		Animate(spring...)

	m.requests.follow(m.sidebar.selected)
	requests := bloom.Fill(bloom.Box(m.panel(paneTable), m.requests.table)).
		ID(paneTable).
		Focusable().
		Min(30)
	logs := bloom.Fixed(46, bloom.Box(m.panel(paneLogs), &m.logs)).
		ID(paneLogs).
		Focusable().
		Collapsible(2)
	content := bloom.Fill(bloom.Column(
		metrics{st: &m.st, frame: m.frame},
		bloom.Fill(bloom.Row(requests, logs).Gap(1)),
	)).ID(paneMain).Min(40).Animate(spring...)

	base := bloom.Column(
		bloom.Text(title).Style(m.st.header),
		bloom.Fill(bloom.Row(sidebar, content).Gap(1)),
		statusbar{st: &m.st, bar: m.bar, drawn: m.drawn},
	)
	// Help's overlay goes over it all, and ? opens it from anywhere.
	return m.help.Attach(bloom.Overlay(base, m.toast.Layer(), m.confirm.Layer(services[m.sidebar.selected])).
		Keys(m.handlers()...))
}

// panel is the frame of pane id, which shows whether it has focus.
func (m *model) panel(id bloom.ID) lipgloss.Style {
	if m.focus.Is(id) {
		return m.st.focused
	}
	return m.st.panel
}

func main() {
	if _, err := tea.NewProgram(newModel(), tea.WithFPS(120)).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
