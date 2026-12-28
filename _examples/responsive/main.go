// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Command responsive is a reader that shows ways to adapt a layout to the
// terminal's size.
//
//   - As the terminal narrows, the details panel collapses first, and the
//     article list second.
//   - The toolbar is a component that rebuilds itself for the space it gets.
//   - The tags wrap onto as many lines as they need.
//   - The reader is a Viewport, which pages by its height on screen.
//   - The status bar is a Measurer. It shows what bloom.Solve finds in the
//     frame about to be drawn.
//   - Below the size the reader needs, bloom.MinSize replaces the layout
//     with a note that says the window is too small.
//
// Keys: up/down pick an article, pgup/pgdown or j/k scroll, q quits. The
// mouse wheel scrolls the reader and a click picks an article.
//
// Each key is a binding with an ID, in keys.go. The app's go on the
// outermost node, and the reader's go on the reader. Nothing takes the
// focus, so keys reach the reader's bindings without it. While the window is
// too small, the reader isn't drawn, so its keys do nothing. The styles are
// made from a bloom/style theme in styles.go.
package main

import (
	"fmt"
	"os"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/_examples/internal/theme"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/bloom/on"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	tint "github.com/lrstanley/bubbletint/v2"
)

// The IDs of the panes, used to find them in a frame.
const (
	paneNav     bloom.ID = "nav"
	paneReader  bloom.ID = "reader"
	paneDetails bloom.ID = "details"
	paneText    bloom.ID = "text" // the reader's viewport, to scroll it
)

// minWidth and minHeight are the smallest window the reader can be used in.
// The width is the reader's minimum, with its border. The height fits the
// toolbar, the status bar, and a few rows of text.
const minWidth, minHeight = 40, 10

type model struct {
	ui   *bloom.Root
	st   styles
	keys keys
	read readerKeys

	selected int
	text     *bloom.Buffer // the selected article's body
	at       bloom.ViewportPos
}

func newModel() *model {
	m := &model{
		st:   newStyles(theme.New(tint.TintGruvboxDark, colorprofile.TrueColor)),
		keys: defaultKeys(),
		read: defaultReaderKeys(),
		text: bloom.NewBuffer(articles[0].body),
	}
	m.ui = bloom.New(bloom.WithTheme(m.st.theme))
	return m
}

func (m *model) Init() tea.Cmd { return m.ui.Init() }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return m, m.ui.Update(msg)
}

// readerHandlers returns the handlers of the reader's bindings. They scroll
// from the reader's position on screen, and a page is the reader's height
// on screen.
func (m *model) readerHandlers() []key.Handler {
	scroll := func(to func(v bloom.ViewportView) bloom.ViewportPos) func() tea.Cmd {
		return func() tea.Cmd {
			if v, ok := m.ui.Frame().Viewport(paneText); ok {
				m.at = to(v)
			}
			return nil
		}
	}
	return []key.Handler{
		key.Do(m.read.Prev, func() tea.Cmd { m.pick(m.selected - 1); return nil }),
		key.Do(m.read.Next, func() tea.Cmd { m.pick(m.selected + 1); return nil }),
		key.Do(m.read.Down, scroll(func(v bloom.ViewportView) bloom.ViewportPos { return v.Down(1) })),
		key.Do(m.read.Up, scroll(func(v bloom.ViewportView) bloom.ViewportPos { return v.Up(1) })),
		key.Do(m.read.PageDown, scroll(bloom.ViewportView.PageDown)),
		key.Do(m.read.PageUp, scroll(bloom.ViewportView.PageUp)),
	}
}

func (m *model) View() tea.View {
	return m.ui.View(m.layout())
}

// layout places the screen. In a window smaller than the reader needs, it
// places a note that says so instead. The app's bindings go on the
// outermost node.
func (m *model) layout() bloom.Child {
	// The status bar says which panes fit and where the reader is.
	// bloom.Solve finds that out by laying out the frame about to be drawn,
	// without drawing it. The status bar has no text while it is solved.
	// That doesn't affect the result, because the status bar is a Measurer,
	// and is the same size whatever it says.
	size := m.ui.Size()
	status := statusbar{st: &m.st, size: size}
	status.frame = bloom.Solve(size.W, size.H, m.screen(status))
	return bloom.MinSize(minWidth, minHeight, m.screen(status)).
		Keys(key.Do(m.keys.Quit, func() tea.Cmd { return tea.Quit }))
}

// screen places the toolbar above the panes, and the status bar below them.
func (m *model) screen(status statusbar) bloom.Child {
	// As the terminal narrows, the details collapse first, then the list.
	nav := bloom.Fixed(24, bloom.Box(m.st.panel, m.articleList())).
		ID(paneNav).
		Collapsible(2)

	// The text wraps to the reader's width. The wheel scrolls it from
	// anywhere over the reader, including its border, three rows per notch.
	text := bloom.Viewport(m.text).ID(paneText).At(m.at).Wrap(bloom.WrapWords).Style(m.st.prose)
	reader := bloom.Fill(bloom.Box(m.st.pane, text)).
		ID(paneReader).
		Min(40).
		Keys(m.readerHandlers()...).
		On(on.Scroll(func(_, dy int) tea.Cmd {
			if v, ok := m.ui.Frame().Viewport(paneText); ok {
				m.at = v.Down(dy * bloom.DefaultWheelStep)
			}
			return nil
		}))

	info := bloom.Percent(28, details{st: &m.st, art: articles[m.selected]}).
		ID(paneDetails).
		Min(28).
		Collapsible(1)

	return bloom.Column(
		toolbar{st: &m.st, title: "reader"},
		bloom.Fill(bloom.Row(nav, reader, info).Gap(1)),
		bloom.View(status),
	)
}

// articleList returns the list of articles. A click on an article opens it.
func (m *model) articleList() bloom.Child {
	items := make([]bloom.Child, 0, len(articles)+1)
	for i, a := range articles {
		st := m.st.item
		if i == m.selected {
			st = m.st.selected
		}
		items = append(items, bloom.Text(a.title).Style(st).On(on.Click(func() tea.Cmd { m.pick(i); return nil })))
	}
	items = append(items, bloom.Space())
	return bloom.Column(items...)
}

// pick opens article i, scrolled to the top. An index out of range picks the
// first or last article.
func (m *model) pick(i int) {
	m.selected = min(max(i, 0), len(articles)-1)
	m.text.SetContent(articles[m.selected].body)
	m.at = bloom.ViewportPos{}
}

func main() {
	if _, err := tea.NewProgram(newModel()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
