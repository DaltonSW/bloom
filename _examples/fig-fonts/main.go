// Copyright (c) Liam Stanley <liam@liam.sh>. All rights reserved. Use of
// this source code is governed by the MIT license that can be found in
// the LICENSE file.

// Command fig-fonts is a gallery of every FIGlet and TOIlet font bundled
// with package fig.
//
// Each font draws a line of text with one of fig's paints: gradients across
// columns, rows, the diagonal, or glyph by glyph, a palette, a rainbow,
// metal, and a fill for the cells inside letters.
//
// A [fig.TextNode] is a bloom node like any other. Here it is centered on
// the stage, and revealed glyph by glyph with [fig.TextNode.Each] when
// the font changes. A note replaces it when the window is too small for
// its font.
//
// Keys: up/down change the font, left/right change the paint, q quits. Fonts
// and paints can be clicked, and the wheel scrolls through the fonts.
//
// Each key is a binding with an ID, in keys.go, and the footer, a help
// bar, lists them. The styles and paints are made from a bloom/style theme
// in styles.go.
package main

import (
	"fmt"
	"os"
	"slices"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/_examples/internal/theme"
	"bloomfx.dev/bloom/anim"
	"bloomfx.dev/bloom/key"
	"bloomfx.dev/petals/help"
	"bloomfx.dev/petals/media/fig/fonts"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	tint "github.com/lrstanley/bubbletint/v2"
)

// gallery is every bundled font, in the order of fonts.Names. standard is
// the index of figlet's standard font, which is shown first.
var (
	gallery  = fonts.All()
	standard = slices.Index(fonts.Names, "standard")
)

type model struct {
	ui   *bloom.Root
	st   styles
	keys keys
	bar  *help.Bar // lists the keys, at the bottom

	font  int // the font shown, as an index into gallery
	paint int // the paint in use, as an index into st.paints

	reveal anim.Value // how much of a new font's glyphs is revealed, from 0 to 1
}

func newModel() *model {
	m := &model{
		st:     newStyles(theme.New(tint.TintTokyoNight, colorprofile.TrueColor)),
		keys:   defaultKeys(),
		font:   standard,
		reveal: anim.NewValue(1, anim.Duration(300*time.Millisecond), anim.Ease(anim.OutCubic), anim.FPS(60)),
	}
	m.ui = bloom.New(bloom.WithTheme(m.st.theme))
	m.bar = help.NewBar(m.ui).Look(help.Chips)
	return m
}

func (m *model) Init() tea.Cmd { return tea.Batch(m.ui.Init(), m.reveal.Play(0, 1)) }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return m, tea.Batch(m.ui.Update(msg), anim.Update(msg, &m.reveal))
}

func (m *model) View() tea.View {
	return m.ui.View(m.layout())
}

// handlers returns the handlers that change the font or the paint, and quit.
func (m *model) handlers() []key.Handler {
	n := len(m.st.paints)
	return []key.Handler{
		key.Do(m.keys.PrevFont, func() tea.Cmd { return m.stepFont(-1) }),
		key.Do(m.keys.NextFont, func() tea.Cmd { return m.stepFont(1) }),
		key.Do(m.keys.PrevPaint, func() tea.Cmd { return m.pickPaint((m.paint + n - 1) % n) }),
		key.Do(m.keys.NextPaint, func() tea.Cmd { return m.pickPaint((m.paint + 1) % n) }),
		key.Do(m.keys.Quit, func() tea.Cmd { return tea.Quit }),
	}
}

// pickFont shows font i, wrapping around the ends of the gallery, and plays
// its reveal.
func (m *model) pickFont(i int) tea.Cmd {
	m.font = (i + len(gallery)) % len(gallery)
	return m.reveal.Play(0, 1)
}

// stepFont shows the font that is by places after the one shown.
func (m *model) stepFont(by int) tea.Cmd { return m.pickFont(m.font + by) }

// pickPaint uses paint i.
func (m *model) pickPaint(i int) tea.Cmd {
	m.paint = i
	return nil
}

// layout places the font list beside the stage, the paints under the stage,
// and the keys at the bottom. The app's bindings go on the outermost node.
func (m *model) layout() bloom.Child {
	list := fontList{st: &m.st, font: m.font, pick: m.pickFont, step: m.stepFont}
	shown := stage{st: &m.st, font: m.font, paint: m.st.paints[m.paint], reveal: m.reveal.Float()}
	paints := paintBar{st: &m.st, paint: m.paint, pick: m.pickPaint}

	return bloom.Column(
		bloom.Fill(bloom.Row(
			bloom.Fixed(30, list).Collapsible(1),
			bloom.Fill(bloom.Column(
				bloom.Fill(shown),
				paints,
			)).Min(40),
		)),
		bloom.Row(m.bar, bloom.Text("   click picks").Style(m.st.dim)),
	).Keys(m.handlers()...)
}

func main() {
	if _, err := tea.NewProgram(newModel()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
