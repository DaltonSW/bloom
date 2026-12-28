// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Command logs demonstrates tailing a long, growing log in a bloom.Viewport.
// The log starts with a quarter of a million lines, and grows while it is
// shown. The viewport lays out and draws only the lines in sight, so
// appending and scrolling cost the same at any length.
//
//   - While the log is scrolled to its end, it follows new lines as tail -f
//     does. Scrolled anywhere else, it stays put.
//   - Lines either wrap at words, or are cut off and scroll sideways. The top
//     line stays at the top when wrapping is turned on or off.
//   - A search marks every match of a regular expression in the lines in
//     sight. Moving between matches also reaches the lines out of sight.
//   - The scrollbars on the border show the scroll position, and can be
//     dragged. Dragging them and turning the wheel both scroll through the
//     same OnScroll function.
//   - The mouse selects text. The rows of a wrapped line are copied as one
//     line, without the line numbers beside them.
//
// Keys: up/down or j/k scroll a line, pgup/pgdown a page, home/end or g/G go
// to the start or the end; left/right or h/l scroll sideways; w turns
// wrapping on and off; # shows or hides line numbers; / searches, n and N
// move between matches, and esc clears the search; p pauses the log; ctrl+c
// copies the selection, or quits when there is none; ? lists every key; q
// quits.
//
// The keys are bloom/key bindings. The log's are on its viewport, in
// logview.go, and the app's are on the outermost node, in keys.go. The help
// petal draws the keys in the status bar, from those bindings. The query
// takes every key while it is typed, so "q" types a letter there. The styles
// are made from a bloom/style theme in styles.go.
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
	"bloomfx.dev/bloom/style"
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

	log    *logview
	bar    *help.Bar     // the key hints, on the status bar's last line
	help   *help.Overlay // lists every key, opened with ?
	paused bool
	status string
}

func newModel() *model {
	m := &model{
		st:     newStyles(theme.New(tint.TintTokyoNight, colorprofile.TrueColor)),
		keys:   defaultKeys(),
		status: "following the log",
	}
	m.ui = bloom.New(bloom.WithTheme(m.st.theme), bloom.WithClipboard(clip.Write))
	m.log = newLogview(m.ui)
	m.log.setStyles(m.st)
	m.log.preload(preloaded)
	m.bar = help.NewBar(m.ui).Annotate(m.annotate).StylesFunc(func(sc style.Scope) help.BarStyles {
		st := help.DefaultBarStyles(sc)
		st.Bar = st.Bar.Padding(0, 1)
		return st
	})
	m.help = help.NewOverlay(m.ui)
	return m
}

func tick() tea.Cmd { return tea.Tick(every, func(time.Time) tea.Msg { return tickMsg{} }) }

func (m *model) Init() tea.Cmd { return tea.Batch(m.ui.Init(), tick()) }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmds := []tea.Cmd{m.ui.Update(msg)}
	// Text pasted from the terminal arrives in its own message. It goes to
	// the query while that is typed, or to the filter in the list of keys
	// while that is open.
	qcmd, _ := m.log.query.Update(msg, m.ui.Frame())
	hcmd, _ := m.help.Update(msg, m.ui.Frame())
	cmds = append(cmds, qcmd, hcmd)
	switch msg := msg.(type) {
	case tickMsg:
		if !m.paused {
			m.log.add()
		}
		cmds = append(cmds, tick())
	case bloom.SelectionMsg:
		m.status = fmt.Sprintf("selected %q; ctrl+c copies", preview(msg.Text))
	case bloom.CopyMsg:
		m.status = fmt.Sprintf("copied %q", preview(msg.Text))
	case statusMsg:
		m.status = string(msg)
	}
	return m, tea.Batch(cmds...)
}

func (m *model) View() tea.View {
	return m.ui.View(m.layout())
}

// handlers returns the app's bindings, for the outermost node.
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

// annotate shows the hint for esc only while there is a search to clear, and
// labels the query's submit key "find".
func (m *model) annotate(h *help.Hint) {
	k := &m.log.keys
	switch h.ID {
	case input.DefaultTextKeyMap().Submit.ID:
		h.Label = "find"
	case k.Clear.ID:
		h.Secondary = m.log.re == nil
	}
}

// preview returns s on one line, cut short enough for the status line.
func preview(s string) string {
	s = strings.ReplaceAll(s, "\n", "⏎")
	if r := []rune(s); len(r) > 40 {
		return string(r[:39]) + "…"
	}
	return s
}

// layout places the log, and the status bar under it.
func (m *model) layout() bloom.Child {
	// The help overlay goes over everything, and ? opens it from anywhere.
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
