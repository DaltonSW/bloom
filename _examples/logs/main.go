// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Command logs tails a server log of a quarter of a million lines, which
// grows as it is shown, in a bloom.Viewport. The viewport lays out and
// draws only the lines in sight, so appending to the log and scrolling
// through it cost the same at any length.
//
//   - It follows the end of the log while it is there, as tail -f does,
//     and stays put when scrolled away from it.
//   - Lines wrap at words, or are cut off and scroll sideways, and either
//     way the top line stays at the top when the wrapping changes.
//   - A search marks every match of a regular expression in the lines in
//     sight, and moves between them, through the lines out of sight too.
//   - The scrollbars on the border follow it, and drag it, and the wheel
//     scrolls it, with the same function.
//   - Text is selected with the mouse, and the rows of a wrapped line are
//     copied as the one line it is, without the line numbers beside it.
//
// Keys: up/down or j/k scroll a line, pgup/pgdown a page, home/end or g/G
// go to the start or the end; left/right or h/l scroll sideways; w wraps;
// # shows line numbers; / searches, n and N move between matches, and esc
// clears the search; p pauses the log; ctrl+c copies the selection, or quits
// when there is none; ? lists every key; q quits. They are bloom/key
// bindings: the log's on its viewport, in logview.go, and the app's on the
// outermost node, in keys.go. The status bar's keys are the help petal's,
// made from those bindings. The query captures text while it is typed, so
// "q" types a q there. The styles are made from a bloom/style theme in
// styles.go.
package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/_examples/internal/clip"
	"bloomfx.dev/bloom/_examples/internal/theme"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/petals/help"
	"bloomfx.dev/petals/input"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	tint "github.com/lrstanley/bubbletint/v2"
)

const (
	paneLog = "log"
	// preloaded is how many lines the log starts with.
	preloaded = 250_000
	// every is how often a line is added to the log.
	every = 150 * time.Millisecond
)

type tickMsg struct{}

type model struct {
	ui   *bloom.Root
	st   styles
	keys keys
	w, h int

	log    *logview
	bar    *help.Bar     // the keys, as the status bar's last line shows them
	help   *help.Overlay // every key, on ?
	paused bool
	status string
}

func newModel() *model {
	m := &model{
		st:     newStyles(theme.New(tint.TintTokyoNight, colorprofile.TrueColor)),
		keys:   defaultKeys(),
		status: "following the log",
	}
	m.ui = bloom.New(bloom.WithColors(theme.Colors(m.st.theme)), bloom.WithClipboard(clip.Write))
	m.log = newLogview(m.ui)
	m.log.setStyles(m.st)
	m.log.preload(preloaded)
	m.bar = help.NewBar(m.ui).Annotate(m.annotate).StylesFunc(func() help.BarStyles {
		st := help.DefaultBarStyles(m.st.theme.Scope)
		st.Bar = st.Bar.Padding(0, 1)
		return st
	})
	m.help = help.NewOverlay(m.ui).
		StylesFunc(func() help.OverlayStyles { return help.DefaultOverlayStyles(m.st.theme.Scope) })
	return m
}

func tick() tea.Cmd { return tea.Tick(every, func(time.Time) tea.Msg { return tickMsg{} }) }

// Init does not return the root's Init, which asks the terminal for its
// colors: the theme's are used instead.
func (m *model) Init() tea.Cmd { return tick() }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd := m.ui.Update(msg)
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
	case tickMsg:
		if !m.paused {
			m.log.add()
		}
		return m, tea.Batch(cmd, tick())
	case bloom.SelectionMsg:
		m.status = fmt.Sprintf("selected %q; ctrl+c copies", preview(msg.Text))
	case bloom.CopyMsg:
		m.status = fmt.Sprintf("copied %q", preview(msg.Text))
	case statusMsg:
		m.status = string(msg)
	case tea.KeyPressMsg:
		// Keys go to the bindings of the layout: the log's, then the app's.
		kcmd, _ := m.ui.Key(msg)
		return m, tea.Batch(cmd, kcmd)
	case tea.PasteMsg, tea.ClipboardMsg:
		// Text the terminal pastes goes to the query, while it's typed, or
		// to the filter of every key, while it's open.
		qcmd, _ := m.log.query.Update(msg, m.ui.Frame())
		hcmd, _ := m.help.Update(msg, m.ui.Frame())
		return m, tea.Batch(cmd, qcmd, hcmd)
	}
	return m, cmd
}

func (m *model) View() tea.View {
	v := m.ui.View(m.w, m.h, m.layout())
	v.AltScreen = true
	// The terminal takes the theme's colors, where terminals let programs
	// set them.
	v.ForegroundColor, v.BackgroundColor = theme.Colors(m.st.theme)
	return v
}

// handlers are the app's bindings, on the outermost node.
func (m *model) handlers() []key.Handler {
	return []key.Handler{
		key.Do(m.keys.Pause, func() tea.Cmd {
			m.paused = !m.paused
			m.status = map[bool]string{true: "paused", false: "resumed"}[m.paused]
			return nil
		}),
		key.Do(m.keys.Copy, func() tea.Cmd {
			if copied := m.ui.CopySelection(); copied != nil {
				return copied
			}
			return tea.Quit
		}),
		key.Do(m.keys.Quit, func() tea.Cmd { return tea.Quit }),
	}
}

// annotate shows esc while there's a search to clear, and calls the
// query's submit "find".
func (m *model) annotate(h *help.Hint) {
	k := &m.log.keys
	switch h.ID {
	case input.DefaultTextKeyMap().Submit.ID:
		h.Label = "find"
	case k.Clear.ID:
		h.Secondary = m.log.term == ""
	}
}

// preview is s cut to a line short enough for the status line.
func preview(s string) string {
	s = strings.ReplaceAll(s, "\n", "⏎")
	if r := []rune(s); len(r) > 40 {
		return string(r[:39]) + "…"
	}
	return s
}

// layout places the log, and the status bar under it.
func (m *model) layout() bloom.Child {
	// Help's overlay goes over it all, and ? opens it from anywhere.
	return m.help.Attach(bloom.Column(
		bloom.Fill(m.log),
		statusbar{
			st:        &m.st,
			status:    m.status,
			searching: m.log.query.Focused(),
			query:     m.log.query,
			view:      m.log.view(),
			lines:     m.log.buf.Len(),
			paused:    m.paused,
			bar:       m.bar,
		},
	).Keys(m.handlers()...))
}

func main() {
	p := tea.NewProgram(newModel())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
